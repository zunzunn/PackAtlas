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
