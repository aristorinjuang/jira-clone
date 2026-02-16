package internal_test

import (
	"context"
	"jira/internal"
	"testing"

	"github.com/stretchr/testify/assert"
)

// boardRepositoryMock is a mock implementation of BoardRepository
type boardRepositoryMock struct{}

func (m *boardRepositoryMock) FindById(ctx context.Context, id string) (*internal.Board, error) {
	return nil, nil
}

func (m *boardRepositoryMock) Save(ctx context.Context, board *internal.Board) error {
	return nil
}

func (m *boardRepositoryMock) FindAll(ctx context.Context) ([]*internal.Board, error) {
	return nil, nil
}

func (m *boardRepositoryMock) Delete(ctx context.Context, board *internal.Board) error {
	return nil
}

// TestBoardRepositoryInterfaceExists verifies that BoardRepository interface exists
func TestBoardRepositoryInterfaceExists(t *testing.T) {
	// This will only compile if BoardRepository exists with these methods
	var _ internal.BoardRepository = (*boardRepositoryMock)(nil)

	t.Run("BoardRepository interface exists", func(t *testing.T) {
		// If this test compiles, the interface exists with the correct signature
		assert.True(t, true)
	})
}
