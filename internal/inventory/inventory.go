// Package inventory discovers packages installed by common developer tools.
// Discovery is read-only: this package never uninstalls software.
package inventory

import (
	"context"
	"errors"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// Package is an installed package as reported by its native package manager.
type Package struct {
	Manager string `json:"manager"`
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Scope   string `json:"scope"`
}

// Warning describes a manager that could not be inspected.
type Warning struct {
	Manager string `json:"manager"`
	Message string `json:"message"`
}

// Result carries packages and non-fatal discovery problems.
type Result struct {
	Packages []Package `json:"packages"`
	Warnings []Warning `json:"warnings,omitempty"`
}

// Runner executes a package manager command. It is replaceable for tests.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}

// Inspector discovers packages without changing the machine.
type Inspector struct {
	Runner  Runner
	Timeout time.Duration
}

// List inspects supported managers. A missing or broken manager becomes a warning
// so one manager cannot hide the results of another.
func List(ctx context.Context) Result { return Inspector{}.List(ctx) }

func (i Inspector) List(ctx context.Context) Result {
	if i.Runner == nil {
		i.Runner = execRunner{}
	}
	if i.Timeout <= 0 {
		i.Timeout = 5 * time.Second
	}
	result := Result{Packages: []Package{}}
	probes := []struct {
		manager string
		command string
		args    []string
		parse   func([]byte) ([]Package, error)
	}{
		{"npm", "npm", []string{"list", "--global", "--depth=0", "--json"}, parseNPM},
		{"pip", "python3", []string{"-m", "pip", "list", "--format=json"}, parsePIP},
		{"pipx", "pipx", []string{"list", "--json"}, parsePIPX},
		{"cargo", "cargo", []string{"install", "--list"}, parseCargo},
		{"gem", "gem", []string{"list", "--local"}, parseGem},
		{"composer", "composer", []string{"global", "show", "--format=json"}, parseComposer},
	}
	for _, p := range probes {
		probeCtx, cancel := context.WithTimeout(ctx, i.Timeout)
		output, err := i.Runner.Run(probeCtx, p.command, p.args...)
		timedOut := errors.Is(probeCtx.Err(), context.DeadlineExceeded)
		cancel()
		if err != nil {
			message := err.Error()
			if timedOut {
				message = "timed out"
			}
			result.Warnings = append(result.Warnings, Warning{Manager: p.manager, Message: message})
			continue
		}
		packages, err := p.parse(output)
		if err != nil {
			result.Warnings = append(result.Warnings, Warning{Manager: p.manager, Message: "could not parse installed package list: " + err.Error()})
			continue
		}
		result.Packages = append(result.Packages, packages...)
	}
	sort.Slice(result.Packages, func(a, b int) bool {
		x, y := result.Packages[a], result.Packages[b]
		if x.Manager != y.Manager {
			return x.Manager < y.Manager
		}
		return strings.ToLower(x.Name) < strings.ToLower(y.Name)
	})
	return result
}
