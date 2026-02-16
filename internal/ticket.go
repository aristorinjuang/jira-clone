package internal

import (
	"errors"
	"time"
)

var (
	ErrTransitionTo = errors.New("failed to change ticket status")
)

// Ticket represents a ticket in the system
type Ticket struct {
	ID              string
	Title           string
	Description     string
	CurrentStatusID string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Assignee        string
	StatusHistory   []StatusChange
}

// TransitionTo changes the ticket's status to the new status if the workflow allows it
func (t *Ticket) TransitionTo(newStatusID string, workflow *Workflow) error {
	if !workflow.CanTransition(t.CurrentStatusID, newStatusID) {
		return ErrTransitionTo
	}
	t.CurrentStatusID = newStatusID
	t.UpdatedAt = time.Now()
	return nil
}

// IsInProgress returns true if the ticket's current status is in the IN_PROGRESS category
func (t Ticket) IsInProgress(workflow *Workflow) bool {
	status := workflow.GetStatus(t.CurrentStatusID)
	if status == nil {
		return false
	}
	return status.IsInProgress()
}

// IsDone returns true if the ticket's current status is in the DONE category
func (t Ticket) IsDone(workflow *Workflow) bool {
	status := workflow.GetStatus(t.CurrentStatusID)
	if status == nil {
		return false
	}
	return status.IsComplete()
}

// IsToDo returns true if the ticket's current status is in the TO_DO category
func (t Ticket) IsToDo(workflow *Workflow) bool {
	status := workflow.GetStatus(t.CurrentStatusID)
	if status == nil {
		return false
	}
	return status.IsToDo()
}

// GetDaysInCurrentStatus returns the number of days the ticket has been in its current status
func (t Ticket) GetDaysInCurrentStatus() int {
	var latestChange *StatusChange
	for i := len(t.StatusHistory) - 1; i >= 0; i-- {
		if t.StatusHistory[i].ToStatusID == t.CurrentStatusID {
			latestChange = &t.StatusHistory[i]
			break
		}
	}

	if latestChange == nil {
		return int(time.Since(t.CreatedAt).Hours() / 24)
	}

	return int(time.Since(latestChange.ChangedAt).Hours() / 24)
}

// AddStatusChange adds a status change to the ticket's history
func (t *Ticket) AddStatusChange(change StatusChange) {
	t.StatusHistory = append(t.StatusHistory, change)
}
