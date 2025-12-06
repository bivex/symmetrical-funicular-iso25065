package cif

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Serializer provides functionality to export/import CIF specifications
type Serializer struct{}

// NewSerializer creates a new serializer instance
func NewSerializer() *Serializer {
	return &Serializer{}
}

// ExportJSON exports the specification to JSON format
func (s *Serializer) ExportJSON(spec *UserRequirementsSpecification, filename string) error {
	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal specification to JSON: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write JSON file: %w", err)
	}

	return nil
}

// ImportJSON imports a specification from JSON format
func (s *Serializer) ImportJSON(filename string) (*UserRequirementsSpecification, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read JSON file: %w", err)
	}

	var spec UserRequirementsSpecification
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	if err := spec.Validate(); err != nil {
		return nil, fmt.Errorf("imported specification is invalid: %w", err)
	}

	return &spec, nil
}

// ExportYAML exports the specification to YAML format
func (s *Serializer) ExportYAML(spec *UserRequirementsSpecification, filename string) error {
	data, err := yaml.Marshal(spec)
	if err != nil {
		return fmt.Errorf("failed to marshal specification to YAML: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write YAML file: %w", err)
	}

	return nil
}

// ImportYAML imports a specification from YAML format
func (s *Serializer) ImportYAML(filename string) (*UserRequirementsSpecification, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read YAML file: %w", err)
	}

	var spec UserRequirementsSpecification
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	if err := spec.Validate(); err != nil {
		return nil, fmt.Errorf("imported specification is invalid: %w", err)
	}

	return &spec, nil
}

// ExportToString exports the specification to a JSON string
func (s *Serializer) ExportToString(spec *UserRequirementsSpecification) (string, error) {
	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal specification: %w", err)
	}
	return string(data), nil
}

// ImportFromString imports a specification from a JSON string
func (s *Serializer) ImportFromString(jsonStr string) (*UserRequirementsSpecification, error) {
	var spec UserRequirementsSpecification
	if err := json.Unmarshal([]byte(jsonStr), &spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON string: %w", err)
	}

	if err := spec.Validate(); err != nil {
		return nil, fmt.Errorf("imported specification is invalid: %w", err)
	}

	return &spec, nil
}

// ExportCIF exports to a custom CIF text format for human readability
func (s *Serializer) ExportCIF(spec *UserRequirementsSpecification, filename string) error {
	var content string

	content += fmt.Sprintf("CIF User Requirements Specification\n")
	content += fmt.Sprintf("===================================\n\n")
	content += fmt.Sprintf("Version: %s\n", spec.CIF.Version)
	content += fmt.Sprintf("Created: %s\n", spec.CIF.CreatedAt.Format("2006-01-02 15:04:05"))
	content += fmt.Sprintf("Updated: %s\n\n", spec.CIF.UpdatedAt.Format("2006-01-02 15:04:05"))

	if spec.InteractiveSystem != nil {
		content += fmt.Sprintf("1. Interactive System\n")
		content += fmt.Sprintf("---------------------\n")
		content += fmt.Sprintf("ID: %s\n", spec.InteractiveSystem.ID)
		content += fmt.Sprintf("Name: %s\n", spec.InteractiveSystem.Name)
		content += fmt.Sprintf("Type: %s\n", spec.InteractiveSystem.Type)
		if spec.InteractiveSystem.Version != "" {
			content += fmt.Sprintf("Version: %s\n", spec.InteractiveSystem.Version)
		}
		if spec.InteractiveSystem.Description != "" {
			content += fmt.Sprintf("Description: %s\n", spec.InteractiveSystem.Description)
		}
		content += "\n"
	}

	if len(spec.Constraints) > 0 {
		content += fmt.Sprintf("2. Constraints\n")
		content += fmt.Sprintf("-------------\n")
		for i, constraint := range spec.Constraints {
			content += fmt.Sprintf("%d. [%s] %s\n", i+1, constraint.Type, constraint.Description)
		}
		content += "\n"
	}

	if spec.ContextOfUseRef != "" {
		content += fmt.Sprintf("3. Context of Use\n")
		content += fmt.Sprintf("-----------------\n")
		content += fmt.Sprintf("Reference: %s\n\n", spec.ContextOfUseRef)
	}

	if len(spec.GoalsAndTasks) > 0 {
		content += fmt.Sprintf("4. Goals and Tasks\n")
		content += fmt.Sprintf("------------------\n")
		for i, goal := range spec.GoalsAndTasks {
			content += s.formatGoal(goal, i+1, 0)
		}
		content += "\n"
	}

	if len(spec.UserRequirements) > 0 {
		content += fmt.Sprintf("5. User Requirements\n")
		content += fmt.Sprintf("--------------------\n")

		// Group requirements by goal/task
		requirementsByGoal := make(map[string][]UserRequirement)
		requirementsByTask := make(map[string][]UserRequirement)

		for _, req := range spec.UserRequirements {
			if req.GoalID != "" {
				requirementsByGoal[req.GoalID] = append(requirementsByGoal[req.GoalID], req)
			} else if req.TaskID != "" {
				requirementsByTask[req.TaskID] = append(requirementsByTask[req.TaskID], req)
			}
		}

		goalNum := 1
		for _, goal := range spec.GoalsAndTasks {
			content += s.formatGoalRequirements(goal, requirementsByGoal, requirementsByTask, goalNum, 0)
			goalNum++
		}

		content += "\n"
	}

	if len(spec.DesignGuidance) > 0 {
		content += fmt.Sprintf("6. Design Guidance\n")
		content += fmt.Sprintf("------------------\n")
		for i, guidance := range spec.DesignGuidance {
			content += fmt.Sprintf("%d. %s (%s)\n", i+1, guidance.Title, guidance.Source)
			content += fmt.Sprintf("   Type: %s\n", guidance.Type)
			if guidance.Description != "" {
				content += fmt.Sprintf("   Description: %s\n", guidance.Description)
			}
			content += "\n"
		}
	}

	if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write CIF file: %w", err)
	}

	return nil
}

