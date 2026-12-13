package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/zunzunn/PackAtlas/internal/local"
	"github.com/zunzunn/PackAtlas/internal/scan"
)

func TestPlanLocalRemovalUsesProjectManager(t *testing.T) {
	dir := t.TempDir()
	projects := []scan.Project{{Path: ".", Ecosystem: "npm", Dependencies: []scan.Dependency{{Name: "react", Direct: true}}}}
	packages := []local.Package{{Project: ".", Ecosystem: "npm", Name: "react", Version: "19"}}
	command, err := planLocalRemoval(dir, "npm", "react", projects, packages)
	if err != nil || !reflect.DeepEqual(command, []string{"npm", "uninstall", "react"}) {
		t.Fatalf("command=%v err=%v", command, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pnpm-lock.yaml"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	command, err = planLocalRemoval(dir, "npm", "react", projects, packages)
	if err != nil || !reflect.DeepEqual(command, []string{"pnpm", "remove", "react"}) {
		t.Fatalf("command=%v err=%v", command, err)
	}
}

func TestPlanLocalRemovalRejectsTransitivePackage(t *testing.T) {
	_, err := planLocalRemoval(t.TempDir(), "npm", "leftpad", []scan.Project{{Path: ".", Ecosystem: "npm"}}, []local.Package{{Project: ".", Ecosystem: "npm", Name: "leftpad"}})
	if err == nil {
		t.Fatal("accepted undeclared transitive package")
	}
}

func TestPlanLocalComposerRemoval(t *testing.T) {
	projects := []scan.Project{{Path: ".", Ecosystem: "php", Dependencies: []scan.Dependency{{Name: "monolog/monolog", Direct: true}}}}
	packages := []local.Package{{Project: ".", Ecosystem: "php", Name: "monolog/monolog", Version: "3.8.0"}}
	command, err := planLocalRemoval(t.TempDir(), "php", "monolog/monolog", projects, packages)
	if err != nil || !reflect.DeepEqual(command, []string{"composer", "remove", "monolog/monolog"}) {
		t.Fatalf("command=%v err=%v", command, err)
	}
}
