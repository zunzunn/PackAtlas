// Package envs stores named, local environment variable profiles.
// Values are stored as plaintext in owner-readable files. Callers must not
// print values unless explicitly requested by the user.
package envs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

var (
	profileName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	ErrNotFound  = errors.New("environment profile not found")
)

// Store manages profiles in Dir. If Dir is empty, the user's configuration
// directory is used. Values are local plaintext; use filesystem encryption
// for protection at rest.
type Store struct{ Dir string }

func DefaultDir() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "packatlas", "envs"), nil
}

func (s Store) dir() (string, error) {
	if s.Dir != "" {
		return s.Dir, nil
	}
	return DefaultDir()
}

func validateProfile(name string) error {
	if !profileName.MatchString(name) || name == "." || name == ".." {
		return fmt.Errorf("invalid profile name %q", name)
	}
	return nil
}

func validateKey(key string) error {
	if !variableName.MatchString(key) {
		return fmt.Errorf("invalid environment variable name %q", key)
	}
	return nil
}

func validateValue(value string) error {
	if strings.IndexByte(value, 0) >= 0 {
		return fmt.Errorf("environment variable value contains a NUL byte")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("environment variable value is not valid UTF-8")
	}
	return nil
}

func (s Store) path(name string) (string, error) {
	if err := validateProfile(name); err != nil {
		return "", err
	}
	dir, err := s.dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name+".json"), nil
}

func (s Store) read(name string) (map[string]string, error) {
	path, err := s.path(name)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("profile is not a regular file")
	}
	if info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("profile file permissions are too broad; expected 0600")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("profile contains invalid UTF-8")
	}
	var values map[string]string
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("invalid profile: %w", err)
	}
	if values == nil {
		values = map[string]string{}
	}
	for key, value := range values {
		if err := validateKey(key); err != nil {
			return nil, err
		}
		if err := validateValue(value); err != nil {
			return nil, fmt.Errorf("invalid value for %s: %w", key, err)
		}
	}
	return values, nil
}

// Create adds an empty profile and fails if it already exists.
func (s Store) Create(name string) error {
	path, err := s.path(name)
	if err != nil {
		return err
	}
	if err := ensureDir(filepath.Dir(path)); err != nil {
		return err
	}
	// Publish only a complete, synced file. A failed write must never leave a
	// half-created profile that future commands mistake for valid state.
	return writePrivateFileExclusive(path, []byte("{}\n"))
}

// Names lists profile names without reading or displaying secret values.
func (s Store) Names() ([]string, error) {
	dir, err := s.dir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		if validateProfile(name) == nil {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

// Keys lists only variable names. Values are not returned.
func (s Store) Keys(name string) ([]string, error) {
	values, err := s.read(name)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys, nil
}

// Get returns one value. The caller controls whether it is displayed.
func (s Store) Get(name, key string) (string, bool, error) {
	if err := validateKey(key); err != nil {
		return "", false, err
	}
	values, err := s.read(name)
	if err != nil {
		return "", false, err
	}
	value, ok := values[key]
	return value, ok, nil
}

func (s Store) Set(name, key, value string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if err := validateValue(value); err != nil {
		return err
	}
	values, err := s.read(name)
	if err != nil {
		return err
	}
	values[key] = value
	return s.write(name, values)
}

func (s Store) Unset(name, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	values, err := s.read(name)
	if err != nil {
		return err
	}
	delete(values, key)
	return s.write(name, values)
}

func (s Store) Delete(name string) error {
	path, err := s.path(name)
	if err != nil {
		return err
	}
	if _, err := s.read(name); err != nil {
		return err
	}
	return os.Remove(path)
}

// Clone creates a new profile with the same values as an existing one.
// It never overwrites an existing destination profile.
func (s Store) Clone(source, destination string) error {
	values, err := s.read(source)
	if err != nil {
		return err
	}
	path, err := s.path(destination)
	if err != nil {
		return err
	}
	if err := ensureDir(filepath.Dir(path)); err != nil {
		return err
	}
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writePrivateFileExclusive(path, data)
}

// Rename changes a profile's name without replacing another profile.
// Both names are validated before any filesystem change.
func (s Store) Rename(oldName, newName string) error {
	oldPath, err := s.path(oldName)
	if err != nil {
		return err
	}
	newPath, err := s.path(newName)
	if err != nil {
		return err
	}
	if oldName == newName {
		return fmt.Errorf("source and destination names are the same")
	}
	if _, err := s.read(oldName); err != nil {
		return err
	}
	// Hard linking publishes the destination atomically and fails if it exists.
	// Removing the old name only after this succeeds preserves the source on error.
	if err := os.Link(oldPath, newPath); err != nil {
		return err
	}
	if err := os.Remove(oldPath); err != nil {
		return fmt.Errorf("destination created but source could not be removed: %w", err)
	}
	return nil
}

func (s Store) write(name string, values map[string]string) error {
	path, err := s.path(name)
	if err != nil {
		return err
	}
	if err := ensureDir(filepath.Dir(path)); err != nil {
		return err
	}
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writePrivateFile(path, data)
}

func writePrivateFile(path string, data []byte) error {
	return writePrivateFileMode(path, data, false)
}

func writePrivateFileExclusive(path string, data []byte) error {
	return writePrivateFileMode(path, data, true)
}

func writePrivateFileMode(path string, data []byte, exclusive bool) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".packatlas-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if exclusive {
		// Linking a completed temporary file is an atomic no-clobber publish.
		return os.Link(tmp, path)
	}
	return os.Rename(tmp, path)
}

func ensureDir(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("profile path is not a directory")
	}
	if info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("profile directory permissions are too broad; expected 0700")
	}
	return nil
}
