package cif

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCIF(t *testing.T) {
	cif := NewCIF()
	assert.Equal(t, "ISO 25065:2019", cif.Version)
	assert.WithinDuration(t, time.Now(), cif.CreatedAt, time.Second)
	assert.WithinDuration(t, time.Now(), cif.UpdatedAt, time.Second)
}

func TestNewUserRequirementsSpecification(t *testing.T) {
	spec := NewUserRequirementsSpecification()
	assert.NotNil(t, spec.CIF)
	assert.Empty(t, spec.Constraints)
	assert.Empty(t, spec.GoalsAndTasks)
	assert.Empty(t, spec.UserRequirements)
	assert.Empty(t, spec.DesignGuidance)
}

func TestUserRequirementsSpecification_Validate(t *testing.T) {
	t.Run("valid specification", func(t *testing.T) {
		spec := createValidSpecification()
		err := spec.Validate()
		assert.NoError(t, err)
	})

	t.Run("missing interactive system", func(t *testing.T) {
		spec := NewUserRequirementsSpecification()
		err := spec.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "interactive system identification is required")
	})

	t.Run("missing goals and tasks", func(t *testing.T) {
		spec := NewUserRequirementsSpecification()
		spec.InteractiveSystem = &InteractiveSystem{
			ID:   "test_system",
			Name: "Test System",
			Type: "software",
		}
		err := spec.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "goals and tasks to be supported are required")
	})

	t.Run("missing user requirements", func(t *testing.T) {
		spec := NewUserRequirementsSpecification()
		spec.InteractiveSystem = &InteractiveSystem{
			ID:   "test_system",
			Name: "Test System",
			Type: "software",
		}
		spec.GoalsAndTasks = []Goal{
			{
				ID:   "goal1",
				Name: "Test Goal",
			},
		}
		err := spec.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user requirements are required")
	})

	t.Run("invalid goal reference", func(t *testing.T) {
		spec := createValidSpecification()
		spec.UserRequirements[0].GoalID = "invalid_goal"
		err := spec.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unknown goal")
	})
}

func TestInteractiveSystemBuilder(t *testing.T) {
	system := NewInteractiveSystem("test_id", "Test System", "software").
		WithVersion("1.0").
		WithDescription("A test system").
		WithPredecessor("old_system", "Old System", "0.9").
		Build()

	assert.Equal(t, "test_id", system.ID)
	assert.Equal(t, "Test System", system.Name)
	assert.Equal(t, "software", system.Type)
	assert.Equal(t, "1.0", system.Version)
	assert.Equal(t, "A test system", system.Description)
	assert.Len(t, system.Predecessors, 1)
	assert.Equal(t, "old_system", system.Predecessors[0].ID)
}

func TestGoalBuilder(t *testing.T) {
	goal := NewGoal("goal1", "Test Goal").
		WithDescription("Goal description").
		WithTask(NewTask("task1", "Test Task").Build()).
		WithSubGoal(Goal{ID: "subgoal1", Name: "Sub Goal"}).
		Build()

	assert.Equal(t, "goal1", goal.ID)
	assert.Equal(t, "Test Goal", goal.Name)
	assert.Equal(t, "Goal description", goal.Description)
	assert.Len(t, goal.Tasks, 1)
	assert.Len(t, goal.SubGoals, 1)
}

func TestTaskBuilder(t *testing.T) {
	task := NewTask("task1", "Test Task").
		WithDescription("Task description").
		WithPrecondition("Precondition 1").
		ForUserGroups("users", "admins").
		WithSubTask(NewTask("subtask1", "Sub Task").Build()).
		Build()

	assert.Equal(t, "task1", task.ID)
	assert.Equal(t, "Test Task", task.Name)
	assert.Equal(t, "Task description", task.Description)
	assert.Contains(t, task.Preconditions, "Precondition 1")
	assert.Contains(t, task.UserGroups, "users")
	assert.Contains(t, task.UserGroups, "admins")
	assert.Len(t, task.SubTasks, 1)
}

