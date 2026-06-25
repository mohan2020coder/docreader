package organizations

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
	orgs := router.Group("/organizations", middleware.JWTProtected(h.cfg))
	orgs.Get("/", middleware.RequireAdmin(), h.List)
	orgs.Get("/:id", h.Get)
	orgs.Put("/:id", h.Update)
	orgs.Get("/:id/stats", h.Stats)
}

type orgRow struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	LogoURL     *string   `json:"logo_url"`
	StorageUsed int64     `json:"storage_used"`
	StorageLimit int64    `json:"storage_limit"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UpdateOrgRequest struct {
	Name    string `json:"name" validate:"omitempty,max=255"`
	LogoURL string `json:"logo_url"`
}

type OrgStats struct {
	TotalUsers  int64 `json:"total_users"`
	TotalDocs   int64 `json:"total_documents"`
	TotalProjects int64 `json:"total_projects"`
	TotalKB     int64 `json:"total_knowledge_bases"`
	StorageUsed int64 `json:"storage_used"`
	StorageLimit int64 `json:"storage_limit"`
	StoragePercent float64 `json:"storage_percent"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	ctx := context.Background()

	page, limit := validation.ValidatePagination(c.QueryInt("page", 1), c.QueryInt("limit", 20))
	offset := (page - 1) * limit

	var total int
	err := h.db.QueryRow(ctx,
		"SELECT COUNT(*) FROM docreader.organizations WHERE deleted_at IS NULL",
	).Scan(&total)
	if err != nil {
		logger.Error("Failed to count organizations", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list organizations")
	}

	rows, err := h.db.Query(ctx,
		`SELECT id, name, slug, logo_url, storage_used, storage_limit, is_active, created_at, updated_at
		 FROM docreader.organizations WHERE deleted_at IS NULL
		 ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		logger.Error("Failed to query organizations", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list organizations")
	}
	defer rows.Close()

	orgs := make([]orgRow, 0)
	for rows.Next() {
		var o orgRow
		if err := rows.Scan(&o.ID, &o.Name, &o.Slug, &o.LogoURL, &o.StorageUsed, &o.StorageLimit, &o.IsActive, &o.CreatedAt, &o.UpdatedAt); err != nil {
			logger.Error("Failed to scan org row", logger.ErrorField(err))
			continue
		}
		orgs = append(orgs, o)
	}

	return responses.Paginated(c, orgs, total, page, limit)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	orgID := c.Params("id")
	userOrgID := middleware.GetOrganizationID(c)
	userRole := middleware.GetUserRole(c)

	if userRole != "admin" && orgID != userOrgID {
		orgID = userOrgID
	}

	ctx := context.Background()

	var o orgRow
	err := h.db.QueryRow(ctx,
		`SELECT id, name, slug, logo_url, storage_used, storage_limit, is_active, created_at, updated_at
		 FROM docreader.organizations WHERE id = $1 AND deleted_at IS NULL`,
		orgID,
	).Scan(&o.ID, &o.Name, &o.Slug, &o.LogoURL, &o.StorageUsed, &o.StorageLimit, &o.IsActive, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Organization not found")
		}
		logger.Error("Failed to get organization", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get organization")
	}

	return responses.Success(c, o)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	orgID := c.Params("id")
	userOrgID := middleware.GetOrganizationID(c)
	userRole := middleware.GetUserRole(c)

	if userRole != "admin" && orgID != userOrgID {
		return responses.Forbidden(c, "Insufficient permissions")
	}

	if userRole != "admin" {
		orgID = userOrgID
	}

	var req UpdateOrgRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	ctx := context.Background()

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.organizations
		 SET name = COALESCE(NULLIF($1, ''), name),
		     logo_url = COALESCE(NULLIF($2, ''), logo_url),
		     updated_at = NOW()
		 WHERE id = $3 AND deleted_at IS NULL`,
		req.Name, req.LogoURL, orgID,
	)
	if err != nil {
		logger.Error("Failed to update organization", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to update organization")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "Organization not found")
	}

	logger.Info("Organization updated", logger.String("org_id", orgID))
	return h.Get(c)
}

func (h *Handler) Stats(c *fiber.Ctx) error {
	orgID := c.Params("id")
	userOrgID := middleware.GetOrganizationID(c)
	userRole := middleware.GetUserRole(c)

	if userRole != "admin" && orgID != userOrgID {
		orgID = userOrgID
	}

	ctx := context.Background()

	var stats OrgStats
	err := h.db.QueryRow(ctx,
		`SELECT
			COALESCE((SELECT COUNT(*) FROM docreader.users WHERE organization_id = $1 AND deleted_at IS NULL), 0),
			COALESCE((SELECT COUNT(*) FROM docreader.documents WHERE organization_id = $1 AND deleted_at IS NULL), 0),
			COALESCE((SELECT COUNT(*) FROM docreader.projects WHERE organization_id = $1 AND deleted_at IS NULL), 0),
			COALESCE((SELECT COUNT(*) FROM docreader.knowledge_bases WHERE organization_id = $1 AND deleted_at IS NULL), 0)
	`, orgID,
	).Scan(&stats.TotalUsers, &stats.TotalDocs, &stats.TotalProjects, &stats.TotalKB)
	if err != nil {
		logger.Error("Failed to get org stats", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get organization stats")
	}

	err = h.db.QueryRow(ctx,
		`SELECT storage_used, storage_limit FROM docreader.organizations WHERE id = $1`,
		orgID,
	).Scan(&stats.StorageUsed, &stats.StorageLimit)
	if err != nil {
		logger.Error("Failed to get storage info", logger.ErrorField(err))
	}

	if stats.StorageLimit > 0 {
		stats.StoragePercent = float64(stats.StorageUsed) / float64(stats.StorageLimit) * 100
	}

	return responses.Success(c, stats)
}
