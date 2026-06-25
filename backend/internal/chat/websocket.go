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

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/pkg/logger"
)

type WSHandler struct {
	db  *pgxpool.Pool
	rdb *redis.Client
	cfg *config.Config
}

func NewWSHandler(db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *WSHandler {
	return &WSHandler{db: db, rdb: rdb, cfg: cfg}
}

func (h *WSHandler) HandleWebSocket(c *websocket.Conn) {
	conversationID := c.Params("conversationId")
	userID := c.Locals("user_id").(string)
	orgID := c.Locals("org_id").(string)

	if conversationID == "" || userID == "" {
		c.WriteMessage(websocket.CloseMessage, []byte("unauthorized"))
		c.Close()
		return
	}

	defer func() {
		logger.Debug("WebSocket connection closed",
			logger.String("conversation_id", conversationID),
			logger.String("user_id", userID),
		)
	}()

	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}

		var req struct {
			Content string `json:"content"`
		}
		if err := json.Unmarshal(msg, &req); err != nil {
			c.WriteMessage(websocket.TextMessage, []byte(`{"error":"invalid message format"}`))
			continue
		}

		if req.Content == "" {
			c.WriteMessage(websocket.TextMessage, []byte(`{"error":"message content is required"}`))
			continue
		}

		history, err := h.getMessageHistory(context.Background(), conversationID)
		if err != nil {
			logger.Error("Failed to get message history", logger.ErrorField(err))
		}

		kbID, err := h.getConversationKB(context.Background(), conversationID, orgID)
		if err != nil {
			c.WriteMessage(websocket.TextMessage, []byte(`{"error":"conversation not found"}`))
			continue
		}

		c.WriteMessage(websocket.TextMessage, []byte(`{"type":"start"}`))

		err = h.storeMessage(context.Background(), conversationID, "user", req.Content, 0)
		if err != nil {
			logger.Error("Failed to store user message", logger.ErrorField(err))
		}

		h.db.Exec(context.Background(),
			`UPDATE docreader.conversations SET message_count = message_count + 1, updated_at = NOW() WHERE id = $1`,
			conversationID,
		)

		var fullResponse strings.Builder
		err = h.streamAIResponse(context.Background(), c, req.Content, kbID, conversationID, history, &fullResponse)
		if err != nil {
			logger.Error("AI streaming failed", logger.ErrorField(err))
			c.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf(`{"type":"error","content":"%s"}`, err.Error())))
			continue
		}

		responseContent := fullResponse.String()
		tokens := countTokens(responseContent)

		err = h.storeMessage(context.Background(), conversationID, "assistant", responseContent, tokens)
		if err != nil {
			logger.Error("Failed to store assistant message", logger.ErrorField(err))
		}

		c.WriteMessage(websocket.TextMessage, []byte(`{"type":"done"}`))
	}
}

func (h *WSHandler) streamAIResponse(ctx context.Context, c *websocket.Conn, query, kbID, conversationID string, history []Message, response *strings.Builder) error {
	payload := map[string]interface{}{
		"query":           query,
		"knowledge_base":  kbID,
		"conversation_id": conversationID,
		"history":         history,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		h.cfg.AIServiceURL+"/api/v1/chat/stream",
		bytes.NewReader(payloadBytes),
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to AI service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("AI service error %d: %s", resp.StatusCode, string(body))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				break
			}

			var chunk struct {
				Token       string `json:"token"`
				Citations   []map[string]interface{} `json:"citations,omitempty"`
				Suggestions []string `json:"suggestions,omitempty"`
			}

			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				response.WriteString(data)
				msg, _ := json.Marshal(map[string]interface{}{
					"type":    "token",
					"content": data,
				})
				c.WriteMessage(websocket.TextMessage, msg)
				continue
			}

			response.WriteString(chunk.Token)
			msg, _ := json.Marshal(map[string]interface{}{
				"type":        "token",
				"content":     chunk.Token,
				"citations":   chunk.Citations,
				"suggestions": chunk.Suggestions,
			})
			c.WriteMessage(websocket.TextMessage, msg)
		}
	}

	return scanner.Err()
}

func (h *WSHandler) getMessageHistory(ctx context.Context, conversationID string) ([]Message, error) {
	rows, err := h.db.Query(ctx,
		`SELECT role, content FROM docreader.messages
		 WHERE conversation_id = $1 ORDER BY created_at ASC LIMIT 50`,
		conversationID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.Role, &m.Content); err != nil {
			continue
		}
		history = append(history, m)
	}
	return history, nil
}

func (h *WSHandler) getConversationKB(ctx context.Context, conversationID, orgID string) (string, error) {
	var kbID string
	err := h.db.QueryRow(ctx,
		`SELECT knowledge_base_id FROM docreader.conversations
		 WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL`,
		conversationID, orgID,
	).Scan(&kbID)
	return kbID, err
}

func (h *WSHandler) storeMessage(ctx context.Context, conversationID, role, content string, tokens int) error {
	_, err := h.db.Exec(ctx,
		`INSERT INTO docreader.messages (conversation_id, role, content, tokens_used)
		 VALUES ($1, $2, $3, $4)`,
		conversationID, role, content, tokens,
	)
	return err
}

func (h *WSHandler) WSUpgrade(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		token = c.Get("Sec-WebSocket-Protocol")
	}

	if token == "" {
		return fiber.ErrUnauthorized
	}

	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.ErrUnauthorized
		}
		return []byte(h.cfg.JWT.Secret), nil
	})
	if err != nil || !parsedToken.Valid {
		return fiber.ErrUnauthorized
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return fiber.ErrUnauthorized
	}

	c.Locals("user_id", claims["sub"].(string))
	c.Locals("org_id", claims["org"].(string))

	return c.Next()
}

func countTokens(text string) int {
	return len(strings.Fields(text))
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
