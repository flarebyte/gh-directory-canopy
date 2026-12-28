package canopy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

const maxVersion = 9007199254740991

type helpRequest struct {
	Command string `json:"command"`
}

type validateRequest struct {
	Command string         `json:"command"`
	Version int64          `json:"version"`
	Values  map[string]any `json:"values"`
}

type runRequest struct {
	validateRequest
	Rule  ruleMetadata `json:"rule"`
	Files []string     `json:"files"`
}

type responseHeader struct {
	Command string `json:"command"`
	Version int64  `json:"version"`
	Status  string `json:"status"`
}

type helpResponse struct {
	Command     string      `json:"command"`
	Version     int64       `json:"version"`
	Description *string     `json:"description"`
	Fields      []valueHelp `json:"fields"`
}

type valueHelp struct {
	Name          string            `json:"name"`
	Type          string            `json:"type"`
	Required      *bool             `json:"required"`
	Description   *string           `json:"description"`
	Constraints   []string          `json:"constraints,omitempty"`
	AllowedValues []json.RawMessage `json:"allowedValues,omitempty"`
	Default       json.RawMessage   `json:"default,omitempty"`
	Examples      []json.RawMessage `json:"examples,omitempty"`
}

type scriptResponse struct {
	responseHeader
	Issues  []validationIssue `json:"issues,omitempty"`
	Checks  []checkResult     `json:"checks,omitempty"`
	Reports []string          `json:"reports,omitempty"`
}

type validationIssue struct {
	Field     string           `json:"field"`
	Code      string           `json:"code"`
	Message   string           `json:"message"`
	Migration *migrationAdvice `json:"migration,omitempty"`
}

type migrationAdvice struct {
	FromVersion  int64  `json:"fromVersion"`
	ToVersion    int64  `json:"toVersion"`
	Instructions string `json:"instructions"`
}

type checkResult struct {
	Test     string         `json:"test"`
	Action   string         `json:"action"`
	Message  string         `json:"message,omitempty"`
	Location *checkLocation `json:"location,omitempty"`
}

type checkLocation struct {
	File   string `json:"file"`
	Line   *int   `json:"line,omitempty"`
	Column *int   `json:"column,omitempty"`
}

func readHelp(data []byte) (helpResponse, error) {
	var help helpResponse
	if err := decodeResponse(data, &help); err != nil {
		return help, err
	}
	if help.Command != "help" || !validVersion(help.Version) || help.Description == nil || help.Fields == nil {
		return help, fmt.Errorf("help response requires command help, version, description, and fields")
	}
	names := make(map[string]bool)
	for _, field := range help.Fields {
		if field.Name == "" || names[field.Name] || field.Required == nil || field.Description == nil || !knownValueType(field.Type) {
			return help, fmt.Errorf("invalid help field %q", field.Name)
		}
		names[field.Name] = true
		values := append(append([]json.RawMessage(nil), field.AllowedValues...), field.Examples...)
		if field.Default != nil {
			values = append(values, field.Default)
		}
		for _, value := range values {
			if !hasValueType(value, field.Type) {
				return help, fmt.Errorf("help field %q contains a value that does not match %s", field.Name, field.Type)
			}
		}
	}
	return help, nil
}

func knownValueType(name string) bool {
	switch name {
	case "string", "string[]", "number", "boolean":
		return true
	default:
		return false
	}
}

