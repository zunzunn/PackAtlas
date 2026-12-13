package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type searchHit struct {
	Ecosystem string   `json:"ecosystem"`
	Name      string   `json:"name"`
	Projects  []string `json:"projects"`
}

func searchCommand(args []string) int {
	if len(args) == 0 {
		return fail(fmt.Errorf("usage: packatlas search <text> [directory|--all] [--json]"))
	}
	query := strings.ToLower(args[0])
	root, jsonOutput, err := scanArgs(args[1:])
	if err != nil {
		return fail(err)
	}
	projects, err := scanProjects(root)
	if err != nil {
		return fail(err)
	}
	groups := map[string]*searchHit{}
	for _, project := range projects {
		for _, dep := range project.Dependencies {
			if !strings.Contains(strings.ToLower(dep.Name), query) {
				continue
			}
			key := project.Ecosystem + "\x00" + strings.ToLower(dep.Name)
			hit := groups[key]
			if hit == nil {
				hit = &searchHit{Ecosystem: project.Ecosystem, Name: dep.Name, Projects: []string{}}
				groups[key] = hit
			}
			found := false
			for _, path := range hit.Projects {
				if path == project.Path {
					found = true
					break
				}
			}
			if !found {
				hit.Projects = append(hit.Projects, project.Path)
			}
		}
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	hits := make([]searchHit, 0, len(keys))
	for _, key := range keys {
		hit := *groups[key]
		sort.Strings(hit.Projects)
		hits = append(hits, hit)
	}
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return envResult(encoder.Encode(hits))
	}
	if len(hits) == 0 {
		fmt.Println("No matching declared packages found.")
		return 0
	}
	for _, hit := range hits {
		fmt.Printf("%-10s %-38s %d projects\n", hit.Ecosystem, hit.Name, len(hit.Projects))
	}
	return 0
}
