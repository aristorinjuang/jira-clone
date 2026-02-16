package internal

import "context"

// BoardRepository defines the interface for board persistence operations
type BoardRepository interface {
	// FindById retrieves a board by its ID
	FindById(ctx context.Context, id string) (*Board, error)

	// Save saves a board (create or update)
	Save(ctx context.Context, board *Board) error

	// FindAll retrieves all boards
	FindAll(ctx context.Context) ([]*Board, error)

	// Delete deletes a board
	Delete(ctx context.Context, board *Board) error
}
