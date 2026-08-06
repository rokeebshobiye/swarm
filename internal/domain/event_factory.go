package domain

import (
	"time"

	"swarm/internal/platform/id"
)

func NewEvent(eventType string, source string, workflow Workflow, taskID string, payload map[string]any) Event {
	return Event{
		ID:           id.New("evt"),
		ProjectID:    workflow.ProjectID,
		RepositoryID: workflow.RepositoryID,
		WorkflowID:   workflow.ID,
		TaskID:       taskID,
		Type:         eventType,
		Source:       source,
		Payload:      payload,
		OccurredAt:   time.Now().UTC(),
	}
}
