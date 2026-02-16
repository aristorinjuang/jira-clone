package internal_test

import (
	"testing"
	"time"
	
	"jira/internal"

	"github.com/stretchr/testify/assert"
)

// TestStatusChange_GetDuration tests the GetDuration method
func TestStatusChange_GetDuration(t *testing.T) {
	type testCase struct {
		name         string
		statusChange internal.StatusChange
		minDuration  time.Duration
		maxDuration  time.Duration
	}
	
	now := time.Now()
	
	testCases := []testCase{
		{
			name: "returns duration since changed at time",
			statusChange: internal.StatusChange{
				FromStatusID: "status1",
				ToStatusID:   "status2",
				ChangedAt:    now.Add(-1 * time.Hour),
				ChangedBy:    "user1",
			},
			minDuration: 59 * time.Minute,
			maxDuration: 61 * time.Minute,
		},
		{
			name: "returns zero duration for recent change",
			statusChange: internal.StatusChange{
				FromStatusID: "status1",
				ToStatusID:   "status2",
				ChangedAt:    now,
				ChangedBy:    "user1",
			},
			minDuration: 0,
			maxDuration: 1 * time.Second,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			duration := tc.statusChange.GetDuration()
			assert.GreaterOrEqual(t, duration, tc.minDuration)
			assert.LessOrEqual(t, duration, tc.maxDuration)
		})
	}
}
