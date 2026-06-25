package dashboard

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/internal/middleware"
	"github.com/docreader/backend/pkg/responses"
)

type Handler struct {
	db  *pgxpool.Pool
	cfg *config.JWTConfig
}

func NewHandler(db *pgxpool.Pool, cfg *config.JWTConfig) *Handler {
	return &Handler{db: db, cfg: cfg}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/admin/stats", middleware.JWTProtected(h.cfg), middleware.RequireAdmin(), h.Stats)
}

type SystemStatsResponse struct {
	TotalDocuments      int               `json:"total_documents"`
	TotalKnowledgeBases int               `json:"total_knowledge_bases"`
	TotalUsers          int               `json:"total_users"`
	TotalOrganizations  int               `json:"total_organizations"`
	TotalStorageUsed    int64             `json:"total_storage_used"`
	TotalQueries        int               `json:"total_queries"`
	DocumentsByStatus   map[string]int    `json:"documents_by_status"`
	QueriesOverTime     []QueryCountByDay `json:"queries_over_time"`
}

type QueryCountByDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

func (h *Handler) Stats(c *fiber.Ctx) error {
	ctx := context.Background()

	var stats SystemStatsResponse

	err := h.db.QueryRow(ctx, `
		SELECT
			COALESCE((SELECT COUNT(*) FROM docreader.documents WHERE deleted_at IS NULL), 0),
			COALESCE((SELECT COUNT(*) FROM docreader.knowledge_bases WHERE deleted_at IS NULL), 0),
			COALESCE((SELECT COUNT(*) FROM docreader.users WHERE deleted_at IS NULL), 0),
			COALESCE((SELECT COUNT(*) FROM docreader.organizations WHERE deleted_at IS NULL), 0),
			COALESCE((SELECT COALESCE(SUM(storage_used), 0) FROM docreader.organizations WHERE deleted_at IS NULL), 0),
			COALESCE((SELECT COUNT(*) FROM docreader.messages WHERE role = 'user'), 0)
	`).Scan(
		&stats.TotalDocuments, &stats.TotalKnowledgeBases,
		&stats.TotalUsers, &stats.TotalOrganizations,
		&stats.TotalStorageUsed, &stats.TotalQueries,
	)
	if err != nil {
		return responses.InternalError(c, "Failed to load system stats")
	}

	stats.DocumentsByStatus = make(map[string]int)
	statusRows, err := h.db.Query(ctx, `
		SELECT status, COUNT(*) FROM docreader.documents
		WHERE deleted_at IS NULL GROUP BY status
	`)
	if err == nil {
		defer statusRows.Close()
		for statusRows.Next() {
			var status string
			var count int
			if err := statusRows.Scan(&status, &count); err == nil {
				stats.DocumentsByStatus[status] = count
			}
		}
	}

	stats.QueriesOverTime = make([]QueryCountByDay, 0)
	queryRows, err := h.db.Query(ctx, `
		SELECT DATE(created_at) as day, COUNT(*) as count
		FROM docreader.messages WHERE role = 'user'
		GROUP BY DATE(created_at) ORDER BY day DESC LIMIT 30
	`)
	if err == nil {
		defer queryRows.Close()
		for queryRows.Next() {
			var day time.Time
			var count int
			if err := queryRows.Scan(&day, &count); err == nil {
				stats.QueriesOverTime = append(stats.QueriesOverTime, QueryCountByDay{
					Date:  day.Format("2006-01-02"),
					Count: count,
				})
			}
		}
	}

	return responses.Success(c, stats)
}
