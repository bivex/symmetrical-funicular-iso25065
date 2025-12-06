package main

import (
	"fmt"
	"log"

	cif "github.com/iso-cif/cif-sdk"
)

func main() {
	fmt.Println("Creating Web Application CIF Specification")
	fmt.Println("=========================================")

	// Example: E-commerce Website User Requirements
	spec, err := cif.NewSpecification().
		WithInteractiveSystem(
			cif.NewInteractiveSystem("ecommerce_site", "Online Shopping Platform", "web_application").
				WithVersion("3.2").
				WithDescription("E-commerce website for buying consumer electronics").
				Build(),
		).
		WithContextOfUse("Context of use for online shopping, Version 2.1").
		AddConstraint(cif.Constraint{
			ID:          "constraint_1",
			Type:        cif.ConstraintTechnical,
			Description: "System must work on modern web browsers (Chrome, Firefox, Safari, Edge)",
		}).
		AddConstraint(cif.Constraint{
			ID:          "constraint_2",
			Type:        cif.ConstraintLegal,
			Description: "Must comply with GDPR for EU users and CCPA for California users",
		}).
		AddGoal(
			cif.NewGoal("goal_purchase", "Customer successfully completes a purchase").
				WithDescription("Complete end-to-end purchase process from product discovery to payment").
				WithTask(
					cif.NewTask("task_browse", "Browse and search for products").
						ForUserGroups("online_shoppers").
						WithPrecondition("User has internet connection").
						WithTask(
							cif.NewTask("task_search", "Search for products using keywords or filters").
								Build(),
						).
						WithTask(
							cif.NewTask("task_view_product", "View detailed product information").
								Build(),
						).
						Build(),
				).
				WithTask(
					cif.NewTask("task_add_to_cart", "Add selected products to shopping cart").
						WithPrecondition("User has selected products").
						Build(),
				).
				WithTask(
					cif.NewTask("task_checkout", "Complete checkout process").
						WithPrecondition("User has items in cart").
						WithTask(
							cif.NewTask("task_enter_shipping", "Enter shipping information").
								Build(),
						).
						WithTask(
							cif.NewTask("task_enter_payment", "Enter payment information").
								Build(),
						).
						WithTask(
							cif.NewTask("task_confirm_order", "Review and confirm order").
								Build(),
						).
						Build(),
				).
				Build(),
		).
		// User-System Interaction Requirements
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("uir_search_1").
				ForTask("task_search").
				CanInput("search keywords or select filter criteria").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("uir_search_2").
				ForTask("task_search").
				CanReceive("search results with product listings").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("uir_product_1").
				ForTask("task_view_product").
				CanRecognize("product details including price, specifications, and reviews").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("uir_cart_1").
				ForTask("task_add_to_cart").
				CanSelect("products to add to cart and specify quantities").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("uir_checkout_1").
				ForTask("task_enter_shipping").
				CanInput("shipping address and contact information").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("uir_checkout_2").
				ForTask("task_enter_payment").
				CanInput("payment method and billing information securely").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			cif.NewUserSystemInteractionRequirement("uir_checkout_3").
				ForTask("task_confirm_order").
				CanRecognize("order summary with all items, prices, and total cost").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		// Use-Related Quality Requirements
		AddUserRequirement(
			cif.NewUseRelatedQualityRequirement("uqr_search_eff").
				ForTask("task_search").
				WithStatement("95% of users shall be able to find relevant products within 3 search attempts").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUseRelatedQualityRequirement("uqr_search_time").
				ForTask("task_search").
				WithStatement("Average search response time shall be less than 2 seconds").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUseRelatedQualityRequirement("uqr_checkout_eff").
				ForTask("task_checkout").
				WithStatement("90% of users shall be able to complete checkout successfully on first attempt").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			cif.NewUseRelatedQualityRequirement("uqr_checkout_time").
				ForTask("task_checkout").
				WithStatement("95% of users shall complete checkout within 5 minutes").
				WithStatus(cif.StatusAccepted).
				Build(),
		).
		AddUserRequirement(
			cif.NewUseRelatedQualityRequirement("uqr_accessibility").
				WithStatement("The website shall meet WCAG 2.1 AA accessibility standards").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddUserRequirement(
			cif.NewUseRelatedQualityRequirement("uqr_mobile").
				WithStatement("The website shall be fully functional on mobile devices with screen width 320px and above").
				WithStatus(cif.StatusImplemented).
				Build(),
		).
		AddDesignGuidance(cif.DesignGuidance{
			ID:          "guidance_1",
			Title:       "Web Content Accessibility Guidelines (WCAG) 2.1",
			Source:      "W3C",
			Type:        cif.GuidanceRegulatory,
			Description: "Accessibility guidelines for web content",
		}).
		AddDesignGuidance(cif.DesignGuidance{
			ID:          "guidance_2",
			Title:       "Material Design Guidelines",
			Source:      "Google",
			Type:        cif.GuidanceStyleGuide,
			Description: "Design system for consistent user experience",
		}).
		Build()

	if err != nil {
		log.Fatalf("Failed to create specification: %v", err)
	}

	// Validate and export
	validator := cif.NewValidator(spec)
	if errors := validator.Validate(); len(errors) > 0 {
		fmt.Printf("Validation issues found:\n")
		for _, err := range errors {
			fmt.Printf("  - %s\n", err.Error())
		}
	} else {
		fmt.Println("✓ Specification is valid according to ISO 25065:2019")
	}

	serializer := cif.NewSerializer()
	if err := serializer.ExportJSON(spec, "web_app_spec.json"); err != nil {
		log.Fatalf("Failed to export: %v", err)
	}

	fmt.Printf("\nE-commerce Website CIF Specification:\n")
	fmt.Printf("  System: %s\n", spec.InteractiveSystem.Name)
	fmt.Printf("  Requirements: %d total (%d interaction, %d quality)\n",
		len(spec.UserRequirements),
		len(filterRequirements(spec.UserRequirements, cif.UserSystemInteractionRequirement)),
		len(filterRequirements(spec.UserRequirements, cif.UseRelatedQualityRequirement)))

	fmt.Println("✓ Web application CIF specification created successfully!")
}

func filterRequirements(reqs []cif.UserRequirement, reqType cif.UserRequirementType) []cif.UserRequirement {
	var filtered []cif.UserRequirement
	for _, req := range reqs {
		if req.Type == reqType {
			filtered = append(filtered, req)
		}
	}
	return filtered
}
