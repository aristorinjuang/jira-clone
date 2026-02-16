package internal

import (
	"errors"
	"sort"

	"github.com/matoous/go-nanoid/v2"
)

var (
	ErrStatusNotFound      = errors.New("status not found")
	ErrInvalidTransition   = errors.New("invalid transition")
	ErrStatusAlreadyExists = errors.New("status already exists")
	ErrInvalidWorkflowName = errors.New("workflow name cannot be empty")
)

// Workflow represents a workflow that defines statuses and transitions
type Workflow struct {
	ID          string
	Name        string
	Description string
	Statuses    map[string]*Status
	Transitions map[string]string // fromStatusID -> toStatusID
}

// AddStatus adds a status to the workflow
func (w *Workflow) AddStatus(status *Status) error {
	if _, exists := w.Statuses[status.ID]; exists {
		return ErrStatusAlreadyExists
	}
	w.Statuses[status.ID] = status
	return nil
}

// RemoveStatus removes a status from the workflow
func (w *Workflow) RemoveStatus(statusID string) error {
	if _, exists := w.Statuses[statusID]; !exists {
		return ErrStatusNotFound
	}

	// Remove all transitions involving this status
	delete(w.Transitions, statusID)
	for fromID, toID := range w.Transitions {
		if toID == statusID {
			delete(w.Transitions, fromID)
		}
	}

	delete(w.Statuses, statusID)
	return nil
}

// AddTransition adds a transition from one status to another
func (w *Workflow) AddTransition(fromStatusID, toStatusID string) error {
	if _, exists := w.Statuses[fromStatusID]; !exists {
		return ErrStatusNotFound
	}
	if _, exists := w.Statuses[toStatusID]; !exists {
		return ErrStatusNotFound
	}

	w.Transitions[fromStatusID] = toStatusID
	return nil
}

// RemoveTransition removes a transition from a status
func (w *Workflow) RemoveTransition(fromStatusID string) error {
	if _, exists := w.Transitions[fromStatusID]; !exists {
		return ErrInvalidTransition
	}

	delete(w.Transitions, fromStatusID)
	return nil
}

// CanTransition checks if a transition from one status to another is allowed
func (w Workflow) CanTransition(fromStatusID, toStatusID string) bool {
	if len(w.Transitions) == 0 {
		return false
	}
	if v, ok := w.Transitions[fromStatusID]; ok {
		return v == toStatusID
	}
	return false
}

// GetInitialStatusID returns the ID of the initial status (status with order 0)
func (w Workflow) GetInitialStatusID() string {
	for _, status := range w.Statuses {
		if status.IsInitialStatus() {
			return status.ID
		}
	}
	return ""
}

// GetNextStatusID returns the next status ID for the current status
func (w Workflow) GetNextStatusID(currentStatusID string) string {
	return w.Transitions[currentStatusID]
}

// GetStatus returns a status by ID
func (w Workflow) GetStatus(statusID string) *Status {
	return w.Statuses[statusID]
}

// ValidateWorkflow checks if the workflow is valid
// A valid workflow must have at least one status and valid transitions
func (w Workflow) ValidateWorkflow() bool {
	if len(w.Statuses) == 0 {
		return false
	}

	// Check that all transitions reference valid statuses
	for fromID, toID := range w.Transitions {
		if _, exists := w.Statuses[fromID]; !exists {
			return false
		}
		if _, exists := w.Statuses[toID]; !exists {
			return false
		}
	}

	// Check that there's exactly one initial status
	initialCount := 0
	for _, status := range w.Statuses {
		if status.IsInitialStatus() {
			initialCount++
		}
	}

	if initialCount != 1 {
		return false
	}

	return true
}

// GetStatusesOrdered returns all statuses ordered by their order field
func (w Workflow) GetStatusesOrdered() []*Status {
	statuses := make([]*Status, 0, len(w.Statuses))
	for _, status := range w.Statuses {
		statuses = append(statuses, status)
	}

	sort.Slice(statuses, func(i, j int) bool {
		return statuses[i].Order < statuses[j].Order
	})

	return statuses
}

// NewWorkflow creates a new workflow
func NewWorkflow(name, description string) (*Workflow, error) {
	if name == "" {
		return nil, ErrInvalidWorkflowName
	}

	return &Workflow{
		ID:          gonanoid.Must(),
		Name:        name,
		Description: description,
		Statuses:    make(map[string]*Status),
		Transitions: make(map[string]string),
	}, nil
}
