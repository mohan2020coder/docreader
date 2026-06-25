package projects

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
	projects := router.Group("/projects", middleware.JWTProtected(h.cfg))
	projects.Get("/", h.List)
	projects.Post("/", h.Create)
	projects.Get("/:id", h.Get)
	projects.Put("/:id", h.Update)
	projects.Delete("/:id", h.Delete)
}

type ProjectResponse struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	Name           string     `json:"name"`
	Description    *string    `json:"description"`
	CreatedBy      *string    `json:"created_by"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateProjectRequest struct {
	Name        string `json:"name" validate:"required,max=255"`
	Description string `json:"description"`
}

type UpdateProjectRequest struct {
	Name        string `json:"name" validate:"omitempty,max=255"`
	Description string `json:"description"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	page, limit := validation.ValidatePagination(c.QueryInt("page", 1), c.QueryInt("limit", 20))
	offset := (page - 1) * limit

	var total int
	err := h.db.QueryRow(ctx,
		"SELECT COUNT(*) FROM docreader.projects WHERE organization_id = $1 AND deleted_at IS NULL",
		orgID,
	).Scan(&total)
	if err != nil {
		logger.Error("Failed to count projects", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list projects")
	}

	rows, err := h.db.Query(ctx,
		`SELECT id, organization_id, name, description, created_by, is_active, created_at, updated_at
		 FROM docreader.projects
		 WHERE organization_id = $1 AND deleted_at IS NULL
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		orgID, limit, offset,
	)
	if err != nil {
		logger.Error("Failed to query projects", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list projects")
	}
	defer rows.Close()

	projects := make([]ProjectResponse, 0)
	for rows.Next() {
		var p ProjectResponse
		if err := rows.Scan(&p.ID, &p.OrganizationID, &p.Name, &p.Description, &p.CreatedBy, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			logger.Error("Failed to scan project row", logger.ErrorField(err))
			continue
		}
		projects = append(projects, p)
	}

	return responses.Paginated(c, projects, total, page, limit)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.Validate(&req); err != nil {
		if vErr, ok := err.(*validation.ValidationError); ok {
			return responses.ValidationError(c, vErr.Errors)
		}
		return responses.Error(c, fiber.StatusBadRequest, err.Error())
	}

	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)
	ctx := context.Background()

	var project ProjectResponse
	var description *string
	if req.Description != "" {
		description = &req.Description
	}

	err := h.db.QueryRow(ctx,
		`INSERT INTO docreader.projects (organization_id, name, description, created_by)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, organization_id, name, description, created_by, is_active, created_at, updated_at`,
		orgID, req.Name, description, userID,
	).Scan(&project.ID, &project.OrganizationID, &project.Name, &project.Description, &project.CreatedBy, &project.IsActive, &project.CreatedAt, &project.UpdatedAt)
	if err != nil {
		logger.Error("Failed to create project", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to create project")
	}

	logger.Info("Project created",
		logger.String("project_id", project.ID),
		logger.String("name", project.Name),
	)

	return responses.Created(c, project)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	projectID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	var p ProjectResponse
	err := h.db.QueryRow(ctx,
		`SELECT id, organization_id, name, description, created_by, is_active, created_at, updated_at
		 FROM docreader.projects
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		projectID, orgID,
	).Scan(&p.ID, &p.OrganizationID, &p.Name, &p.Description, &p.CreatedBy, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Project not found")
		}
		logger.Error("Failed to get project", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get project")
	}

	return responses.Success(c, p)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	projectID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)

	var req UpdateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	ctx := context.Background()

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.projects
		 SET name = COALESCE(NULLIF($1, ''), name),
		     description = COALESCE(NULLIF($2, ''), description),
		     updated_at = NOW()
		 WHERE id = $3 AND organization_id = $4 AND deleted_at IS NULL`,
		req.Name, req.Description, projectID, orgID,
	)
	if err != nil {
		logger.Error("Failed to update project", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to update project")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "Project not found")
	}

	logger.Info("Project updated", logger.String("project_id", projectID))
	return h.Get(c)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	projectID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.projects SET deleted_at = NOW(), is_active = false, updated_at = NOW()
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		projectID, orgID,
	)
	if err != nil {
		logger.Error("Failed to delete project", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to delete project")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "Project not found")
	}

	logger.Info("Project deleted", logger.String("project_id", projectID))
	return responses.Success(c, map[string]string{"message": "Project deleted successfully"})
}
