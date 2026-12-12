package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zunzunn/PackAtlas/internal/scan"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 0
	}
	switch args[0] {
	case "help", "-h", "--help":
		usage()
		return 0
	case "version", "--version":
		fmt.Println("packatlas dev")
		return 0
	case "scan":
		return scanCommand(args[1:])
	case "find":
		return findCommand(args[1:])
	case "deps":
		return depsCommand(args[1:])
	case "env":
		return envCommand(args[1:])
	case "installed":
		return installedCommand(args[1:])
	case "remove":
		return removeCommand(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		usage()
		return 2
	}
}

func usage() {
	fmt.Print(`PackAtlas — one map for your development dependencies and environments

Usage:
  packatlas scan [directory] [--json]   Discover projects and declared dependencies
  packatlas find <package> [directory]  Show projects using a package
  packatlas deps [directory]            List declared dependencies by project
  packatlas env help                    Manage local environment profiles
  packatlas installed [--json]          List globally installed packages
  packatlas remove <manager> <name> [directory] [--yes]  Preview or run removal
  packatlas version                     Show version
`)
}

func scanCommand(args []string) int {
	root, jsonOutput, err := scanArgs(args)
	if err != nil {
		return fail(err)
	}
	projects, err := scan.Scan(root)
	if err != nil {
		return fail(err)
	}
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(projects); err != nil {
			return fail(err)
		}
		return 0
	}
	if len(projects) == 0 {
		fmt.Println("No supported project manifests found.")
		return 0
	}
	for _, project := range projects {
		fmt.Printf("%s  [%s]  %d dependencies\n", displayPath(root, project.Path), project.Ecosystem, len(project.Dependencies))
	}
	return 0
}

func findCommand(args []string) int {
	if len(args) == 0 || len(args) > 2 {
		return fail(errors.New("usage: packatlas find <package> [directory]"))
	}
	name := strings.ToLower(args[0])
	root := "."
	if len(args) == 2 {
		root = args[1]
	}
	projects, err := scan.Scan(root)
	if err != nil {
		return fail(err)
	}
	found := false
	for _, project := range projects {
		for _, dependency := range project.Dependencies {
			if sameName(project.Ecosystem, dependency.Name, name) {
				fmt.Printf("%s  [%s]  %s\n", displayPath(root, project.Path), project.Ecosystem, dependency.Version)
				found = true
			}
		}
	}
	if !found {
		fmt.Printf("No projects use %s.\n", args[0])
	}
	return 0
}

func depsCommand(args []string) int {
	if len(args) > 1 {
		return fail(errors.New("usage: packatlas deps [directory]"))
	}
	root := "."
	if len(args) == 1 {
		root = args[0]
	}
	projects, err := scan.Scan(root)
	if err != nil {
		return fail(err)
	}
	for _, project := range projects {
		fmt.Printf("%s [%s]\n", project.Manifest, project.Ecosystem)
		for _, dependency := range project.Dependencies {
			label := dependency.Name
			if dependency.Version != "" {
				label += " " + dependency.Version
			}
			if dependency.Group != "" {
				label += " (" + dependency.Group + ")"
			}
			if !dependency.Direct {
				label += " (indirect)"
			}
			fmt.Printf("  %s\n", label)
		}
	}
	if len(projects) == 0 {
		fmt.Println("No supported project manifests found.")
	}
	return 0
}

func scanArgs(args []string) (string, bool, error) {
	root := "."
	jsonOutput := false
	seenRoot := false
	for _, arg := range args {
		switch arg {
		case "--json":
			jsonOutput = true
		default:
			if strings.HasPrefix(arg, "-") || seenRoot {
				return "", false, fmt.Errorf("invalid scan argument: %s", arg)
			}
			root, seenRoot = arg, true
		}
	}
	return root, jsonOutput, nil
}

func displayPath(root, path string) string {
	if !filepath.IsAbs(path) {
		return path
	}
	absRoot, err1 := filepath.Abs(root)
	absPath, err2 := filepath.Abs(path)
	if err1 != nil || err2 != nil {
		return path
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path
	}
	if rel == "." {
		return filepath.Base(absRoot)
	}
	return rel
}

var pythonSeparator = regexp.MustCompile(`[-_.]+`)

func sameName(ecosystem, left, right string) bool {
	if ecosystem == "python" {
		return pythonSeparator.ReplaceAllString(strings.ToLower(left), "-") == pythonSeparator.ReplaceAllString(strings.ToLower(right), "-")
	}
	return strings.EqualFold(left, right)
}

func fail(err error) int { fmt.Fprintln(os.Stderr, "packatlas:", err); return 1 }
