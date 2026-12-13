// Package space measures project-local dependency directories without changing them.
package space

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/zunzunn/PackAtlas/internal/scan"
)

type Entry struct {
	Project   string `json:"project"`
	Ecosystem string `json:"ecosystem"`
	Kind      string `json:"kind"`
	Path      string `json:"path"`
	Bytes     int64  `json:"bytes"`
	Files     int64  `json:"files"`
}

func Scan(projects []scan.Project, root string) ([]Entry, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	var out []Entry
	for _, project := range projects {
		var dirs []string
		switch project.Ecosystem {
		case "npm":
			dirs = []string{"node_modules"}
		case "python":
			dirs = []string{".venv", "venv"}
		case "php":
			dirs = []string{"vendor"}
		case "rust":
			dirs = []string{"target"}
		default:
			continue
		}
		projectPath := project.Path
		if !filepath.IsAbs(projectPath) {
			projectPath = filepath.Join(root, projectPath)
		}
		for _, kind := range dirs {
			path := filepath.Join(projectPath, kind)
			if _, ok := seen[path]; ok {
				continue
			}
			seen[path] = struct{}{}
			info, err := os.Lstat(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				continue
			}
			entry := Entry{Project: project.Path, Ecosystem: project.Ecosystem, Kind: kind, Path: path}
			err = filepath.WalkDir(path, func(child string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if d.Type()&os.ModeSymlink != 0 {
					return nil
				}
				if d.IsDir() {
					return nil
				}
				info, err := d.Info()
				if err != nil {
					return err
				}
				if info.Mode().IsRegular() {
					entry.Bytes += info.Size()
					entry.Files++
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
			out = append(out, entry)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}
