package internal_test

import (
	"jira/internal"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTicketTransitionService_MoveTicket tests the MoveTicket method
func TestTicketTransitionService_MoveTicket(t *testing.T) {
	type testCase struct {
		name        string
		setupBoard  func() *internal.Board
		ticketID    string
		toStatusID  string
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

	service := internal.NewTicketTransitionService()

	testCases := []testCase{
		{
			name: "moves ticket successfully",
			setupBoard: func() *internal.Board {
				b, _ := internal.NewBoard("Test Board", "Description", workflow)
				_, _ = b.CreateTicket("Test", "Description")
				return b
			},
			ticketID:    "", // Will be set in test
			toStatusID:  "status2",
			expectError: nil,
		},
		{
			name: "returns error when ticket not found",
			setupBoard: func() *internal.Board {
				b, _ := internal.NewBoard("Test Board", "Description", workflow)
				return b
			},
			ticketID:    "nonexistent",
			toStatusID:  "status2",
			expectError: internal.ErrTicketNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			board := tc.setupBoard()
			ticketID := tc.ticketID
			if ticketID == "" && len(board.Tickets) > 0 {
				for id := range board.Tickets {
					ticketID = id
					break
				}
			}

			err := service.MoveTicket(board, ticketID, tc.toStatusID)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.Equal(t, tc.toStatusID, board.Tickets[ticketID].CurrentStatusID)
			}
		})
	}
}

// TestTicketTransitionService_ValidateTransition tests the ValidateTransition method
func TestTicketTransitionService_ValidateTransition(t *testing.T) {
	type testCase struct {
		name         string
		workflow     *internal.Workflow
		fromStatusID string
		toStatusID   string
		expected     bool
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

	service := internal.NewTicketTransitionService()

	testCases := []testCase{
		{
			name:         "returns true for valid transition",
			workflow:     workflow,
			fromStatusID: "status1",
			toStatusID:   "status2",
			expected:     true,
		},
		{
			name:         "returns false for invalid transition",
			workflow:     workflow,
			fromStatusID: "status2",
			toStatusID:   "status1",
			expected:     false,
		},
		{
			name:         "returns false when no transition exists",
			workflow:     workflow,
			fromStatusID: "status1",
			toStatusID:   "status3",
			expected:     false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, service.ValidateTransition(tc.workflow, tc.fromStatusID, tc.toStatusID))
		})
	}
}

// TestTicketTransitionService_CanTicketMoveTo tests the CanTicketMoveTo method
func TestTicketTransitionService_CanTicketMoveTo(t *testing.T) {
	type testCase struct {
		name     string
		board    *internal.Board
		ticketID string
		statusID string
		expected bool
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

	board, _ := internal.NewBoard("Test Board", "Description", workflow)
	ticket, _ := board.CreateTicket("Test Ticket", "Description")

	service := internal.NewTicketTransitionService()

	testCases := []testCase{
		{
			name:     "returns true for valid transition",
			board:    board,
			ticketID: ticket.ID,
			statusID: "status2",
			expected: true,
		},
		{
			name:     "returns false for invalid transition",
			board:    board,
			ticketID: ticket.ID,
			statusID: "status1",
			expected: false,
		},
		{
			name:     "returns false when ticket not found",
			board:    board,
			ticketID: "nonexistent",
			statusID: "status2",
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, service.CanTicketMoveTo(tc.board, tc.ticketID, tc.statusID))
		})
	}
}

// TestTicketTransitionService_GetAvailableNextStatus tests the GetAvailableNextStatus method
func TestTicketTransitionService_GetAvailableNextStatus(t *testing.T) {
	type testCase struct {
		name         string
		board        *internal.Board
		ticketID     string
		expectStatus *internal.Status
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

	board, _ := internal.NewBoard("Test Board", "Description", workflow)
	ticket, _ := board.CreateTicket("Test Ticket", "Description")

	service := internal.NewTicketTransitionService()

	testCases := []testCase{
		{
			name:         "returns next status when available",
			board:        board,
			ticketID:     ticket.ID,
			expectStatus: status2,
		},
		{
			name:         "returns nil when ticket not found",
			board:        board,
			ticketID:     "nonexistent",
			expectStatus: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			status := service.GetAvailableNextStatus(tc.board, tc.ticketID)
			if tc.expectStatus == nil {
				assert.Nil(t, status)
			} else {
				assert.Equal(t, tc.expectStatus.ID, status.ID)
			}
		})
	}
}

// TestNewTicketTransitionService tests the NewTicketTransitionService constructor
func TestNewTicketTransitionService(t *testing.T) {
	service := internal.NewTicketTransitionService()
	assert.NotNil(t, service)
}
