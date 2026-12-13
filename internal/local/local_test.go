package local

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/zunzunn/PackAtlas/internal/scan"
)

func TestListNPMAndPython(t *testing.T) {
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
	write("web/node_modules/react/package.json", `{"name":"react","version":"19.0.0"}`)
	write("web/node_modules/@types/node/package.json", `{"name":"@types/node","version":"22.0.0"}`)
	write("api/.venv/lib/python3.13/site-packages/requests-2.32.dist-info/METADATA", "Metadata-Version: 2.3\nName: requests\nVersion: 2.32\n\nDescription\n")
	projects := []scan.Project{{Path: "web", Ecosystem: "npm"}, {Path: "api", Ecosystem: "python"}, {Path: "api", Ecosystem: "python"}}
	got, err := List(projects, root)
	if err != nil {
		t.Fatal(err)
	}
	want := []Package{
		{Project: "api", Ecosystem: "python", Name: "requests", Version: "2.32"},
		{Project: "web", Ecosystem: "npm", Name: "@types/node", Version: "22.0.0"},
		{Project: "web", Ecosystem: "npm", Name: "react", Version: "19.0.0"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("packages: %#v", got)
	}
}

func TestListSkipsSymlinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(outside, "pkg"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "pkg", "package.json"), []byte(`{"name":"bad","version":"1"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "web", "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "pkg"), filepath.Join(root, "web", "node_modules", "linked")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	got, err := List([]scan.Project{{Path: "web", Ecosystem: "npm"}}, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("symlink package included: %#v", got)
	}
}

func TestListAllowsPnpmPackageLinkInsideNodeModules(t *testing.T) {
	root := t.TempDir()
	modules := filepath.Join(root, "web", "node_modules")
	store := filepath.Join(modules, ".pnpm", "react@19.0.0", "node_modules", "react")
	if err := os.MkdirAll(store, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store, "package.json"), []byte(`{"name":"react","version":"19.0.0"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(store, filepath.Join(modules, "react")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	got, err := List([]scan.Project{{Path: "web", Ecosystem: "npm"}}, root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []Package{{Project: "web", Ecosystem: "npm", Name: "react", Version: "19.0.0"}}) {
		t.Fatalf("packages=%#v", got)
	}
}

func TestListSkipsSymlinkedInstallDirectory(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(outside, "pkg"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "pkg", "package.json"), []byte(`{"name":"bad","version":"1"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "web"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "web", "node_modules")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	got, err := List([]scan.Project{{Path: "web", Ecosystem: "npm"}}, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("symlinked install directory included: %#v", got)
	}
}

func TestRejectsPathEscape(t *testing.T) {
	_, err := List([]scan.Project{{Path: "../other", Ecosystem: "npm"}}, t.TempDir())
	if err == nil {
		t.Fatal("expected path escape error")
	}
}
