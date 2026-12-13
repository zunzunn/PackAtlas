package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zunzunn/PackAtlas/internal/roots"
)

func TestScanAllDeduplicatesOverlappingRoots(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	workspace := filepath.Join(t.TempDir(), "workspace")
	project := filepath.Join(workspace, "app")
	if err := os.MkdirAll(project, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "package.json"), []byte(`{"dependencies":{"react":"19"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := roots.Add(workspace); err != nil {
		t.Fatal(err)
	}
	if err := roots.Add(project); err != nil {
		t.Fatal(err)
	}
	projects, err := scanProjects("--all")
	if err != nil {
		t.Fatal(err)
	}
	canonicalProject, err := filepath.EvalSymlinks(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Path != canonicalProject {
		t.Fatalf("projects=%#v", projects)
	}
}

func TestPythonNamesNormalizeForSearch(t *testing.T) {
	if !sameName("python", "my_pkg.name", "my-pkg-name") {
		t.Fatal("Python equivalent names did not match")
	}
	if sameName("npm", "my_pkg", "my-pkg") {
		t.Fatal("npm names should remain distinct")
	}
}

func TestScanArgsRejectsConflictingRoots(t *testing.T) {
	if _, _, err := scanArgs([]string{"--all", "/tmp"}); err == nil {
		t.Fatal("accepted both --all and a directory")
	}
	if _, _, err := scanArgs([]string{"/tmp", "--all"}); err == nil {
		t.Fatal("accepted both a directory and --all")
	}
}

func TestSubcommandHelp(t *testing.T) {
	if code := run([]string{"help", "scan"}); code != 0 {
		t.Fatalf("help scan exit=%d", code)
	}
	if code := run([]string{"scan", "--help"}); code != 0 {
		t.Fatalf("scan help exit=%d", code)
	}
	if code := run([]string{"help", "missing"}); code != 1 {
		t.Fatalf("unknown help exit=%d", code)
	}
}
