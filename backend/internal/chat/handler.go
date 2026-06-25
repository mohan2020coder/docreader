package chat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/internal/middleware"
	"github.com/docreader/backend/pkg/logger"
	"github.com/docreader/backend/pkg/responses"
	"github.com/docreader/backend/pkg/validation"
)

type Handler struct {
	db        *pgxpool.Pool
	rdb       *redis.Client
	cfg       *config.Config
	wsHandler *WSHandler
}

func NewHandler(db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *Handler {
	return &Handler{
		db:        db,
		rdb:       rdb,
		cfg:       cfg,
		wsHandler: NewWSHandler(db, rdb, cfg),
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	convs := router.Group("/conversations", middleware.JWTProtected(&h.cfg.JWT))
	convs.Get("/", h.List)
	convs.Post("/", h.Create)
	convs.Get("/:id", h.Get)
	convs.Delete("/:id", h.Delete)
	convs.Put("/:id", h.Update)
	convs.Post("/:id/messages", h.SendMessage)
	convs.Post("/:id/messages/stream", h.StreamMessage)
	convs.Get("/:id/messages", h.ListMessages)

	router.Get("/ws/chat/:conversationId", h.wsHandler.WSUpgrade, websocket.New(h.wsHandler.HandleWebSocket, websocket.Config{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
	}))
}

type ConversationResponse struct {
	ID              string     `json:"id"`
	OrganizationID  string     `json:"organization_id"`
	ProjectID       *string    `json:"project_id"`
	KnowledgeBaseID *string    `json:"knowledge_base_id"`
	UserID          string     `json:"user_id"`
	Title           *string    `json:"title"`
	MessageCount    int        `json:"message_count"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateConversationRequest struct {
	ProjectID       string `json:"project_id" validate:"omitempty,uuid"`
	KnowledgeBaseID string `json:"knowledge_base_id" validate:"omitempty,uuid"`
	Title           string `json:"title" validate:"omitempty,max=500"`
}

type MessageRequest struct {
	Content         string `json:"content" validate:"required"`
	KnowledgeBaseID string `json:"knowledge_base_id" validate:"omitempty,uuid"`
}

type MessageResponse struct {
	ID                string                   `json:"id"`
	ConversationID    string                   `json:"conversation_id"`
	Role              string                   `json:"role"`
	Content           string                   `json:"content"`
	TokensUsed        int                      `json:"tokens_used"`
	Citations         []map[string]interface{} `json:"citations"`
	SuggestedQuestions []string                `json:"suggested_questions"`
	CreatedAt         time.Time                `json:"created_at"`
}

func (h *Handler) List(c *fiber.Ctx) error {
	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)
	ctx := context.Background()

	page, limit := validation.ValidatePagination(c.QueryInt("page", 1), c.QueryInt("limit", 20))
	offset := (page - 1) * limit

	projectID := c.Query("project_id")

	where := "WHERE organization_id = $1 AND user_id = $2 AND deleted_at IS NULL"
	args := []interface{}{orgID, userID}
	argIdx := 3

	if projectID != "" {
		where += " AND project_id = $3"
		args = append(args, projectID)
		argIdx = 4
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM docreader.conversations " + where
	err := h.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		logger.Error("Failed to count conversations", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list conversations")
	}

	query := fmt.Sprintf(
		`SELECT id, organization_id, project_id, knowledge_base_id, user_id, title, message_count, is_active, created_at, updated_at
		 FROM docreader.conversations %s ORDER BY updated_at DESC LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1,
	)
	args = append(args, limit, offset)

	rows, err := h.db.Query(ctx, query, args...)
	if err != nil {
		logger.Error("Failed to query conversations", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list conversations")
	}
	defer rows.Close()

	convs := make([]ConversationResponse, 0)
	for rows.Next() {
		var conv ConversationResponse
		if err := rows.Scan(&conv.ID, &conv.OrganizationID, &conv.ProjectID, &conv.KnowledgeBaseID, &conv.UserID, &conv.Title, &conv.MessageCount, &conv.IsActive, &conv.CreatedAt, &conv.UpdatedAt); err != nil {
			logger.Error("Failed to scan conversation row", logger.ErrorField(err))
			continue
		}
		convs = append(convs, conv)
	}

	return responses.Paginated(c, convs, total, page, limit)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateConversationRequest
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

	title := req.Title
	if title == "" {
		title = "New Chat"
	}

	var projectID, kbID *string
	if req.ProjectID != "" {
		projectID = &req.ProjectID
	}
	if req.KnowledgeBaseID != "" {
		kbID = &req.KnowledgeBaseID
	}

	var conv ConversationResponse
	err := h.db.QueryRow(ctx,
		`INSERT INTO docreader.conversations (organization_id, project_id, knowledge_base_id, user_id, title)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, organization_id, project_id, knowledge_base_id, user_id, title, message_count, is_active, created_at, updated_at`,
		orgID, projectID, kbID, userID, title,
	).Scan(&conv.ID, &conv.OrganizationID, &conv.ProjectID, &conv.KnowledgeBaseID, &conv.UserID, &conv.Title, &conv.MessageCount, &conv.IsActive, &conv.CreatedAt, &conv.UpdatedAt)
	if err != nil {
		logger.Error("Failed to create conversation", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to create conversation")
	}

	logger.Info("Conversation created",
		logger.String("conversation_id", conv.ID),
	)

	return responses.Created(c, conv)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	convID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)
	ctx := context.Background()

	var conv ConversationResponse
	err := h.db.QueryRow(ctx,
		`SELECT id, organization_id, project_id, knowledge_base_id, user_id, title, message_count, is_active, created_at, updated_at
		 FROM docreader.conversations
		 WHERE id = $1 AND organization_id = $2 AND user_id = $3 AND deleted_at IS NULL`,
		convID, orgID, userID,
	).Scan(&conv.ID, &conv.OrganizationID, &conv.ProjectID, &conv.KnowledgeBaseID, &conv.UserID, &conv.Title, &conv.MessageCount, &conv.IsActive, &conv.CreatedAt, &conv.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Conversation not found")
		}
		logger.Error("Failed to get conversation", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to get conversation")
	}

	return responses.Success(c, conv)
}

type UpdateConversationRequest struct {
	Title           *string `json:"title" validate:"omitempty,max=500"`
	KnowledgeBaseID *string `json:"knowledge_base_id" validate:"omitempty"`
}

func (h *Handler) Update(c *fiber.Ctx) error {
	convID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)

	var req UpdateConversationRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	ctx := context.Background()

	if req.Title != nil {
		result, err := h.db.Exec(ctx,
			`UPDATE docreader.conversations SET title = $1, updated_at = NOW()
			 WHERE id = $2 AND organization_id = $3 AND user_id = $4 AND deleted_at IS NULL`,
			*req.Title, convID, orgID, userID,
		)
		if err != nil {
			logger.Error("Failed to update conversation title", logger.ErrorField(err))
			return responses.InternalError(c, "Failed to update conversation")
		}
		if result.RowsAffected() == 0 {
			return responses.NotFound(c, "Conversation not found")
		}
	}

	if req.KnowledgeBaseID != nil {
		var kbID *string
		if *req.KnowledgeBaseID != "" {
			kbID = req.KnowledgeBaseID
		}
		result, err := h.db.Exec(ctx,
			`UPDATE docreader.conversations SET knowledge_base_id = $1, updated_at = NOW()
			 WHERE id = $2 AND organization_id = $3 AND user_id = $4 AND deleted_at IS NULL`,
			kbID, convID, orgID, userID,
		)
		if err != nil {
			logger.Error("Failed to update conversation KB", logger.ErrorField(err))
			return responses.InternalError(c, "Failed to update conversation")
		}
		if result.RowsAffected() == 0 {
			return responses.NotFound(c, "Conversation not found")
		}
	}

	return h.Get(c)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	convID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)
	ctx := context.Background()

	result, err := h.db.Exec(ctx,
		`UPDATE docreader.conversations SET deleted_at = NOW(), is_active = false, updated_at = NOW()
		 WHERE id = $1 AND organization_id = $2 AND user_id = $3 AND deleted_at IS NULL`,
		convID, orgID, userID,
	)
	if err != nil {
		logger.Error("Failed to delete conversation", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to delete conversation")
	}

	if result.RowsAffected() == 0 {
		return responses.NotFound(c, "Conversation not found")
	}

	return responses.Success(c, map[string]string{"message": "Conversation deleted successfully"})
}

func (h *Handler) SendMessage(c *fiber.Ctx) error {
	convID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)

	var req MessageRequest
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

	var msgKBID *string
	err := h.db.QueryRow(ctx,
		`SELECT knowledge_base_id FROM docreader.conversations
		 WHERE id = $1 AND organization_id = $2 AND user_id = $3 AND deleted_at IS NULL`,
		convID, orgID, userID,
	).Scan(&msgKBID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Conversation not found")
		}
		logger.Error("Failed to get conversation", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to send message")
	}

	var kbID string
	if req.KnowledgeBaseID != "" {
		kbID = req.KnowledgeBaseID
	} else if msgKBID != nil {
		kbID = *msgKBID
	}

	_, err = h.db.Exec(ctx,
		`INSERT INTO docreader.messages (conversation_id, role, content) VALUES ($1, 'user', $2)`,
		convID, req.Content,
	)
	if err != nil {
		logger.Error("Failed to store user message", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to send message")
	}

	h.db.Exec(ctx,
		`UPDATE docreader.conversations SET message_count = message_count + 1, updated_at = NOW() WHERE id = $1`,
		convID,
	)

	history, err := h.wsHandler.getMessageHistory(ctx, convID)
	if err != nil {
		history = []Message{}
	}

	aiResp, err := h.callAIService(ctx, req.Content, kbID, convID, history)
	if err != nil {
		logger.Error("AI service call failed", logger.ErrorField(err))

		_, _ = h.db.Exec(ctx,
			`INSERT INTO docreader.messages (conversation_id, role, content) VALUES ($1, 'assistant', $2)`,
			convID, "I'm sorry, I encountered an error processing your request. Please try again.",
		)

		return responses.Success(c, MessageResponse{
			ConversationID: convID,
			Role:           "assistant",
			Content:        "I'm sorry, I encountered an error processing your request. Please try again.",
			CreatedAt:      time.Now(),
		})
	}

	_, err = h.db.Exec(ctx,
		`INSERT INTO docreader.messages (conversation_id, role, content, tokens_used, citations, suggested_questions)
		 VALUES ($1, 'assistant', $2, $3, $4, $5)`,
		convID, aiResp.Content, aiResp.TokensUsed, aiResp.CitationsJSON, aiResp.SuggestionsJSON,
	)
	if err != nil {
		logger.Error("Failed to store assistant message", logger.ErrorField(err))
	}

	return responses.Success(c, aiResp)
}

func (h *Handler) StreamMessage(c *fiber.Ctx) error {
	convID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)

	var req MessageRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	ctx := context.Background()

	var streamKBID *string
	err := h.db.QueryRow(ctx,
		`SELECT knowledge_base_id FROM docreader.conversations
		 WHERE id = $1 AND organization_id = $2 AND user_id = $3 AND deleted_at IS NULL`,
		convID, orgID, userID,
	).Scan(&streamKBID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return responses.NotFound(c, "Conversation not found")
		}
		logger.Error("Failed to get conversation", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to stream message")
	}

	var kbID string
	if req.KnowledgeBaseID != "" {
		kbID = req.KnowledgeBaseID
	} else if streamKBID != nil {
		kbID = *streamKBID
	}

	_, err = h.db.Exec(ctx,
		`INSERT INTO docreader.messages (conversation_id, role, content) VALUES ($1, 'user', $2)`,
		convID, req.Content,
	)
	if err != nil {
		logger.Error("Failed to store user message", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to process message")
	}

	h.db.Exec(ctx,
		`UPDATE docreader.conversations SET message_count = message_count + 1, updated_at = NOW() WHERE id = $1`,
		convID,
	)

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		defer w.Flush()

		payload := map[string]interface{}{
			"message":           req.Content,
			"knowledge_base_id": kbID,
			"conversation_id":   convID,
		}
		body, err := json.Marshal(payload)
		if err != nil {
			data, _ := json.Marshal(map[string]string{"error": "Failed to create request"})
			w.WriteString("data: " + string(data) + "\n\n")
			w.Flush()
			return
		}

		aiReq, err := http.NewRequestWithContext(ctx, "POST", h.cfg.AIServiceURL+"/api/v1/chat/stream", bytes.NewReader(body))
		if err != nil {
			data, _ := json.Marshal(map[string]string{"error": "Failed to create AI request"})
			w.WriteString("data: " + string(data) + "\n\n")
			w.Flush()
			return
		}
		aiReq.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 300 * time.Second}
		aiResp, err := client.Do(aiReq)
		if err != nil {
			data, _ := json.Marshal(map[string]string{"error": "AI service unavailable"})
			w.WriteString("data: " + string(data) + "\n\n")
			w.Flush()
			return
		}
		defer aiResp.Body.Close()

		if aiResp.StatusCode != http.StatusOK {
			data, _ := json.Marshal(map[string]string{"error": "AI service error"})
			w.WriteString("data: " + string(data) + "\n\n")
			w.Flush()
			return
		}

		var fullContent string
		var citations []map[string]interface{}
		var suggestions []string

		scanner := bufio.NewScanner(aiResp.Body)
		scanner.Buffer(make([]byte, 1024*64), 1024*256)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := line[6:]
			if data == "[DONE]" {
				w.WriteString("data: [DONE]\n\n")
				w.Flush()
				break
			}

			var event map[string]interface{}
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				continue
			}

			eventType, _ := event["type"].(string)
			switch eventType {
			case "answer":
				content, _ := event["content"].(string)
				if content != "" {
					fullContent += content
					chunk, _ := json.Marshal(map[string]string{"content": content})
					w.WriteString("data: " + string(chunk) + "\n\n")
					w.Flush()
				}
			case "citations":
				if raw, ok := event["citations"]; ok {
					if rawList, ok := raw.([]interface{}); ok {
						citations = make([]map[string]interface{}, 0, len(rawList))
						for _, c := range rawList {
							if cm, ok := c.(map[string]interface{}); ok {
								citations = append(citations, cm)
							}
						}
					}
				}
				fwd, _ := json.Marshal(event)
				w.WriteString("data: " + string(fwd) + "\n\n")
				w.Flush()
			case "suggestions":
				if raw, ok := event["suggestions"]; ok {
					if rawList, ok := raw.([]interface{}); ok {
						suggestions = make([]string, 0, len(rawList))
						for _, s := range rawList {
							if str, ok := s.(string); ok {
								suggestions = append(suggestions, str)
							}
						}
					}
				}
				fwd, _ := json.Marshal(event)
				w.WriteString("data: " + string(fwd) + "\n\n")
				w.Flush()
			}
		}

		if err := scanner.Err(); err != nil {
			logger.Error("AI stream scanner error", logger.ErrorField(err))
			errorData, _ := json.Marshal(map[string]string{"error": "Stream error: " + err.Error()})
			w.WriteString("data: " + string(errorData) + "\n\n")
			w.WriteString("data: [DONE]\n\n")
			w.Flush()
		}

		h.db.Exec(ctx,
			`INSERT INTO docreader.messages (conversation_id, role, content, tokens_used, citations, suggested_questions)
			 VALUES ($1, 'assistant', $2, $3, $4, $5)`,
			convID, fullContent, countTokens(req.Content)+countTokens(fullContent), citations, suggestions,
		)
	})

	return nil
}

