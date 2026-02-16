package internal_test

import (
	"jira/internal"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestTicket_TransitionTo tests the TransitionTo method
func TestTicket_TransitionTo(t *testing.T) {
	type testCase struct {
		name        string
		ticket      *internal.Ticket
		newStatusID string
		workflow    *internal.Workflow
		expectError error
	}

	status1 := &internal.Status{ID: "status1", Name: "To Do", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "In Progress", Order: 1, Category: internal.InProgress}

	workflow := &internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
			"status2": status2,
		},
		Transitions: map[string]string{
			"status1": "status2",
		},
	}

	testCases := []testCase{
		{
			name: "transitions successfully",
			ticket: &internal.Ticket{
				ID:              "ticket1",
				CurrentStatusID: "status1",
			},
			newStatusID: "status2",
			workflow:    workflow,
			expectError: nil,
		},
		{
			name: "returns error when transition is not allowed",
			ticket: &internal.Ticket{
				ID:              "ticket1",
				CurrentStatusID: "status2",
			},
			newStatusID: "status1",
			workflow:    workflow,
			expectError: internal.ErrTransitionTo,
		},
		{
			name: "returns error when no transition exists",
			ticket: &internal.Ticket{
				ID:              "ticket1",
				CurrentStatusID: "status1",
			},
			newStatusID: "status3",
			workflow:    workflow,
			expectError: internal.ErrTransitionTo,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.ticket.TransitionTo(tc.newStatusID, tc.workflow)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.Equal(t, tc.newStatusID, tc.ticket.CurrentStatusID)
			}
		})
	}
}

// TestTicket_IsInProgress tests the IsInProgress method
func TestTicket_IsInProgress(t *testing.T) {
	type testCase struct {
		name     string
		ticket   *internal.Ticket
		workflow *internal.Workflow
		expected bool
	}

	status1 := &internal.Status{ID: "status1", Name: "To Do", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "In Progress", Order: 1, Category: internal.InProgress}

	workflow := &internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
			"status2": status2,
		},
		Transitions: make(map[string]string),
	}

	testCases := []testCase{
		{
			name: "returns true when status is IN_PROGRESS",
			ticket: &internal.Ticket{
				CurrentStatusID: "status2",
			},
			workflow: workflow,
			expected: true,
		},
		{
			name: "returns false when status is TODO",
			ticket: &internal.Ticket{
				CurrentStatusID: "status1",
			},
			workflow: workflow,
			expected: false,
		},
		{
			name: "returns false when status not found",
			ticket: &internal.Ticket{
				CurrentStatusID: "status3",
			},
			workflow: workflow,
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.ticket.IsInProgress(tc.workflow))
		})
	}
}

// TestTicket_IsDone tests the IsDone method
func TestTicket_IsDone(t *testing.T) {
	type testCase struct {
		name     string
		ticket   *internal.Ticket
		workflow *internal.Workflow
		expected bool
	}

	status1 := &internal.Status{ID: "status1", Name: "To Do", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "In Progress", Order: 1, Category: internal.InProgress}
	status3 := &internal.Status{ID: "status3", Name: "Done", Order: 2, Category: internal.Done}

	workflow := &internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
			"status2": status2,
			"status3": status3,
		},
		Transitions: make(map[string]string),
	}

	testCases := []testCase{
		{
			name: "returns true when status is DONE",
			ticket: &internal.Ticket{
				CurrentStatusID: "status3",
			},
			workflow: workflow,
			expected: true,
		},
		{
			name: "returns false when status is TODO",
			ticket: &internal.Ticket{
				CurrentStatusID: "status1",
			},
			workflow: workflow,
			expected: false,
		},
		{
			name: "returns false when status is IN_PROGRESS",
			ticket: &internal.Ticket{
				CurrentStatusID: "status2",
			},
			workflow: workflow,
			expected: false,
		},
		{
			name: "returns false when status not found",
			ticket: &internal.Ticket{
				CurrentStatusID: "status4",
			},
			workflow: workflow,
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.ticket.IsDone(tc.workflow))
		})
	}
}

// TestTicket_IsToDo tests the IsToDo method
func TestTicket_IsToDo(t *testing.T) {
	type testCase struct {
		name     string
		ticket   *internal.Ticket
		workflow *internal.Workflow
		expected bool
	}

	status1 := &internal.Status{ID: "status1", Name: "To Do", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "In Progress", Order: 1, Category: internal.InProgress}

	workflow := &internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
			"status2": status2,
		},
		Transitions: make(map[string]string),
	}

	testCases := []testCase{
		{
			name: "returns true when status is TODO",
			ticket: &internal.Ticket{
				CurrentStatusID: "status1",
			},
			workflow: workflow,
			expected: true,
		},
		{
			name: "returns false when status is IN_PROGRESS",
			ticket: &internal.Ticket{
				CurrentStatusID: "status2",
			},
			workflow: workflow,
			expected: false,
		},
		{
			name: "returns false when status not found",
			ticket: &internal.Ticket{
				CurrentStatusID: "status3",
			},
			workflow: workflow,
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.ticket.IsToDo(tc.workflow))
		})
	}
}

// TestTicket_GetDaysInCurrentStatus tests the GetDaysInCurrentStatus method
func TestTicket_GetDaysInCurrentStatus(t *testing.T) {
	// Case 1: No status history - returns days since CreatedAt
	ticket1 := &internal.Ticket{
		ID:              "ticket1",
		CurrentStatusID: "status1",
		CreatedAt:       time.Now(),
		StatusHistory:   []internal.StatusChange{},
	}
	days1 := ticket1.GetDaysInCurrentStatus()
	assert.Equal(t, 0, days1)

	// Case 2: With status history - returns days since latest change to current status
	ticket2 := &internal.Ticket{
		ID:              "ticket2",
		CurrentStatusID: "status2",
		CreatedAt:       time.Now().Add(-48 * time.Hour), // Created 2 days ago
		StatusHistory: []internal.StatusChange{
			{
				FromStatusID: "status1",
				ToStatusID:   "status2",
				ChangedAt:    time.Now().Add(-24 * time.Hour), // Changed to status2 1 day ago
				ChangedBy:    "user1",
			},
		},
	}
	days2 := ticket2.GetDaysInCurrentStatus()
	assert.Equal(t, 1, days2)

	// Case 3: Status history exists but no change to current status
	ticket3 := &internal.Ticket{
		ID:              "ticket3",
		CurrentStatusID: "status3",
		CreatedAt:       time.Now().Add(-48 * time.Hour), // Created 2 days ago
		StatusHistory: []internal.StatusChange{
			{
				FromStatusID: "status1",
				ToStatusID:   "status2", // Changed to status2, not status3
				ChangedAt:    time.Now().Add(-24 * time.Hour),
				ChangedBy:    "user1",
			},
		},
	}
	days3 := ticket3.GetDaysInCurrentStatus()
	assert.Equal(t, 2, days3) // Should return days since CreatedAt
}

// TestTicket_AddStatusChange tests the AddStatusChange method
func TestTicket_AddStatusChange(t *testing.T) {
	ticket := &internal.Ticket{
		ID:              "ticket1",
		CurrentStatusID: "status1",
		StatusHistory:   []internal.StatusChange{},
	}

	change := internal.StatusChange{
		FromStatusID: "status1",
		ToStatusID:   "status2",
		ChangedBy:    "user1",
	}

	ticket.AddStatusChange(change)

	assert.Equal(t, 1, len(ticket.StatusHistory))
	assert.Equal(t, change, ticket.StatusHistory[0])
}
