package inventory

import (
	"errors"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Usage links a package name and ecosystem to a project. The caller builds it
// from its own project scanner, keeping inventory independent of file formats.
type Usage struct {
	Ecosystem string `json:"ecosystem"`
	Name      string `json:"name"`
	Project   string `json:"project"`
}

// RemovalPlan is an advisory plan. It never runs an uninstall command.
type RemovalPlan struct {
	Package       Package  `json:"package"`
	UsedBy        []string `json:"used_by"`
	Command       []string `json:"command,omitempty"`
	SafeToSuggest bool     `json:"safe_to_suggest"`
	Reason        string   `json:"reason,omitempty"`
}

var ErrUnknownManager = errors.New("unsupported package manager")

// PlanRemoval shows a native uninstall command and known project references.
// It marks referenced packages unsafe to suggest deleting. This is advisory:
// local project imports may be dynamic and an empty UsedBy is not proof of safety.
func PlanRemoval(pkg Package, usages []Usage) (RemovalPlan, error) {
	plan := RemovalPlan{Package: pkg}
	if !validPackageName(pkg.Name) {
		return plan, errors.New("invalid package name")
	}
	seenProjects := map[string]bool{}
	for _, u := range usages {
		if sameEcosystem(pkg.Manager, u.Ecosystem) && samePackageName(pkg.Manager, pkg.Name, u.Name) && !seenProjects[u.Project] {
			plan.UsedBy = append(plan.UsedBy, u.Project)
			seenProjects[u.Project] = true
		}
	}
	sort.Strings(plan.UsedBy)
	switch pkg.Manager {
	case "npm":
		plan.Command = []string{"npm", "uninstall", "--global", "--", pkg.Name}
	case "pnpm":
		plan.Command = []string{"pnpm", "remove", "--global", pkg.Name}
	case "yarn":
		plan.Command = []string{"yarn", "global", "remove", pkg.Name}
	case "brew-formula":
		plan.Command = []string{"brew", "uninstall", "--formula", pkg.Name}
	case "brew-cask":
		plan.Command = []string{"brew", "uninstall", "--cask", pkg.Name}
	case "pip":
		plan.Command = []string{"python3", "-m", "pip", "uninstall", pkg.Name}
	case "pipx":
		plan.Command = []string{"pipx", "uninstall", pkg.Name}
	case "uv":
		plan.Command = []string{"uv", "tool", "uninstall", pkg.Name}
	case "dotnet":
		plan.Command = []string{"dotnet", "tool", "uninstall", "--global", pkg.Name}
	case "dart":
		plan.Command = []string{"dart", "pub", "global", "deactivate", pkg.Name}
	case "bun":
		plan.Command = []string{"bun", "remove", "--global", pkg.Name}
	case "cargo":
		plan.Command = []string{"cargo", "uninstall", pkg.Name}
	case "gem":
		plan.Command = []string{"gem", "uninstall", pkg.Name}
	case "composer":
		plan.Command = []string{"composer", "global", "remove", pkg.Name}
	default:
		return plan, ErrUnknownManager
	}
	if len(plan.UsedBy) > 0 {
		plan.Reason = "referenced by scanned projects"
		return plan, nil
	}
	// Removing pip itself can leave the selected Python interpreter unable to
	// manage its own packages. These are infrastructure rather than ordinary
	// application dependencies.
	if pkg.Manager == "pip" {
		switch strings.ToLower(pkg.Name) {
		case "pip", "setuptools", "wheel":
			plan.Reason = "core Python packaging tool; remove it with the Python environment manager instead"
			return plan, nil
		}
	}
	plan.SafeToSuggest = true
	plan.Reason = "no references found in scanned projects; other projects and system dependencies may still use this package"
	if pkg.Manager == "brew-formula" || pkg.Manager == "brew-cask" {
		plan.Reason += "; check Homebrew dependents before removal"
	}
	return plan, nil
}

func validPackageName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, "-") || strings.HasPrefix(name, "/") {
		return false
	}
	for _, ch := range name {
		if unicode.IsControl(ch) || unicode.IsSpace(ch) {
			return false
		}
	}
	return true
}

var pythonNameSeparator = regexp.MustCompile(`[-_.]+`)

func samePackageName(manager, left, right string) bool {
	if manager == "pip" || manager == "pipx" || manager == "uv" {
		return pythonNameSeparator.ReplaceAllString(strings.ToLower(left), "-") == pythonNameSeparator.ReplaceAllString(strings.ToLower(right), "-")
	}
	return strings.EqualFold(left, right)
}

func sameEcosystem(manager, ecosystem string) bool {
	switch manager {
	case "npm", "pnpm", "yarn", "bun":
		return ecosystem == "npm" || ecosystem == "node"
	case "pip", "pipx", "uv":
		return ecosystem == "python" || ecosystem == "pip"
	case "cargo":
		return ecosystem == "rust" || ecosystem == "cargo"
	case "gem":
		return ecosystem == "ruby" || ecosystem == "gem"
	case "composer":
		return ecosystem == "php" || ecosystem == "composer"
	case "dotnet":
		return ecosystem == "dotnet" || ecosystem == "nuget"
	case "dart":
		return ecosystem == "dart" || ecosystem == "pub"
	default:
		return false
	}
}
