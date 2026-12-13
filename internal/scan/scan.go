// Package scan inventories declared dependencies in local project manifests.
// It never executes package managers or follows symlinks.
package scan

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Dependency is a dependency declared by a project. Version is the declaration,
// which may be a range or an empty string when no constraint is specified.
type Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Direct  bool   `json:"direct"`
	Group   string `json:"group,omitempty"`
}

// Project represents one manifest, with Path relative to the scan root.
type Project struct {
	Path         string       `json:"path"`
	Manifest     string       `json:"manifest"`
	Ecosystem    string       `json:"ecosystem"`
	Dependencies []Dependency `json:"dependencies"`
}

type parser struct {
	ecosystem string
	parse     func([]byte) ([]Dependency, error)
}

var parsers = map[string]parser{
	"package.json":     {"npm", parsePackageJSON},
	"pyproject.toml":   {"python", parsePyproject},
	"requirements.txt": {"python", parseRequirements},
	"requirements.in":  {"python", parseRequirements},
	"Pipfile":          {"python", parsePipfile},
	"setup.cfg":        {"python", parseSetupCfg},
	"go.mod":           {"go", parseGoMod},
	"Cargo.toml":       {"rust", parseCargo},
	"Gemfile":          {"ruby", parseGemfile},
	"composer.json":    {"php", parseComposer},
	"pom.xml":          {"maven", parsePom},
	"deno.json":        {"deno", parseDeno},
	"deno.jsonc":       {"deno", parseDeno},
	"pubspec.yaml":     {"dart", parsePubspec},
	"Project.toml":     {"julia", parseJuliaProject},
	"DESCRIPTION":      {"r", parseRDescription},
	"Package.swift":    {"swift", parseSwiftPackage},
	"build.gradle":     {"gradle", parseGradle},
	"build.gradle.kts": {"gradle", parseGradle},
	"vcpkg.json":       {"vcpkg", parseVcpkg},
	"conanfile.txt":    {"conan", parseConan},
}

func parserFor(name string) (parser, bool) {
	if p, ok := parsers[name]; ok {
		return p, true
	}
	if strings.HasSuffix(strings.ToLower(name), ".csproj") {
		return parser{"nuget", parseCSProj}, true
	}
	return parser{}, false
}

var skippedDirs = map[string]bool{
	".git": true, ".hg": true, ".svn": true, "node_modules": true,
	"vendor": true, "target": true, "dist": true, "build": true,
	".venv": true, "venv": true, "__pycache__": true, ".tox": true,
	".next": true, ".cache": true, ".packatlas": true,
	".gradle": true, ".idea": true, ".dart_tool": true, "Pods": true,
	"coverage": true, ".mypy_cache": true, ".pytest_cache": true,
	"obj": true, "bin": true,
	"vcpkg_installed": true,
}

// Scan walks root and reports supported manifest files in stable path order.
// Malformed supported manifests produce errors with their relative paths.
func Scan(root string) ([]Project, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("scan root is not a directory")
	}
	projects := []Project{}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			if path != root && skippedDirs[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		p, ok := parserFor(entry.Name())
		if !ok {
			return nil
		}
		var deps []Dependency
		if entry.Name() == "requirements.txt" || entry.Name() == "requirements.in" {
			deps, err = parseRequirementsFile(root, path)
		} else {
			var data []byte
			data, err = readManifest(path)
			if err == nil {
				deps, err = p.parse(data)
			}
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		if err != nil {
			return errors.New(filepath.ToSlash(rel) + ": " + err.Error())
		}
		sort.Slice(deps, func(i, j int) bool {
			if deps[i].Name != deps[j].Name {
				return strings.ToLower(deps[i].Name) < strings.ToLower(deps[j].Name)
			}
			return deps[i].Group < deps[j].Group
		})
		projects = append(projects, Project{Path: filepath.ToSlash(filepath.Dir(rel)), Manifest: filepath.ToSlash(rel), Ecosystem: p.ecosystem, Dependencies: deps})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(projects, func(i, j int) bool { return projects[i].Manifest < projects[j].Manifest })
	return projects, nil
}
