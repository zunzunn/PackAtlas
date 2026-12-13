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
		{"uv", "uv", []string{"tool", "list"}, parseUVTools},
		{"dotnet", "dotnet", []string{"tool", "list", "--global"}, parseDotnetTools},
		{"dart", "dart", []string{"pub", "global", "list"}, parseDartGlobal},
		{"bun", "bun", []string{"pm", "ls", "-g"}, parseBunGlobal},
		{"cargo", "cargo", []string{"install", "--list"}, parseCargo},
		{"gem", "gem", []string{"list", "--local"}, parseGem},
		{"composer", "composer", []string{"global", "show", "--format=json"}, parseComposer},
		{"pnpm", "pnpm", []string{"list", "--global", "--depth=0", "--json"}, parsePNPM},
		{"yarn", "yarn", []string{"global", "list", "--json"}, parseYarnClassic},
		{"brew-formula", "brew", []string{"list", "--formula", "--versions"}, parseBrewFormula},
		{"brew-cask", "brew", []string{"list", "--cask", "--versions"}, parseBrewCask},
	}
	// Run independent package managers concurrently so one slow manager does not
	// multiply the latency of every other probe. Collect in declaration order.
	type probeResult struct {
		packages []Package
		warning  *Warning
	}
	replies := make([]chan probeResult, len(probes))
	for idx, p := range probes {
		replies[idx] = make(chan probeResult, 1)
		go func(idx int, p struct {
			manager string
			command string
			args    []string
			parse   func([]byte) ([]Package, error)
		}) {
			probeCtx, cancel := context.WithTimeout(ctx, i.Timeout)
			defer cancel()
			output, err := i.Runner.Run(probeCtx, p.command, p.args...)
			timedOut := errors.Is(probeCtx.Err(), context.DeadlineExceeded)
			if err != nil {
				message := err.Error()
				if timedOut {
					message = "timed out"
				}
				// npm list can exit nonzero for an invalid or missing dependency
				// while still printing a useful JSON inventory. Keep that partial
				// inventory, but surface the nonzero status to the caller.
				if p.manager == "npm" && !timedOut && len(output) > 0 {
					if packages, parseErr := p.parse(output); parseErr == nil {
						replies[idx] <- probeResult{packages: packages, warning: &Warning{Manager: p.manager, Message: "package manager exited with an error; inventory may be incomplete: " + message}}
						return
					}
				}
				replies[idx] <- probeResult{warning: &Warning{Manager: p.manager, Message: message}}
				return
			}
			packages, err := p.parse(output)
			if err != nil {
				replies[idx] <- probeResult{warning: &Warning{Manager: p.manager, Message: "could not parse installed package list: " + err.Error()}}
				return
			}
			replies[idx] <- probeResult{packages: packages}
		}(idx, p)
	}
	for _, reply := range replies {
		response := <-reply
		if response.warning != nil {
			result.Warnings = append(result.Warnings, *response.warning)
		}
		result.Packages = append(result.Packages, response.packages...)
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
