package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

const taskQueueKey = "agent-platform:tasks"

type RedisQueue struct {
	client *redis.Client
}

func NewRedisQueue(ctx context.Context, redisURL string) (*RedisQueue, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return &RedisQueue{client: client}, nil
}

func (q *RedisQueue) Close() error {
	return q.client.Close()
}

func (q *RedisQueue) PublishTask(ctx context.Context, taskID string) error {
	return q.client.RPush(ctx, taskQueueKey, taskID).Err()
}

func (q *RedisQueue) ConsumeTask(ctx context.Context) (string, error) {
	result, err := q.client.BLPop(ctx, 0, taskQueueKey).Result()
	if err != nil {
		return "", err
	}
	if len(result) < 2 {
		return "", ErrClosed
	}
	return result[1], nil
}
