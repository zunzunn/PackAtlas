package inventory

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

type fakeRunner struct {
	results  map[string][]byte
	failures map[string]error
}

type slowRunner struct{}

type partialNPMRunner struct{}

func (partialNPMRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	if name == "npm" {
		return []byte(`{"dependencies":{"typescript":{"version":"5.0.0"}}}`), errors.New("exit status 1")
	}
	return nil, errors.New("not installed")
}

func TestListKeepsNPMResultsOnNonzeroExit(t *testing.T) {
	got := Inspector{Runner: partialNPMRunner{}}.List(context.Background())
	if len(got.Packages) != 1 || got.Packages[0].Name != "typescript" {
		t.Fatalf("packages=%#v", got.Packages)
	}
	if len(got.Warnings) == 0 || got.Warnings[0].Manager != "npm" || !strings.Contains(got.Warnings[0].Message, "incomplete") {
		t.Fatalf("warnings=%#v", got.Warnings)
	}
}

func (slowRunner) Run(ctx context.Context, _ string, _ ...string) ([]byte, error) {
	select {
	case <-time.After(100 * time.Millisecond):
		return nil, errors.New("unavailable")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestListRunsProbesConcurrently(t *testing.T) {
	start := time.Now()
	Inspector{Runner: slowRunner{}, Timeout: time.Second}.List(context.Background())
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("independent probes took %v; expected concurrent discovery", elapsed)
	}
}

func (f fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	key := name + " " + strings.Join(args, " ")
	if err := f.failures[key]; err != nil {
		return nil, err
	}
	output, ok := f.results[key]
	if !ok {
		return nil, errors.New("not installed")
	}
	return output, nil
}

func TestParsers(t *testing.T) {
	cases := []struct {
		name  string
		parse func([]byte) ([]Package, error)
		input string
		want  Package
	}{
		{"npm", parseNPM, `{"dependencies":{"@scope/cli":{"version":"1.2.3"}}}`, Package{Manager: "npm", Name: "@scope/cli", Version: "1.2.3", Scope: "global"}},
		{"pip", parsePIP, `[{"name":"requests","version":"2.32.0"}]`, Package{Manager: "pip", Name: "requests", Version: "2.32.0", Scope: "python3"}},
		{"pipx", parsePIPX, `{"venvs":{"black":{"metadata":{"main_package":{"package":"black","package_version":"25.1"}}}}}`, Package{Manager: "pipx", Name: "black", Version: "25.1", Scope: "isolated"}},
		{"uv", parseUVTools, "black v26.3.1\n- black\n- blackd\n", Package{Manager: "uv", Name: "black", Version: "26.3.1", Scope: "isolated"}},
		{"dotnet", parseDotnetTools, "Package Id          Version      Commands\n-----------------------------------------\ndotnet-ef           9.0.0        dotnet-ef\n", Package{Manager: "dotnet", Name: "dotnet-ef", Version: "9.0.0", Scope: "global"}},
		{"dart", parseDartGlobal, "pp_tool 1.0.3\n", Package{Manager: "dart", Name: "pp_tool", Version: "1.0.3", Scope: "global"}},
		{"bun", parseBunGlobal, "/home/me/.bun/install/global node_modules (1 installed)\n└── @types/node@22.0.0\n", Package{Manager: "bun", Name: "@types/node", Version: "22.0.0", Scope: "global"}},
		{"cargo", parseCargo, "ripgrep v14.1.0:\n    rg\n", Package{Manager: "cargo", Name: "ripgrep", Version: "14.1.0", Scope: "global"}},
		{"gem", parseGem, "rake (13.2.1)\n", Package{Manager: "gem", Name: "rake", Version: "13.2.1", Scope: "local"}},
		{"composer", parseComposer, `{"installed":[{"name":"phpunit/phpunit","version":"11.0"}]}`, Package{Manager: "composer", Name: "phpunit/phpunit", Version: "11.0", Scope: "global"}},
		{"pnpm", parsePNPM, `[{"dependencies":{"@scope/cli":{"version":"3.0"}}}]`, Package{Manager: "pnpm", Name: "@scope/cli", Version: "3.0", Scope: "global"}},
		{"yarn", parseYarnClassic, "{\"type\":\"table\",\"data\":{\"head\":[\"Package\",\"Version\"],\"body\":[[\"typescript\",\"5.0\"]]}}\n", Package{Manager: "yarn", Name: "typescript", Version: "5.0", Scope: "global"}},
		{"brew-formula", parseBrewFormula, "ripgrep 14.1.1\n", Package{Manager: "brew-formula", Name: "ripgrep", Version: "14.1.1", Scope: "global"}},
		{"brew-cask", parseBrewCask, "visual-studio-code 1.99.0\n", Package{Manager: "brew-cask", Name: "visual-studio-code", Version: "1.99.0", Scope: "global"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.parse([]byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0] != tc.want {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestListPartialResultsAndOrder(t *testing.T) {
	runner := fakeRunner{results: map[string][]byte{
		"npm list --global --depth=0 --json": []byte(`{"dependencies":{"zulu":{"version":"2"},"alpha":{"version":"1"}}}`),
		"python3 -m pip list --format=json":  []byte(`[{"name":"requests","version":"2"}]`),
		"cargo install --list":               []byte("ripgrep v14.1.0:\n    rg\n"),
	}}
	got := Inspector{Runner: runner, Timeout: time.Second}.List(context.Background())
	if len(got.Packages) != 4 {
		t.Fatalf("packages: %#v", got.Packages)
	}
	if len(got.Warnings) != 11 || got.Warnings[0].Manager != "pipx" {
		t.Fatalf("warnings: %#v", got.Warnings)
	}
	names := []string{}
	for _, p := range got.Packages {
		names = append(names, p.Name)
	}
	if !reflect.DeepEqual(names, []string{"ripgrep", "alpha", "zulu", "requests"}) {
		t.Fatalf("order: %#v", names)
	}
}

func TestPlanRemoval(t *testing.T) {
	pkg := Package{Manager: "npm", Name: "typescript", Version: "5"}
	used, err := PlanRemoval(pkg, []Usage{{Ecosystem: "npm", Name: "typescript", Project: "/work/a"}, {Ecosystem: "python", Name: "typescript", Project: "/work/b"}})
	if err != nil {
		t.Fatal(err)
	}
	if used.SafeToSuggest || !reflect.DeepEqual(used.UsedBy, []string{"/work/a"}) {
		t.Fatalf("used plan: %#v", used)
	}
	if !reflect.DeepEqual(used.Command, []string{"npm", "uninstall", "--global", "--", "typescript"}) {
		t.Fatalf("command: %#v", used.Command)
	}
	unused, err := PlanRemoval(pkg, nil)
	if err != nil || !unused.SafeToSuggest {
		t.Fatalf("unused plan: %#v, %v", unused, err)
	}
}

func TestPlanRemovalNormalizesPythonPackageNames(t *testing.T) {
	plan, err := PlanRemoval(Package{Manager: "pip", Name: "my-pkg"}, []Usage{{Ecosystem: "python", Name: "my_pkg", Project: "demo"}})
	if err != nil {
		t.Fatal(err)
	}
	if plan.SafeToSuggest || !reflect.DeepEqual(plan.UsedBy, []string{"demo"}) {
		t.Fatalf("plan=%#v", plan)
	}
}

func TestUVToolRemovalPlan(t *testing.T) {
	plan, err := PlanRemoval(Package{Manager: "uv", Name: "my_pkg"}, []Usage{{Ecosystem: "python", Name: "my-pkg", Project: "demo"}})
	if err != nil || plan.SafeToSuggest || !reflect.DeepEqual(plan.Command, []string{"uv", "tool", "uninstall", "my_pkg"}) {
		t.Fatalf("plan=%#v, err=%v", plan, err)
	}
}

func TestDotnetToolRemovalPlan(t *testing.T) {
	plan, err := PlanRemoval(Package{Manager: "dotnet", Name: "dotnet-ef"}, []Usage{{Ecosystem: "nuget", Name: "dotnet-ef", Project: "demo"}})
	if err != nil || plan.SafeToSuggest || !reflect.DeepEqual(plan.Command, []string{"dotnet", "tool", "uninstall", "--global", "dotnet-ef"}) {
		t.Fatalf("plan=%#v, err=%v", plan, err)
	}
}

func TestDartGlobalRemovalPlan(t *testing.T) {
	plan, err := PlanRemoval(Package{Manager: "dart", Name: "melos"}, []Usage{{Ecosystem: "dart", Name: "melos", Project: "demo"}})
	if err != nil || plan.SafeToSuggest || !reflect.DeepEqual(plan.Command, []string{"dart", "pub", "global", "deactivate", "melos"}) {
		t.Fatalf("plan=%#v, err=%v", plan, err)
	}
}

func TestBunGlobalRemovalPlan(t *testing.T) {
	plan, err := PlanRemoval(Package{Manager: "bun", Name: "typescript"}, []Usage{{Ecosystem: "npm", Name: "typescript", Project: "demo"}})
	if err != nil || plan.SafeToSuggest || !reflect.DeepEqual(plan.Command, []string{"bun", "remove", "--global", "typescript"}) {
		t.Fatalf("plan=%#v, err=%v", plan, err)
	}
}

func TestBunGlobalRejectsMalformedTreeEntry(t *testing.T) {
	if _, err := parseBunGlobal([]byte("/global node_modules\n└── malformed\n")); err == nil {
		t.Fatal("expected malformed entry error")
	}
}

func TestUVToolRejectsUnrecognizedOutput(t *testing.T) {
	if _, err := parseUVTools([]byte("this is not uv output\n")); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestPlanRemovalRejectsUnsafeName(t *testing.T) {
	for _, name := range []string{"--prefix=/tmp", ".", "..", "/tmp/pkg", "foo\x1b[31m", "foo\nbar", "foo bar"} {
		_, err := PlanRemoval(Package{Manager: "npm", Name: name}, nil)
		if err == nil {
			t.Fatalf("expected invalid package name error for %q", name)
		}
	}
}

func TestPlanRemovalDeduplicatesReferences(t *testing.T) {
	plan, err := PlanRemoval(Package{Manager: "pip", Name: "requests"}, []Usage{
		{Ecosystem: "python", Name: "requests", Project: "z"},
		{Ecosystem: "python", Name: "requests", Project: "a"},
		{Ecosystem: "pip", Name: "requests", Project: "z"},
	})
	if err != nil || !reflect.DeepEqual(plan.UsedBy, []string{"a", "z"}) {
		t.Fatalf("plan=%#v, err=%v", plan, err)
	}
}

func TestMalformedHomebrewEntryIsWarning(t *testing.T) {
	runner := fakeRunner{results: map[string][]byte{
		"brew list --formula --versions": []byte("malformed\n"),
	}}
	got := Inspector{Runner: runner}.List(context.Background())
	found := false
	for _, warning := range got.Warnings {
		if warning.Manager == "brew-formula" && strings.Contains(warning.Message, "unrecognized Homebrew entry") {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings=%#v", got.Warnings)
	}
}

func TestCorePythonPackagingToolsAreNotSuggestedForRemoval(t *testing.T) {
	for _, name := range []string{"pip", "Setuptools", "wheel"} {
		plan, err := PlanRemoval(Package{Manager: "pip", Name: name}, nil)
		if err != nil || plan.SafeToSuggest || !strings.Contains(plan.Reason, "core Python") {
			t.Fatalf("name=%s plan=%#v err=%v", name, plan, err)
		}
	}
}

func TestHomebrewPlanMentionsDependents(t *testing.T) {
	plan, err := PlanRemoval(Package{Manager: "brew-formula", Name: "python@3.13"}, nil)
	if err != nil || !strings.Contains(plan.Reason, "Homebrew dependents") {
		t.Fatalf("plan=%#v err=%v", plan, err)
	}
}

func TestHomebrewParserMultipleVersions(t *testing.T) {
	got, err := parseBrewFormula([]byte("openssl@3 3.5.0 3.5.1\n"))
	if err != nil || len(got) != 1 || got[0].Version != "3.5.0, 3.5.1" {
		t.Fatalf("packages=%#v err=%v", got, err)
	}
}

func TestPipParserIgnoresEditableLocationField(t *testing.T) {
	got, err := parsePIP([]byte(`[{"name":"sample","version":"1.0","editable_project_location":"/work/sample"}]`))
	if err != nil || len(got) != 1 || got[0].Name != "sample" {
		t.Fatalf("packages=%#v err=%v", got, err)
	}
}
