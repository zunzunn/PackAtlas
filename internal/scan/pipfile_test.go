package scan

import (
	"sort"
	"testing"
)

func TestParsePipfilePackages(t *testing.T) {
	deps, err := parsePipfile([]byte(`[packages]
requests = "~=2.32"
my-package = {git = "https://example.com/repo.git"}
[dev-packages]
pytest = "*"
`))
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(deps, func(i, j int) bool { return deps[i].Name < deps[j].Name })
	if len(deps) != 3 || deps[0].Name != "my-package" || deps[0].Version != "" || deps[1].Name != "pytest" || deps[2].Name != "requests" || deps[2].Version != "~=2.32" {
		t.Fatalf("deps=%#v", deps)
	}
}
