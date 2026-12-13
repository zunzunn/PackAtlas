package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/zunzunn/PackAtlas/internal/space"
)

func spaceCommand(args []string) int {
	root, jsonOutput, err := scanArgs(args)
	if err != nil {
		return fail(err)
	}
	projects, err := scanProjects(root)
	if err != nil {
		return fail(err)
	}
	entries, err := space.Scan(projects, root)
	if err != nil {
		return fail(err)
	}
	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return envResult(encoder.Encode(entries))
	}
	if len(entries) == 0 {
		fmt.Println("No supported local dependency directories found.")
		return 0
	}
	var total int64
	for _, entry := range entries {
		fmt.Printf("%-10s %8d files  %s\n", humanBytes(entry.Bytes), entry.Files, entry.Path)
		total += entry.Bytes
	}
	fmt.Printf("Total: %s\n", humanBytes(total))
	return 0
}

func humanBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	value := float64(n)
	for _, unit := range units {
		value /= 1024
		if value < 1024 || unit == "TiB" {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
	}
	return fmt.Sprintf("%d B", n)
}