func TestUserSystemInteractionRequirementBuilder(t *testing.T) {
	req := NewUserSystemInteractionRequirement("uir1").
		ForUserGroups("users").
		ForGoal("goal1").
		CanRecognize("important information").
		WithConditions("during normal operation").
		WithImportance("high").
		WithStatus(StatusAccepted).
		Build()

	assert.Equal(t, "uir1", req.ID)
	assert.Equal(t, UserSystemInteractionRequirement, req.Type)
	assert.Contains(t, req.Statement, "shall be able to recognize important information")
	assert.Contains(t, req.Statement, "during normal operation")
	assert.Contains(t, req.UserGroups, "users")
	assert.Equal(t, "goal1", req.GoalID)
	assert.Equal(t, "high", req.Importance)
	assert.Equal(t, StatusAccepted, req.Status)
}

func TestUseRelatedQualityRequirementBuilder(t *testing.T) {
	req := NewUseRelatedQualityRequirement("uqr1").
		ForUserGroups("users").
		ForTask("task1").
		Effectiveness("complete the task correctly").
		WithCriterion("95% of the time").
		WithConditions("under normal conditions").
		WithStatus(StatusImplemented).
		Build()

	assert.Equal(t, "uqr1", req.ID)
	assert.Equal(t, UseRelatedQualityRequirement, req.Type)
	assert.Contains(t, req.Statement, "95% of the time complete the task correctly")
	assert.Contains(t, req.Statement, "95% of the time")
	assert.Contains(t, req.Statement, "under normal conditions")
	assert.Contains(t, req.UserGroups, "users")
	assert.Equal(t, "task1", req.TaskID)
	assert.Equal(t, StatusImplemented, req.Status)
}

func TestSpecificationBuilder(t *testing.T) {
	spec, err := NewSpecification().
		WithInteractiveSystem(InteractiveSystem{
			ID:   "test_system",
			Name: "Test System",
			Type: "software",
		}).
		WithContextOfUse("test context").
		AddConstraint(Constraint{
			ID:          "constraint1",
			Type:        ConstraintTechnical,
			Description: "Test constraint",
		}).
		AddGoal(Goal{
			ID:   "goal1",
			Name: "Test Goal",
		}).
		AddUserRequirement(UserRequirement{
			ID:       "req1",
			Type:     UserSystemInteractionRequirement,
			Statement: "Test requirement",
		}).
		AddDesignGuidance(DesignGuidance{
			ID:     "guidance1",
			Title:  "Test Guidance",
			Source: "ISO 9241",
			Type:   GuidanceStandard,
		}).
		Build()

	require.NoError(t, err)
	assert.NotNil(t, spec.InteractiveSystem)
	assert.Equal(t, "test context", spec.ContextOfUseRef)
	assert.Len(t, spec.Constraints, 1)
	assert.Len(t, spec.GoalsAndTasks, 1)
	assert.Len(t, spec.UserRequirements, 1)
	assert.Len(t, spec.DesignGuidance, 1)
}

func TestValidator_Validate(t *testing.T) {
	validator := NewValidator(createValidSpecification())

	errors := validator.Validate()
	assert.Empty(t, errors)
}

