package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/zunzunn/PackAtlas/internal/scan"
	"github.com/zunzunn/PackAtlas/internal/space"
)

func cleanCommand(args []string) int {
	if len(args) != 2 && !(len(args) == 3 && args[2] == "--yes") {
		return fail(errors.New("usage: packatlas clean <project-dir> <node_modules|.venv|venv|vendor|target> [--yes]"))
	}
	projectDir, err := filepath.Abs(args[0])
	if err != nil {
		return fail(err)
	}
	projectDir, err = filepath.EvalSymlinks(projectDir)
	if err != nil {
		return fail(err)
	}
	projects, err := scan.Scan(projectDir)
	if err != nil {
		return fail(err)
	}
	entry, err := cleanTarget(projectDir, args[1], projects)
	if err != nil {
		return fail(err)
	}
	fmt.Printf("Directory: %s\nSize: %s in %d files\n", entry.Path, humanBytes(entry.Bytes), entry.Files)
	if len(args) == 2 {
		fmt.Println("No files were removed. Pass --yes to delete this directory.")
		return 0
	}
	if err := os.RemoveAll(entry.Path); err != nil {
		return fail(err)
	}
	fmt.Println("Removed.")
	return 0
}

func cleanTarget(projectDir, kind string, projects []scan.Project) (space.Entry, error) {
	allowed := map[string]bool{"node_modules": true, ".venv": true, "venv": true, "vendor": true, "target": true}
	if !allowed[kind] {
		return space.Entry{}, errors.New("unsupported dependency directory kind")
	}
	var rootProjects []scan.Project
	for _, project := range projects {
		if project.Path == "." {
			rootProjects = append(rootProjects, project)
		}
	}
	if len(rootProjects) == 0 {
		return space.Entry{}, errors.New("no supported project manifest in this directory")
	}
	entries, err := space.Scan(rootProjects, projectDir)
	if err != nil {
		return space.Entry{}, err
	}
	for _, entry := range entries {
		if entry.Kind == kind && entry.Path == filepath.Join(projectDir, kind) {
			return entry, nil
		}
	}
	return space.Entry{}, fmt.Errorf("%s is not an eligible local dependency directory", kind)
}
