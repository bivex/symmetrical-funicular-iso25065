package cif

import (
	"fmt"
	"regexp"
	"strings"
)

// Validator provides comprehensive validation for CIF specifications
type Validator struct {
	spec *UserRequirementsSpecification
}

// NewValidator creates a new validator for a specification
func NewValidator(spec *UserRequirementsSpecification) *Validator {
	return &Validator{spec: spec}
}

// Validate performs comprehensive validation according to ISO 25065:2019
func (v *Validator) Validate() []ValidationError {
	var errors []ValidationError

	// Basic structure validation
	errors = append(errors, v.validateBasicStructure()...)

	// Content element validation
	errors = append(errors, v.validateInteractiveSystem()...)
	errors = append(errors, v.validateConstraints()...)
	errors = append(errors, v.validateContextOfUse()...)
	errors = append(errors, v.validateGoalsAndTasks()...)
	errors = append(errors, v.validateUserRequirements()...)
	errors = append(errors, v.validateDesignGuidance()...)

	// Cross-reference validation
	errors = append(errors, v.validateCrossReferences()...)

	// Semantic validation
	errors = append(errors, v.validateSemanticCompliance()...)

	return errors
}

// ValidationError represents a validation issue
type ValidationError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Severity string `json:"severity"` // "error", "warning", "info"
}

// Error implements the error interface
func (ve ValidationError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", ve.Severity, ve.Field, ve.Message)
}

func (v *Validator) validateBasicStructure() []ValidationError {
	var errors []ValidationError

	if v.spec.CIF == nil {
		errors = append(errors, ValidationError{
			Field:   "cif",
			Code:    "MISSING_CIF",
			Message: "CIF metadata is required",
			Severity: "error",
		})
	} else {
		if v.spec.CIF.Version != "ISO 25065:2019" {
			errors = append(errors, ValidationError{
				Field:   "cif.version",
				Code:    "INVALID_VERSION",
				Message: "CIF version must be 'ISO 25065:2019'",
				Severity: "error",
			})
		}
	}

	return errors
}

func (v *Validator) validateInteractiveSystem() []ValidationError {
	var errors []ValidationError

	if v.spec.InteractiveSystem == nil {
		errors = append(errors, ValidationError{
			Field:   "interactive_system",
			Code:    "MISSING_SYSTEM",
			Message: "Interactive system identification is required (6.2.1)",
			Severity: "error",
		})
		return errors
	}

	system := v.spec.InteractiveSystem

	if system.ID == "" {
		errors = append(errors, ValidationError{
			Field:   "interactive_system.id",
			Code:    "MISSING_ID",
			Message: "Interactive system ID is required",
			Severity: "error",
		})
	}

	if system.Name == "" {
		errors = append(errors, ValidationError{
			Field:   "interactive_system.name",
			Code:    "MISSING_NAME",
			Message: "Interactive system name is required",
			Severity: "error",
		})
	}

	if system.Type == "" {
		errors = append(errors, ValidationError{
			Field:   "interactive_system.type",
			Code:    "MISSING_TYPE",
			Message: "Interactive system type is required (e.g., smartphone, web application)",
			Severity: "error",
		})
	}

	// Validate ID format (should be unique and meaningful)
	if !isValidID(system.ID) {
		errors = append(errors, ValidationError{
			Field:   "interactive_system.id",
			Code:    "INVALID_ID_FORMAT",
			Message: "ID should be alphanumeric with underscores/hyphens, no spaces",
			Severity: "warning",
		})
	}

	return errors
}

