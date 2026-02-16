package internal_test

import (
	"context"
	"jira/internal"
	"testing"
)

// workflowRepositoryMock is a mock implementation of WorkflowRepository
type workflowRepositoryMock struct{}

func (m *workflowRepositoryMock) FindById(ctx context.Context, id string) (*internal.Workflow, error) {
	return nil, nil
}

func (m *workflowRepositoryMock) Save(ctx context.Context, workflow *internal.Workflow) error {
	return nil
}

func (m *workflowRepositoryMock) FindAll(ctx context.Context) ([]*internal.Workflow, error) {
	return nil, nil
}

func (m *workflowRepositoryMock) Delete(ctx context.Context, workflow *internal.Workflow) error {
	return nil
}

// TestWorkflowRepositoryInterfaceExists verifies that WorkflowRepository interface exists with FindById
func TestWorkflowRepositoryInterfaceExists(t *testing.T) {
	var _ internal.WorkflowRepository = (*workflowRepositoryMock)(nil)
}

// TestWorkflowRepository_Save verifies that WorkflowRepository has Save method
func TestWorkflowRepository_Save(t *testing.T) {
	var repo internal.WorkflowRepository = &workflowRepositoryMock{}
	_ = repo.Save(context.Background(), &internal.Workflow{})
}

// TestWorkflowRepository_FindAll verifies that WorkflowRepository has FindAll method
func TestWorkflowRepository_FindAll(t *testing.T) {
	var repo internal.WorkflowRepository = &workflowRepositoryMock{}
	_, _ = repo.FindAll(context.Background())
}

// TestWorkflowRepository_Delete verifies that WorkflowRepository has Delete method
func TestWorkflowRepository_Delete(t *testing.T) {
	var repo internal.WorkflowRepository = &workflowRepositoryMock{}
	_ = repo.Delete(context.Background(), &internal.Workflow{})
}
