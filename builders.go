package cif

import (
	"fmt"
	"strings"
)

// Builders provides fluent APIs for constructing CIF elements according to ISO 25065:2019

// UserSystemInteractionRequirementBuilder builds user-system interaction requirements
type UserSystemInteractionRequirementBuilder struct {
	req UserRequirement
}

// NewUserSystemInteractionRequirement creates a new builder for user-system interaction requirements
func NewUserSystemInteractionRequirement(id string) *UserSystemInteractionRequirementBuilder {
	return &UserSystemInteractionRequirementBuilder{
		req: UserRequirement{
			ID:   id,
			Type: UserSystemInteractionRequirement,
		},
	}
}

// ForUserGroups specifies which user groups this requirement applies to
func (b *UserSystemInteractionRequirementBuilder) ForUserGroups(groups ...string) *UserSystemInteractionRequirementBuilder {
	b.req.UserGroups = append(b.req.UserGroups, groups...)
	return b
}

// ForGoal specifies the goal this requirement supports
func (b *UserSystemInteractionRequirementBuilder) ForGoal(goalID string) *UserSystemInteractionRequirementBuilder {
	b.req.GoalID = goalID
	return b
}

// ForTask specifies the task this requirement supports
func (b *UserSystemInteractionRequirementBuilder) ForTask(taskID string) *UserSystemInteractionRequirementBuilder {
	b.req.TaskID = taskID
	return b
}

// CanRecognize specifies that users shall be able to recognize specific information
func (b *UserSystemInteractionRequirementBuilder) CanRecognize(information string) *UserSystemInteractionRequirementBuilder {
	b.req.Statement = fmt.Sprintf("With the system, the user shall be able to recognize %s", information)
	return b
}

// CanInput specifies that users shall be able to input information or entities
func (b *UserSystemInteractionRequirementBuilder) CanInput(input string) *UserSystemInteractionRequirementBuilder {
	b.req.Statement = fmt.Sprintf("With the system, the user shall be able to input %s", input)
	return b
}

// CanSelect specifies that users shall be able to make selections
func (b *UserSystemInteractionRequirementBuilder) CanSelect(selection string) *UserSystemInteractionRequirementBuilder {
	b.req.Statement = fmt.Sprintf("With the system, the user shall be able to select %s", selection)
	return b
}

// CanReceive specifies that users shall be able to receive outputs
func (b *UserSystemInteractionRequirementBuilder) CanReceive(output string) *UserSystemInteractionRequirementBuilder {
	b.req.Statement = fmt.Sprintf("With the system, the user shall be able to receive %s", output)
	return b
}

// WithConditions specifies the conditions under which the requirement applies
func (b *UserSystemInteractionRequirementBuilder) WithConditions(conditions ...string) *UserSystemInteractionRequirementBuilder {
	b.req.Conditions = append(b.req.Conditions, conditions...)
	return b
}

// BasedOnUserNeed adds user need information
func (b *UserSystemInteractionRequirementBuilder) BasedOnUserNeed(description, example string) *UserSystemInteractionRequirementBuilder {
	if b.req.BasedOn == nil {
		b.req.BasedOn = &RequirementBasis{}
	}
	b.req.BasedOn.UserNeeds = append(b.req.BasedOn.UserNeeds, UserNeed{
		Description: description,
		Example:     example,
	})
	return b
}

// WithImportance sets the importance level
func (b *UserSystemInteractionRequirementBuilder) WithImportance(importance string) *UserSystemInteractionRequirementBuilder {
	b.req.Importance = importance
	return b
}

// WithStatus sets the requirement status
func (b *UserSystemInteractionRequirementBuilder) WithStatus(status RequirementStatus) *UserSystemInteractionRequirementBuilder {
	b.req.Status = status
	return b
}

// Build creates the UserRequirement
func (b *UserSystemInteractionRequirementBuilder) Build() UserRequirement {
	// Add conditions to statement if present
	if len(b.req.Conditions) > 0 {
		conditions := strings.Join(b.req.Conditions, " and ")
		b.req.Statement = fmt.Sprintf("%s under %s", b.req.Statement, conditions)
	}

	// Replace generic "user" with specific user groups if present
	if len(b.req.UserGroups) > 0 {
		userGroupText := strings.Join(b.req.UserGroups, " and ")
		b.req.Statement = strings.Replace(b.req.Statement, "the user", userGroupText, 1)
	}

	return b.req
}

// UseRelatedQualityRequirementBuilder builds use-related quality requirements
type UseRelatedQualityRequirementBuilder struct {
	req UserRequirement
}

// NewUseRelatedQualityRequirement creates a new builder for use-related quality requirements
func NewUseRelatedQualityRequirement(id string) *UseRelatedQualityRequirementBuilder {
	return &UseRelatedQualityRequirementBuilder{
		req: UserRequirement{
			ID:   id,
			Type: UseRelatedQualityRequirement,
		},
	}
}

