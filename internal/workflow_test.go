package internal_test

import (
	"jira/internal"
	"testing"

	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/stretchr/testify/assert"
)

func TestWorkflow_CanTransition(t *testing.T) {
	type testCase struct {
		name       string
		workflow   internal.Workflow
		fromStatus string
		toStatus   string
		expected   bool
	}
	fromStatus := gonanoid.Must()
	toStatus := gonanoid.Must()
	testCases := []testCase{
		{
			name: "valid",
			workflow: internal.Workflow{
				Transitions: map[string]string{
					fromStatus: toStatus,
				},
			},
			fromStatus: fromStatus,
			toStatus:   toStatus,
			expected:   true,
		},
		{
			name:       "invalid",
			fromStatus: fromStatus,
			toStatus:   fromStatus,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.workflow.CanTransition(tc.fromStatus, tc.toStatus))
		})
	}
}

// TestWorkflow_AddStatus tests the AddStatus method
func TestWorkflow_AddStatus(t *testing.T) {
	type testCase struct {
		name        string
		workflow    internal.Workflow
		status      *internal.Status
		expectError error
	}

	status1 := &internal.Status{ID: "status1", Name: "Status 1", Order: 0, Category: internal.ToDo}

	testCases := []testCase{
		{
			name:        "adds new status successfully",
			workflow:    internal.Workflow{Statuses: make(map[string]*internal.Status), Transitions: make(map[string]string)},
			status:      status1,
			expectError: nil,
		},
		{
			name: "returns error when status already exists",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
				},
				Transitions: make(map[string]string),
			},
			status:      status1,
			expectError: internal.ErrStatusAlreadyExists,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.workflow.AddStatus(tc.status)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.Contains(t, tc.workflow.Statuses, tc.status.ID)
			}
		})
	}
}

// TestWorkflow_RemoveStatus tests the RemoveStatus method
func TestWorkflow_RemoveStatus(t *testing.T) {
	type testCase struct {
		name        string
		workflow    internal.Workflow
		statusID    string
		expectError error
	}

	status1 := &internal.Status{ID: "status1", Name: "Status 1", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "Status 2", Order: 1, Category: internal.InProgress}

	testCases := []testCase{
		{
			name: "removes status successfully",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
				},
				Transitions: make(map[string]string),
			},
			statusID:    "status1",
			expectError: nil,
		},
		{
			name: "returns error when status not found",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
				},
				Transitions: make(map[string]string),
			},
			statusID:    "status2",
			expectError: internal.ErrStatusNotFound,
		},
		{
			name: "removes transitions involving the status",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
					"status2": status2,
				},
				Transitions: map[string]string{
					"status1": "status2",
					"status2": "status1",
				},
			},
			statusID:    "status1",
			expectError: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.workflow.RemoveStatus(tc.statusID)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.NotContains(t, tc.workflow.Statuses, tc.statusID)
			}
		})
	}
}

// TestWorkflow_AddTransition tests the AddTransition method
func TestWorkflow_AddTransition(t *testing.T) {
	type testCase struct {
		name         string
		workflow     internal.Workflow
		fromStatusID string
		toStatusID   string
		expectError  error
	}

	status1 := &internal.Status{ID: "status1", Name: "Status 1", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "Status 2", Order: 1, Category: internal.InProgress}

	testCases := []testCase{
		{
			name: "adds transition successfully",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
					"status2": status2,
				},
				Transitions: make(map[string]string),
			},
			fromStatusID: "status1",
			toStatusID:   "status2",
			expectError:  nil,
		},
		{
			name: "returns error when from status not found",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status2": status2,
				},
				Transitions: make(map[string]string),
			},
			fromStatusID: "status1",
			toStatusID:   "status2",
			expectError:  internal.ErrStatusNotFound,
		},
		{
			name: "returns error when to status not found",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
				},
				Transitions: make(map[string]string),
			},
			fromStatusID: "status1",
			toStatusID:   "status2",
			expectError:  internal.ErrStatusNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.workflow.AddTransition(tc.fromStatusID, tc.toStatusID)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.Equal(t, tc.toStatusID, tc.workflow.Transitions[tc.fromStatusID])
			}
		})
	}
}

// TestWorkflow_RemoveTransition tests the RemoveTransition method
func TestWorkflow_RemoveTransition(t *testing.T) {
	type testCase struct {
		name         string
		workflow     internal.Workflow
		fromStatusID string
		expectError  error
	}

	testCases := []testCase{
		{
			name: "removes transition successfully",
			workflow: internal.Workflow{
				Transitions: map[string]string{
					"status1": "status2",
				},
			},
			fromStatusID: "status1",
			expectError:  nil,
		},
		{
			name: "returns error when transition not found",
			workflow: internal.Workflow{
				Transitions: map[string]string{},
			},
			fromStatusID: "status1",
			expectError:  internal.ErrInvalidTransition,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.workflow.RemoveTransition(tc.fromStatusID)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.NotContains(t, tc.workflow.Transitions, tc.fromStatusID)
			}
		})
	}
}

