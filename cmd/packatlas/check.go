package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/zunzunn/PackAtlas/internal/local"
	"github.com/zunzunn/PackAtlas/internal/scan"
)

type checkItem struct {
	Manifest   string `json:"manifest"`
	Ecosystem  string `json:"ecosystem"`
	Name       string `json:"name"`
	Constraint string `json:"constraint,omitempty"`
	Installed  string `json:"installed,omitempty"`
	Group      string `json:"group,omitempty"`
	Status     string `json:"status"`
}

type checkResult struct {
	Items           []checkItem `json:"items"`
	Present         int         `json:"present"`
	Missing         int         `json:"missing"`
	OptionalMissing int         `json:"optional_missing"`
	Unverified      int         `json:"unverified"`
}

func checkCommand(args []string) int {
	root, jsonOutput, err := scanArgs(args)
	if err != nil {
		return fail(err)
	}
	projects, err := scanProjects(root)
	if err != nil {
		return fail(err)
	}
	packages, err := localPackages(root)
	if err != nil {
		return fail(err)
	}
	result := checkInstallations(root, projects, packages)
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(result); err != nil {
			return fail(err)
		}
	} else {
		for _, item := range result.Items {
			if item.Status == "present" {
				continue
			}
			fmt.Printf("%-18s %-38s %s [%s]\n", item.Status, item.Name, item.Manifest, item.Ecosystem)
		}
		fmt.Printf("Present: %d  Missing: %d  Optional missing: %d  Unverified: %d\n", result.Present, result.Missing, result.OptionalMissing, result.Unverified)
	}
	if result.Missing > 0 {
		return 1
	}
	return 0
}

func checkInstallations(root string, projects []scan.Project, packages []local.Package) checkResult {
	installed := map[string]string{}
	for _, pkg := range packages {
		installed[projectPackageKey(pkg.Project, pkg.Ecosystem, pkg.Name)] = pkg.Version
	}
	result := checkResult{Items: []checkItem{}}
	for _, project := range projects {
		if project.Ecosystem != "npm" && project.Ecosystem != "python" && project.Ecosystem != "php" {
			continue
		}
		projectPath := project.Path
		if !filepath.IsAbs(projectPath) {
			projectPath = filepath.Join(root, projectPath)
		}
		pnp := project.Ecosystem == "npm" && exists(filepath.Join(projectPath, ".pnp.cjs"))
		for _, dep := range project.Dependencies {
			if !dep.Direct {
				continue
			}
			item := checkItem{Manifest: project.Manifest, Ecosystem: project.Ecosystem, Name: dep.Name, Constraint: dep.Version, Group: dep.Group}
			var present bool
			item.Installed, present = installed[projectPackageKey(project.Path, project.Ecosystem, dep.Name)]
			switch {
			case present:
				item.Status = "present"
				result.Present++
			case pnp:
				item.Status = "unverified"
				result.Unverified++
			case requiredDependency(project.Ecosystem, dep.Group):
				item.Status = "missing"
				result.Missing++
			default:
				item.Status = "optional missing"
				result.OptionalMissing++
			}
			result.Items = append(result.Items, item)
		}
	}
	return result
}

func requiredDependency(ecosystem, group string) bool {
	switch ecosystem {
	case "npm":
		return group == "dependencies"
	case "python":
		return group == "dependencies" || group == "requirements" || group == "packages"
	case "php":
		return group == "require"
	default:
		return false
	}
}