func (v *Validator) validateConstraints() []ValidationError {
	var errors []ValidationError

	for i, constraint := range v.spec.Constraints {
		field := fmt.Sprintf("constraints[%d]", i)

		if constraint.ID == "" {
			errors = append(errors, ValidationError{
				Field:   field + ".id",
				Code:    "MISSING_ID",
				Message: "Constraint ID is required",
				Severity: "error",
			})
		}

		if constraint.Description == "" {
			errors = append(errors, ValidationError{
				Field:   field + ".description",
				Code:    "MISSING_DESCRIPTION",
				Message: "Constraint description is required",
				Severity: "error",
			})
		}

		// Validate constraint type
		validTypes := []ConstraintType{
			ConstraintTechnical, ConstraintBudget, ConstraintTime,
			ConstraintLegal, ConstraintEnvironmental, ConstraintOrganizational,
		}
		valid := false
		for _, validType := range validTypes {
			if constraint.Type == validType {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, ValidationError{
				Field:   field + ".type",
				Code:    "INVALID_TYPE",
				Message: "Invalid constraint type",
				Severity: "error",
			})
		}
	}

	return errors
}

func (v *Validator) validateContextOfUse() []ValidationError {
	var errors []ValidationError

	if v.spec.ContextOfUseRef == "" {
		errors = append(errors, ValidationError{
			Field:   "context_of_use_ref",
			Code:    "MISSING_CONTEXT",
			Message: "Reference to context of use description is required (6.4)",
			Severity: "error",
		})
	}

	return errors
}

func (v *Validator) validateGoalsAndTasks() []ValidationError {
	var errors []ValidationError

	if len(v.spec.GoalsAndTasks) == 0 {
		errors = append(errors, ValidationError{
			Field:   "goals_and_tasks",
			Code:    "MISSING_GOALS",
			Message: "Goals and tasks to be supported are required (6.5)",
			Severity: "error",
		})
		return errors
	}

	// Collect all goal and task IDs for uniqueness check
	idMap := make(map[string]bool)

	for i, goal := range v.spec.GoalsAndTasks {
		field := fmt.Sprintf("goals_and_tasks[%d]", i)
		errors = append(errors, v.validateGoal(goal, field, idMap)...)
	}

	return errors
}

func (v *Validator) validateGoal(goal Goal, field string, idMap map[string]bool) []ValidationError {
	var errors []ValidationError

	if goal.ID == "" {
		errors = append(errors, ValidationError{
			Field:   field + ".id",
			Code:    "MISSING_ID",
			Message: "Goal ID is required",
			Severity: "error",
		})
	} else {
		if idMap[goal.ID] {
			errors = append(errors, ValidationError{
				Field:   field + ".id",
				Code:    "DUPLICATE_ID",
				Message: "Goal ID must be unique",
				Severity: "error",
			})
		}
		idMap[goal.ID] = true
	}

	if goal.Name == "" {
		errors = append(errors, ValidationError{
			Field:   field + ".name",
			Code:    "MISSING_NAME",
			Message: "Goal name is required",
			Severity: "error",
		})
	}

	// Validate sub-goals recursively
	for i, subGoal := range goal.SubGoals {
		subField := fmt.Sprintf("%s.sub_goals[%d]", field, i)
		errors = append(errors, v.validateGoal(subGoal, subField, idMap)...)
	}

	// Validate tasks
	for i, task := range goal.Tasks {
		taskField := fmt.Sprintf("%s.tasks[%d]", field, i)
		errors = append(errors, v.validateTask(task, taskField, idMap)...)
	}

	return errors
}

func (v *Validator) validateTask(task Task, field string, idMap map[string]bool) []ValidationError {
	var errors []ValidationError

	if task.ID == "" {
		errors = append(errors, ValidationError{
			Field:   field + ".id",
			Code:    "MISSING_ID",
			Message: "Task ID is required",
			Severity: "error",
		})
	} else {
		if idMap[task.ID] {
			errors = append(errors, ValidationError{
				Field:   field + ".id",
				Code:    "DUPLICATE_ID",
				Message: "Task ID must be unique",
				Severity: "error",
			})
		}
		idMap[task.ID] = true
	}

	if task.Name == "" {
		errors = append(errors, ValidationError{
			Field:   field + ".name",
			Code:    "MISSING_NAME",
			Message: "Task name is required",
			Severity: "error",
		})
	}

	// Validate sub-tasks recursively
	for i, subTask := range task.SubTasks {
		subField := fmt.Sprintf("%s.sub_tasks[%d]", field, i)
		errors = append(errors, v.validateTask(subTask, subField, idMap)...)
	}

	return errors
}

