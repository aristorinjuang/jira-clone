package internal

import "time"

// StatusChange represents a change in ticket status
type StatusChange struct {
	FromStatusID string
	ToStatusID   string
	ChangedAt    time.Time
	ChangedBy    string
}

// GetDuration returns the duration since this status change occurred
func (sc StatusChange) GetDuration() time.Duration {
	return time.Since(sc.ChangedAt)
}
