// Package examples provides comprehensive usage examples of the CIF SDK
// following ISO 25065:2019 Common Industry Format for usability user requirements.
package main

import (
	"fmt"
	"log"

	cif "github.com/iso-cif/cif-sdk"
)

func main() {
	// Example: Immigration Kiosk User Requirements Specification
	// Based on the example in ISO 25065:2019 Annex A

	fmt.Println("Creating Immigration Kiosk CIF Specification")
	fmt.Println("============================================")

	// Create the specification using the builder pattern
	spec, err := cif.NewSpecification().
		WithInteractiveSystem(
			cif.NewInteractiveSystem("immigration_kiosk", "Automated Entry Checking and Authorization Kiosk", "kiosk").
				WithVersion("2.1").
				WithDescription("Automated immigration processing system for border control").
				WithPredecessor("legacy_system", "Manual Immigration Processing", "1.0").
				Build(),
		).
		WithContextOfUse("Context of use for immigration processing, Version 7.4").
		AddConstraint(cif.Constraint{
			ID:          "constraint_1",
			Type:        cif.ConstraintBudget,
			Description: "Only 20 kiosks have been authorized for each international airport in the country",
		}).
		AddConstraint(cif.Constraint{
			ID:          "constraint_2",
			Type:        cif.ConstraintLegal,
			Description: "The given legal requirements to enter the country are the same whichever means of entry is being taken",
		}).
		AddConstraint(cif.Constraint{
			ID:          "constraint_3",
			Type:        cif.ConstraintTechnical,
			Description: "Users must have a valid passport or national identity card with biometric information",
		}).
		AddGoal(
			cif.NewGoal("goal_1", "The traveller has entered the country").
				WithDescription("Complete immigration process successfully").
				WithTask(
					cif.NewTask("task_1", "Complete the immigration process using the automated entry checking and authorization process").
						ForUserGroups("air_passengers").
						WithPrecondition("User is 16 years or older").
						WithPrecondition("User has valid passport").
						WithPrecondition("User has entitlement to enter the country").
						WithSubTask(
							cif.NewTask("task_1_1", "Identify whether eligible to use the automated entry checking and authorization system").
								Build(),
						).
						WithSubTask(
							cif.NewTask("task_1_2", "Locate an available kiosk").
								Build(),
						).
						WithSubTask(
							cif.NewTask("task_1_3", "Identify which activities to be carried out").
								Build(),
						).
						WithSubTask(
							cif.NewTask("task_1_4", "Provide information contained in passport").
								Build(),
						).
						WithSubTask(
							cif.NewTask("task_1_5", "Get your face recognized correctly").
								Build(),
						).
						WithSubTask(
							cif.NewTask("task_1_6", "Receive confirmation that authorization was granted or that manual checking is required").
								Build(),
						).
						WithSubTask(
							cif.NewTask("task_1_7", "Proceed to country or to border protection officer").
								Build(),
						).
						Build(),
				).
				Build(),
		).
		AddUserRequirement(
			// Use-related quality requirement for the overall goal
			cif.NewUseRelatedQualityRequirement("u-qr1").
				WithStatement("With the immigration processing system, the average time that air passengers take to pass through immigration shall be half the average time taken currently").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			cif.NewUseRelatedQualityRequirement("u-qr2").
				WithStatement("With the immigration processing system, arriving passengers shall experience screening at current levels of security and safety").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			cif.NewUseRelatedQualityRequirement("u-qr3").
				WithStatement("The immigration processing system shall be accessible to the widest possible range of users (including people in wheelchairs and persons with smaller stature)").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			// Effectiveness requirement for the main task
			cif.NewUseRelatedQualityRequirement("u-qr1_1").
				ForTask("task_1").
				WithStatement("95% of all users shall be able to successfully complete the authorization process without assistance").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			// Efficiency requirement for the main task
			cif.NewUseRelatedQualityRequirement("u-qr1_2").
				ForTask("task_1").
				WithStatement("When the user is in front of an available kiosk, the user shall be able to complete the authorization process in 2 minutes on average").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			// User-system interaction requirement for subtask 1.1
			cif.NewUserSystemInteractionRequirement("u-ir1_1_1").
				ForTask("task_1_1").
				CanRecognize("that the automated entry checking and authorization kiosk is present, once having reached the immigration hall").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			// Quality requirement for subtask 1.1
			cif.NewUseRelatedQualityRequirement("u-qr1_1_1").
				ForTask("task_1_1").
				WithStatement("at least 95% of eligible users shall recognize that they are eligible to use the automated system, once having reached the immigration hall").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			// User-system interaction requirement for subtask 1.2
			cif.NewUserSystemInteractionRequirement("u-ir1_2_1").
				ForTask("task_1_2").
				CanRecognize("whether it is ready for use or not (for each available kiosk)").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			// User-system interaction requirement for subtask 1.3
			cif.NewUserSystemInteractionRequirement("u-ir1_3_1").
				ForTask("task_1_3").
				CanRecognize("which activity needs to be performed next").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			// User-system interaction requirements for subtask 1.4
			cif.NewUserSystemInteractionRequirement("u-ir1_4_1").
				ForTask("task_1_4").
				CanRecognize("how to place the passport, so it can be read by the system").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("u-ir1_4_2").
				ForTask("task_1_4").
				CanInput("the passport, so it can be read by the system").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			// Quality requirement for subtask 1.4
			cif.NewUseRelatedQualityRequirement("u-qr1_4_1").
				ForTask("task_1_4").
				WithStatement("95% of users shall correctly insert their passport within 15 seconds").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			// User-system interaction requirements for subtask 1.5
			cif.NewUserSystemInteractionRequirement("u-ir1_5_1").
				ForTask("task_1_5").
				CanRecognize("how to position himself to initiate the facial recognition").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("u-ir1_5_2").
				ForTask("task_1_5").
				CanInput("positioning to initiate the facial recognition").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			// Quality requirement for subtask 1.5
			cif.NewUseRelatedQualityRequirement("u-qr1_5_3").
				ForTask("task_1_5").
				WithStatement("95% of users shall correctly position themselves within 10 seconds").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			// User-system interaction requirements for subtask 1.6
			cif.NewUserSystemInteractionRequirement("u-ir1_6_1").
				ForTask("task_1_6").
				CanReceive("record confirming that the process has been successfully completed or that manual checking is required").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("u-ir1_6_2").
				ForTask("task_1_6").
				CanRecognize("what to do next (if authorization is not granted by the system)").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("u-ir1_6_3").
				ForTask("task_1_6").
				CanRecognize("how to proceed to the country (if authorization is granted)").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddDesignGuidance(cif.DesignGuidance{
			ID:          "guidance_1",
			Title:       "Ergonomics of human-system interaction — Part 110: Dialogue principles",
			Source:      "ISO 9241-110",
			Type:        cif.GuidanceStandard,
			Description: "Principles for designing dialogue between user and system",
		}).
		AddDesignGuidance(cif.DesignGuidance{
			ID:          "guidance_2",
			Title:       "Ergonomics of human-system interaction — Part 112: Principles for the presentation of information",
			Source:      "ISO 9241-112",
			Type:        cif.GuidanceStandard,
			Description: "Guidelines for presenting information to users",
		}).
		AddDesignGuidance(cif.DesignGuidance{
			ID:          "guidance_3",
			Title:       "Ergonomics of human-system interaction — Part 171: Guidance on software accessibility",
			Source:      "ISO 9241-171",
			Type:        cif.GuidanceStandard,
			Description: "Accessibility guidelines for interactive systems",
		}).
		Build()

	if err != nil {
		log.Fatalf("Failed to create specification: %v", err)
	}

	// Validate the specification
	fmt.Println("\nValidating specification...")
	validator := cif.NewValidator(spec)
	errors := validator.Validate()

	if len(errors) > 0 {
		fmt.Printf("Found %d validation issues:\n", len(errors))
		for _, err := range errors {
			fmt.Printf("  - %s\n", err.Error())
		}
	} else {
		fmt.Println("✓ Specification is valid according to ISO 25065:2019")
	}

	// Export the specification
	serializer := cif.NewSerializer()

	// Export as JSON
	fmt.Println("\nExporting specification as JSON...")
	if err := serializer.ExportJSON(spec, "immigration_kiosk_spec.json"); err != nil {
		log.Fatalf("Failed to export JSON: %v", err)
	}
	fmt.Println("✓ Exported to immigration_kiosk_spec.json")

	// Export as YAML
	fmt.Println("Exporting specification as YAML...")
	if err := serializer.ExportYAML(spec, "immigration_kiosk_spec.yaml"); err != nil {
		log.Fatalf("Failed to export YAML: %v", err)
	}
	fmt.Println("✓ Exported to immigration_kiosk_spec.yaml")

	// Export as human-readable CIF format
	fmt.Println("Exporting specification as CIF text...")
	if err := serializer.ExportCIF(spec, "immigration_kiosk_spec.cif"); err != nil {
		log.Fatalf("Failed to export CIF: %v", err)
	}
	fmt.Println("✓ Exported to immigration_kiosk_spec.cif")

	// Display summary
	fmt.Printf("\nSpecification Summary:\n")
	fmt.Printf("  Interactive System: %s (%s)\n", spec.InteractiveSystem.Name, spec.InteractiveSystem.Type)
	fmt.Printf("  Goals: %d\n", len(spec.GoalsAndTasks))
	fmt.Printf("  User Requirements: %d\n", len(spec.UserRequirements))
	fmt.Printf("  Constraints: %d\n", len(spec.Constraints))
	fmt.Printf("  Design Guidance: %d\n", len(spec.DesignGuidance))

	// Count requirement types
	interactionReqs := 0
	qualityReqs := 0
	for _, req := range spec.UserRequirements {
		if req.Type == cif.UserSystemInteractionRequirement {
			interactionReqs++
		} else {
			qualityReqs++
		}
	}

	fmt.Printf("  - User-System Interaction Requirements: %d\n", interactionReqs)
	fmt.Printf("  - Use-Related Quality Requirements: %d\n", qualityReqs)

	fmt.Println("\n✓ Immigration kiosk CIF specification created successfully!")
}
