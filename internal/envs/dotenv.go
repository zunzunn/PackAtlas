package envs

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func NewStore(dir string) Store { return Store{Dir: dir} }

func (s Store) ListProfiles() ([]string, error) { return s.Names() }

// Render produces dotenv text in stable key order. It contains secret values;
// callers should write it only to a private file or to an explicit command.
func (s Store) Render(name string) (string, error) {
	values, err := s.read(name)
	if err != nil {
		return "", err
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out strings.Builder
	for _, key := range keys {
		out.WriteString(key)
		out.WriteByte('=')
		out.WriteString(strconv.Quote(values[key]))
		out.WriteByte('\n')
	}
	return out.String(), nil
}

// WriteDotenv exports a profile atomically to an owner-readable file. It
// refuses to overwrite an existing file unless overwrite is true.
func (s Store) WriteDotenv(name, target string, overwrite bool) error {
	content, err := s.Render(name)
	if err != nil {
		return err
	}
	if overwrite {
		return writePrivateFile(target, []byte(content))
	}
	return writePrivateFileExclusive(target, []byte(content))
}

// ImportDotenv reads simple dotenv assignments into a profile. When replace
// is false, existing keys are preserved. The file is parsed as data, never
// executed as shell code.
func (s Store) ImportDotenv(name, source string, replace bool) (int, error) {
	values, err := s.read(name)
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return 0, err
	}
	parsed, err := parseDotenv(string(data))
	if err != nil {
		return 0, err
	}
	count := 0
	for key, value := range parsed {
		if _, exists := values[key]; exists && !replace {
			continue
		}
		values[key] = value
		count++
	}
	if count == 0 {
		return 0, nil
	}
	if err := s.write(name, values); err != nil {
		return 0, err
	}
	return count, nil
}

func parseDotenv(data string) (map[string]string, error) {
	values := map[string]string{}
	scanner := bufio.NewScanner(strings.NewReader(data))
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		key, raw, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || validateKey(key) != nil {
			return nil, fmt.Errorf("invalid assignment on line %d", lineNumber)
		}
		raw = strings.TrimSpace(raw)
		if strings.HasPrefix(raw, "\"") {
			decoded, err := strconv.Unquote(raw)
			if err != nil {
				return nil, fmt.Errorf("invalid quoted value on line %d: %w", lineNumber, err)
			}
			values[key] = decoded
		} else if strings.HasPrefix(raw, "'") {
			if len(raw) < 2 || !strings.HasSuffix(raw, "'") {
				return nil, fmt.Errorf("invalid quoted value on line %d", lineNumber)
			}
			values[key] = raw[1 : len(raw)-1]
		} else {
			values[key] = raw
		}
		if err := validateValue(values[key]); err != nil {
			return nil, fmt.Errorf("invalid value on line %d: %w", lineNumber, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

// Missing returns variable names declared in an example dotenv file but
// absent from the profile. It does not inspect or return secret values.
func (s Store) Missing(name, examplePath string) ([]string, error) {
	values, err := s.read(name)
	if err != nil {
		return nil, err
	}
	expected, err := exampleKeys(examplePath)
	if err != nil {
		return nil, err
	}
	missing := make([]string, 0)
	for key := range expected {
		if _, exists := values[key]; !exists {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	return missing, nil
}

// Extra returns profile variable names that the example file does not
// declare. It never returns the corresponding values.
func (s Store) Extra(name, examplePath string) ([]string, error) {
	values, err := s.read(name)
	if err != nil {
		return nil, err
	}
	expected, err := exampleKeys(examplePath)
	if err != nil {
		return nil, err
	}
	extra := make([]string, 0)
	for key := range values {
		if _, exists := expected[key]; !exists {
			extra = append(extra, key)
		}
	}
	sort.Strings(extra)
	return extra, nil
}

func exampleKeys(examplePath string) (map[string]struct{}, error) {
	f, err := os.Open(examplePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	keys := map[string]struct{}{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, _, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if validateKey(key) != nil {
			continue
		}
		keys[key] = struct{}{}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return keys, nil
}
