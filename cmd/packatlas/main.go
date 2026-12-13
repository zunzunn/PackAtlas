package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zunzunn/PackAtlas/internal/roots"
	"github.com/zunzunn/PackAtlas/internal/scan"
)

var version = "dev"

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 0
	}
	if args[0] == "help" && len(args) == 2 {
		return commandHelp(args[1])
	}
	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
		return commandHelp(args[0])
	}
	switch args[0] {
	case "help", "-h", "--help":
		usage()
		return 0
	case "version", "--version":
		fmt.Println("packatlas " + version)
		return 0
	case "scan":
		return scanCommand(args[1:])
	case "find":
		return findCommand(args[1:])
	case "info":
		return infoCommand(args[1:])
	case "search":
		return searchCommand(args[1:])
	case "report":
		return reportCommand(args[1:])
	case "check":
		return checkCommand(args[1:])
	case "space":
		return spaceCommand(args[1:])
	case "clean":
		return cleanCommand(args[1:])
	case "deps":
		return depsCommand(args[1:])
	case "drift":
		return driftCommand(args[1:])
	case "roots":
		return rootsCommand(args[1:])
	case "env":
		return envCommand(args[1:])
	case "installed":
		return installedCommand(args[1:])
	case "local":
		return localCommand(args[1:])
	case "remove":
		return removeCommand(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		usage()
		return 2
	}
}

func commandHelp(name string) int {
	switch name {
	case "env":
		envUsage()
		return 0
	case "roots":
		rootsUsage()
		return 0
	}
	commands := map[string]string{
		"scan":      "scan [directory|--all] [--json] — discover project manifests",
		"deps":      "deps [directory|--all] [--json] — list declared dependencies",
		"find":      "find <package> [directory|--all] [--json] — find exact package declarations",
		"search":    "search <text> [directory|--all] [--json] — search package names",
		"info":      "info <package> [directory|--all] [--json] — combine declarations and installations",
		"drift":     "drift [directory|--all] — compare declared versions",
		"installed": "installed [--json] [--manager NAME] [--search TEXT] — inspect global packages",
		"local":     "local [directory|--all] [--json] — inspect project-local packages",
		"remove":    "remove <manager> <package> [directory] [--yes] — preview or run global removal",
		"check":     "check [directory|--all] [--json] — check local direct installations",
		"space":     "space [directory|--all] [--json] — measure local dependency storage",
		"clean":     "clean <project-dir> <kind> [--yes] — preview or remove local dependency storage",
		"report":    "report [directory|--all] --out <file.html> — write a local HTML report",
		"version":   "version — show the current version",
	}
	line, ok := commands[name]
	if !ok {
		return fail(fmt.Errorf("unknown command: %s", name))
	}
	fmt.Println("Usage: packatlas " + line)
	return 0
}

func usage() {
	fmt.Print(`PackAtlas — one map for your development dependencies and environments

Usage:
  packatlas scan [directory|--all] [--json]  Discover projects
  packatlas find <package> [directory|--all] [--json]  Show projects using a package
  packatlas info <package> [directory|--all] [--json]  Show package details
  packatlas search <text> [directory|--all] [--json]  Search package names
  packatlas report [directory|--all] --out <file.html>  Write a local HTML report
  packatlas check [directory|--all] [--json]  Check local direct installations
  packatlas space [directory|--all] [--json]  Measure local dependency storage
  packatlas clean <project-dir> <kind> [--yes]  Preview or delete local dependency directory
  packatlas deps [directory|--all] [--json]  List declared dependencies by project
  packatlas drift [directory|--all]     Show conflicting declared versions
  packatlas roots help                  Manage saved scan directories
  packatlas env help                    Manage local environment profiles
  packatlas installed [--json] [--manager NAME] [--search TEXT]  List global packages
  packatlas local [directory|--all] [--json]  List project-local installations
  packatlas local remove <npm|python|php> <package> <project-dir> [--yes]
  packatlas remove <manager> <name> [directory] [--yes]  Preview or run removal
  packatlas version                     Show version
`)
}

func scanCommand(args []string) int {
	root, jsonOutput, err := scanArgs(args)
	if err != nil {
		return fail(err)
	}
	projects, err := scanProjects(root)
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

type findHit struct {
	Project   string `json:"project"`
	Ecosystem string `json:"ecosystem"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	Group     string `json:"group,omitempty"`
}

func findCommand(args []string) int {
	if len(args) == 0 {
		return fail(errors.New("usage: packatlas find <package> [directory|--all] [--json]"))
	}
	name := strings.ToLower(args[0])
	root, jsonOutput, err := scanArgs(args[1:])
	if err != nil {
		return fail(err)
	}
	projects, err := scanProjects(root)
	if err != nil {
		return fail(err)
	}
	hits := make([]findHit, 0)
	for _, project := range projects {
		for _, dependency := range project.Dependencies {
			if sameName(project.Ecosystem, dependency.Name, name) {
				hits = append(hits, findHit{Project: project.Path, Ecosystem: project.Ecosystem, Name: dependency.Name, Version: dependency.Version, Group: dependency.Group})
			}
		}
	}
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return envResult(encoder.Encode(hits))
	}
	for _, hit := range hits {
		fmt.Printf("%s  [%s]  %s\n", displayPath(root, hit.Project), hit.Ecosystem, hit.Version)
	}
	if len(hits) == 0 {
		fmt.Printf("No projects use %s.\n", args[0])
	}
	return 0
}

func depsCommand(args []string) int {
	root, jsonOutput, err := scanArgs(args)
	if err != nil {
		return fail(err)
	}
	projects, err := scanProjects(root)
	if err != nil {
		return fail(err)
	}
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return envResult(encoder.Encode(projects))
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
		case "--all":
			if seenRoot {
				return "", false, fmt.Errorf("--all cannot be combined with a directory")
			}
			root, seenRoot = "--all", true
		default:
			if strings.HasPrefix(arg, "-") || seenRoot {
				return "", false, fmt.Errorf("invalid scan argument: %s", arg)
			}
			root, seenRoot = arg, true
		}
	}
	return root, jsonOutput, nil
}

func scanProjects(root string) ([]scan.Project, error) {
	if root != "--all" {
		return scan.Scan(root)
	}
	paths, err := roots.List()
	if err != nil {
		return nil, err
	}
	projects := make([]scan.Project, 0)
	seen := make(map[string]struct{})
	for _, path := range paths {
		found, err := scan.Scan(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		for _, project := range found {
			project.Path = filepath.Join(path, project.Path)
			project.Manifest = filepath.Join(path, project.Manifest)
			if _, duplicate := seen[project.Manifest]; duplicate {
				continue
			}
			seen[project.Manifest] = struct{}{}
			projects = append(projects, project)
		}
	}
	return projects, nil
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
