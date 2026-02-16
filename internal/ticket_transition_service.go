package internal

// TicketTransitionService provides domain service logic for ticket transitions
type TicketTransitionService struct{}

// MoveTicket moves a ticket to a new status on the board
func (s *TicketTransitionService) MoveTicket(board *Board, ticketID, toStatusID string) error {
	return board.MoveTicket(ticketID, toStatusID)
}

// ValidateTransition validates if a transition is allowed in the workflow
func (s *TicketTransitionService) ValidateTransition(workflow *Workflow, fromStatusID, toStatusID string) bool {
	return workflow.CanTransition(fromStatusID, toStatusID)
}

// CanTicketMoveTo checks if a ticket can move to the specified status
func (s *TicketTransitionService) CanTicketMoveTo(board *Board, ticketID, statusID string) bool {
	ticket, exists := board.Tickets[ticketID]
	if !exists {
		return false
	}
	return board.ValidateTicketTransition(ticket, statusID)
}

// GetAvailableNextStatus returns the next available status for a ticket
func (s *TicketTransitionService) GetAvailableNextStatus(board *Board, ticketID string) *Status {
	ticket, exists := board.Tickets[ticketID]
	if !exists {
		return nil
	}
	nextStatusID := board.Workflow.GetNextStatusID(ticket.CurrentStatusID)
	return board.Workflow.GetStatus(nextStatusID)
}

// NewTicketTransitionService creates a new ticket transition service
func NewTicketTransitionService() *TicketTransitionService {
	return &TicketTransitionService{}
}
