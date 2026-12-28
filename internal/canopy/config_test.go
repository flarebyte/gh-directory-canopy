package canopy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestConfigPreservesScriptValues(t *testing.T) {
	const source = `
rules: [{
	name: "example"
	description: ""
	purpose: ""
	architecture_notes: ""
	responsibilities: []
	scripts: [{name: "check", path: "check.py", version: 1}]
	values: {
		threshold: 0.12345678901234567890123456789
		limit: 9223372036854775809
		enabled: true
		extensions: [".py", ".ts"]
		empty: []
		note: "fixture"
	}
}]
`
	cfg, err := parseConfig([]byte(source), configName)
	if err != nil {
		t.Fatal(err)
	}
	rule := cfg.Rules[0]
	request, err := json.Marshal(validateRequest{Command: "validate", Version: rule.Scripts[0].Version, Values: rule.Values})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"command":"validate","version":1,"values":{"empty":[],"enabled":true,"extensions":[".py",".ts"],"limit":9223372036854775809,"note":"fixture","threshold":0.12345678901234567890123456789}}`
	if string(request) != want {
		t.Fatalf("request = %s, want %s", request, want)
	}
	if rule.Scripts[0].Runtime != "python3" || cfg.ScriptTimeoutSeconds != 30 || cfg.DevOutput.Format != "text" {
		t.Fatalf("unexpected defaults: runtime=%q timeout=%d format=%q", rule.Scripts[0].Runtime, cfg.ScriptTimeoutSeconds, cfg.DevOutput.Format)
	}
}

func TestConfigRejectsInvalidRules(t *testing.T) {
	const valid = `{
	name: "files"
	description: ""
	purpose: ""
	architecture_notes: ""
	responsibilities: []
	scripts: [{name: "check", path: "check.py", version: 1}]
}`
	tests := []struct {
		name, source, want string
	}{
		{"unknown field", "rules: []\nunknown: true", "unknown"},
		{"duplicate rule", "rules: [" + valid + "," + valid + "]", `duplicate name "files"`},
		{"flag-like name", "rules: [" + strings.Replace(valid, `"files"`, `"--all"`, 1) + "]", `invalid name "--all"`},
		{"duplicate script", "rules: [" + strings.Replace(valid, "{name: \"check\", path: \"check.py\", version: 1}", "{name: \"check\", path: \"check.py\", version: 1}, {name: \"check\", path: \"other.py\", version: 1}", 1) + "]", `script: duplicate name "check"`},
		{"wrong dependency manager", "rules: [" + strings.Replace(valid, "version: 1", `version: 1, dependencies: {manager: "bun", root: "."}`, 1) + "]", "requires dependency manager uv"},
		{"invalid pattern", "rules: [" + valid + ` & {filters: {include: {names: ["["]}}}]`, "invalid pattern"},
		{"invalid prefix", "rules: [" + valid + ` & {filters: {exclude: {pathPrefixes: ["../outside/"]}}}]`, "invalid relative directory prefix"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseConfig([]byte(test.source), configName); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("parseConfig error = %v, want %q", err, test.want)
			}
		})
	}
}