func (v *Validator) validateUserRequirements() []ValidationError {
	var errors []ValidationError

	if len(v.spec.UserRequirements) == 0 {
		errors = append(errors, ValidationError{
			Field:   "user_requirements",
			Code:    "MISSING_REQUIREMENTS",
			Message: "User requirements are required (6.6)",
			Severity: "error",
		})
		return errors
	}

	idMap := make(map[string]bool)

	for i, req := range v.spec.UserRequirements {
		field := fmt.Sprintf("user_requirements[%d]", i)
		errors = append(errors, v.validateUserRequirement(req, field, idMap)...)
	}

	return errors
}

func (v *Validator) validateUserRequirement(req UserRequirement, field string, idMap map[string]bool) []ValidationError {
	var errors []ValidationError

	if req.ID == "" {
		errors = append(errors, ValidationError{
			Field:   field + ".id",
			Code:    "MISSING_ID",
			Message: "User requirement ID is required (6.6.2.1)",
			Severity: "error",
		})
	} else {
		if idMap[req.ID] {
			errors = append(errors, ValidationError{
				Field:   field + ".id",
				Code:    "DUPLICATE_ID",
				Message: "User requirement ID must be unique",
				Severity: "error",
			})
		}
		idMap[req.ID] = true
	}

	if req.Statement == "" {
		errors = append(errors, ValidationError{
			Field:   field + ".statement",
			Code:    "MISSING_STATEMENT",
			Message: "User requirement statement is required",
			Severity: "error",
		})
	}

	// Validate requirement type
	if req.Type != UserSystemInteractionRequirement && req.Type != UseRelatedQualityRequirement {
		errors = append(errors, ValidationError{
			Field:   field + ".type",
			Code:    "INVALID_TYPE",
			Message: "Requirement type must be user_system_interaction or use_related_quality",
			Severity: "error",
		})
	}

	// Validate statement format based on type
	if req.Type == UserSystemInteractionRequirement {
		errors = append(errors, v.validateInteractionRequirementStatement(req.Statement, field)...)
	} else if req.Type == UseRelatedQualityRequirement {
		errors = append(errors, v.validateQualityRequirementStatement(req.Statement, field)...)
	}

	return errors
}

func (v *Validator) validateInteractionRequirementStatement(statement, field string) []ValidationError {
	var errors []ValidationError

	// Check for required keywords
	requiredKeywords := []string{"shall be able to"}
	hasKeyword := false
	for _, keyword := range requiredKeywords {
		if strings.Contains(strings.ToLower(statement), keyword) {
			hasKeyword = true
			break
		}
	}

	if !hasKeyword {
		errors = append(errors, ValidationError{
			Field:   field + ".statement",
			Code:    "INVALID_FORMAT",
			Message: "User-system interaction requirements should contain 'shall be able to'",
			Severity: "warning",
		})
	}

	return errors
}

func (v *Validator) validateQualityRequirementStatement(statement, field string) []ValidationError {
	var errors []ValidationError

	// Quality requirements should contain measurable criteria
	measurementIndicators := []string{"%", "seconds", "minutes", "hours", "95", "99"}
	hasMeasurement := false
	for _, indicator := range measurementIndicators {
		if strings.Contains(statement, indicator) {
			hasMeasurement = true
			break
		}
	}

	if !hasMeasurement {
		errors = append(errors, ValidationError{
			Field:   field + ".statement",
			Code:    "MISSING_CRITERIA",
			Message: "Use-related quality requirements should include measurable criteria",
			Severity: "info",
		})
	}

	return errors
}

