package tools

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type AuditEvent struct {
	ID         string    `json:"id"`
	WorkflowID string    `json:"workflow_id"`
	TaskID     string    `json:"task_id"`
	Agent      string    `json:"agent"`
	Tool       string    `json:"tool"`
	Status     string    `json:"status"`
	Input      any       `json:"input,omitempty"`
	Output     any       `json:"output,omitempty"`
	Error      string    `json:"error,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}

type AuditLog struct {
	mu     sync.RWMutex
	events []AuditEvent
}

func NewAuditLog() *AuditLog {
	return &AuditLog{events: []AuditEvent{}}
}

func (l *AuditLog) Record(event AuditEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
}

func (l *AuditLog) List() []AuditEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	events := make([]AuditEvent, len(l.events))
	copy(events, l.events)
	return events
}

func NewAuditID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return "audit_" + hex.EncodeToString(b[:])
}
