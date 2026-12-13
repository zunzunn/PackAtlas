package scan

import "testing"

func TestDenoJSONCImports(t *testing.T) {
	data := []byte(`{
		// URL in a string must survive comment removal
		"imports": {
			"react": "npm:react@19.0.0",
			"@std/path": "jsr:@std/path@^1.0.0",
			"local": "./local.ts",
			"remote": "https://example.com/mod.ts",
		},
		"scopes": {"https://example.com/": {"lodash": "npm:lodash@4.17.21",},},
	}`)
	deps, err := parseDeno(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 3 {
		t.Fatalf("expected package imports only: %#v", deps)
	}
	want := map[string]string{"react": "19.0.0", "@std/path": "^1.0.0", "lodash": "4.17.21"}
	for _, dep := range deps {
		if want[dep.Name] != dep.Version {
			t.Fatalf("unexpected dependency: %#v", dep)
		}
	}
}

func TestDenoRejectsMalformedJSONC(t *testing.T) {
	if _, err := parseDeno([]byte(`{"imports": {"a": }}`)); err == nil {
		t.Fatal("expected parse error")
	}
}
