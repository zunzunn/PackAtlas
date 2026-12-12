package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/zunzunn/PackAtlas/internal/local"
	"github.com/zunzunn/PackAtlas/internal/roots"
	"github.com/zunzunn/PackAtlas/internal/scan"
)

func localCommand(args []string) int {
	if len(args) > 0 && args[0] == "remove" {
		return localRemoveCommand(args[1:])
	}
	root, jsonOutput, err := scanArgs(args)
	if err != nil {
		return fail(err)
	}
	packages, err := localPackages(root)
	if err != nil {
		return fail(err)
	}
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return envResult(encoder.Encode(packages))
	}
	if len(packages) == 0 {
		fmt.Println("No supported project-local installations found.")
		return 0
	}
	for _, pkg := range packages {
		fmt.Printf("%-36s %-8s %-38s %s\n", pkg.Project, pkg.Ecosystem, pkg.Name, pkg.Version)
	}
	return 0
}

func localPackages(root string) ([]local.Package, error) {
	paths := []string{root}
	if root == "--all" {
		var err error
		paths, err = roots.List()
		if err != nil {
			return nil, err
		}
	}
	result := []local.Package{}
	seen := map[string]struct{}{}
	for _, path := range paths {
		projects, err := scan.Scan(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		packages, err := local.List(projects, path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		for _, pkg := range packages {
			if root == "--all" {
				pkg.Project = filepath.Join(path, pkg.Project)
			}
			key := pkg.Project + "\x00" + pkg.Ecosystem + "\x00" + pkg.Name + "\x00" + pkg.Version
			if _, duplicate := seen[key]; duplicate {
				continue
			}
			seen[key] = struct{}{}
			result = append(result, pkg)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.Project != b.Project {
			return a.Project < b.Project
		}
		if a.Ecosystem != b.Ecosystem {
			return a.Ecosystem < b.Ecosystem
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Version < b.Version
	})
	return result, nil
}
