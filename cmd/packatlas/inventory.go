package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/zunzunn/PackAtlas/internal/inventory"
	"github.com/zunzunn/PackAtlas/internal/scan"
)

func installedCommand(args []string) int {
	jsonOutput := false
	manager, query := "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOutput = true
		case "--manager":
			if manager != "" || i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				return fail(fmt.Errorf("usage: packatlas installed [--json] [--manager NAME] [--search TEXT]"))
			}
			i++
			manager = args[i]
		case "--search":
			if query != "" || i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				return fail(fmt.Errorf("usage: packatlas installed [--json] [--manager NAME] [--search TEXT]"))
			}
			i++
			query = args[i]
		default:
			return fail(fmt.Errorf("invalid installed argument: %s", args[i]))
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	result := filterInventory(inventory.List(ctx), manager, query)
	if jsonOutput {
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

func filterInventory(result inventory.Result, manager, query string) inventory.Result {
	filtered := inventory.Result{Packages: []inventory.Package{}, Warnings: []inventory.Warning{}}
	for _, pkg := range result.Packages {
		if manager != "" && !strings.EqualFold(pkg.Manager, manager) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(pkg.Name), strings.ToLower(query)) {
			continue
		}
		filtered.Packages = append(filtered.Packages, pkg)
	}
	for _, warning := range result.Warnings {
		if manager == "" || strings.EqualFold(warning.Manager, manager) {
			filtered.Warnings = append(filtered.Warnings, warning)
		}
	}
	return filtered
}

func removeCommand(args []string) int {
	if len(args) < 2 || len(args) > 4 {
		return fail(fmt.Errorf("usage: packatlas remove <manager> <name> [directory] [--yes]"))
	}
	root := "."
	execute := false
	seenRoot := false
	for _, arg := range args[2:] {
		if arg == "--yes" {
			execute = true
			continue
		}
		if strings.HasPrefix(arg, "-") || seenRoot {
			return fail(fmt.Errorf("invalid remove argument: %s", arg))
		}
		root, seenRoot = arg, true
	}
	if execute && !seenRoot {
		return fail(fmt.Errorf("specify a directory to scan before using --yes"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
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
			if sameName(project.Ecosystem, dependency.Name, target.Name) {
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
	if !execute {
		fmt.Println("No package was removed. Pass --yes to run the suggested command.")
		return 0
	}
	if !plan.SafeToSuggest {
		return fail(fmt.Errorf("refusing to remove %s/%s: %s", target.Manager, target.Name, plan.Reason))
	}
	cmd := exec.Command(plan.Command[0], plan.Command[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fail(err)
	}
	return 0
}
