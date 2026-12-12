package main

import (
	"fmt"

	"github.com/zunzunn/PackAtlas/internal/roots"
)

func rootsCommand(args []string) int {
	if len(args) == 0 || args[0] == "help" {
		rootsUsage()
		return 0
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			rootsUsage()
			return 2
		}
		paths, err := roots.List()
		if err != nil {
			return fail(err)
		}
		for _, path := range paths {
			fmt.Println(path)
		}
	case "add":
		if len(args) != 2 {
			rootsUsage()
			return 2
		}
		if err := roots.Add(args[1]); err != nil {
			return fail(err)
		}
	case "remove":
		if len(args) != 2 {
			rootsUsage()
			return 2
		}
		if err := roots.Remove(args[1]); err != nil {
			return fail(err)
		}
	default:
		rootsUsage()
		return 2
	}
	return 0
}

func rootsUsage() {
	fmt.Print(`Usage:
  packatlas roots add <directory>
  packatlas roots list
  packatlas roots remove <directory>

Use --all with scan, find, or deps to search every saved directory.
`)
}
