package canopy

import "testing"

func TestRejectMalformedScriptResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"extra JSON", `{"command":"run","version":1,"status":"completed","checks":[]} {}`},
		{"wrong command", `{"command":"validate","version":1,"status":"valid"}`},
		{"wrong version", `{"command":"run","version":2,"status":"completed","checks":[]}`},
		{"unknown field", `{"command":"run","version":1,"status":"completed","checks":[],"extra":true}`},
		{"missing checks", `{"command":"run","version":1,"status":"completed"}`},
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