// ForUserGroups specifies which user groups this requirement applies to
func (b *UseRelatedQualityRequirementBuilder) ForUserGroups(groups ...string) *UseRelatedQualityRequirementBuilder {
	b.req.UserGroups = append(b.req.UserGroups, groups...)
	return b
}

// ForGoal specifies the goal this requirement supports
func (b *UseRelatedQualityRequirementBuilder) ForGoal(goalID string) *UseRelatedQualityRequirementBuilder {
	b.req.GoalID = goalID
	return b
}

// ForTask specifies the task this requirement supports
func (b *UseRelatedQualityRequirementBuilder) ForTask(taskID string) *UseRelatedQualityRequirementBuilder {
	b.req.TaskID = taskID
	return b
}

// Effectiveness specifies effectiveness criteria (accuracy and completeness)
func (b *UseRelatedQualityRequirementBuilder) Effectiveness(criteria string) *UseRelatedQualityRequirementBuilder {
	b.req.Statement = fmt.Sprintf("With the system, users shall be able to %s", criteria)
	return b
}

// Efficiency specifies efficiency criteria (resources used vs results achieved)
func (b *UseRelatedQualityRequirementBuilder) Efficiency(criteria string) *UseRelatedQualityRequirementBuilder {
	b.req.Statement = fmt.Sprintf("With the system, users shall be able to %s", criteria)
	return b
}

// Satisfaction specifies satisfaction criteria (user physical, cognitive, emotional responses)
func (b *UseRelatedQualityRequirementBuilder) Satisfaction(criteria string) *UseRelatedQualityRequirementBuilder {
	b.req.Statement = fmt.Sprintf("With the system, users shall be satisfied with %s", criteria)
	return b
}

// Accessibility specifies accessibility criteria
func (b *UseRelatedQualityRequirementBuilder) Accessibility(criteria string) *UseRelatedQualityRequirementBuilder {
	b.req.Statement = fmt.Sprintf("The system shall be accessible to %s", criteria)
	return b
}

// WithCriterion adds specific measurable criteria
func (b *UseRelatedQualityRequirementBuilder) WithCriterion(criterion string) *UseRelatedQualityRequirementBuilder {
	if strings.Contains(b.req.Statement, "shall be able to") {
		b.req.Statement = strings.Replace(b.req.Statement, "shall be able to", fmt.Sprintf("shall be able to %s", criterion), 1)
	} else if strings.Contains(b.req.Statement, "shall be satisfied with") {
		b.req.Statement = strings.Replace(b.req.Statement, "shall be satisfied with", fmt.Sprintf("shall be satisfied with %s", criterion), 1)
	} else {
		b.req.Statement = fmt.Sprintf("%s (%s)", b.req.Statement, criterion)
	}
	return b
}

// WithConditions specifies the conditions under which the requirement applies
func (b *UseRelatedQualityRequirementBuilder) WithConditions(conditions ...string) *UseRelatedQualityRequirementBuilder {
	b.req.Conditions = append(b.req.Conditions, conditions...)
	return b
}

// BasedOnUserNeed adds user need information
func (b *UseRelatedQualityRequirementBuilder) BasedOnUserNeed(description, example string) *UseRelatedQualityRequirementBuilder {
	if b.req.BasedOn == nil {
		b.req.BasedOn = &RequirementBasis{}
	}
	b.req.BasedOn.UserNeeds = append(b.req.BasedOn.UserNeeds, UserNeed{
		Description: description,
		Example:     example,
	})
	return b
}

// WithImportance sets the importance level
func (b *UseRelatedQualityRequirementBuilder) WithImportance(importance string) *UseRelatedQualityRequirementBuilder {
	b.req.Importance = importance
	return b
}

// WithStatement sets the complete requirement statement
func (b *UseRelatedQualityRequirementBuilder) WithStatement(statement string) *UseRelatedQualityRequirementBuilder {
	b.req.Statement = statement
	return b
}

// WithStatus sets the requirement status
func (b *UseRelatedQualityRequirementBuilder) WithStatus(status RequirementStatus) *UseRelatedQualityRequirementBuilder {
	b.req.Status = status
	return b
}

// Build creates the UserRequirement
func (b *UseRelatedQualityRequirementBuilder) Build() UserRequirement {
	// Add conditions to statement if present
	if len(b.req.Conditions) > 0 {
		conditions := strings.Join(b.req.Conditions, " and ")
		b.req.Statement = fmt.Sprintf("%s under %s", b.req.Statement, conditions)
	}

	// Replace generic "users" with specific user groups if present
	if len(b.req.UserGroups) > 0 {
		userGroupText := strings.Join(b.req.UserGroups, " and ")
		b.req.Statement = strings.Replace(b.req.Statement, "users", userGroupText, -1)
	}

	return b.req
}

// InteractiveSystemBuilder builds interactive system definitions
type InteractiveSystemBuilder struct {
	system InteractiveSystem
}

// NewInteractiveSystem creates a new builder for interactive systems
func NewInteractiveSystem(id, name, systemType string) *InteractiveSystemBuilder {
	return &InteractiveSystemBuilder{
		system: InteractiveSystem{
			ID:   id,
			Name: name,
			Type: systemType,
		},
	}
}