func hasValueType(raw json.RawMessage, expected string) bool {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if decoder.Decode(&value) != nil {
		return false
	}
	switch value := value.(type) {
	case string:
		return expected == "string"
	case bool:
		return expected == "boolean"
	case json.Number:
		return expected == "number"
	case []any:
		if expected != "string[]" {
			return false
		}
		for _, item := range value {
			if _, ok := item.(string); !ok {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func readScriptResponse(data []byte, command string, version int64) (scriptResponse, error) {
	var result scriptResponse
	if err := decodeResponse(data, &result); err != nil {
		return result, err
	}
	if err := validateResponseFields(data); err != nil {
		return result, err
	}
	if result.Command != command || !validVersion(result.Version) {
		return result, fmt.Errorf("expected command %q and a positive safe integer version in response", command)
	}
	switch {
	case result.Status == "invalid":
		if len(result.Issues) == 0 || result.Checks != nil {
			return result, fmt.Errorf("invalid response requires issues and cannot include checks")
		}
		return result, validateIssues(result.Issues, version, result.Version)
	case command == "validate" && result.Status == "valid":
		if result.Checks != nil || result.Issues != nil {
			return result, fmt.Errorf("valid response cannot include checks or issues")
		}
	case command == "run" && result.Status == "completed":
		if result.Checks == nil || result.Issues != nil {
			return result, fmt.Errorf("completed response requires checks and cannot include issues")
		}
		for _, check := range result.Checks {
			if err := validateCheck(check); err != nil {
				return result, err
			}
		}
	default:
		return result, fmt.Errorf("invalid response status %q for %s", result.Status, command)
	}
	if result.Version != version {
		return result, fmt.Errorf("configured version %d does not match response version %d", version, result.Version)
	}
	return result, nil
}

// Do not treat an explicit null as an omitted optional field or an empty array.
func validateResponseFields(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("invalid JSON response: %w", err)
	}
	for field, value := range fields {
		switch field {
		case "command", "version", "status":
		case "checks", "issues", "reports":
			if !bytes.HasPrefix(bytes.TrimSpace(value), []byte("[")) {
				return fmt.Errorf("response field %q must be an array", field)
			}
		default:
			return fmt.Errorf("unrecognized response field %q", field)
		}
	}
	return nil
}

func decodeResponse(data []byte, result any) error {
	if !utf8.Valid(data) || !json.Valid(data) {
		return fmt.Errorf("expected exactly one UTF-8 JSON response")
	}
	data = bytes.TrimSpace(data)
	if data[0] != '{' {
		return fmt.Errorf("expected a JSON response object")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(result); err != nil {
		return fmt.Errorf("invalid JSON response: %w", err)
	}
	return nil
}

func validVersion(version int64) bool {
	return version > 0 && version <= maxVersion
}

func validateIssues(issues []validationIssue, configured, reported int64) error {
	mismatch := false
	for _, issue := range issues {
		if !validPointer(issue.Field) || strings.TrimSpace(issue.Message) == "" {
			return fmt.Errorf("validation issue requires a JSON Pointer and message")
		}
		switch issue.Code {
		case "required", "invalid_type", "invalid_value":
			if issue.Migration != nil {
				return fmt.Errorf("migration advice requires a version mismatch")
			}
		case "version_mismatch":
			if issue.Field != "/version" || configured == reported {
				return fmt.Errorf("version mismatch requires differing versions and the /version field")
			}
			mismatch = true
			if advice := issue.Migration; advice != nil &&
				(advice.FromVersion != configured || advice.ToVersion != reported ||
					strings.TrimSpace(advice.Instructions) == "") {
				return fmt.Errorf("migration advice requires the configured and reported versions and instructions")
			}
		default:
			return fmt.Errorf("unrecognized validation issue code %q", issue.Code)
		}
	}
	if configured != reported && !mismatch {
		return fmt.Errorf("response version %d differs from configured version %d without a version mismatch issue", reported, configured)
	}
	return nil
}

func validPointer(pointer string) bool {
	return strings.HasPrefix(pointer, "/") &&
		!strings.Contains(strings.NewReplacer("~0", "", "~1", "").Replace(pointer), "~")
}

func validateCheck(check checkResult) error {
	if strings.TrimSpace(check.Test) == "" {
		return fmt.Errorf("check requires a test name")
	}
	switch check.Action {
	case "pass", "skip":
	case "fail":
		if strings.TrimSpace(check.Message) == "" {
			return fmt.Errorf("failed check %q requires a message", check.Test)
		}
	default:
		return fmt.Errorf("check %q has invalid action %q", check.Test, check.Action)
	}
	if loc := check.Location; loc != nil {
		if _, err := localProjectPath(loc.File, false); err != nil || loc.Line != nil && *loc.Line <= 0 ||
			loc.Column != nil && (loc.Line == nil || *loc.Column <= 0) {
			return fmt.Errorf("check %q has an invalid location", check.Test)
		}
	}
	return nil
}