// TestWorkflow_GetInitialStatusID tests the GetInitialStatusID method
func TestWorkflow_GetInitialStatusID(t *testing.T) {
	type testCase struct {
		name     string
		workflow internal.Workflow
		expected string
	}

	status1 := &internal.Status{ID: "status1", Name: "Status 1", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "Status 2", Order: 1, Category: internal.InProgress}

	testCases := []testCase{
		{
			name: "returns initial status ID",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
					"status2": status2,
				},
			},
			expected: "status1",
		},
		{
			name:     "returns empty string when no initial status",
			workflow: internal.Workflow{Statuses: map[string]*internal.Status{}},
			expected: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.workflow.GetInitialStatusID())
		})
	}
}

// TestWorkflow_GetNextStatusID tests the GetNextStatusID method
func TestWorkflow_GetNextStatusID(t *testing.T) {
	workflow := internal.Workflow{
		Transitions: map[string]string{
			"status1": "status2",
		},
	}

	assert.Equal(t, "status2", workflow.GetNextStatusID("status1"))
	assert.Equal(t, "", workflow.GetNextStatusID("status2"))
}

// TestWorkflow_GetStatus tests the GetStatus method
func TestWorkflow_GetStatus(t *testing.T) {
	status1 := &internal.Status{ID: "status1", Name: "Status 1", Order: 0, Category: internal.ToDo}

	workflow := internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
		},
	}

	assert.Equal(t, status1, workflow.GetStatus("status1"))
	assert.Nil(t, workflow.GetStatus("status2"))
}

// TestWorkflow_ValidateWorkflow tests the ValidateWorkflow method
func TestWorkflow_ValidateWorkflow(t *testing.T) {
	type testCase struct {
		name     string
		workflow internal.Workflow
		expected bool
	}

	status1 := &internal.Status{ID: "status1", Name: "Status 1", Order: 0, Category: internal.ToDo}
	status2 := &internal.Status{ID: "status2", Name: "Status 2", Order: 1, Category: internal.InProgress}

	testCases := []testCase{
		{
			name: "valid workflow with one initial status",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
				},
			},
			expected: true,
		},
		{
			name:     "invalid workflow with no statuses",
			workflow: internal.Workflow{Statuses: map[string]*internal.Status{}},
			expected: false,
		},
		{
			name: "invalid workflow with no initial status",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status2": status2,
				},
			},
			expected: false,
		},
		{
			name: "invalid workflow with multiple initial statuses",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
					"status3": {ID: "status3", Name: "Status 3", Order: 0, Category: internal.ToDo},
				},
			},
			expected: false,
		},
		{
			name: "invalid workflow with transition to non-existent status",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
				},
				Transitions: map[string]string{
					"status1": "status2",
				},
			},
			expected: false,
		},
		{
			name: "invalid workflow with transition from non-existent status",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status2": status2,
				},
				Transitions: map[string]string{
					"status1": "status2",
				},
			},
			expected: false,
		},
		{
			name: "valid workflow with transitions",
			workflow: internal.Workflow{
				Statuses: map[string]*internal.Status{
					"status1": status1,
					"status2": status2,
				},
				Transitions: map[string]string{
					"status1": "status2",
				},
			},
			expected: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.workflow.ValidateWorkflow())
		})
	}
}

// TestWorkflow_GetStatusesOrdered tests the GetStatusesOrdered method
func TestWorkflow_GetStatusesOrdered(t *testing.T) {
	status1 := &internal.Status{ID: "status1", Name: "Status 1", Order: 1, Category: internal.InProgress}
	status2 := &internal.Status{ID: "status2", Name: "Status 2", Order: 0, Category: internal.ToDo}
	status3 := &internal.Status{ID: "status3", Name: "Status 3", Order: 2, Category: internal.Done}

	workflow := internal.Workflow{
		Statuses: map[string]*internal.Status{
			"status1": status1,
			"status2": status2,
			"status3": status3,
		},
	}

	ordered := workflow.GetStatusesOrdered()
	assert.Equal(t, 3, len(ordered))
	assert.Equal(t, "status2", ordered[0].ID)
	assert.Equal(t, "status1", ordered[1].ID)
	assert.Equal(t, "status3", ordered[2].ID)
}

// TestNewWorkflow tests the NewWorkflow constructor
func TestNewWorkflow(t *testing.T) {
	type testCase struct {
		name        string
		nameParam   string
		description string
		expectError error
	}

	testCases := []testCase{
		{
			name:        "creates workflow successfully",
			nameParam:   "My Workflow",
			description: "A test workflow",
			expectError: nil,
		},
		{
			name:        "returns error when name is empty",
			nameParam:   "",
			description: "A test workflow",
			expectError: internal.ErrInvalidWorkflowName,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			workflow, err := internal.NewWorkflow(tc.nameParam, tc.description)
			assert.ErrorIs(t, err, tc.expectError)
			if tc.expectError == nil {
				assert.NotEmpty(t, workflow.ID)
				assert.Equal(t, tc.nameParam, workflow.Name)
				assert.Equal(t, tc.description, workflow.Description)
				assert.NotNil(t, workflow.Statuses)
				assert.NotNil(t, workflow.Transitions)
			}
		})
	}
}
