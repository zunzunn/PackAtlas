// Package roots stores directories that PackAtlas should scan.
package roots

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
)

// Store persists a root list at Path. Use Default for the user's normal store.
type Store struct{ Path string }

// Default returns the user's PackAtlas root registry.
func Default() (Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Store{}, err
	}
	return Store{Path: filepath.Join(dir, "packatlas", "roots.json")}, nil
}

// Add registers an existing directory in the default store.
func Add(path string) error {
	store, err := Default()
	if err != nil {
		return err
	}
	return store.Add(path)
}

// Remove unregisters a directory from the default store.
func Remove(path string) error {
	store, err := Default()
	if err != nil {
		return err
	}
	return store.Remove(path)
}

// List returns all registered directories in the default store.
func List() ([]string, error) {
	store, err := Default()
	if err != nil {
		return nil, err
	}
	return store.List()
}

func canonical(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("root is not a directory")
	}
	return filepath.Clean(path), nil
}

// Add registers an existing directory. Duplicate paths are ignored.
func (s Store) Add(path string) error {
	path, err := canonical(path)
	if err != nil {
		return err
	}
	list, err := s.List()
	if err != nil {
		return err
	}
	for _, current := range list {
		if current == path {
			return nil
		}
	}
	return s.write(append(list, path))
}

// Remove unregisters a path. Missing paths are ignored, including paths no
// longer present on disk.
func (s Store) Remove(path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if resolved, resolveErr := filepath.EvalSymlinks(path); resolveErr == nil {
		path = resolved
	}
	path = filepath.Clean(path)
	list, err := s.List()
	if err != nil {
		return err
	}
	var next []string
	for _, current := range list {
		if current != path {
			next = append(next, current)
		}
	}
	if len(next) == len(list) {
		return nil
	}
	return s.write(next)
}

// List returns deduplicated roots in lexical order. Paths remain listed if a
// directory is subsequently moved or deleted, so users can remove stale roots.
func (s Store) List() ([]string, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var paths []string
	if err := json.Unmarshal(data, &paths); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	out := []string{}
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			return nil, errors.New("root registry contains relative path")
		}
		path = filepath.Clean(path)
		if !seen[path] {
			seen[path] = true
			out = append(out, path)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (s Store) write(paths []string) error {
	sort.Strings(paths)
	data, err := json.MarshalIndent(paths, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".roots-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.Path)
}