func TestValidator_ValidateInteractiveSystem(t *testing.T) {
	t.Run("missing system", func(t *testing.T) {
		spec := NewUserRequirementsSpecification()
		validator := NewValidator(spec)
		errors := validator.Validate()
		found := false
		for _, msg := range errorMessages(errors) {
			if strings.Contains(msg, "Interactive system identification is required") {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected error about missing interactive system")
	})

	t.Run("missing ID", func(t *testing.T) {
		spec := NewUserRequirementsSpecification()
		spec.InteractiveSystem = &InteractiveSystem{Name: "Test", Type: "software"}
		validator := NewValidator(spec)
		errors := validator.Validate()
		found := false
		for _, msg := range errorMessages(errors) {
			if strings.Contains(msg, "Interactive system ID is required") {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected error about missing ID")
	})
}

func TestValidator_ValidateGoalsAndTasks(t *testing.T) {
	t.Run("missing goals", func(t *testing.T) {
		spec := NewUserRequirementsSpecification()
		spec.InteractiveSystem = &InteractiveSystem{ID: "test", Name: "Test", Type: "software"}
		validator := NewValidator(spec)
		errors := validator.Validate()
		found := false
		for _, msg := range errorMessages(errors) {
			if strings.Contains(msg, "Goals and tasks to be supported are required") {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected error about missing goals")
	})

	t.Run("duplicate goal IDs", func(t *testing.T) {
		spec := NewUserRequirementsSpecification()
		spec.InteractiveSystem = &InteractiveSystem{ID: "test", Name: "Test", Type: "software"}
		spec.GoalsAndTasks = []Goal{
			{ID: "goal1", Name: "Goal 1"},
			{ID: "goal1", Name: "Goal 2"},
		}
		spec.UserRequirements = []UserRequirement{
			{ID: "req1", Type: UserSystemInteractionRequirement, Statement: "Test"},
		}
		validator := NewValidator(spec)
		errors := validator.Validate()
		found := false
		for _, msg := range errorMessages(errors) {
			if strings.Contains(msg, "Goal ID must be unique") {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected error about duplicate goal IDs")
	})
}

func TestValidator_ValidateUserRequirements(t *testing.T) {
	t.Run("missing requirements", func(t *testing.T) {
		spec := NewUserRequirementsSpecification()
		spec.InteractiveSystem = &InteractiveSystem{ID: "test", Name: "Test", Type: "software"}
		spec.GoalsAndTasks = []Goal{{ID: "goal1", Name: "Goal 1"}}
		validator := NewValidator(spec)
		errors := validator.Validate()
		found := false
		for _, msg := range errorMessages(errors) {
			if strings.Contains(msg, "User requirements are required") {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected error about missing requirements")
	})

	t.Run("invalid requirement type", func(t *testing.T) {
		spec := createValidSpecification()
		spec.UserRequirements[0].Type = "invalid_type"
		validator := NewValidator(spec)
		errors := validator.Validate()
		found := false
		for _, msg := range errorMessages(errors) {
			if strings.Contains(msg, "Requirement type must be") {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected error about invalid requirement type")
	})
}

func TestValidator_ValidateCrossReferences(t *testing.T) {
	spec := createValidSpecification()
	spec.UserRequirements = append(spec.UserRequirements, UserRequirement{
		ID:        "req2",
		Type:      UserSystemInteractionRequirement,
		Statement: "Test",
		GoalID:    "invalid_goal",
	})
	validator := NewValidator(spec)
	errors := validator.Validate()
	found := false
	for _, msg := range errorMessages(errors) {
		if strings.Contains(msg, "unknown goal") {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected error about unknown goal reference")
}

func TestSerializer_ExportToString(t *testing.T) {
	spec := createValidSpecification()
	serializer := NewSerializer()

	jsonStr, err := serializer.ExportToString(spec)
	require.NoError(t, err)
	assert.Contains(t, jsonStr, "ISO 25065:2019")
	assert.Contains(t, jsonStr, "test_system")
}

func TestSerializer_ImportFromString(t *testing.T) {
	spec := createValidSpecification()
	serializer := NewSerializer()

	jsonStr, err := serializer.ExportToString(spec)
	require.NoError(t, err)

	importedSpec, err := serializer.ImportFromString(jsonStr)
	require.NoError(t, err)
	assert.Equal(t, spec.InteractiveSystem.ID, importedSpec.InteractiveSystem.ID)
	assert.Len(t, importedSpec.UserRequirements, len(spec.UserRequirements))
}

// Helper functions

func createValidSpecification() *UserRequirementsSpecification {
	spec := NewUserRequirementsSpecification()
	spec.InteractiveSystem = &InteractiveSystem{
		ID:   "test_system",
		Name: "Test System",
		Type: "software",
	}
	spec.ContextOfUseRef = "test context"
	spec.GoalsAndTasks = []Goal{
		{
			ID:   "goal1",
			Name: "Test Goal",
			Tasks: []Task{
				{
					ID:   "task1",
					Name: "Test Task",
				},
			},
		},
	}
	spec.UserRequirements = []UserRequirement{
		{
			ID:        "req1",
			Type:      UserSystemInteractionRequirement,
			Statement: "With the system, the user shall be able to perform an action",
			GoalID:    "goal1",
		},
	}
	spec.Constraints = []Constraint{
		{
			ID:          "constraint1",
			Type:        ConstraintTechnical,
			Description: "Test constraint",
		},
	}
	spec.DesignGuidance = []DesignGuidance{
		{
			ID:     "guidance1",
			Title:  "Test Guidance",
			Source: "ISO Test",
			Type:   GuidanceStandard,
		},
	}
	return spec
}

func errorMessages(errors []ValidationError) []string {
	messages := make([]string, len(errors))
	for i, err := range errors {
		messages[i] = err.Message
	}
	return messages
}
