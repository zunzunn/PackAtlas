package inventory

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

func parseNPM(data []byte) ([]Package, error) {
	var v struct {
		Dependencies map[string]struct {
			Version string `json:"version"`
		} `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	packages := make([]Package, 0, len(v.Dependencies))
	for name, item := range v.Dependencies {
		packages = append(packages, Package{Manager: "npm", Name: name, Version: item.Version, Scope: "global"})
	}
	return packages, nil
}

func parsePIP(data []byte) ([]Package, error) {
	var v []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	packages := make([]Package, 0, len(v))
	for _, item := range v {
		if item.Name == "" {
			continue
		}
		packages = append(packages, Package{Manager: "pip", Name: item.Name, Version: item.Version, Scope: "python3"})
	}
	return packages, nil
}

func parsePIPX(data []byte) ([]Package, error) {
	var v struct {
		Venvs map[string]struct {
			Metadata struct {
				MainPackage struct {
					Package        string `json:"package"`
					PackageVersion string `json:"package_version"`
				} `json:"main_package"`
			} `json:"metadata"`
		} `json:"venvs"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	packages := make([]Package, 0, len(v.Venvs))
	for name, item := range v.Venvs {
		if item.Metadata.MainPackage.Package != "" {
			name = item.Metadata.MainPackage.Package
		}
		packages = append(packages, Package{Manager: "pipx", Name: name, Version: item.Metadata.MainPackage.PackageVersion, Scope: "isolated"})
	}
	return packages, nil
}

func parseCargo(data []byte) ([]Package, error) {
	packages := []Package{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			continue
		}
		// Cargo prints: package-name v1.2.3:
		name, version, ok := strings.Cut(line, " v")
		if !ok || !strings.HasSuffix(version, ":") || strings.TrimSpace(name) == "" {
			continue
		}
		packages = append(packages, Package{Manager: "cargo", Name: name, Version: strings.TrimSuffix(version, ":"), Scope: "global"})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("cargo output: %w", err)
	}
	return packages, nil
}

// parseGem handles the default human-readable output of `gem list --local`.
// A package may have multiple installed versions, which are reported separately.
func parseGem(data []byte) ([]Package, error) {
	packages := []Package{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "***") {
			continue
		}
		name, versions, ok := strings.Cut(line, " (")
		if !ok || !strings.HasSuffix(versions, ")") || name == "" {
			continue
		}
		for _, version := range strings.Split(strings.TrimSuffix(versions, ")"), ", ") {
			// Gem may append platform or default metadata after the version.
			version = strings.TrimSpace(strings.TrimSuffix(version, " default"))
			if version != "" {
				packages = append(packages, Package{Manager: "gem", Name: name, Version: version, Scope: "local"})
			}
		}
	}
	return packages, scanner.Err()
}

func parseComposer(data []byte) ([]Package, error) {
	var v struct {
		Installed []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"installed"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	packages := make([]Package, 0, len(v.Installed))
	for _, item := range v.Installed {
		if item.Name != "" {
			packages = append(packages, Package{Manager: "composer", Name: item.Name, Version: item.Version, Scope: "global"})
		}
	}
	return packages, nil
}

// parsePNPM reads pnpm's global list, an array of project objects.
func parsePNPM(data []byte) ([]Package, error) {
	var roots []struct {
		Dependencies map[string]struct {
			Version string `json:"version"`
		} `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &roots); err != nil {
		return nil, err
	}
	packages := []Package{}
	for _, root := range roots {
		for name, dep := range root.Dependencies {
			packages = append(packages, Package{Manager: "pnpm", Name: name, Version: dep.Version, Scope: "global"})
		}
	}
	return packages, nil
}

// parseYarnClassic reads newline-delimited JSON from Yarn 1.x. Yarn Berry
// removed `yarn global`; that command fails and is reported as a warning.
func parseYarnClassic(data []byte) ([]Package, error) {
	packages := []Package{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		var line struct {
			Type string `json:"type"`
			Data struct {
				Head []string   `json:"head"`
				Body [][]string `json:"body"`
			} `json:"data"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			return nil, err
		}
		if line.Type != "table" {
			continue
		}
		for _, row := range line.Data.Body {
			if len(row) >= 2 && row[0] != "" {
				packages = append(packages, Package{Manager: "yarn", Name: row[0], Version: row[1], Scope: "global"})
			}
		}
	}
	return packages, scanner.Err()
}

func parseBrewFormula(data []byte) ([]Package, error) { return parseBrew(data, "brew-formula") }
func parseBrewCask(data []byte) ([]Package, error)    { return parseBrew(data, "brew-cask") }
func parseBrew(data []byte, manager string) ([]Package, error) {
	packages := []Package{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		if len(fields) < 2 || !validPackageName(fields[0]) {
			return nil, fmt.Errorf("unrecognized Homebrew entry: %q", scanner.Text())
		}
		packages = append(packages, Package{Manager: manager, Name: fields[0], Version: strings.Join(fields[1:], ", "), Scope: "global"})
	}
	return packages, scanner.Err()
}

// parseUVTools reads the text format of `uv tool list`. Executable names on
// indented `- command` lines are not packages and are deliberately ignored.
func parseUVTools(data []byte) ([]Package, error) {
	packages := []Package{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "-") {
			continue
		}
		if line == "No tools installed" {
			continue
		}
		name, version, ok := strings.Cut(line, " v")
		if !ok || !validPackageName(name) || strings.TrimSpace(version) == "" {
			return nil, fmt.Errorf("unrecognized uv tool entry: %q", line)
		}
		packages = append(packages, Package{Manager: "uv", Name: name, Version: strings.TrimSpace(version), Scope: "isolated"})
	}
	return packages, scanner.Err()
}

// parseDotnetTools reads the tabular output of `dotnet tool list --global`.
func parseDotnetTools(data []byte) ([]Package, error) {
	packages := []Package{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 || strings.EqualFold(fields[0], "Package") || strings.HasPrefix(fields[0], "-") {
			continue
		}
		packages = append(packages, Package{Manager: "dotnet", Name: fields[0], Version: fields[1], Scope: "global"})
	}
	return packages, scanner.Err()
}

// parseDartGlobal reads one activated package and version per line.
func parseDartGlobal(data []byte) ([]Package, error) {
	packages := []Package{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		if len(fields) < 2 || fields[0] == "" || fields[1] == "" {
			return nil, fmt.Errorf("unrecognized dart pub global entry: %q", scanner.Text())
		}
		packages = append(packages, Package{Manager: "dart", Name: fields[0], Version: fields[1], Scope: "global"})
	}
	return packages, scanner.Err()
}

// parseBunGlobal reads the direct-dependency tree from `bun pm ls -g`.
func parseBunGlobal(data []byte) ([]Package, error) {
	packages := []Package{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "├── ") && !strings.HasPrefix(line, "└── ") {
			continue // heading with global installation path
		}
		entry := strings.TrimPrefix(strings.TrimPrefix(line, "├── "), "└── ")
		at := strings.LastIndexByte(entry, '@')
		if at <= 0 || at == len(entry)-1 || !validPackageName(entry[:at]) {
			return nil, fmt.Errorf("unrecognized Bun package entry: %q", line)
		}
		packages = append(packages, Package{Manager: "bun", Name: entry[:at], Version: entry[at+1:], Scope: "global"})
	}
	return packages, scanner.Err()
}
