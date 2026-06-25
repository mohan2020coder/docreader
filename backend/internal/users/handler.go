package users

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/internal/middleware"
	"github.com/docreader/backend/pkg/logger"
	"github.com/docreader/backend/pkg/responses"
	"github.com/docreader/backend/pkg/validation"
)

type Handler struct {
	db  *pgxpool.Pool
	cfg *config.JWTConfig
}

func NewHandler(db *pgxpool.Pool, cfg *config.JWTConfig) *Handler {
	return &Handler{db: db, cfg: cfg}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	users := router.Group("/users", middleware.JWTProtected(h.cfg))
	users.Get("/", middleware.RequireAdmin(), h.List)
	users.Get("/:id", h.Get)
	users.Put("/:id", h.Update)
	users.Delete("/:id", h.Delete)
	users.Put("/:id/role", middleware.RequireAdmin(), h.UpdateRole)
}

type userRow struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	Email          string     `json:"email"`
	FirstName      *string    `json:"first_name"`
	LastName       *string    `json:"last_name"`
	Role           string     `json:"role"`
	AvatarURL      *string    `json:"avatar_url"`
	IsActive       bool       `json:"is_active"`
	EmailVerified  bool       `json:"email_verified"`
	LastLoginAt    *time.Time `json:"last_login_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type UpdateUserRequest struct {
	FirstName string `json:"first_name" validate:"omitempty,max=100"`
	LastName  string `json:"last_name" validate:"omitempty,max=100"`
}

type UpdateRoleRequest struct {
	Role string `json:"role" validate:"required,role"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	page, limit := validation.ValidatePagination(c.QueryInt("page", 1), c.QueryInt("limit", 20))
	offset := (page - 1) * limit

	var total int
	err := h.db.QueryRow(ctx,
		"SELECT COUNT(*) FROM docreader.users WHERE organization_id = $1 AND deleted_at IS NULL",
		orgID,
	).Scan(&total)
	if err != nil {
		logger.Error("Failed to count users", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list users")
	}

	rows, err := h.db.Query(ctx,
		`SELECT id, organization_id, email, first_name, last_name, role, avatar_url,
		        is_active, email_verified_at IS NOT NULL, last_login_at, created_at, updated_at
		 FROM docreader.users
		 WHERE organization_id = $1 AND deleted_at IS NULL
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		orgID, limit, offset,
	)
	if err != nil {
		logger.Error("Failed to query users", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list users")
	}
	defer rows.Close()

	users := make([]userRow, 0)
	for rows.Next() {
		var u userRow
		if err := rows.Scan(&u.ID, &u.OrganizationID, &u.Email, &u.FirstName, &u.LastName, &u.Role, &u.AvatarURL, &u.IsActive, &u.EmailVerified, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt); err != nil {
			logger.Error("Failed to scan user row", logger.ErrorField(err))
			continue
		}
		users = append(users, u)
	}

	return responses.Paginated(c, users, total, page, limit)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	userID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	var u struct {
		ID            string     `json:"id"`
		OrganizationID string    `json:"organization_id"`
		Email         string     `json:"email"`
		FirstName     *string    `json:"first_name"`
		LastName      *string    `json:"last_name"`
		Role          string     `json:"role"`
		AvatarURL     *string    `json:"avatar_url"`
		IsActive      bool       `json:"is_active"`
		EmailVerified bool       `json:"email_verified"`
		LastLoginAt   *time.Time `json:"last_login_at"`
		CreatedAt     time.Time  `json:"created_at"`
		UpdatedAt     time.Time  `json:"updated_at"`
	}

	err := h.db.QueryRow(ctx,
		`SELECT id, organization_id, email, first_name, last_name, role, avatar_url,
		        is_active, email_verified_at IS NOT NULL, last_login_at, created_at, updated_at
		 FROM docreader.users
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		userID, orgID,
	).Scan(&u.ID, &u.OrganizationID, &u.Email, &u.FirstName, &u.LastName, &u.Role, &u.AvatarURL, &u.IsActive, &u.EmailVerified, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "User not found")
		}
		logger.Error("Failed to get user", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get user")
	}

	return responses.Success(c, u)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	userID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	currentUserID := middleware.GetUserID(c)
	currentRole := middleware.GetUserRole(c)

	if currentUserID != userID && currentRole != "admin" {
		return responses.Forbidden(c, "You can only update your own profile")
	}

	var req UpdateUserRequest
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

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.users
		 SET first_name = COALESCE(NULLIF($1, ''), first_name),
		     last_name = COALESCE(NULLIF($2, ''), last_name),
		     updated_at = NOW()
		 WHERE id = $3 AND organization_id = $4 AND deleted_at IS NULL`,
		req.FirstName, req.LastName, userID, orgID,
	)
	if err != nil {
		logger.Error("Failed to update user", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to update user")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "User not found")
	}

	logger.Info("User updated", logger.String("user_id", userID))
	return h.Get(c)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	userID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.users SET deleted_at = NOW(), is_active = false, updated_at = NOW()
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		userID, orgID,
	)
	if err != nil {
		logger.Error("Failed to delete user", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to delete user")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "User not found")
	}

	logger.Info("User deleted", logger.String("user_id", userID))
	return responses.Success(c, map[string]string{"message": "User deleted successfully"})
}

func (h *Handler) UpdateRole(c *fiber.Ctx) error {
	userID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)

	var req UpdateRoleRequest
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

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.users SET role = $1, updated_at = NOW()
		 WHERE id = $2 AND organization_id = $3 AND deleted_at IS NULL`,
		req.Role, userID, orgID,
	)
	if err != nil {
		logger.Error("Failed to update user role", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to update user role")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "User not found")
	}

	logger.Info("User role updated",
		logger.String("user_id", userID),
		logger.String("new_role", req.Role),
	)

	return h.Get(c)
}
