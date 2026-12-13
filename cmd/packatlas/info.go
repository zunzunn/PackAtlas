package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zunzunn/PackAtlas/internal/inventory"
)

func infoCommand(args []string) int {
	if len(args) == 0 || len(args) > 2 {
		return fail(fmt.Errorf("usage: packatlas info <package> [directory|--all]"))
	}
	name := args[0]
	root := "."
	if len(args) == 2 {
		root = args[1]
	}
	projects, err := scanProjects(root)
	if err != nil {
		return fail(err)
	}
	localPackagesFound, err := localPackages(root)
	if err != nil {
		return fail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	installed := inventory.List(ctx)

	fmt.Printf("Package: %s\n", name)
	fmt.Println("Declared in projects:")
	declarations := 0
	for _, project := range projects {
		for _, dependency := range project.Dependencies {
			if !sameName(project.Ecosystem, dependency.Name, name) {
				continue
			}
			fmt.Printf("  %-40s %-10s %s\n", project.Manifest, project.Ecosystem, dependency.Version)
			declarations++
		}
	}
	if declarations == 0 {
		fmt.Println("  None in scanned projects")
	}

	fmt.Println("Installed in projects:")
	localCount := 0
	for _, pkg := range localPackagesFound {
		if !sameName(pkg.Ecosystem, pkg.Name, name) {
			continue
		}
		fmt.Printf("  %-40s %-10s %s\n", pkg.Project, pkg.Ecosystem, pkg.Version)
		localCount++
	}
	if localCount == 0 {
		fmt.Println("  None found")
	}

	fmt.Println("Installed by global tools:")
	globalCount := 0
	for _, pkg := range installed.Packages {
		ecosystem := pkg.Manager
		if pkg.Manager == "pip" || pkg.Manager == "pipx" || pkg.Manager == "uv" {
			ecosystem = "python"
		}
		if !sameName(ecosystem, pkg.Name, name) {
			continue
		}
		fmt.Printf("  %-12s %-38s %s\n", pkg.Manager, pkg.Name, pkg.Version)
		globalCount++
	}
	if globalCount == 0 {
		fmt.Println("  None found")
	}
	if len(installed.Warnings) > 0 {
		managers := make([]string, 0, len(installed.Warnings))
		for _, warning := range installed.Warnings {
			managers = append(managers, warning.Manager)
		}
		fmt.Printf("Uninspected managers: %s\n", strings.Join(managers, ", "))
	}
	return 0
}
