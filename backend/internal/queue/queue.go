package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/docreader/backend/pkg/logger"
)

type JobPayload struct {
	ID             string `json:"id"`
	Type           string `json:"type"`
	DocumentID     string `json:"document_id"`
	OrganizationID string `json:"organization_id"`
	KnowledgeBaseID string `json:"knowledge_base_id"`
	ProjectID      string `json:"project_id"`
	UserID         string `json:"user_id"`
	FileURL        string `json:"file_url"`
	Config         string `json:"config"`
}

type Queue struct {
	client *redis.Client
	prefix string
}

func NewQueue(client *redis.Client, prefix string) *Queue {
	return &Queue{
		client: client,
		prefix: prefix,
	}
}

func (q *Queue) Enqueue(ctx context.Context, queueName string, payload JobPayload) error {
	payload.ID = uuid.New().String()
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal job payload: %w", err)
	}

	key := fmt.Sprintf("%s:%s", q.prefix, queueName)
	err = q.client.LPush(ctx, key, data).Err()
	if err != nil {
		return fmt.Errorf("failed to enqueue job: %w", err)
	}

	logger.Debug("Job enqueued",
		logger.String("queue", queueName),
		logger.String("job_id", payload.ID),
		logger.String("document_id", payload.DocumentID),
	)

	return nil
}

func (q *Queue) Dequeue(ctx context.Context, queueName string, timeout time.Duration) (*JobPayload, error) {
	key := fmt.Sprintf("%s:%s", q.prefix, queueName)
	result, err := q.client.BRPop(ctx, timeout, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to dequeue job: %w", err)
	}

	if len(result) < 2 {
		return nil, nil
	}

	var payload JobPayload
	err = json.Unmarshal([]byte(result[1]), &payload)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal job payload: %w", err)
	}

	logger.Debug("Job dequeued",
		logger.String("queue", queueName),
		logger.String("job_id", payload.ID),
	)

	return &payload, nil
}

func (q *Queue) Acknowledge(ctx context.Context, queueName, jobID string) error {
	logger.Debug("Job acknowledged",
		logger.String("queue", queueName),
		logger.String("job_id", jobID),
	)
	return nil
}

func (q *Queue) Requeue(ctx context.Context, queueName string, payload JobPayload, delay time.Duration) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal job payload for requeue: %w", err)
	}

	key := fmt.Sprintf("%s:%s:dlq", q.prefix, queueName)
	err = q.client.LPush(ctx, key, data).Err()
	if err != nil {
		return fmt.Errorf("failed to requeue job: %w", err)
	}

	logger.Warn("Job requeued to DLQ",
		logger.String("queue", queueName),
		logger.String("job_id", payload.ID),
		logger.String("delay", delay.String()),
	)

	return nil
}

func (q *Queue) Stats(ctx context.Context, queueName string) (map[string]int64, error) {
	key := fmt.Sprintf("%s:%s", q.prefix, queueName)
	dlqKey := fmt.Sprintf("%s:%s:dlq", q.prefix, queueName)

	pipe := q.client.Pipeline()
	pending := pipe.LLen(ctx, key)
	dlq := pipe.LLen(ctx, dlqKey)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get queue stats: %w", err)
	}

	return map[string]int64{
		"pending": pending.Val(),
		"dlq":     dlq.Val(),
	}, nil
}

func (q *Queue) Clear(ctx context.Context, queueName string) error {
	key := fmt.Sprintf("%s:%s", q.prefix, queueName)
	err := q.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to clear queue: %w", err)
	}
	return nil
}
