package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJuliaProjectDependenciesAndCompat(t *testing.T) {
	root := t.TempDir()
	data := `[deps]
DataFrames = "a93c6f00-e57d-5684-b7b6-d8193f3e46c0"
[weakdeps]
ChainRulesCore = "d360d2e6-b24c-11e9-a2a3-2f2a531a6dd2"
[extras]
Test = "8dfed614-e22c-5e08-85e1-65c5234f0b40"
[compat]
DataFrames = "1.6"
julia = "1.10"
`
	if err := os.WriteFile(filepath.Join(root, "Project.toml"), []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	projects, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Ecosystem != "julia" || len(projects[0].Dependencies) != 3 {
		t.Fatalf("projects: %#v", projects)
	}
	found := false
	for _, dep := range projects[0].Dependencies {
		if dep.Name == "DataFrames" {
			found = true
			if dep.Version != "1.6" || dep.Group != "deps" {
				t.Fatalf("incorrect Julia dependency: %#v", dep)
			}
		}
		if dep.Name == "julia" {
			t.Fatal("Julia runtime should not be a package")
		}
	}
	if !found {
		t.Fatal("missing DataFrames")
	}
}