func (s *Serializer) formatGoal(goal Goal, num int, level int) string {
	indent := ""
	for i := 0; i < level; i++ {
		indent += "  "
	}

	content := fmt.Sprintf("%s%d. Goal: %s\n", indent, num, goal.Name)
	if goal.Description != "" {
		content += fmt.Sprintf("%s   Description: %s\n", indent, goal.Description)
	}

	subNum := 1
	for _, subGoal := range goal.SubGoals {
		content += s.formatGoal(subGoal, subNum, level+1)
		subNum++
	}

	taskNum := 1
	for _, task := range goal.Tasks {
		content += s.formatTask(task, taskNum, level+1)
		taskNum++
	}

	return content
}

func (s *Serializer) formatTask(task Task, num int, level int) string {
	indent := ""
	for i := 0; i < level; i++ {
		indent += "  "
	}

	content := fmt.Sprintf("%s%d. Task: %s\n", indent, num, task.Name)
	if task.Description != "" {
		content += fmt.Sprintf("%s   Description: %s\n", indent, task.Description)
	}
	if len(task.UserGroups) > 0 {
		content += fmt.Sprintf("%s   User Groups: %s\n", indent, fmt.Sprintf("%v", task.UserGroups))
	}
	if len(task.Preconditions) > 0 {
		content += fmt.Sprintf("%s   Preconditions: %s\n", indent, fmt.Sprintf("%v", task.Preconditions))
	}

	subTaskNum := 1
	for _, subTask := range task.SubTasks {
		content += s.formatTask(subTask, subTaskNum, level+1)
		subTaskNum++
	}

	return content
}

func (s *Serializer) formatGoalRequirements(goal Goal, reqsByGoal, reqsByTask map[string][]UserRequirement, num int, level int) string {
	indent := ""
	for i := 0; i < level; i++ {
		indent += "  "
	}

	content := ""

	// Add requirements for this goal
	if goalReqs, exists := reqsByGoal[goal.ID]; exists {
		content += fmt.Sprintf("%sGoal %d: %s\n", indent, num, goal.Name)
		for i, req := range goalReqs {
			content += s.formatRequirement(req, i+1, level+1)
		}
	}

	// Process sub-goals
	subNum := 1
	for _, subGoal := range goal.SubGoals {
		content += s.formatGoalRequirements(subGoal, reqsByGoal, reqsByTask, subNum, level+1)
		subNum++
	}

	// Process tasks
	taskNum := 1
	for _, task := range goal.Tasks {
		content += s.formatTaskRequirements(task, reqsByTask, taskNum, level+1)
		taskNum++
	}

	return content
}

func (s *Serializer) formatTaskRequirements(task Task, reqsByTask map[string][]UserRequirement, num int, level int) string {
	indent := ""
	for i := 0; i < level; i++ {
		indent += "  "
	}

	content := ""

	// Add requirements for this task
	if taskReqs, exists := reqsByTask[task.ID]; exists {
		content += fmt.Sprintf("%sTask %d: %s\n", indent, num, task.Name)
		for i, req := range taskReqs {
			content += s.formatRequirement(req, i+1, level+1)
		}
	}

	// Process sub-tasks
	subNum := 1
	for _, subTask := range task.SubTasks {
		content += s.formatTaskRequirements(subTask, reqsByTask, subNum, level+1)
		subNum++
	}

	return content
}

func (s *Serializer) formatRequirement(req UserRequirement, num int, level int) string {
	indent := ""
	for i := 0; i < level; i++ {
		indent += "  "
	}

	content := fmt.Sprintf("%s%d. [%s] %s\n", indent, num, req.Type, req.Statement)

	if req.Status != "" {
		content += fmt.Sprintf("%s   Status: %s\n", indent, req.Status)
	}
	if req.Importance != "" {
		content += fmt.Sprintf("%s   Importance: %s\n", indent, req.Importance)
	}
	if len(req.Conditions) > 0 {
		content += fmt.Sprintf("%s   Conditions: %s\n", indent, fmt.Sprintf("%v", req.Conditions))
	}
	if len(req.UserGroups) > 0 {
		content += fmt.Sprintf("%s   User Groups: %s\n", indent, fmt.Sprintf("%v", req.UserGroups))
	}

	return content
}
