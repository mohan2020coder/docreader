package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/internal/middleware"
	"github.com/docreader/backend/pkg/logger"
	"github.com/docreader/backend/pkg/responses"
	"github.com/docreader/backend/pkg/validation"
)

type Handler struct {
	db     *pgxpool.Pool
	rdb    *redis.Client
	cfg    *config.JWTConfig
	appCfg *config.Config
}

func NewHandler(db *pgxpool.Pool, rdb *redis.Client, cfg *config.JWTConfig, appCfg *config.Config) *Handler {
	return &Handler{
		db:     db,
		rdb:    rdb,
		cfg:    cfg,
		appCfg: appCfg,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.Refresh)
	auth.Post("/logout", h.Logout)
	auth.Post("/forgot-password", h.ForgotPassword)
	auth.Post("/reset-password", h.ResetPassword)

	me := auth.Group("/me", middleware.JWTProtected(h.cfg))
	me.Get("/", h.Me)
}

func (h *Handler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.Validate(&req); err != nil {
		if vErr, ok := err.(*validation.ValidationError); ok {
			return responses.ValidationError(c, vErr.Errors)
		}
		return responses.Error(c, fiber.StatusBadRequest, err.Error())
	}

	ctx := context.Background()

	tx, err := h.db.Begin(ctx)
	if err != nil {
		logger.Error("Failed to begin transaction", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to create account")
	}
	defer tx.Rollback(ctx)

	var existingEmail string
	err = tx.QueryRow(ctx, "SELECT email FROM docreader.users WHERE email = $1 AND deleted_at IS NULL", req.Email).Scan(&existingEmail)
	if err == nil {
		return responses.Conflict(c, "Email already registered")
	}
	if err != pgx.ErrNoRows {
		logger.Error("Failed to check existing email", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to create account")
	}

	var orgID string
	err = tx.QueryRow(ctx,
		`INSERT INTO docreader.organizations (name, slug) VALUES ($1, $2) RETURNING id`,
		req.OrgName, req.OrgSlug,
	).Scan(&orgID)
	if err != nil {
		logger.Error("Failed to create organization", logger.ErrorField(err))
		return responses.Error(c, fiber.StatusConflict, "Organization slug already exists")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		logger.Error("Failed to hash password", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to create account")
	}

	var userID string
	now := time.Now()
	err = tx.QueryRow(ctx,
		`INSERT INTO docreader.users (organization_id, email, password_hash, first_name, last_name, role, email_verified_at)
		 VALUES ($1, $2, $3, $4, $5, 'admin', $6) RETURNING id`,
		orgID, req.Email, string(passwordHash), req.FirstName, req.LastName, now,
	).Scan(&userID)
	if err != nil {
		logger.Error("Failed to create user", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to create account")
	}

	if err := tx.Commit(ctx); err != nil {
		logger.Error("Failed to commit transaction", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to create account")
	}

	logger.Info("User registered",
		logger.String("user_id", userID),
		logger.String("org_id", orgID),
		logger.String("email", req.Email),
	)

	tokens, err := h.generateTokens(ctx, userID, orgID, "admin", req.Email)
	if err != nil {
		return responses.InternalError(c, "Account created but failed to generate tokens")
	}

	return responses.Created(c, tokens)
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.Validate(&req); err != nil {
		if vErr, ok := err.(*validation.ValidationError); ok {
			return responses.ValidationError(c, vErr.Errors)
		}
		return responses.Error(c, fiber.StatusBadRequest, err.Error())
	}

	ctx := context.Background()

	var user struct {
		ID             string
		OrganizationID string
		PasswordHash   string
		FirstName      string
		LastName       string
		Role           string
		Email          string
	}

	err := h.db.QueryRow(ctx,
		`SELECT id, organization_id, password_hash, first_name, last_name, role, email
		 FROM docreader.users
		 WHERE email = $1 AND is_active = true AND deleted_at IS NULL`,
		req.Email,
	).Scan(
		&user.ID, &user.OrganizationID, &user.PasswordHash,
		&user.FirstName, &user.LastName, &user.Role, &user.Email,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.Error(c, fiber.StatusUnauthorized, "Invalid email or password")
		}
		logger.Error("Failed to query user", logger.ErrorField(err))
		return responses.InternalError(c, "Login failed")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return responses.Error(c, fiber.StatusUnauthorized, "Invalid email or password")
	}

	now := time.Now()
	_, _ = h.db.Exec(ctx,
		"UPDATE docreader.users SET last_login_at = $1 WHERE id = $2",
		now, user.ID,
	)

	logger.Info("User logged in",
		logger.String("user_id", user.ID),
		logger.String("email", user.Email),
	)

	tokens, err := h.generateTokens(ctx, user.ID, user.OrganizationID, user.Role, user.Email)
	if err != nil {
		return responses.InternalError(c, "Login failed")
	}

	return responses.Success(c, tokens)
}

func (h *Handler) Refresh(c *fiber.Ctx) error {
	var req RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.Validate(&req); err != nil {
		if vErr, ok := err.(*validation.ValidationError); ok {
			return responses.ValidationError(c, vErr.Errors)
		}
		return responses.Error(c, fiber.StatusBadRequest, err.Error())
	}

	ctx := context.Background()

	refreshKey := "refresh_token:" + req.RefreshToken
	data, err := h.rdb.Get(ctx, refreshKey).Result()
	if err != nil {
		return responses.Unauthorized(c, "Invalid or expired refresh token")
	}

	var tokenData struct {
		UserID string `json:"user_id"`
		OrgID  string `json:"org_id"`
		Role   string `json:"role"`
		Email  string `json:"email"`
	}
	if err := json.Unmarshal([]byte(data), &tokenData); err != nil {
		return responses.Unauthorized(c, "Invalid refresh token data")
	}

	h.rdb.Del(ctx, refreshKey)

	tokens, err := h.generateTokens(ctx, tokenData.UserID, tokenData.OrgID, tokenData.Role, tokenData.Email)
	if err != nil {
		return responses.InternalError(c, "Failed to refresh token")
	}

	return responses.Success(c, tokens)
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	var req RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.RefreshToken != "" {
		ctx := context.Background()
		h.rdb.Del(ctx, "refresh_token:"+req.RefreshToken)
	}

	logger.Info("User logged out")
	return responses.Success(c, map[string]string{"message": "Logged out successfully"})
}

func (h *Handler) ForgotPassword(c *fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.Validate(&req); err != nil {
		if vErr, ok := err.(*validation.ValidationError); ok {
			return responses.ValidationError(c, vErr.Errors)
		}
		return responses.Error(c, fiber.StatusBadRequest, err.Error())
	}

	ctx := context.Background()

	var userID string
	err := h.db.QueryRow(ctx,
		"SELECT id FROM docreader.users WHERE email = $1 AND is_active = true AND deleted_at IS NULL",
		req.Email,
	).Scan(&userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.Success(c, map[string]string{"message": "If the email exists, a reset link has been sent"})
		}
		logger.Error("Failed to query user for password reset", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to process request")
	}

	resetToken := generateResetToken()
	resetKey := "password_reset:" + resetToken
	h.rdb.Set(ctx, resetKey, userID, 1*time.Hour)

	logger.Info("Password reset requested",
		logger.String("user_id", userID),
		logger.String("email", req.Email),
	)

	return responses.Success(c, map[string]string{
		"message": "If the email exists, a reset link has been sent",
		"reset_token": resetToken,
	})
}

func (h *Handler) ResetPassword(c *fiber.Ctx) error {
	var req ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.Validate(&req); err != nil {
		if vErr, ok := err.(*validation.ValidationError); ok {
			return responses.ValidationError(c, vErr.Errors)
		}
		return responses.Error(c, fiber.StatusBadRequest, err.Error())
	}

	ctx := context.Background()

	resetKey := "password_reset:" + req.Token
	userID, err := h.rdb.Get(ctx, resetKey).Result()
	if err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid or expired reset token")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		logger.Error("Failed to hash password", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to reset password")
	}

	_, err = h.db.Exec(ctx,
		"UPDATE docreader.users SET password_hash = $1, updated_at = NOW() WHERE id = $2",
		string(passwordHash), userID,
	)
	if err != nil {
		logger.Error("Failed to update password", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to reset password")
	}

	h.rdb.Del(ctx, resetKey)

	logger.Info("Password reset completed", logger.String("user_id", userID))

	return responses.Success(c, map[string]string{"message": "Password reset successfully"})
}

func (h *Handler) Me(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return responses.Unauthorized(c, "User not authenticated")
	}

	ctx := context.Background()

	var user UserResponse
	var firstName, lastName, avatarURL *string
	var emailVerifiedAt *time.Time
	var lastLoginAt *time.Time
	var isActive bool

	err := h.db.QueryRow(ctx,
		`SELECT id, organization_id, email, first_name, last_name, role, avatar_url,
		        is_active, email_verified_at, last_login_at, created_at, updated_at
		 FROM docreader.users WHERE id = $1 AND deleted_at IS NULL`,
		userID,
	).Scan(
		&user.ID, &user.OrganizationID, &user.Email,
		&firstName, &lastName, &user.Role, &avatarURL,
		&isActive, &emailVerifiedAt, &lastLoginAt,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "User not found")
		}
		logger.Error("Failed to query user", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get user profile")
	}

	if firstName != nil {
		user.FirstName = *firstName
	}
	if lastName != nil {
		user.LastName = *lastName
	}
	if avatarURL != nil {
		user.AvatarURL = *avatarURL
	}
	user.IsActive = isActive
	user.EmailVerified = emailVerifiedAt != nil
	user.LastLoginAt = lastLoginAt

	return responses.Success(c, user)
}

func (h *Handler) generateTokens(ctx context.Context, userID, orgID, role, email string) (*AuthResponse, error) {
	now := time.Now()
	accessExp := now.Add(h.cfg.Expiration)

	accessClaims := jwt.MapClaims{
		"sub":   userID,
		"org":   orgID,
		"role":  role,
		"email": email,
		"type":  "access",
		"iat":   now.Unix(),
		"exp":   accessExp.Unix(),
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenStr, err := accessToken.SignedString([]byte(h.cfg.Secret))
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	refreshToken := generateRefreshToken()

	refreshData, _ := json.Marshal(map[string]string{
		"user_id": userID,
		"org_id":  orgID,
		"role":    role,
		"email":   email,
	})

	err = h.rdb.Set(ctx, "refresh_token:"+refreshToken, refreshData, h.cfg.RefreshExpiration).Err()
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	userResp := UserResponse{
		ID:             userID,
		OrganizationID: orgID,
		Email:          email,
		Role:           role,
		IsActive:       true,
		EmailVerified:  true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	return &AuthResponse{
		AccessToken:  accessTokenStr,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(h.cfg.Expiration.Seconds()),
		User:         userResp,
	}, nil
}

func generateRefreshToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func generateResetToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}
