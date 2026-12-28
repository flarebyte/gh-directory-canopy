package canopy

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type runReport struct {
	Status     string       `json:"status"`
	DurationMs int64        `json:"durationMs"`
	Tests      int          `json:"tests"`
	Failed     int          `json:"failed"`
	Skipped    int          `json:"skipped"`
	Errors     int          `json:"errors"`
	Invalid    int          `json:"invalid"`
	Rules      []ruleReport `json:"rules"`
}

type ruleReport struct {
	Name    string         `json:"name"`
	Scripts []scriptReport `json:"scripts"`
}

type scriptReport struct {
	Name    string            `json:"name"`
	Path    string            `json:"path"`
	Status  string            `json:"status"`
	Checks  *[]checkResult    `json:"checks,omitempty"`
	Version int64             `json:"version,omitempty"`
	Issues  []validationIssue `json:"issues,omitempty"`
	Error   string            `json:"error,omitempty"`
	Reports []string          `json:"reports,omitempty"`
}

func (report *runReport) record(script scriptReport) {
	switch script.Status {
	case "error":
		report.Errors++
	case "invalid":
		report.Invalid++
	}
	if script.Checks == nil {
		return
	}
	for _, check := range *script.Checks {
		report.Tests++
		switch check.Action {
		case "fail":
			report.Failed++
		case "skip":
			report.Skipped++
		}
	}
}

func (report runReport) exitCode() int {
	if report.Invalid != 0 {
		return 2
	}
	if report.Failed != 0 || report.Errors != 0 {
		return 1
	}
	return 0
}

func writeHelp(out io.Writer, help helpResponse, format string) error {
	if format == "json" {
		return writeJSON(out, help)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "%s\nVersion: %d\nValues:\n", *help.Description, help.Version)
	for _, field := range help.Fields {
		required := "optional"
		if *field.Required {
			required = "required"
		}
		fmt.Fprintf(&text, "- %s (%s, %s): %s\n", field.Name, field.Type, required, *field.Description)
		for _, constraint := range field.Constraints {
			fmt.Fprintf(&text, "  Constraint: %s\n", constraint)
		}
		if field.Default != nil {
			fmt.Fprintf(&text, "  Default: %s\n", field.Default)
		}
		if len(field.AllowedValues) != 0 {
			fmt.Fprintf(&text, "  Allowed values: %s\n", field.AllowedValues)
		}
		if len(field.Examples) != 0 {
			fmt.Fprintf(&text, "  Examples: %s\n", field.Examples)
		}
	}
	_, err := io.WriteString(out, text.String())
	return err
}

func writeReport(out io.Writer, report runReport, options devOutput) error {
	if options.Format == "json" {
		return writeJSON(out, report)
	}
	color := reportColor(out, options.Color)
	var text, details, reports strings.Builder
	for _, rule := range report.Rules {
		for _, script := range rule.Scripts {
			address := fmt.Sprintf("%s / %s", rule.Name, script.Name)
			label := fmt.Sprintf("%s (%s)", address, script.Path)
			if script.Checks != nil {
				for _, check := range *script.Checks {
					if options.Style == "per_test" {
						writeCheckEvent(&text, address, check, options.ShowPassed, color)
					}
					if check.Action == "fail" {
						writeFailure(&details, label, check)
					}
				}
			}
			for _, issue := range script.Issues {
				fmt.Fprintf(&details, "- %s / %s (%s)\n  %s\n", label, issue.Field, issue.Code, issue.Message)
				if issue.Migration != nil {
					fmt.Fprintf(&details, "  Migrate %d → %d: %s\n",
						issue.Migration.FromVersion, issue.Migration.ToVersion, issue.Migration.Instructions)
				}
			}
			if script.Error != "" {
				fmt.Fprintf(&details, "- %s\n  %s\n", label, script.Error)
			}
			for _, path := range script.Reports {
				fmt.Fprintf(&reports, "Report: %s — %s\n", address, path)
			}
		}
	}
	if report.Status == "fail" || options.ShowPassed {
		status := paint(strings.ToUpper(report.Status), report.Status == "pass", color)
		fmt.Fprintf(&text, "LINT %s duration=%s tests=%d failed=%d skipped=%d errors=%d",
			status, time.Duration(report.DurationMs)*time.Millisecond, report.Tests, report.Failed, report.Skipped, report.Errors)
		if report.Invalid != 0 {
			fmt.Fprintf(&text, " invalid=%d", report.Invalid)
		}
		text.WriteByte('\n')
	}
	if details.Len() != 0 {
		text.WriteString("FAILED:\n")
		text.WriteString(details.String())
	}
	text.WriteString(reports.String())
	_, err := io.WriteString(out, text.String())
	return err
}

func writeCheckEvent(text *strings.Builder, address string, check checkResult, showPassed, color bool) {
	mark := "↷"
	switch check.Action {
	case "pass":
		if !showPassed {
			return
		}
		mark = paint("✓", true, color)
	case "fail":
		mark = paint("✗", false, color)
	}
	fmt.Fprintf(text, "%s %s / %s\n", mark, address, check.Test)
}

func writeFailure(out *strings.Builder, label string, check checkResult) {
	fmt.Fprintf(out, "- %s / %s\n", label, check.Test)
	if loc := check.Location; loc != nil {
		fmt.Fprintf(out, "  at %s", loc.File)
		if loc.Line != nil {
			fmt.Fprintf(out, ":%d", *loc.Line)
		}
		if loc.Column != nil {
			fmt.Fprintf(out, ":%d", *loc.Column)
		}
		out.WriteByte('\n')
	}
	fmt.Fprintf(out, "  %s\n", check.Message)
}

func reportColor(out io.Writer, mode any) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	switch mode {
	case true, "true":
		return true
	case false, "false":
		return false
	}
	file, ok := out.(*os.File)
	if !ok || os.Getenv("TERM") == "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func paint(text string, success, enabled bool) string {
	if !enabled {
		return text
	}
	if success {
		return "\x1b[32m" + text + "\x1b[0m"
	}
	return "\x1b[31m" + text + "\x1b[0m"
}
