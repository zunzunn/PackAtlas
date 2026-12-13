package main

import (
	"fmt"
	"sort"
	"strings"
)

type driftUse struct {
	path    string
	version string
}

func driftCommand(args []string) int {
	if len(args) > 1 {
		return fail(fmt.Errorf("usage: packatlas drift [directory|--all]"))
	}
	root := "."
	if len(args) == 1 {
		root = args[0]
	}
	projects, err := scanProjects(root)
	if err != nil {
		return fail(err)
	}
	groups := map[string][]driftUse{}
	for _, project := range projects {
		for _, dependency := range project.Dependencies {
			if dependency.Version == "" {
				continue
			}
			name := strings.ToLower(dependency.Name)
			if project.Ecosystem == "python" {
				name = pythonSeparator.ReplaceAllString(name, "-")
			}
			ecosystem := project.Ecosystem
			if ecosystem == "maven" || ecosystem == "gradle" {
				ecosystem = "jvm"
			}
			if ecosystem == "deno" {
				if _, registry, ok := strings.Cut(dependency.Group, ":"); ok {
					ecosystem += ":" + registry
				}
			}
			key := ecosystem + "/" + name
			groups[key] = append(groups[key], driftUse{path: project.Manifest, version: dependency.Version})
		}
	}
	keys := make([]string, 0, len(groups))
	for key, uses := range groups {
		versions := map[string]struct{}{}
		for _, use := range uses {
			versions[use.version] = struct{}{}
		}
		if len(versions) > 1 {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		fmt.Println("No declared version drift found.")
		return 0
	}
	for _, key := range keys {
		fmt.Println(key)
		uses := groups[key]
		sort.Slice(uses, func(i, j int) bool {
			if uses[i].path != uses[j].path {
				return uses[i].path < uses[j].path
			}
			return uses[i].version < uses[j].version
		})
		for _, use := range uses {
			fmt.Printf("  %-40s %s\n", use.path, use.version)
		}
	}
	return 0
}
