package scan

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestScanFindsProjectsAndSkipsVendorDirectories(t *testing.T) {
	root := t.TempDir()
	write := func(path, content string) {
		t.Helper()
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("web/package.json", `{"dependencies":{"react":"^19.0.0"},"devDependencies":{"vite":"*"}}`)
	write("api/requirements.txt", "requests>=2.0\n# comment\n-r extra.txt\n")
	write("api/extra.txt", "httpx==0.27\n")
	write("web/node_modules/nope/package.json", `{"dependencies":{"bad":"1"}}`)
	projects, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 2 {
		t.Fatalf("got %d projects: %#v", len(projects), projects)
	}
	if projects[0].Manifest != "api/requirements.txt" || projects[1].Manifest != "web/package.json" {
		t.Fatalf("unexpected order: %#v", projects)
	}
	if got := projects[1].Dependencies; !reflect.DeepEqual(got, []Dependency{{Name: "react", Version: "^19.0.0", Direct: true, Group: "dependencies"}, {Name: "vite", Version: "*", Direct: true, Group: "devDependencies"}}) {
		t.Fatalf("deps: %#v", got)
	}
}

func TestParsers(t *testing.T) {
	cases := []struct{ name, input, want string }{
		{"go.mod", "module example.com/a\nrequire (\n github.com/a/b v1.2.3\n github.com/c/d v2.0.0 // indirect\n)\n", "github.com/a/b"},
		{"Cargo.toml", "[dependencies]\nserde = { version = \"1.0\", features = [\"derive\"] }\n", "serde"},
		{"Cargo.toml", "[dependencies.serde]\nversion = \"1.0\"\nfeatures = [\"derive\"]\n", "serde"},
		{"pyproject.toml", "[project]\ndependencies = [\"httpx>=0.27\", \"pydantic==2\"]\n", "httpx"},
		{"pyproject.toml", "[project]\ndependencies = [\"httpx>=0.27,<1\", \"pydantic==2\"]\n", "httpx"},
		{"Gemfile", "source 'https://rubygems.org'\ngem 'rails', '~> 8.0'\n", "rails"},
		{"composer.json", `{"require":{"php":"^8.2","monolog/monolog":"^3"}}`, "monolog/monolog"},
		{"pom.xml", `<project><dependencies><dependency><groupId>org.example</groupId><artifactId>lib</artifactId><version>1.0</version></dependency></dependencies></project>`, "org.example:lib"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			deps, err := parsers[tc.name].parse([]byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, dep := range deps {
				if dep.Name == tc.want {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing %s from %#v", tc.want, deps)
			}
		})
	}
}

func TestMalformedManifestIdentifiesPath(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte("{"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Scan(root)
	if err == nil || !strings.Contains(err.Error(), "package.json") {
		t.Fatalf("expected path in error, got %v", err)
	}
}

func TestNestedRequirementsStayWithRootManifest(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"requirements.txt": "-r deps/base.txt\nrequests>=2\n",
		"deps/base.txt":    "--requirement=more.txt\nhttpx==0.27\n",
		"deps/more.txt":    "pydantic>=2,<3\n",
	}
	for path, contents := range files {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	projects, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 {
		t.Fatalf("expected one project, got %#v", projects)
	}
	if len(projects[0].Dependencies) != 3 {
		t.Fatalf("nested dependencies: %#v", projects[0].Dependencies)
	}
}

func TestRequirementsIncludeSafety(t *testing.T) {
	for _, tc := range []struct {
		name, main, extra string
		symlink           bool
	}{
		{"cycle", "-r nested.txt\n", "-r requirements.txt\n", false},
		{"escape", "-r ../outside.txt\n", "", false},
		{"symlink", "-r nested.txt\n", "requests==2\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "requirements.txt"), []byte(tc.main), 0644); err != nil {
				t.Fatal(err)
			}
			if tc.symlink {
				outside := filepath.Join(t.TempDir(), "extra.txt")
				if err := os.WriteFile(outside, []byte(tc.extra), 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(outside, filepath.Join(root, "nested.txt")); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			} else if tc.extra != "" {
				if err := os.WriteFile(filepath.Join(root, "nested.txt"), []byte(tc.extra), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Scan(root); err == nil {
				t.Fatal("expected unsafe include error")
			}
		})
	}
}

func TestScanAcceptsSymlinkedRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"dependencies":{"react":"19"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "linked-project")
	if err := os.Symlink(root, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	projects, err := Scan(link)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Manifest != "package.json" {
		t.Fatalf("projects=%#v", projects)
	}
}

func TestScanReadsRequirementsIn(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "requirements.in"), []byte("requests>=2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	projects, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Manifest != "requirements.in" || len(projects[0].Dependencies) != 1 || projects[0].Dependencies[0].Name != "requests" {
		t.Fatalf("projects=%#v", projects)
	}
}
