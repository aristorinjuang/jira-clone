package internal

import "context"

// WorkflowRepository defines the interface for workflow persistence operations
type WorkflowRepository interface {
	// FindById retrieves a workflow by its ID
	FindById(ctx context.Context, id string) (*Workflow, error)

	// Save saves a workflow (create or update)
	Save(ctx context.Context, workflow *Workflow) error

	// FindAll retrieves all workflows
	FindAll(ctx context.Context) ([]*Workflow, error)

	// Delete deletes a workflow
	Delete(ctx context.Context, workflow *Workflow) error
}
