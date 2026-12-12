package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zunzunn/PackAtlas/internal/inventory"
	"github.com/zunzunn/PackAtlas/internal/scan"
)

func installedCommand(args []string) int {
	if len(args) > 1 || len(args) == 1 && args[0] != "--json" {
		return fail(fmt.Errorf("usage: packatlas installed [--json]"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	result := inventory.List(ctx)
	if len(args) == 1 {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return envResult(encoder.Encode(result))
	}
	for _, pkg := range result.Packages {
		fmt.Printf("%-12s %-38s %-16s %s\n", pkg.Manager, pkg.Name, pkg.Version, pkg.Scope)
	}
	for _, warning := range result.Warnings {
		fmt.Fprintf(os.Stderr, "warning: %s: %s\n", warning.Manager, warning.Message)
	}
	return 0
}

func removeCommand(args []string) int {
	if len(args) < 2 || len(args) > 3 {
		return fail(fmt.Errorf("usage: packatlas remove <manager> <name> [directory]"))
	}
	root := "."
	if len(args) == 3 {
		root = args[2]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	result := inventory.List(ctx)
	var target *inventory.Package
	for i := range result.Packages {
		pkg := &result.Packages[i]
		if strings.EqualFold(pkg.Manager, args[0]) && strings.EqualFold(pkg.Name, args[1]) {
			target = pkg
			break
		}
	}
	if target == nil {
		return fail(fmt.Errorf("installed package %s/%s not found", args[0], args[1]))
	}
	projects, err := scan.Scan(root)
	if err != nil {
		return fail(err)
	}
	var usages []inventory.Usage
	for _, project := range projects {
		for _, dependency := range project.Dependencies {
			if strings.EqualFold(dependency.Name, target.Name) {
				usages = append(usages, inventory.Usage{Ecosystem: project.Ecosystem, Name: dependency.Name, Project: project.Path})
			}
		}
	}
	plan, err := inventory.PlanRemoval(*target, usages)
	if err != nil {
		return fail(err)
	}
	fmt.Printf("Package: %s/%s %s\n", target.Manager, target.Name, target.Version)
	if len(plan.UsedBy) > 0 {
		fmt.Println("Referenced by:")
		for _, usage := range plan.UsedBy {
			fmt.Printf("  %s\n", usage)
		}
	} else {
		fmt.Println("No references found in the scanned directory.")
	}
	if plan.SafeToSuggest {
		fmt.Printf("Suggested command: %s\n", strings.Join(plan.Command, " "))
	}
	if plan.Reason != "" {
		fmt.Println(plan.Reason)
	}
	fmt.Println("No package was removed.")
	return 0
}
