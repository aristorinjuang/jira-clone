package internal

// Status represents a status in a workflow
type Status struct {
	ID          string
	Name        string
	Description string
	Order       int
	Category    StatusCategory
}

// IsInitialStatus returns true if this is the initial status (order is 0)
func (s Status) IsInitialStatus() bool {
	return s.Order == 0
}

// IsFinalStatus returns true if this is the final status
// A status is considered final if its category is DONE
func (s Status) IsFinalStatus() bool {
	return s.Category == Done
}

// IsComplete returns true if the status is in DONE category
func (s Status) IsComplete() bool {
	return s.Category == Done
}

// IsInProgress returns true if the status is in IN_PROGRESS category
func (s Status) IsInProgress() bool {
	return s.Category == InProgress
}

// IsToDo returns true if the status is in TO_DO category
func (s Status) IsToDo() bool {
	return s.Category == ToDo
}
