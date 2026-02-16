package internal_test

import (
	"jira/internal"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatusCategory_String(t *testing.T) {
	type testCase struct {
		name           string
		statusCategory internal.StatusCategory
	}
	testCases := []testCase{
		{
			name:           "TO_DO",
			statusCategory: internal.ToDo,
		},
		{
			name:           "IN_PROGRESS",
			statusCategory: internal.InProgress,
		},
		{
			name:           "DONE",
			statusCategory: internal.Done,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.statusCategory.String(), tc.name)
		})
	}
}