func (v *Validator) validateDesignGuidance() []ValidationError {
	var errors []ValidationError

	for i, guidance := range v.spec.DesignGuidance {
		field := fmt.Sprintf("design_guidance[%d]", i)

		if guidance.Title == "" {
			errors = append(errors, ValidationError{
				Field:   field + ".title",
				Code:    "MISSING_TITLE",
				Message: "Design guidance title is required",
				Severity: "error",
			})
		}

		if guidance.Source == "" {
			errors = append(errors, ValidationError{
				Field:   field + ".source",
				Code:    "MISSING_SOURCE",
				Message: "Design guidance source is required",
				Severity: "error",
			})
		}

		// Validate guidance type
		validTypes := []GuidanceType{
			GuidanceStandard, GuidanceStyleGuide, GuidanceSectorSpecific, GuidanceRegulatory,
		}
		valid := false
		for _, validType := range validTypes {
			if guidance.Type == validType {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, ValidationError{
				Field:   field + ".type",
				Code:    "INVALID_TYPE",
				Message: "Invalid design guidance type",
				Severity: "error",
			})
		}
	}

	return errors
}

func (v *Validator) validateCrossReferences() []ValidationError {
	var errors []ValidationError

	// Build maps of valid goal and task IDs
	validGoalIDs := make(map[string]bool)
	validTaskIDs := make(map[string]bool)

	var collectIDsFromTasks func(tasks []Task)
	collectIDsFromTasks = func(tasks []Task) {
		for _, task := range tasks {
			validTaskIDs[task.ID] = true
			collectIDsFromTasks(task.SubTasks)
		}
	}

	var collectIDs func(goals []Goal)
	collectIDs = func(goals []Goal) {
		for _, goal := range goals {
			validGoalIDs[goal.ID] = true
			for _, task := range goal.Tasks {
				validTaskIDs[task.ID] = true
				collectIDsFromTasks(task.SubTasks)
			}
			collectIDs(goal.SubGoals)
		}
	}

	collectIDs(v.spec.GoalsAndTasks)

	// Validate references in user requirements
	for i, req := range v.spec.UserRequirements {
		field := fmt.Sprintf("user_requirements[%d]", i)

		if req.GoalID != "" && !validGoalIDs[req.GoalID] {
			errors = append(errors, ValidationError{
				Field:   field + ".goal_id",
				Code:    "INVALID_REFERENCE",
				Message: fmt.Sprintf("References unknown goal ID: %s", req.GoalID),
				Severity: "error",
			})
		}

		if req.TaskID != "" && !validTaskIDs[req.TaskID] {
			errors = append(errors, ValidationError{
				Field:   field + ".task_id",
				Code:    "INVALID_REFERENCE",
				Message: fmt.Sprintf("References unknown task ID: %s", req.TaskID),
				Severity: "error",
			})
		}
	}

	return errors
}

func (v *Validator) validateSemanticCompliance() []ValidationError {
	var errors []ValidationError

	// Check that user requirements are structured by goals/tasks (6.6.3)
	unstructuredReqs := 0
	for _, req := range v.spec.UserRequirements {
		if req.GoalID == "" && req.TaskID == "" {
			unstructuredReqs++
		}
	}

	if unstructuredReqs > 0 {
		errors = append(errors, ValidationError{
			Field:   "user_requirements",
			Code:    "UNSTRUCTURED_REQUIREMENTS",
			Message: fmt.Sprintf("%d user requirements are not associated with goals or tasks", unstructuredReqs),
			Severity: "warning",
		})
	}

	// Check for missing design guidance (6.7)
	if len(v.spec.DesignGuidance) == 0 {
		errors = append(errors, ValidationError{
			Field:   "design_guidance",
			Code:    "MISSING_GUIDANCE",
			Message: "Design guidance should be provided when applicable (6.7)",
			Severity: "info",
		})
	}

	return errors
}

// isValidID checks if an ID follows proper naming conventions
func isValidID(id string) bool {
	match, _ := regexp.MatchString(`^[a-zA-Z_][a-zA-Z0-9_-]*$`, id)
	return match
}

// ValidateSpecification is a convenience function to validate a specification
func ValidateSpecification(spec *UserRequirementsSpecification) []ValidationError {
	validator := NewValidator(spec)
	return validator.Validate()
}
