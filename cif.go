// Package cif provides a Go SDK for implementing the Common Industry Format (CIF)
// for usability user requirements specification according to ISO 25065:2019.
//
// The CIF provides a framework and consistent terminology for specifying user requirements
// for interactive systems. User requirements are categorized into:
//   - User-system interaction requirements (what users are enabled to do)
//   - Use-related quality requirements (effectiveness, efficiency, satisfaction criteria)
package cif

import (
	"fmt"
	"time"
)

// CIF represents the Common Industry Format specification
type CIF struct {
	Version   string    `json:"version" yaml:"version"`
	CreatedAt time.Time `json:"created_at" yaml:"created_at"`
	UpdatedAt time.Time `json:"updated_at" yaml:"updated_at"`
}

// NewCIF creates a new CIF specification instance
func NewCIF() *CIF {
	now := time.Now()
	return &CIF{
		Version:   "ISO 25065:2019",
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// UserRequirementsSpecification represents the complete CIF specification
// containing all required content elements as defined in ISO 25065:2019
type UserRequirementsSpecification struct {
	CIF *CIF `json:"cif" yaml:"cif"`

	// Required content elements (6.1)
	InteractiveSystem   *InteractiveSystem   `json:"interactive_system" yaml:"interactive_system"`
	Constraints         []Constraint         `json:"constraints" yaml:"constraints"`
	ContextOfUseRef     string               `json:"context_of_use_ref" yaml:"context_of_use_ref"` // Reference to context of use description
	GoalsAndTasks       []Goal               `json:"goals_and_tasks" yaml:"goals_and_tasks"`
	UserRequirements    []UserRequirement    `json:"user_requirements" yaml:"user_requirements"`
	DesignGuidance      []DesignGuidance     `json:"design_guidance" yaml:"design_guidance"`
}

// NewUserRequirementsSpecification creates a new user requirements specification
func NewUserRequirementsSpecification() *UserRequirementsSpecification {
	return &UserRequirementsSpecification{
		CIF:             NewCIF(),
		Constraints:     []Constraint{},
		GoalsAndTasks:   []Goal{},
		UserRequirements: []UserRequirement{},
		DesignGuidance:  []DesignGuidance{},
	}
}

// InteractiveSystem represents the system for which user requirements are specified
type InteractiveSystem struct {
	ID          string `json:"id" yaml:"id"`
	Name        string `json:"name" yaml:"name"`
	Type        string `json:"type" yaml:"type"`        // e.g., "smartphone", "customer relationship management system"
	Version     string `json:"version,omitempty" yaml:"version,omitempty"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`

	// Optional predecessors
	Predecessors []Predecessor `json:"predecessors,omitempty" yaml:"predecessors,omitempty"`
}

// Predecessor represents previous versions of the interactive system
type Predecessor struct {
	ID          string `json:"id" yaml:"id"`
	Name        string `json:"name" yaml:"name"`
	Version     string `json:"version,omitempty" yaml:"version,omitempty"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// Constraint represents externally imposed limitations on design and implementation
type Constraint struct {
	ID          string `json:"id" yaml:"id"`
	Type        ConstraintType `json:"type" yaml:"type"`
	Description string `json:"description" yaml:"description"`
}

// ConstraintType defines the categories of constraints
type ConstraintType string

const (
	ConstraintTechnical    ConstraintType = "technical"    // e.g., development platform limitations
	ConstraintBudget       ConstraintType = "budget"       // e.g., cost limitations
	ConstraintTime         ConstraintType = "time"         // e.g., schedule limitations
	ConstraintLegal        ConstraintType = "legal"        // e.g., regulatory requirements
	ConstraintEnvironmental ConstraintType = "environmental" // e.g., physical conditions
	ConstraintOrganizational ConstraintType = "organizational" // e.g., social norms, work practices
)

// Goal represents intended outcomes of use, independent of implementation means
type Goal struct {
	ID          string `json:"id" yaml:"id"`
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`

	// Hierarchical structure
	SubGoals []Goal `json:"sub_goals,omitempty" yaml:"sub_goals,omitempty"`
	Tasks    []Task `json:"tasks,omitempty" yaml:"tasks,omitempty"`
}

// Task represents activities undertaken to achieve a goal
type Task struct {
	ID             string `json:"id" yaml:"id"`
	Name           string `json:"name" yaml:"name"`
	Description    string `json:"description,omitempty" yaml:"description,omitempty"`
	Preconditions  []string `json:"preconditions,omitempty" yaml:"preconditions,omitempty"`
	UserGroups     []string `json:"user_groups,omitempty" yaml:"user_groups,omitempty"`

	// Hierarchical structure
	SubTasks []Task `json:"sub_tasks,omitempty" yaml:"sub_tasks,omitempty"`
}

// UserRequirement represents requirements for use that provide basis for design and evaluation
type UserRequirement struct {
	ID          string                `json:"id" yaml:"id"`
	Type        UserRequirementType   `json:"type" yaml:"type"`
	Statement   string                `json:"statement" yaml:"statement"`

	// Context information
	UserGroups      []string `json:"user_groups,omitempty" yaml:"user_groups,omitempty"`
	GoalID          string   `json:"goal_id,omitempty" yaml:"goal_id,omitempty"`
	TaskID          string   `json:"task_id,omitempty" yaml:"task_id,omitempty"`
	Conditions      []string `json:"conditions,omitempty" yaml:"conditions,omitempty"`

	// Additional information (6.6.2)
	BasedOn         *RequirementBasis `json:"based_on,omitempty" yaml:"based_on,omitempty"`
	VersionHistory  []VersionEntry    `json:"version_history,omitempty" yaml:"version_history,omitempty"`
	Importance      string            `json:"importance,omitempty" yaml:"importance,omitempty"`
	Status          RequirementStatus `json:"status,omitempty" yaml:"status,omitempty"`
	RelatedRequirements []string      `json:"related_requirements,omitempty" yaml:"related_requirements,omitempty"`
}

// UserRequirementType defines the two categories of user requirements
type UserRequirementType string

const (
	UserSystemInteractionRequirement UserRequirementType = "user_system_interaction" // What users are enabled to do
	UseRelatedQualityRequirement     UserRequirementType = "use_related_quality"     // Effectiveness, efficiency, satisfaction criteria
)

// RequirementBasis documents what the requirement is based on
type RequirementBasis struct {
	UserNeeds     []UserNeed `json:"user_needs,omitempty" yaml:"user_needs,omitempty"`
	ContextOfUse  string     `json:"context_of_use,omitempty" yaml:"context_of_use,omitempty"`
	OtherSources  []string   `json:"other_sources,omitempty" yaml:"other_sources,omitempty"`
}

// UserNeed represents identified prerequisites for achieving intended outcomes
type UserNeed struct {
	Description string `json:"description" yaml:"description"`
	Example     string `json:"example,omitempty" yaml:"example,omitempty"`
}

// VersionEntry tracks changes to requirements
type VersionEntry struct {
	Version     string    `json:"version" yaml:"version"`
	Date        time.Time `json:"date" yaml:"date"`
	Change      string    `json:"change" yaml:"change"`
	Rationale   string    `json:"rationale,omitempty" yaml:"rationale,omitempty"`
}

// RequirementStatus represents the current state of a requirement
type RequirementStatus string

const (
	StatusNew         RequirementStatus = "new"
	StatusModified    RequirementStatus = "modified"
	StatusAccepted    RequirementStatus = "accepted"
	StatusRejected    RequirementStatus = "rejected"
	StatusDeferred    RequirementStatus = "deferred"
	StatusImplemented RequirementStatus = "implemented"
	StatusNotImplemented RequirementStatus = "not_implemented"
)

// DesignGuidance represents user interface design principles and guidelines
type DesignGuidance struct {
	ID          string `json:"id" yaml:"id"`
	Title       string `json:"title" yaml:"title"`
	Source      string `json:"source" yaml:"source"`      // e.g., "ISO 9241-110"
	Type        GuidanceType `json:"type" yaml:"type"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// GuidanceType defines categories of design guidance
type GuidanceType string

const (
	GuidanceStandard     GuidanceType = "standard"     // International standards
	GuidanceStyleGuide   GuidanceType = "style_guide"  // Manufacturer style guides
	GuidanceSectorSpecific GuidanceType = "sector_specific" // Industry-specific standards
	GuidanceRegulatory   GuidanceType = "regulatory"  // Legal requirements
)

// Validate checks if the user requirements specification conforms to ISO 25065:2019
func (urs *UserRequirementsSpecification) Validate() error {
	if urs.InteractiveSystem == nil {
		return fmt.Errorf("interactive system identification is required")
	}

	if len(urs.GoalsAndTasks) == 0 {
		return fmt.Errorf("goals and tasks to be supported are required")
	}

	if len(urs.UserRequirements) == 0 {
		return fmt.Errorf("user requirements are required")
	}

	// Validate user requirements are properly structured by goals/tasks
	goalTaskMap := make(map[string]bool)

	var collectTaskIDs func(tasks []Task)
	collectTaskIDs = func(tasks []Task) {
		for _, task := range tasks {
			goalTaskMap[task.ID] = true
			collectTaskIDs(task.SubTasks)
		}
	}

	for _, goal := range urs.GoalsAndTasks {
		goalTaskMap[goal.ID] = true
		collectTaskIDs(goal.Tasks)
	}

	for _, req := range urs.UserRequirements {
		if req.GoalID != "" && !goalTaskMap[req.GoalID] {
			return fmt.Errorf("user requirement %s references unknown goal %s", req.ID, req.GoalID)
		}
		if req.TaskID != "" && !goalTaskMap[req.TaskID] {
			return fmt.Errorf("user requirement %s references unknown task %s", req.ID, req.TaskID)
		}
	}

	return nil
}

// AddGoal adds a new goal to the specification
func (urs *UserRequirementsSpecification) AddGoal(goal Goal) {
	urs.GoalsAndTasks = append(urs.GoalsAndTasks, goal)
}

// AddUserRequirement adds a user requirement to the specification
func (urs *UserRequirementsSpecification) AddUserRequirement(req UserRequirement) {
	urs.UserRequirements = append(urs.UserRequirements, req)
}

// AddConstraint adds a constraint to the specification
func (urs *UserRequirementsSpecification) AddConstraint(constraint Constraint) {
	urs.Constraints = append(urs.Constraints, constraint)
}

// AddDesignGuidance adds design guidance to the specification
func (urs *UserRequirementsSpecification) AddDesignGuidance(guidance DesignGuidance) {
	urs.DesignGuidance = append(urs.DesignGuidance, guidance)
}
