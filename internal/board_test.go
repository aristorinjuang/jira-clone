package internal_test

import (
	"jira/internal"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestBoard_CreateTicket tests the CreateTicket method
func TestBoard_CreateTicket(t *testing.T) {
	type testCase struct {
		name        string
		board       *internal.Board
		title       string
		description string
		expectError error
	}

	status1 := &internal.Status{ID: "status1", Name: "To Do", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "In Progress", Order: 1, Category: internal.InProgress}

	workflowWithInitial := &internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
			"status2": status2,
		},
		Transitions: make(map[string]string),
	}

	workflowWithoutInitial := &internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status2": status2,
		},
		Transitions: make(map[string]string),
	}

	board1, _ := internal.NewBoard("Test Board", "Description", workflowWithInitial)
	board2, _ := internal.NewBoard("Test Board 2", "Description", workflowWithoutInitial)

	testCases := []testCase{
		{
			name:        "creates ticket successfully",
			board:       board1,
			title:       "Test Ticket",
			description: "Test Description",
			expectError: nil,
		},
		{
			name:        "returns error when no initial status",
			board:       board2,
			title:       "Test Ticket",
			description: "Test Description",
			expectError: internal.ErrInvalidStatus,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ticket, err := tc.board.CreateTicket(tc.title, tc.description)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.NotEmpty(t, ticket.ID)
				assert.Equal(t, tc.title, ticket.Title)
				assert.Equal(t, tc.description, ticket.Description)
				assert.Equal(t, "status1", ticket.CurrentStatusID)
				assert.Contains(t, tc.board.Tickets, ticket.ID)
			}
		})
	}
}

// TestBoard_MoveTicket tests the MoveTicket method
func TestBoard_MoveTicket(t *testing.T) {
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
		{
			name: "returns error when transition is invalid",
			setupBoard: func() *internal.Board {
				b, _ := internal.NewBoard("Test Board", "Description", workflow)
				ticket, _ := b.CreateTicket("Test", "Description")
				// Try to move back to status1 when only status1->status2 is allowed
				b.Tickets[ticket.ID] = ticket
				return b
			},
			ticketID:    "", // Will be set in test
			toStatusID:  "status1",
			expectError: internal.ErrInvalidTicketTransition,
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

			err := board.MoveTicket(ticketID, tc.toStatusID)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.Equal(t, tc.toStatusID, board.Tickets[ticketID].CurrentStatusID)
				assert.Len(t, board.Tickets[ticketID].StatusHistory, 1)
			}
		})
	}
}

// TestBoard_GetTicketsByStatus tests the GetTicketsByStatus method
func TestBoard_GetTicketsByStatus(t *testing.T) {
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
	ticket1, _ := board.CreateTicket("Ticket 1", "Description 1")
	board.MoveTicket(ticket1.ID, "status2")
	ticket2, _ := board.CreateTicket("Ticket 2", "Description 2")

	status1Tickets := board.GetTicketsByStatus("status1")
	status2Tickets := board.GetTicketsByStatus("status2")

	assert.Equal(t, 1, len(status1Tickets))
	assert.Equal(t, 1, len(status2Tickets))
	assert.Contains(t, status1Tickets, ticket2)
	assert.Contains(t, status2Tickets, ticket1)
}

// TestBoard_GetTicketsInProgress tests the GetTicketsInProgress method
func TestBoard_GetTicketsInProgress(t *testing.T) {
	status1 := &internal.Status{ID: "status1", Name: "To Do", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "In Progress", Order: 1, Category: internal.InProgress}
	status3 := &internal.Status{ID: "status3", Name: "Done", Order: 2, Category: internal.Done}

	workflow := &internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
			"status2": status2,
			"status3": status3,
		},
		Transitions: map[string]string{
			"status1": "status2",
			"status2": "status3",
		},
	}

	board, _ := internal.NewBoard("Test Board", "Description", workflow)
	ticket1, _ := board.CreateTicket("Ticket 1", "Description 1")
	board.MoveTicket(ticket1.ID, "status2")
	ticket2, _ := board.CreateTicket("Ticket 2", "Description 2")
	board.MoveTicket(ticket2.ID, "status3")

	inProgressTickets := board.GetTicketsInProgress()

	assert.Equal(t, 1, len(inProgressTickets))
	assert.Contains(t, inProgressTickets, ticket1)
}

// TestBoard_ValidateTicketTransition tests the ValidateTicketTransition method
func TestBoard_ValidateTicketTransition(t *testing.T) {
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

	// Valid transition
	assert.True(t, board.ValidateTicketTransition(ticket, "status2"))
	// Invalid transition
	assert.False(t, board.ValidateTicketTransition(ticket, "status1"))
}

// TestNewBoard tests the NewBoard constructor
func TestNewBoard(t *testing.T) {
	type testCase struct {
		name        string
		boardName   string
		description string
		workflow    *internal.Workflow
		expectError error
	}

	status1 := &internal.Status{ID: "status1", Name: "To Do", Order: 0, Category: internal.ToDo}
	workflow := &internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
		},
		Transitions: make(map[string]string),
	}

	testCases := []testCase{
		{
			name:        "creates board successfully",
			boardName:   "Test Board",
			description: "Test Description",
			workflow:    workflow,
			expectError: nil,
		},
		{
			name:        "returns error when name is empty",
			boardName:   "",
			description: "Test Description",
			workflow:    workflow,
			expectError: internal.ErrInvalidName,
		},
		{
			name:        "returns error when workflow is nil",
			boardName:   "Test Board",
			description: "Test Description",
			workflow:    nil,
			expectError: internal.ErrInvalidWorkflow,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			board, err := internal.NewBoard(tc.boardName, tc.description, tc.workflow)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.NotEmpty(t, board.ID)
				assert.Equal(t, tc.boardName, board.Name)
				assert.Equal(t, tc.description, board.Description)
				assert.Equal(t, tc.workflow, board.Workflow)
				assert.NotNil(t, board.Tickets)
			}
		})
	}
}
