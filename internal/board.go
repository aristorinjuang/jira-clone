package internal

import (
	"errors"
	"time"

	"github.com/matoous/go-nanoid/v2"
)

var (
	ErrTicketNotFound         = errors.New("ticket not found")
	ErrInvalidStatus          = errors.New("invalid status")
	ErrInvalidTicketTransition = errors.New("invalid ticket transition")
	ErrInvalidName            = errors.New("name cannot be empty")
	ErrInvalidWorkflow        = errors.New("workflow cannot be nil")
)

// Board represents a board that contains tickets and uses a workflow
type Board struct {
	ID        string
	Name      string
	Description string
	CreatedAt time.Time
	Workflow  *Workflow
	Tickets   map[string]*Ticket // ticketID -> Ticket
}

// CreateTicket creates a new ticket on the board with the initial status from the workflow
func (b *Board) CreateTicket(title, description string) (*Ticket, error) {
	initialStatusID := b.Workflow.GetInitialStatusID()
	if initialStatusID == "" {
		return nil, ErrInvalidStatus
	}

	ticket := &Ticket{
		ID:              gonanoid.Must(),
		Title:           title,
		Description:     description,
		CurrentStatusID: initialStatusID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		StatusHistory:   []StatusChange{},
	}

	b.Tickets[ticket.ID] = ticket
	return ticket, nil
}

// MoveTicket moves a ticket to a new status
func (b *Board) MoveTicket(ticketID, toStatusID string) error {
	ticket, exists := b.Tickets[ticketID]
	if !exists {
		return ErrTicketNotFound
	}

	if !b.ValidateTicketTransition(ticket, toStatusID) {
		return ErrInvalidTicketTransition
	}

	fromStatusID := ticket.CurrentStatusID
	ticket.CurrentStatusID = toStatusID
	ticket.UpdatedAt = time.Now()

	statusChange := StatusChange{
		FromStatusID: fromStatusID,
		ToStatusID:   toStatusID,
		ChangedAt:    time.Now(),
	}

	ticket.AddStatusChange(statusChange)
	return nil
}

// GetTicketsByStatus returns all tickets with the specified status
func (b Board) GetTicketsByStatus(statusID string) []*Ticket {
	tickets := make([]*Ticket, 0)
	for _, ticket := range b.Tickets {
		if ticket.CurrentStatusID == statusID {
			tickets = append(tickets, ticket)
		}
	}
	return tickets
}

// GetTicketsInProgress returns all tickets that are in progress
func (b Board) GetTicketsInProgress() []*Ticket {
	tickets := make([]*Ticket, 0)
	for _, ticket := range b.Tickets {
		if ticket.IsInProgress(b.Workflow) {
			tickets = append(tickets, ticket)
		}
	}
	return tickets
}

// ValidateTicketTransition validates if a ticket can transition to the specified status
func (b Board) ValidateTicketTransition(ticket *Ticket, toStatusID string) bool {
	return b.Workflow.CanTransition(ticket.CurrentStatusID, toStatusID)
}

// NewBoard creates a new board
func NewBoard(name, description string, workflow *Workflow) (*Board, error) {
	if name == "" {
		return nil, ErrInvalidName
	}
	if workflow == nil {
		return nil, ErrInvalidWorkflow
	}

	return &Board{
		ID:          gonanoid.Must(),
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
		Workflow:    workflow,
		Tickets:     make(map[string]*Ticket),
	}, nil
}