// WithVersion sets the system version
func (b *InteractiveSystemBuilder) WithVersion(version string) *InteractiveSystemBuilder {
	b.system.Version = version
	return b
}

// WithDescription sets the system description
func (b *InteractiveSystemBuilder) WithDescription(description string) *InteractiveSystemBuilder {
	b.system.Description = description
	return b
}

// WithPredecessor adds a predecessor system
func (b *InteractiveSystemBuilder) WithPredecessor(id, name, version string) *InteractiveSystemBuilder {
	b.system.Predecessors = append(b.system.Predecessors, Predecessor{
		ID:      id,
		Name:    name,
		Version: version,
	})
	return b
}

// Build creates the InteractiveSystem
func (b *InteractiveSystemBuilder) Build() InteractiveSystem {
	return b.system
}

// GoalBuilder builds goal definitions
type GoalBuilder struct {
	goal Goal
}

// NewGoal creates a new builder for goals
func NewGoal(id, name string) *GoalBuilder {
	return &GoalBuilder{
		goal: Goal{
			ID:   id,
			Name: name,
		},
	}
}

// WithDescription sets the goal description
func (b *GoalBuilder) WithDescription(description string) *GoalBuilder {
	b.goal.Description = description
	return b
}

// WithSubGoal adds a sub-goal
func (b *GoalBuilder) WithSubGoal(subGoal Goal) *GoalBuilder {
	b.goal.SubGoals = append(b.goal.SubGoals, subGoal)
	return b
}

// WithTask adds a task that supports this goal
func (b *GoalBuilder) WithTask(task Task) *GoalBuilder {
	b.goal.Tasks = append(b.goal.Tasks, task)
	return b
}

// Build creates the Goal
func (b *GoalBuilder) Build() Goal {
	return b.goal
}

// TaskBuilder builds task definitions
type TaskBuilder struct {
	task Task
}

// NewTask creates a new builder for tasks
func NewTask(id, name string) *TaskBuilder {
	return &TaskBuilder{
		task: Task{
			ID:   id,
			Name: name,
		},
	}
}

// WithDescription sets the task description
func (b *TaskBuilder) WithDescription(description string) *TaskBuilder {
	b.task.Description = description
	return b
}

// WithPrecondition adds a precondition for the task
func (b *TaskBuilder) WithPrecondition(precondition string) *TaskBuilder {
	b.task.Preconditions = append(b.task.Preconditions, precondition)
	return b
}

// ForUserGroups specifies which user groups perform this task
func (b *TaskBuilder) ForUserGroups(groups ...string) *TaskBuilder {
	b.task.UserGroups = append(b.task.UserGroups, groups...)
	return b
}

// WithSubTask adds a sub-task
func (b *TaskBuilder) WithSubTask(subTask Task) *TaskBuilder {
	b.task.SubTasks = append(b.task.SubTasks, subTask)
	return b
}

// WithTask adds a sub-task (alias for WithSubTask for convenience)
func (b *TaskBuilder) WithTask(subTask Task) *TaskBuilder {
	return b.WithSubTask(subTask)
}

// Build creates the Task
func (b *TaskBuilder) Build() Task {
	return b.task
}

// SpecificationBuilder provides a high-level builder for complete specifications
type SpecificationBuilder struct {
	spec *UserRequirementsSpecification
}

// NewSpecification creates a new specification builder
func NewSpecification() *SpecificationBuilder {
	return &SpecificationBuilder{
		spec: NewUserRequirementsSpecification(),
	}
}

// WithInteractiveSystem sets the interactive system
func (b *SpecificationBuilder) WithInteractiveSystem(system InteractiveSystem) *SpecificationBuilder {
	b.spec.InteractiveSystem = &system
	return b
}

// WithContextOfUse sets the context of use reference
func (b *SpecificationBuilder) WithContextOfUse(reference string) *SpecificationBuilder {
	b.spec.ContextOfUseRef = reference
	return b
}

// AddConstraint adds a constraint
func (b *SpecificationBuilder) AddConstraint(constraint Constraint) *SpecificationBuilder {
	b.spec.AddConstraint(constraint)
	return b
}

// AddGoal adds a goal
func (b *SpecificationBuilder) AddGoal(goal Goal) *SpecificationBuilder {
	b.spec.AddGoal(goal)
	return b
}

// AddUserRequirement adds a user requirement
func (b *SpecificationBuilder) AddUserRequirement(req UserRequirement) *SpecificationBuilder {
	b.spec.AddUserRequirement(req)
	return b
}

// AddDesignGuidance adds design guidance
func (b *SpecificationBuilder) AddDesignGuidance(guidance DesignGuidance) *SpecificationBuilder {
	b.spec.AddDesignGuidance(guidance)
	return b
}

// Build creates the UserRequirementsSpecification
func (b *SpecificationBuilder) Build() (*UserRequirementsSpecification, error) {
	if err := b.spec.Validate(); err != nil {
		return nil, fmt.Errorf("specification validation failed: %w", err)
	}
	return b.spec, nil
}
