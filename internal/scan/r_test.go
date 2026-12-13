package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRDescriptionFoldedDependencies(t *testing.T) {
	root := t.TempDir()
	data := `Package: example
Version: 0.1.0
Depends: R (>= 4.3), methods
Imports: dplyr (>= 1.1),
 ggplot2,
 R6 (>= 2.5)
Suggests: testthat (>= 3.0)
LinkingTo: Rcpp
Remotes: github::someone/extra
`
	if err := os.WriteFile(filepath.Join(root, "DESCRIPTION"), []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	projects, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Ecosystem != "r" || len(projects[0].Dependencies) != 6 {
		t.Fatalf("projects: %#v", projects)
	}
	want := map[string]string{"methods": "", "dplyr": ">= 1.1", "ggplot2": "", "R6": ">= 2.5", "testthat": ">= 3.0", "Rcpp": ""}
	for _, dep := range projects[0].Dependencies {
		version, ok := want[dep.Name]
		if !ok || dep.Version != version {
			t.Fatalf("unexpected R dependency: %#v", dep)
		}
	}
}
