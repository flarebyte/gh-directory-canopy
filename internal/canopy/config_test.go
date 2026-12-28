package canopy

import (
	"encoding/json"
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
