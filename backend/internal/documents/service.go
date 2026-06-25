package documents

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/internal/queue"
	"github.com/docreader/backend/internal/storage"
	"github.com/docreader/backend/pkg/logger"
)

var supportedTypes = map[string]string{
	".pdf":  "application/pdf",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".txt":  "text/plain",
	".csv":  "text/csv",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".xls":  "application/vnd.ms-excel",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".tiff": "image/tiff",
	".bmp":  "image/bmp",
}

type Service struct {
	db      *pgxpool.Pool
	rdb     *redis.Client
	storage storage.Driver
	queue   *queue.Queue
	cfg     *config.Config
}

func NewService(db *pgxpool.Pool, rdb *redis.Client, storageDriver storage.Driver, q *queue.Queue, cfg *config.Config) *Service {
	return &Service{
		db:      db,
		rdb:     rdb,
		storage: storageDriver,
		queue:   q,
		cfg:     cfg,
	}
}

type UploadResult struct {
	ID             string `json:"id"`
	Filename       string `json:"filename"`
	OriginalName   string `json:"original_filename"`
	FileSize       int64  `json:"file_size"`
	FileType       string `json:"file_type"`
	MimeType       string `json:"mime_type"`
	Status         string `json:"status"`
	OrganizationID string `json:"organization_id"`
	ProjectID      string `json:"project_id"`
}

func (s *Service) Upload(ctx context.Context, orgID, projectID, userID, kbID string, file io.Reader, headerFilename string, fileSize int64) (*UploadResult, error) {
	ext := strings.ToLower(filepath.Ext(headerFilename))
	mimeType, ok := supportedTypes[ext]
	if !ok {
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}

	if fileSize > s.cfg.UploadMaxSize {
		return nil, fmt.Errorf("file size exceeds maximum allowed size of %d bytes", s.cfg.UploadMaxSize)
	}

	fileData, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	hash := sha256.Sum256(fileData)
	checksum := hex.EncodeToString(hash[:])
	fileID := uuid.New().String()
	storedFilename := fileID + ext
	filePath := fmt.Sprintf("%s/%s/%s", orgID, projectID, storedFilename)

	contentType := mimeType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	err = s.storage.Upload(ctx, filePath, bytes.NewReader(fileData), int64(len(fileData)), contentType)
	if err != nil {
		return nil, fmt.Errorf("failed to store file: %w", err)
	}

	var docID string
	err = s.db.QueryRow(ctx,
		`INSERT INTO docreader.documents
		 (organization_id, project_id, filename, original_filename, file_path, file_size, file_type, mime_type, checksum, storage_driver, uploaded_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 RETURNING id`,
		orgID, projectID, storedFilename, headerFilename, filePath, fileSize, ext, mimeType, checksum, s.cfg.StorageDriver, userID,
	).Scan(&docID)
	if err != nil {
		s.storage.Delete(ctx, filePath)
		return nil, fmt.Errorf("failed to create document record: %w", err)
	}

	orgIDuuid := orgID
	err = s.queue.Enqueue(ctx, "document_processing", queue.JobPayload{
		Type:            "process",
		DocumentID:      docID,
		OrganizationID:  orgIDuuid,
		ProjectID:       projectID,
		UserID:          userID,
		KnowledgeBaseID: kbID,
		FileURL:         filePath,
	})
	if err != nil {
		logger.Warn("Failed to enqueue processing job", logger.ErrorField(err))
	}

	logger.Info("Document uploaded",
		logger.String("document_id", docID),
		logger.String("filename", headerFilename),
		logger.Int64("size", fileSize),
	)

	return &UploadResult{
		ID:             docID,
		Filename:       storedFilename,
		OriginalName:   headerFilename,
		FileSize:       fileSize,
		FileType:       ext,
		MimeType:       mimeType,
		Status:         "pending",
		OrganizationID: orgID,
		ProjectID:      projectID,
	}, nil
}

func (s *Service) Delete(ctx context.Context, docID, orgID string) error {
	var filePath, storageDriver string
	err := s.db.QueryRow(ctx,
		`SELECT file_path, storage_driver FROM docreader.documents
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		docID, orgID,
	).Scan(&filePath, &storageDriver)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	_, err = s.db.Exec(ctx,
		`UPDATE docreader.documents SET deleted_at = NOW(), status = 'deleted', updated_at = NOW()
		 WHERE id = $1 AND organization_id = $2`,
		docID, orgID,
	)
	if err != nil {
		return fmt.Errorf("failed to delete document record: %w", err)
	}

	if err := s.storage.Delete(ctx, filePath); err != nil {
		logger.Warn("Failed to delete file from storage",
			logger.String("file_path", filePath),
			logger.ErrorField(err),
		)
	}

	logger.Info("Document deleted", logger.String("document_id", docID))
	return nil
}

func (s *Service) GetDownloadURL(ctx context.Context, docID, orgID string, expiry time.Duration) (string, error) {
	var filePath string
	err := s.db.QueryRow(ctx,
		`SELECT file_path FROM docreader.documents
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		docID, orgID,
	).Scan(&filePath)
	if err != nil {
		return "", fmt.Errorf("document not found: %w", err)
	}

	url, err := s.storage.GetURL(ctx, filePath, expiry)
	if err != nil {
		return "", fmt.Errorf("failed to generate download URL: %w", err)
	}

	return url, nil
}

func (s *Service) CheckStorageLimit(ctx context.Context, orgID string, fileSize int64) error {
	var storageUsed, storageLimit int64
	err := s.db.QueryRow(ctx,
		`SELECT storage_used, storage_limit FROM docreader.organizations WHERE id = $1`,
		orgID,
	).Scan(&storageUsed, &storageLimit)
	if err != nil {
		return fmt.Errorf("failed to check storage limit: %w", err)
	}

	if storageUsed+fileSize > storageLimit {
		return fmt.Errorf("storage limit exceeded")
	}

	return nil
}

func (s *Service) UpdateStorageUsed(ctx context.Context, orgID string, delta int64) error {
	_, err := s.db.Exec(ctx,
		`UPDATE docreader.organizations SET storage_used = GREATEST(0, storage_used + $1), updated_at = NOW() WHERE id = $2`,
		delta, orgID,
	)
	return err
}

func (s *Service) CreateVersion(ctx context.Context, docID, userID, filePath string, fileSize int64, checksum, changeNotes string) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO docreader.document_versions (document_id, version_number, file_path, file_size, checksum, change_notes, created_by)
		 SELECT $1, COALESCE(MAX(version_number), 0) + 1, $2, $3, $4, $5, $6
		 FROM docreader.document_versions WHERE document_id = $1`,
		docID, filePath, fileSize, checksum, changeNotes, userID,
	)
	return err
}
