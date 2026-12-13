package scan

import "testing"

func TestParseSetupCfgRequirements(t *testing.T) {
	deps, err := parseSetupCfg([]byte(`[metadata]
name = demo
[options]
install_requires =
    requests>=2
    pydantic>=2,<3
packages = find:
[options.extras_require]
dev =
    pytest>=8
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 3 || deps[0].Name != "requests" || deps[0].Group != "dependencies" || deps[1].Name != "pydantic" || deps[2].Name != "pytest" || deps[2].Group != "dev" {
		t.Fatalf("deps=%#v", deps)
	}
}
