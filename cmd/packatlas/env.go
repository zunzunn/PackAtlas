package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/zunzunn/PackAtlas/internal/envs"
)

func envCommand(args []string) int {
	if len(args) == 0 || args[0] == "help" {
		envUsage()
		return 0
	}
	dir, err := envs.DefaultDir()
	if err != nil {
		return fail(err)
	}
	store := envs.NewStore(dir)
	switch args[0] {
	case "path":
		if len(args) != 1 {
			return envUsageError()
		}
		fmt.Println(dir)
	case "list":
		if len(args) != 1 {
			return envUsageError()
		}
		names, err := store.Names()
		if err != nil {
			return fail(err)
		}
		for _, name := range names {
			fmt.Println(name)
		}
	case "create":
		if len(args) != 2 {
			return envUsageError()
		}
		return envResult(store.Create(args[1]))
	case "clone":
		if len(args) != 3 {
			return envUsageError()
		}
		return envResult(store.Clone(args[1], args[2]))
	case "rename":
		if len(args) != 3 {
			return envUsageError()
		}
		return envResult(store.Rename(args[1], args[2]))
	case "diff":
		if len(args) != 3 {
			return envUsageError()
		}
		return envDiff(store, args[1], args[2])
	case "keys":
		if len(args) != 2 {
			return envUsageError()
		}
		keys, err := store.Keys(args[1])
		if err != nil {
			return fail(err)
		}
		for _, key := range keys {
			fmt.Println(key)
		}
	case "set":
		if len(args) != 4 || args[3] != "--stdin" {
			return envUsageError()
		}
		value, err := io.ReadAll(io.LimitReader(os.Stdin, 1024*1024+1))
		if err != nil {
			return fail(err)
		}
		if len(value) > 1024*1024 {
			return fail(fmt.Errorf("value exceeds 1 MiB"))
		}
		return envResult(store.Set(args[1], args[2], strings.TrimSuffix(string(value), "\n")))
	case "get":
		if len(args) != 3 {
			return envUsageError()
		}
		value, ok, err := store.Get(args[1], args[2])
		if err != nil {
			return fail(err)
		}
		if !ok {
			return fail(fmt.Errorf("key %s not found", args[2]))
		}
		fmt.Println(value)
	case "unset":
		if len(args) != 3 {
			return envUsageError()
		}
		return envResult(store.Unset(args[1], args[2]))
	case "export":
		if len(args) != 2 && !(len(args) == 4 && args[2] == "--to") {
			return envUsageError()
		}
		if len(args) == 4 {
			return envResult(store.WriteDotenv(args[1], args[3], false))
		}
		value, err := store.Render(args[1])
		if err != nil {
			return fail(err)
		}
		fmt.Print(value)
	case "import":
		if len(args) != 3 {
			return envUsageError()
		}
		count, err := store.ImportDotenv(args[1], args[2], false)
		if err != nil {
			return fail(err)
		}
		fmt.Printf("Imported %d keys.\n", count)
	case "check":
		if len(args) != 3 && !(len(args) == 4 && args[3] == "--extra") {
			return envUsageError()
		}
		missing, err := store.Missing(args[1], args[2])
		if err != nil {
			return fail(err)
		}
		if len(missing) > 0 {
			fmt.Println("Missing keys:")
		}
		for _, key := range missing {
			fmt.Println("  " + key)
		}
		if len(args) == 4 {
			extra, err := store.Extra(args[1], args[2])
			if err != nil {
				return fail(err)
			}
			if len(extra) > 0 {
				fmt.Println("Extra keys:")
			}
			for _, key := range extra {
				fmt.Println("  " + key)
			}
		}
		if len(missing) > 0 {
			return 1
		}
		if len(missing) == 0 && len(args) == 3 {
			fmt.Println("All example keys are present.")
		}
		if len(missing) == 0 && len(args) == 4 {
			fmt.Println("All required keys are present.")
		}
		return 0
	case "run":
		if len(args) < 4 || args[2] != "--" {
			return envUsageError()
		}
		keys, err := store.Keys(args[1])
		if err != nil {
			return fail(err)
		}
		environment := os.Environ()
		for _, key := range keys {
			value, _, err := store.Get(args[1], key)
			if err != nil {
				return fail(err)
			}
			environment = append(environment, key+"="+value)
		}
		cmd := exec.Command(args[3], args[4:]...)
		cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = environment, os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				return exit.ExitCode()
			}
			return fail(err)
		}
	case "delete":
		if len(args) != 3 || args[2] != "--yes" {
			return envUsageError()
		}
		return envResult(store.Delete(args[1]))
	default:
		return envUsageError()
	}
	return 0
}

func envResult(err error) int {
	if err != nil {
		return fail(err)
	}
	return 0
}

func envDiff(store envs.Store, left, right string) int {
	leftKeys, err := store.Keys(left)
	if err != nil {
		return fail(err)
	}
	rightKeys, err := store.Keys(right)
	if err != nil {
		return fail(err)
	}
	keys := make(map[string]struct{}, len(leftKeys)+len(rightKeys))
	for _, key := range leftKeys {
		keys[key] = struct{}{}
	}
	for _, key := range rightKeys {
		keys[key] = struct{}{}
	}
	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	slices.Sort(ordered)
	for _, key := range ordered {
		leftValue, leftOK, err := store.Get(left, key)
		if err != nil {
			return fail(err)
		}
		rightValue, rightOK, err := store.Get(right, key)
		if err != nil {
			return fail(err)
		}
		status := "same"
		switch {
		case !leftOK:
			status = "only in " + right
		case !rightOK:
			status = "only in " + left
		case leftValue != rightValue:
			status = "different"
		}
		fmt.Printf("%-32s %s\n", key, status)
	}
	return 0
}
func envUsageError() int { envUsage(); return 2 }
func envUsage() {
	fmt.Print(`Usage:
  packatlas env path
  packatlas env list
  packatlas env create <profile>
  packatlas env clone <source> <new-profile>
  packatlas env rename <old-profile> <new-profile>
  packatlas env diff <profile> <profile>
  packatlas env keys <profile>
  packatlas env set <profile> <KEY> --stdin
  packatlas env get <profile> <KEY>
  packatlas env unset <profile> <KEY>
  packatlas env export <profile>
  packatlas env export <profile> --to <file>
  packatlas env import <profile> <.env file>
  packatlas env check <profile> <.env.example> [--extra]
  packatlas env run <profile> -- <command> [args...]
  packatlas env delete <profile> --yes

Values are stored locally. ` + "`get`" + ` and ` + "`export`" + ` print secrets; use them deliberately.
`)
}