func (h *Handler) ListMessages(c *fiber.Ctx) error {
	convID := c.Params("id")
	orgID := middleware.GetOrganizationID(c)
	userID := middleware.GetUserID(c)
	ctx := context.Background()

	page, limit := validation.ValidatePagination(c.QueryInt("page", 1), c.QueryInt("limit", 50))
	offset := (page - 1) * limit

	var total int
	err := h.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM docreader.messages m
		 JOIN docreader.conversations c ON c.id = m.conversation_id
		 WHERE m.conversation_id = $1 AND c.organization_id = $2 AND c.user_id = $3 AND c.deleted_at IS NULL`,
		convID, orgID, userID,
	).Scan(&total)
	if err != nil {
		logger.Error("Failed to count messages", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list messages")
	}

	rows, err := h.db.Query(ctx,
		`SELECT id, conversation_id, role, content, tokens_used, citations, suggested_questions, created_at
		 FROM docreader.messages
		 WHERE conversation_id = $1
		 ORDER BY created_at ASC LIMIT $2 OFFSET $3`,
		convID, limit, offset,
	)
	if err != nil {
		logger.Error("Failed to query messages", logger.ErrorField(err))
		return responses.InternalError(c, "Failed to list messages")
	}
	defer rows.Close()

	messages := make([]MessageResponse, 0)
	for rows.Next() {
		var msg MessageResponse
		if err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.Role, &msg.Content, &msg.TokensUsed, &msg.Citations, &msg.SuggestedQuestions, &msg.CreatedAt); err != nil {
			logger.Error("Failed to scan message row", logger.ErrorField(err))
			continue
		}
		messages = append(messages, msg)
	}

	return responses.Paginated(c, messages, total, page, limit)
}

type AIResponse struct {
	Content         string `json:"content"`
	TokensUsed      int    `json:"tokens_used"`
	CitationsJSON   []map[string]interface{} `json:"citations"`
	SuggestionsJSON []string                `json:"suggested_questions"`
}

func (h *Handler) callAIService(ctx context.Context, query, kbID, conversationID string, history []Message) (*AIResponse, error) {
	h.wsHandler.storeMessage(ctx, conversationID, "user", query, 0)

	payload := map[string]interface{}{
		"message":           query,
		"knowledge_base_id": kbID,
		"conversation_id":   conversationID,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", h.cfg.AIServiceURL+"/api/v1/chat", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ai-service request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ai-service returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var aiResp struct {
		Answer           string                   `json:"answer"`
		Citations        []map[string]interface{} `json:"citations"`
		SuggestedQuestions []string                `json:"suggested_questions"`
	}
	if err := json.Unmarshal(respBody, &aiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &AIResponse{
		Content:         aiResp.Answer,
		TokensUsed:      countTokens(query) + countTokens(aiResp.Answer),
		CitationsJSON:   aiResp.Citations,
		SuggestionsJSON: aiResp.SuggestedQuestions,
	}, nil
}
