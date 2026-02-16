package internal_test

import (
	"testing"
	
	"jira/internal"

	"github.com/stretchr/testify/assert"
)

// TestStatus_IsInitialStatus tests the IsInitialStatus method
func TestStatus_IsInitialStatus(t *testing.T) {
	type testCase struct {
		name     string
		status   internal.Status
		expected bool
	}
	
	testCases := []testCase{
		{
			name: "returns true when order is 0",
			status: internal.Status{
				Order: 0,
			},
			expected: true,
		},
		{
			name: "returns false when order is not 0",
			status: internal.Status{
				Order: 1,
			},
			expected: false,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.status.IsInitialStatus())
		})
	}
}

// TestStatus_IsFinalStatus tests the IsFinalStatus method
func TestStatus_IsFinalStatus(t *testing.T) {
	type testCase struct {
		name     string
		status   internal.Status
		expected bool
	}
	
	testCases := []testCase{
		{
			name: "returns true when category is DONE",
			status: internal.Status{
				Category: internal.Done,
			},
			expected: true,
		},
		{
			name: "returns false when category is TODO",
			status: internal.Status{
				Category: internal.ToDo,
			},
			expected: false,
		},
		{
			name: "returns false when category is IN_PROGRESS",
			status: internal.Status{
				Category: internal.InProgress,
			},
			expected: false,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.status.IsFinalStatus())
		})
	}
}

// TestStatus_IsComplete tests the IsComplete method
func TestStatus_IsComplete(t *testing.T) {
	type testCase struct {
		name     string
		status   internal.Status
		expected bool
	}
	
	testCases := []testCase{
		{
			name: "returns true when category is DONE",
			status: internal.Status{
				Category: internal.Done,
			},
			expected: true,
		},
		{
			name: "returns false when category is TODO",
			status: internal.Status{
				Category: internal.ToDo,
			},
			expected: false,
		},
		{
			name: "returns false when category is IN_PROGRESS",
			status: internal.Status{
				Category: internal.InProgress,
			},
			expected: false,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.status.IsComplete())
		})
	}
}

// TestStatus_IsInProgress tests the IsInProgress method
func TestStatus_IsInProgress(t *testing.T) {
	type testCase struct {
		name     string
		status   internal.Status
		expected bool
	}
	
	testCases := []testCase{
		{
			name: "returns true when category is IN_PROGRESS",
			status: internal.Status{
				Category: internal.InProgress,
			},
			expected: true,
		},
		{
			name: "returns false when category is TODO",
			status: internal.Status{
				Category: internal.ToDo,
			},
			expected: false,
		},
		{
			name: "returns false when category is DONE",
			status: internal.Status{
				Category: internal.Done,
			},
			expected: false,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.status.IsInProgress())
		})
	}
}

// TestStatus_IsToDo tests the IsToDo method
func TestStatus_IsToDo(t *testing.T) {
	type testCase struct {
		name     string
		status   internal.Status
		expected bool
	}
	
	testCases := []testCase{
		{
			name: "returns true when category is TODO",
			status: internal.Status{
				Category: internal.ToDo,
			},
			expected: true,
		},
		{
			name: "returns false when category is IN_PROGRESS",
			status: internal.Status{
				Category: internal.InProgress,
			},
			expected: false,
		},
		{
			name: "returns false when category is DONE",
			status: internal.Status{
				Category: internal.Done,
			},
			expected: false,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.status.IsToDo())
		})
	}
}
