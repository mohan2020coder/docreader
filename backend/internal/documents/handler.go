package documents

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/internal/middleware"
	"github.com/docreader/backend/internal/queue"
	"github.com/docreader/backend/internal/storage"
	"github.com/docreader/backend/pkg/logger"
	"github.com/docreader/backend/pkg/responses"
	"github.com/docreader/backend/pkg/validation"
)

type Handler struct {
	db      *pgxpool.Pool
	rdb     *redis.Client
	service *Service
	cfg     *config.JWTConfig
}

func NewHandler(db *pgxpool.Pool, rdb *redis.Client, storageDriver storage.Driver, q *queue.Queue, cfg *config.Config) *Handler {
	return &Handler{
		db:      db,
		rdb:     rdb,
		service: NewService(db, rdb, storageDriver, q, cfg),
		cfg:     &cfg.JWT,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	docs := router.Group("/documents", middleware.JWTProtected(h.cfg))
	docs.Post("/upload", h.Upload)
	docs.Get("/", h.List)
	docs.Get("/:id", h.Get)
	docs.Delete("/:id", h.Delete)
	docs.Get("/:id/download", h.Download)
	docs.Get("/:id/versions", h.Versions)
	docs.Post("/:id/reprocess", h.Reprocess)
}

type DocumentResponse struct {
	ID              string     `json:"id"`
	OrganizationID  string     `json:"organization_id"`
	ProjectID       string     `json:"project_id"`
	KnowledgeBaseID *string    `json:"knowledge_base_id"`
	Filename        string     `json:"filename"`
	OriginalFilename string    `json:"original_filename"`
	FileSize        int64      `json:"file_size"`
	FileType        string     `json:"file_type"`
	MimeType        string     `json:"mime_type"`
	PageCount       int        `json:"page_count"`
	ChunkCount      int        `json:"chunk_count"`
	Status          string     `json:"status"`
	ProcessingError *string    `json:"processing_error"`
	UploadedBy      *string    `json:"uploaded_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (h *Handler) Upload(c *fiber.Ctx) error {
	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)
	projectID := c.Query("project_id")
	kbID := c.Query("knowledge_base_id")

	if projectID == "" {
		return responses.Error(c, fiber.StatusBadRequest, "project_id query parameter is required")
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "No file provided")
	}

	if err := validation.ValidateFileHeader(fileHeader); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, err.Error())
	}

	if fileHeader.Size > h.service.cfg.UploadMaxSize {
		return responses.Error(c, fiber.StatusRequestEntityTooLarge,
			"File size exceeds maximum allowed size")
	}

	if err := h.service.CheckStorageLimit(c.Context(), orgID, fileHeader.Size); err != nil {
		return responses.Error(c, fiber.StatusPaymentRequired, err.Error())
	}

	file, err := fileHeader.Open()
	if err != nil {
		logger.Error("Failed to open file", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to process file")
	}
	defer file.Close()

	result, err := h.service.Upload(c.Context(), orgID, projectID, userID, kbID, file, fileHeader.Filename, fileHeader.Size)
	if err != nil {
		logger.Error("Failed to upload document", logger.ErrorField(err))
		return responses.Error(c, fiber.StatusInternalServerError, "Failed to upload document: "+err.Error())
	}

	if err := h.service.UpdateStorageUsed(c.Context(), orgID, fileHeader.Size); err != nil {
		logger.Warn("Failed to update storage used", logger.ErrorField(err))
	}

	if kbID != "" {
		_, _ = h.db.Exec(c.Context(),
			`UPDATE docreader.documents SET knowledge_base_id = $1, updated_at = NOW() WHERE id = $2`,
			kbID, result.ID,
		)
	}

	return responses.Created(c, result)
}

func (h *Handler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	page, limit := validation.ValidatePagination(c.QueryInt("page", 1), c.QueryInt("limit", 20))
	offset := (page - 1) * limit

	projectID := c.Query("project_id")
	kbID := c.Query("knowledge_base_id")
	status := c.Query("status")

	where := "WHERE organization_id = $1 AND deleted_at IS NULL"
	args := []interface{}{orgID}
	argIdx := 2

	if projectID != "" {
		where += fmt.Sprintf(" AND project_id = $%d", argIdx)
		args = append(args, projectID)
		argIdx++
	}
	if kbID != "" {
		where += fmt.Sprintf(" AND knowledge_base_id = $%d", argIdx)
		args = append(args, kbID)
		argIdx++
	}
	if status != "" {
		where += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM docreader.documents " + where
	err := h.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		logger.Error("Failed to count documents", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list documents")
	}

	query := fmt.Sprintf(
		`SELECT id, organization_id, project_id, knowledge_base_id, filename, original_filename,
		        file_size, file_type, mime_type, page_count, chunk_count, status, processing_error, uploaded_by, created_at, updated_at
		 FROM docreader.documents %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1,
	)
	args = append(args, limit, offset)

	rows, err := h.db.Query(ctx, query, args...)
	if err != nil {
		logger.Error("Failed to query documents", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list documents")
	}
	defer rows.Close()

	docs := make([]DocumentResponse, 0)
	for rows.Next() {
		var d DocumentResponse
		if err := rows.Scan(&d.ID, &d.OrganizationID, &d.ProjectID, &d.KnowledgeBaseID, &d.Filename, &d.OriginalFilename, &d.FileSize, &d.FileType, &d.MimeType, &d.PageCount, &d.ChunkCount, &d.Status, &d.ProcessingError, &d.UploadedBy, &d.CreatedAt, &d.UpdatedAt); err != nil {
			logger.Error("Failed to scan document row", logger.ErrorField(err))
			continue
		}
		docs = append(docs, d)
	}

	return responses.Paginated(c, docs, total, page, limit)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	docID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	var d DocumentResponse
	err := h.db.QueryRow(ctx,
		`SELECT id, organization_id, project_id, knowledge_base_id, filename, original_filename,
		        file_size, file_type, mime_type, page_count, chunk_count, status, processing_error, uploaded_by, created_at, updated_at
		 FROM docreader.documents
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		docID, orgID,
	).Scan(&d.ID, &d.OrganizationID, &d.ProjectID, &d.KnowledgeBaseID, &d.Filename, &d.OriginalFilename, &d.FileSize, &d.FileType, &d.MimeType, &d.PageCount, &d.ChunkCount, &d.Status, &d.ProcessingError, &d.UploadedBy, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Document not found")
		}
		logger.Error("Failed to get document", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get document")
	}

	return responses.Success(c, d)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	docID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)

	if err := h.service.Delete(c.Context(), docID, orgID); err != nil {
		if err.Error() == "document not found" {
			return responses.NotFound(c, "Document not found")
		}
		logger.Error("Failed to delete document", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to delete document")
	}

	return responses.Success(c, map[string]string{"message": "Document deleted successfully"})
}

func (h *Handler) Download(c *fiber.Ctx) error {
	docID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)

	url, err := h.service.GetDownloadURL(c.Context(), docID, orgID, 15*time.Minute)
	if err != nil {
		if err.Error() == "document not found" {
			return responses.NotFound(c, "Document not found")
		}
		logger.Error("Failed to generate download URL", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to generate download URL")
	}

	return responses.Success(c, map[string]string{
		"url":       url,
		"expires_in": "900",
	})
}

func (h *Handler) Versions(c *fiber.Ctx) error {
	docID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	rows, err := h.db.Query(ctx,
		`SELECT dv.id, dv.document_id, dv.version_number, dv.file_path, dv.file_size,
		        dv.checksum, dv.change_notes, dv.created_by, dv.created_at
		 FROM docreader.document_versions dv
		 JOIN docreader.documents d ON d.id = dv.document_id
		 WHERE dv.document_id = $1 AND d.organization_id = $2 AND d.deleted_at IS NULL
		 ORDER BY dv.version_number DESC`,
		docID, orgID,
	)
	if err != nil {
		logger.Error("Failed to query document versions", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list versions")
	}
	defer rows.Close()

	type VersionResponse struct {
		ID            string    `json:"id"`
		DocumentID    string    `json:"document_id"`
		VersionNumber int       `json:"version_number"`
		FilePath      string    `json:"file_path"`
		FileSize      int64     `json:"file_size"`
		Checksum      *string   `json:"checksum"`
		ChangeNotes   *string   `json:"change_notes"`
		CreatedBy     *string   `json:"created_by"`
		CreatedAt     time.Time `json:"created_at"`
	}

	versions := make([]VersionResponse, 0)
	for rows.Next() {
		var v VersionResponse
		if err := rows.Scan(&v.ID, &v.DocumentID, &v.VersionNumber, &v.FilePath, &v.FileSize, &v.Checksum, &v.ChangeNotes, &v.CreatedBy, &v.CreatedAt); err != nil {
			logger.Error("Failed to scan version row", logger.ErrorField(err))
			continue
		}
		versions = append(versions, v)
	}

	return responses.Success(c, versions)
}

func (h *Handler) Reprocess(c *fiber.Ctx) error {
	docID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	ctx := context.Background()

	var filePath, status string
	var kbID *string
	err := h.db.QueryRow(ctx,
		`SELECT file_path, status, knowledge_base_id FROM docreader.documents
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		docID, orgID,
	).Scan(&filePath, &status, &kbID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Document not found")
		}
		logger.Error("Failed to get document for reprocess", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to reprocess document")
	}

	_, err = h.db.Exec(ctx,
		`UPDATE docreader.documents SET status = 'pending', processing_error = NULL, updated_at = NOW() WHERE id = $1`,
		docID,
	)
	if err != nil {
		logger.Error("Failed to reset document status", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to reprocess document")
	}

	kbValue := ""
	if kbID != nil {
		kbValue = *kbID
	}

	err = h.service.queue.Enqueue(ctx, "document_processing", queue.JobPayload{
		Type:            "reprocess",
		DocumentID:      docID,
		OrganizationID:  orgID,
		KnowledgeBaseID: kbValue,
		FileURL:         filePath,
	})
	if err != nil {
		logger.Error("Failed to enqueue reprocess job", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to reprocess document")
	}

	logger.Info("Document queued for reprocessing", logger.String("document_id", docID))

	return responses.Success(c, map[string]string{
		"message": "Document queued for reprocessing",
		"id":      docID,
	})
}
