package canopy

import (
	"strings"
	"testing"
)

func TestRejectMalformedScriptResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"extra JSON", `{"command":"run","version":1,"status":"completed","checks":[]} {}`},
		{"wrong command", `{"command":"validate","version":1,"status":"valid"}`},
		{"wrong version", `{"command":"run","version":2,"status":"completed","checks":[]}`},
		{"unknown field", `{"command":"run","version":1,"status":"completed","checks":[],"extra":true}`},
		{"wrong field case", `{"COMMAND":"run","version":1,"status":"completed","checks":[]}`},
		{"missing checks", `{"command":"run","version":1,"status":"completed"}`},
		{"null reports", `{"command":"run","version":1,"status":"completed","checks":[],"reports":null}`},
		{"null issues", `{"command":"run","version":1,"status":"completed","checks":[],"issues":null}`},
		{"null checks on invalid response", `{"command":"run","version":1,"status":"invalid","issues":[{"field":"/values/key","code":"required","message":"Set the key"}],"checks":null}`},
		{"missing failure message", `{"command":"run","version":1,"status":"completed","checks":[{"test":"check","action":"fail"}]}`},
		{"column without line", `{"command":"run","version":1,"status":"completed","checks":[{"test":"check","action":"pass","location":{"file":"a","column":2}}]}`},
		{"unsupported issue code", `{"command":"run","version":1,"status":"invalid","issues":[{"field":"/values/key","code":"typo","message":"Fix the key"}]}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := readScriptResponse([]byte(test.body), "run", 1); err == nil {
				t.Fatal("expected a protocol error")
			}
		})
	}
}

func TestRejectMalformedHelpResponses(t *testing.T) {
	const header = `{"command":"help","version":1,"description":"fixture","fields":`
	tests := []struct {
		body, want string
	}{
		{`[]`, "JSON response object"},
		{`{"command":"help","version":1,"description":"fixture"}`, "requires command help"},
		{header + `[{"name":"field","type":"object","required":false,"description":"fixture"}]}`, "invalid help field"},
		{header + `[{"name":"field","type":"number","required":false,"description":"fixture","default":null}]}`, "does not match number"},
		{header + `[{"name":"field","type":"string","required":false,"description":"fixture","default":[]}]}`, "does not match string"},
		{header + `[{"name":"field","type":"string[]","required":false,"description":"fixture","examples":[[123]]}]}`, "does not match string[]"},
	}
	for _, test := range tests {
		t.Run(test.want, func(t *testing.T) {
			if _, err := readHelp([]byte(test.body)); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("readHelp error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestValidationIssueContract(t *testing.T) {
	tests := []struct {
		issue    validationIssue
		reported int64
		want     string
	}{
		{validationIssue{Field: "/values/name~2", Code: "required", Message: "Set the name"}, 1, "JSON Pointer"},
		{validationIssue{Field: "/values/name", Code: "required", Message: "Set the name", Migration: &migrationAdvice{}}, 1, "migration advice requires"},
		{validationIssue{Field: "/values/name", Code: "version_mismatch", Message: "Different version"}, 2, "differing versions and the /version field"},
		{validationIssue{Field: "/version", Code: "version_mismatch", Message: "Different version", Migration: &migrationAdvice{FromVersion: 2, ToVersion: 1, Instructions: "Change the pin"}}, 2, "migration advice requires"},
		{validationIssue{Field: "/values/name", Code: "required", Message: "Set the name"}, 2, "without a version mismatch issue"},
		{validationIssue{Field: "/values/name~1with~0escape", Code: "required", Message: "Set the name"}, 1, ""},
	}
	for _, test := range tests {
		t.Run(test.issue.Code+" "+test.want, func(t *testing.T) {
			err := validateIssues([]validationIssue{test.issue}, 1, test.reported)
			if test.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("validateIssues error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestRejectUnexpectedValidationPayloads(t *testing.T) {
	for _, body := range []string{
		`{"command":"validate","version":1,"status":"valid","checks":[]}`,
		`{"command":"validate","version":1,"status":"unknown"}`,
	} {
		if _, err := readScriptResponse([]byte(body), "validate", 1); err == nil {
			t.Fatalf("accepted %s", body)
		}
	}
}
