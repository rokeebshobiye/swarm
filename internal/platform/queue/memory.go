package queue

import (
	"context"
	"errors"
)

var ErrClosed = errors.New("queue closed")

type MemoryQueue struct {
	tasks chan string
}

func NewMemoryQueue(buffer int) *MemoryQueue {
	return &MemoryQueue{tasks: make(chan string, buffer)}
}

func (q *MemoryQueue) PublishTask(ctx context.Context, taskID string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case q.tasks <- taskID:
		return nil
	}
}

func (q *MemoryQueue) ConsumeTask(ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case taskID, ok := <-q.tasks:
		if !ok {
			return "", ErrClosed
		}
		return taskID, nil
	}
}
