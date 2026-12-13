package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/zunzunn/PackAtlas/internal/local"
	"github.com/zunzunn/PackAtlas/internal/scan"
)

func localRemoveCommand(args []string) int {
	if len(args) != 3 && !(len(args) == 4 && args[3] == "--yes") {
		return fail(errors.New("usage: packatlas local remove <npm|python|php> <package> <project-dir> [--yes]"))
	}
	projectDir, err := filepath.Abs(args[2])
	if err != nil {
		return fail(err)
	}
	projects, err := scan.Scan(projectDir)
	if err != nil {
		return fail(err)
	}
	packages, err := local.List(projects, projectDir)
	if err != nil {
		return fail(err)
	}
	command, err := planLocalRemoval(projectDir, args[0], args[1], projects, packages)
	if err != nil {
		return fail(err)
	}
	fmt.Printf("Project: %s\nCommand: %s\n", projectDir, strings.Join(command, " "))
	if args[0] == "python" {
		fmt.Println("The project manifest is not changed by pip uninstall.")
	}
	if len(args) == 3 {
		fmt.Println("No package was removed. Pass --yes to run this command.")
		return 0
	}
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Dir = projectDir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fail(err)
	}
	return 0
}

func planLocalRemoval(dir, ecosystem, name string, projects []scan.Project, packages []local.Package) ([]string, error) {
	if ecosystem != "npm" && ecosystem != "python" && ecosystem != "php" {
		return nil, errors.New("local removal supports npm, python, and php")
	}
	if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\r\n") {
		return nil, errors.New("invalid package name")
	}
	declared := false
	for _, project := range projects {
		if project.Path != "." || project.Ecosystem != ecosystem {
			continue
		}
		for _, dependency := range project.Dependencies {
			if dependency.Direct && sameName(ecosystem, dependency.Name, name) {
				declared = true
			}
		}
	}
	if !declared {
		return nil, fmt.Errorf("%s is not a direct dependency declared at %s", name, dir)
	}
	installed := false
	for _, pkg := range packages {
		if pkg.Project == "." && pkg.Ecosystem == ecosystem && sameName(ecosystem, pkg.Name, name) {
			installed = true
		}
	}
	if !installed {
		return nil, fmt.Errorf("%s is not installed locally at %s", name, dir)
	}
	if ecosystem == "npm" {
		if exists(filepath.Join(dir, "pnpm-lock.yaml")) {
			return []string{"pnpm", "remove", name}, nil
		}
		if exists(filepath.Join(dir, "yarn.lock")) {
			return []string{"yarn", "remove", name}, nil
		}
		return []string{"npm", "uninstall", name}, nil
	}
	if ecosystem == "php" {
		return []string{"composer", "remove", name}, nil
	}
	for _, folder := range []string{".venv", "venv"} {
		if !exists(filepath.Join(dir, folder, "pyvenv.cfg")) {
			continue
		}
		python := filepath.Join(dir, folder, "bin", "python")
		if exists(python) {
			return []string{python, "-m", "pip", "uninstall", "-y", name}, nil
		}
	}
	return nil, errors.New("local Python virtual environment not found")
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }
