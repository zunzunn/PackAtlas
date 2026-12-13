package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zunzunn/PackAtlas/internal/inventory"
	"github.com/zunzunn/PackAtlas/internal/local"
)

type packageDeclaration struct {
	Project    string `json:"project"`
	Ecosystem  string `json:"ecosystem"`
	Constraint string `json:"constraint,omitempty"`
}

type packageInfo struct {
	Name         string               `json:"name"`
	Declarations []packageDeclaration `json:"declarations"`
	Local        []local.Package      `json:"local"`
	Global       []inventory.Package  `json:"global"`
	Warnings     []inventory.Warning  `json:"warnings,omitempty"`
}

func infoCommand(args []string) int {
	if len(args) == 0 {
		return fail(fmt.Errorf("usage: packatlas info <package> [directory|--all] [--json]"))
	}
	name := args[0]
	root, jsonOutput, err := scanArgs(args[1:])
	if err != nil {
		return fail(err)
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
	result := packageInfo{Name: name, Declarations: []packageDeclaration{}, Local: []local.Package{}, Global: []inventory.Package{}, Warnings: installed.Warnings}
	for _, project := range projects {
		for _, dependency := range project.Dependencies {
			if sameName(project.Ecosystem, dependency.Name, name) {
				result.Declarations = append(result.Declarations, packageDeclaration{Project: project.Manifest, Ecosystem: project.Ecosystem, Constraint: dependency.Version})
			}
		}
	}
	for _, pkg := range localPackagesFound {
		if sameName(pkg.Ecosystem, pkg.Name, name) {
			result.Local = append(result.Local, pkg)
		}
	}
	for _, pkg := range installed.Packages {
		ecosystem := pkg.Manager
		if pkg.Manager == "pip" || pkg.Manager == "pipx" || pkg.Manager == "uv" {
			ecosystem = "python"
		}
		if sameName(ecosystem, pkg.Name, name) {
			result.Global = append(result.Global, pkg)
		}
	}
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return envResult(encoder.Encode(result))
	}
	printPackageInfo(result)
	return 0
}

func printPackageInfo(info packageInfo) {
	fmt.Printf("Package: %s\n", info.Name)
	fmt.Println("Declared in projects:")
	for _, declaration := range info.Declarations {
		fmt.Printf("  %-40s %-10s %s\n", declaration.Project, declaration.Ecosystem, declaration.Constraint)
	}
	if len(info.Declarations) == 0 {
		fmt.Println("  None in scanned projects")
	}
	fmt.Println("Installed in projects:")
	for _, pkg := range info.Local {
		fmt.Printf("  %-40s %-10s %s\n", pkg.Project, pkg.Ecosystem, pkg.Version)
	}
	if len(info.Local) == 0 {
		fmt.Println("  None found")
	}
	fmt.Println("Installed by global tools:")
	for _, pkg := range info.Global {
		fmt.Printf("  %-12s %-38s %s\n", pkg.Manager, pkg.Name, pkg.Version)
	}
	if len(info.Global) == 0 {
		fmt.Println("  None found")
	}
	if len(info.Warnings) > 0 {
		managers := make([]string, 0, len(info.Warnings))
		for _, warning := range info.Warnings {
			managers = append(managers, warning.Manager)
		}
		fmt.Printf("Uninspected managers: %s\n", strings.Join(managers, ", "))
	}
}
