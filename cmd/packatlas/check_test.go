package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zunzunn/PackAtlas/internal/local"
	"github.com/zunzunn/PackAtlas/internal/scan"
)

func TestCheckInstallationsRequiredOptionalAndPresent(t *testing.T) {
	projects := []scan.Project{{Path: ".", Manifest: "package.json", Ecosystem: "npm", Dependencies: []scan.Dependency{
		{Name: "react", Direct: true, Group: "dependencies"},
		{Name: "vite", Direct: true, Group: "devDependencies"},
		{Name: "typescript", Direct: true, Group: "dependencies"},
	}}}
	packages := []local.Package{{Project: ".", Ecosystem: "npm", Name: "react", Version: "19"}}
	result := checkInstallations(t.TempDir(), projects, packages)
	if result.Present != 1 || result.Missing != 1 || result.OptionalMissing != 1 || result.Unverified != 0 {
		t.Fatalf("result=%#v", result)
	}
}

func TestCheckInstallationsYarnPnPIsUnverified(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".pnp.cjs"), []byte(""), 0600); err != nil {
		t.Fatal(err)
	}
	projects := []scan.Project{{Path: ".", Manifest: "package.json", Ecosystem: "npm", Dependencies: []scan.Dependency{{Name: "react", Direct: true, Group: "dependencies"}}}}
	result := checkInstallations(root, projects, nil)
	if result.Missing != 0 || result.Unverified != 1 {
		t.Fatalf("result=%#v", result)
	}
}
