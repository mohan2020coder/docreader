package knowledgebase

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/internal/middleware"
	"github.com/docreader/backend/internal/queue"
	"github.com/docreader/backend/pkg/logger"
	"github.com/docreader/backend/pkg/responses"
	"github.com/docreader/backend/pkg/validation"
)

type Handler struct {
	db    *pgxpool.Pool
	cfg   *config.JWTConfig
	queue *queue.Queue
}

func NewHandler(db *pgxpool.Pool, cfg *config.Config, q *queue.Queue) *Handler {
	return &Handler{
		db:    db,
		cfg:   &cfg.JWT,
		queue: q,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	kbs := router.Group("/knowledge-bases", middleware.JWTProtected(h.cfg))
	kbs.Get("/", h.List)
	kbs.Post("/", h.Create)
	kbs.Get("/:id", h.Get)
	kbs.Put("/:id", h.Update)
	kbs.Delete("/:id", h.Delete)
	kbs.Post("/:id/documents", h.AssignDocuments)
	kbs.Delete("/:id/documents/:docId", h.RemoveDocument)
	kbs.Post("/:id/rebuild", h.Rebuild)
	kbs.Get("/:id/status", h.Status)
}

type KBResponse struct {
	ID              string     `json:"id"`
	OrganizationID  string     `json:"organization_id"`
	ProjectID       string     `json:"project_id"`
	Name            string     `json:"name"`
	Description     *string    `json:"description"`
	EmbeddingModel  string     `json:"embedding_model"`
	ChunkSize       int        `json:"chunk_size"`
	ChunkOverlap    int        `json:"chunk_overlap"`
	Status          string     `json:"status"`
	DocumentCount   int        `json:"document_count"`
	VectorCount     int        `json:"vector_count"`
	CreatedBy       *string    `json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateKBRequest struct {
	Name           string `json:"name" validate:"required,max=255"`
	Description    string `json:"description"`
	ProjectID      string `json:"project_id" validate:"required,uuid"`
	EmbeddingModel string `json:"embedding_model" validate:"omitempty"`
	ChunkSize      int    `json:"chunk_size" validate:"omitempty,min=100,max=2000"`
	ChunkOverlap   int    `json:"chunk_overlap" validate:"omitempty,min=0,max=500"`
}

type UpdateKBRequest struct {
	Name           string `json:"name" validate:"omitempty,max=255"`
	Description    string `json:"description"`
	EmbeddingModel string `json:"embedding_model"`
	ChunkSize      int    `json:"chunk_size" validate:"omitempty,min=100,max=2000"`
	ChunkOverlap   int    `json:"chunk_overlap" validate:"omitempty,min=0,max=500"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrganizationID(c)
	projectID := c.Query("project_id")
	if projectID == "" {
		return responses.Error(c, fiber.StatusBadRequest, "project_id query parameter is required")
	}

	ctx := context.Background()

	page, limit := validation.ValidatePagination(c.QueryInt("page", 1), c.QueryInt("limit", 20))
	offset := (page - 1) * limit

	var total int
	err := h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM docreader.knowledge_bases
		 WHERE organization_id = $1 AND project_id = $2 AND deleted_at IS NULL`,
		orgID, projectID,
	).Scan(&total)
	if err != nil {
		logger.Error("Failed to count knowledge bases", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list knowledge bases")
	}

	rows, err := h.db.Query(ctx,
		`SELECT id, organization_id, project_id, name, description, embedding_model,
		        chunk_size, chunk_overlap, status, document_count, vector_count, created_by, created_at, updated_at
		 FROM docreader.knowledge_bases
		 WHERE organization_id = $1 AND project_id = $2 AND deleted_at IS NULL
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		orgID, projectID, limit, offset,
	)
	if err != nil {
		logger.Error("Failed to query knowledge bases", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list knowledge bases")
	}
	defer rows.Close()

	kbs := make([]KBResponse, 0)
	for rows.Next() {
		var kb KBResponse
		if err := rows.Scan(&kb.ID, &kb.OrganizationID, &kb.ProjectID, &kb.Name, &kb.Description, &kb.EmbeddingModel, &kb.ChunkSize, &kb.ChunkOverlap, &kb.Status, &kb.DocumentCount, &kb.VectorCount, &kb.CreatedBy, &kb.CreatedAt, &kb.UpdatedAt); err != nil {
			logger.Error("Failed to scan KB row", logger.ErrorField(err))
			continue
		}
		kbs = append(kbs, kb)
	}

	return responses.Paginated(c, kbs, total, page, limit)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateKBRequest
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

	if req.ChunkSize == 0 {
		req.ChunkSize = 500
	}
	if req.ChunkOverlap == 0 {
		req.ChunkOverlap = 100
	}
	if req.EmbeddingModel == "" {
		req.EmbeddingModel = "all-MiniLM-L6-v2"
	}

	ctx := context.Background()

	var kb KBResponse
	err := h.db.QueryRow(ctx,
		`INSERT INTO docreader.knowledge_bases
		 (organization_id, project_id, name, description, embedding_model, chunk_size, chunk_overlap, created_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, organization_id, project_id, name, description, embedding_model,
		           chunk_size, chunk_overlap, status, document_count, vector_count, created_by, created_at, updated_at`,
		orgID, req.ProjectID, req.Name, req.Description, req.EmbeddingModel, req.ChunkSize, req.ChunkOverlap, userID,
	).Scan(&kb.ID, &kb.OrganizationID, &kb.ProjectID, &kb.Name, &kb.Description, &kb.EmbeddingModel, &kb.ChunkSize, &kb.ChunkOverlap, &kb.Status, &kb.DocumentCount, &kb.VectorCount, &kb.CreatedBy, &kb.CreatedAt, &kb.UpdatedAt)
	if err != nil {
		logger.Error("Failed to create knowledge base", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to create knowledge base")
	}

	logger.Info("Knowledge base created",
		logger.String("kb_id", kb.ID),
		logger.String("name", kb.Name),
	)

	return responses.Created(c, kb)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	kbID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	var kb KBResponse
	err := h.db.QueryRow(ctx,
		`SELECT id, organization_id, project_id, name, description, embedding_model,
		        chunk_size, chunk_overlap, status, document_count, vector_count, created_by, created_at, updated_at
		 FROM docreader.knowledge_bases
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		kbID, orgID,
	).Scan(&kb.ID, &kb.OrganizationID, &kb.ProjectID, &kb.Name, &kb.Description, &kb.EmbeddingModel, &kb.ChunkSize, &kb.ChunkOverlap, &kb.Status, &kb.DocumentCount, &kb.VectorCount, &kb.CreatedBy, &kb.CreatedAt, &kb.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Knowledge base not found")
		}
		logger.Error("Failed to get knowledge base", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get knowledge base")
	}

	return responses.Success(c, kb)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	kbID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)

	var req UpdateKBRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	ctx := context.Background()

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.knowledge_bases
		 SET name = COALESCE(NULLIF($1, ''), name),
		     description = COALESCE(NULLIF($2, ''), description),
		     embedding_model = COALESCE(NULLIF($3, ''), embedding_model),
		     chunk_size = CASE WHEN $4 > 0 THEN $4 ELSE chunk_size END,
		     chunk_overlap = CASE WHEN $5 >= 0 THEN $5 ELSE chunk_overlap END,
		     updated_at = NOW()
		 WHERE id = $6 AND organization_id = $7 AND deleted_at IS NULL`,
		req.Name, req.Description, req.EmbeddingModel, req.ChunkSize, req.ChunkOverlap, kbID, orgID,
	)
	if err != nil {
		logger.Error("Failed to update knowledge base", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to update knowledge base")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "Knowledge base not found")
	}

	logger.Info("Knowledge base updated", logger.String("kb_id", kbID))
	return h.Get(c)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	kbID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.knowledge_bases SET deleted_at = NOW(), status = 'deleted', updated_at = NOW()
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		kbID, orgID,
	)
	if err != nil {
		logger.Error("Failed to delete knowledge base", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to delete knowledge base")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "Knowledge base not found")
	}

	logger.Info("Knowledge base deleted", logger.String("kb_id", kbID))
	return responses.Success(c, map[string]string{"message": "Knowledge base deleted successfully"})
}

func (h *Handler) AssignDocuments(c *fiber.Ctx) error {
	kbID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)

	var req struct {
		DocumentIDs []string `json:"document_ids" validate:"required,min=1"`
	}
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	ctx := context.Background()

	for _, docID := range req.DocumentIDs {
		result, err := h.db.Exec(ctx,
			`UPDATE docreader.documents SET knowledge_base_id = $1, updated_at = NOW()
			 WHERE id = $2 AND organization_id = $3 AND deleted_at IS NULL`,
			kbID, docID, orgID,
		)
		if err != nil {
			logger.Error("Failed to assign document", logger.String("doc_id", docID), logger.ErrorField(err))
			continue
		}
		if result.RowsAffected() > 0 {
			h.db.Exec(ctx,
				`UPDATE docreader.knowledge_bases SET document_count = (
					SELECT COUNT(*) FROM docreader.documents WHERE knowledge_base_id = $1 AND deleted_at IS NULL
				), updated_at = NOW() WHERE id = $1`, kbID,
			)
		}
	}

	return responses.Success(c, map[string]string{"message": "Documents assigned successfully"})
}

func (h *Handler) RemoveDocument(c *fiber.Ctx) error {
	kbID := c.Params("id")
	docID := c.Params("docId")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.documents SET knowledge_base_id = NULL, updated_at = NOW()
		 WHERE id = $1 AND organization_id = $2 AND knowledge_base_id = $3 AND deleted_at IS NULL`,
		docID, orgID, kbID,
	)
	if err != nil {
		logger.Error("Failed to remove document from KB", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to remove document")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "Document not found in this knowledge base")
	}

	h.db.Exec(ctx,
		`UPDATE docreader.knowledge_bases SET document_count = (
			SELECT COUNT(*) FROM docreader.documents WHERE knowledge_base_id = $1 AND deleted_at IS NULL
		), updated_at = NOW() WHERE id = $1`, kbID,
	)

	return responses.Success(c, map[string]string{"message": "Document removed from knowledge base"})
}

func (h *Handler) Rebuild(c *fiber.Ctx) error {
	kbID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	_, err := h.db.Exec(ctx,
		`UPDATE docreader.knowledge_bases SET status = 'indexing', updated_at = NOW() WHERE id = $1 AND organization_id = $2`,
		kbID, orgID,
	)
	if err != nil {
		logger.Error("Failed to update KB status", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to rebuild knowledge base")
	}

	err = h.queue.Enqueue(ctx, "kb_rebuild", queue.JobPayload{
		Type:           "rebuild_embeddings",
		KnowledgeBaseID: kbID,
		OrganizationID: orgID,
	})
	if err != nil {
		logger.Error("Failed to enqueue rebuild job", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to start rebuild")
	}

	return responses.Success(c, map[string]string{"message": "Knowledge base rebuild queued"})
}

func (h *Handler) Status(c *fiber.Ctx) error {
	kbID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	var status, embeddingModel string
	var documentCount, vectorCount int
	err := h.db.QueryRow(ctx,
		`SELECT status, embedding_model, document_count, vector_count
		 FROM docreader.knowledge_bases WHERE id = $1 AND organization_id = $2`,
		kbID, orgID,
	).Scan(&status, &embeddingModel, &documentCount, &vectorCount)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Knowledge base not found")
		}
		logger.Error("Failed to get KB status", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get status")
	}

	type IndexingStatus struct {
		Status        string `json:"status"`
		Model         string `json:"embedding_model"`
		Documents     int    `json:"document_count"`
		Vectors       int    `json:"vector_count"`
		IsIndexed     bool   `json:"is_indexed"`
		IndexProgress string `json:"index_progress"`
	}

	isIndexed := status == "active"
	progress := "complete"
	if status == "indexing" {
		progress = fmt.Sprintf("%d/%d documents indexed", vectorCount, documentCount)
	} else if status == "error" {
		progress = "failed"
	}

	return responses.Success(c, IndexingStatus{
		Status:        status,
		Model:         embeddingModel,
		Documents:     documentCount,
		Vectors:       vectorCount,
		IsIndexed:     isIndexed,
		IndexProgress: progress,
	})
}
