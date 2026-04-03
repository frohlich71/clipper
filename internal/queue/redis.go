package queue

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const jobQueueKey = "clipper:jobs:pending"

// RedisQueue implements domain.Queue using a Redis list.
// Simple FIFO: LPUSH to enqueue, RPOP to dequeue.
type RedisQueue struct {
	client *redis.Client
}

func NewRedisQueue(client *redis.Client) *RedisQueue {
	return &RedisQueue{client: client}
}

func (q *RedisQueue) Enqueue(ctx context.Context, jobID uuid.UUID) error {
	err := q.client.LPush(ctx, jobQueueKey, jobID.String()).Err()
	if err != nil {
		return fmt.Errorf("enqueue job %s: %w", jobID, err)
	}
	return nil
}

func (q *RedisQueue) Dequeue(ctx context.Context) (*uuid.UUID, error) {
	result, err := q.client.RPop(ctx, jobQueueKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // queue empty
		}
		return nil, fmt.Errorf("dequeue: %w", err)
	}

	id, err := uuid.Parse(result)
	if err != nil {
		return nil, fmt.Errorf("parsing job ID %q: %w", result, err)
	}
	return &id, nil
}
