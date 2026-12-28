package canopy

import (
	"bytes"
	"strings"
	"testing"
)

func TestReportExitPrecedence(t *testing.T) {
	checks := []checkResult{{Test: "one", Action: "fail"}, {Test: "two", Action: "skip"}}
	var report runReport
	report.record(scriptReport{Status: "fail", Checks: &checks})
	report.record(scriptReport{Status: "error"})
	report.record(scriptReport{Status: "invalid"})
	if report.exitCode() != 2 || report.Tests != 2 || report.Failed != 1 ||
		report.Skipped != 1 || report.Errors != 1 || report.Invalid != 1 {
		t.Fatalf("unexpected report counts: %+v", report)
	}
}

func TestTextReportKeepsReportLinksWithHiddenPasses(t *testing.T) {
	checks := []checkResult{{Test: "test", Action: "pass"}}
	report := runReport{
		Status: "pass",
		Rules: []ruleReport{{Name: "rule", Scripts: []scriptReport{{
			Name: "script", Status: "pass", Checks: &checks, Reports: []string{"details.txt"},
		}}}},
	}
	var out bytes.Buffer
	if err := writeReport(&out, report, devOutput{Style: "per_test", ShowPassed: false}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "Report: rule / script — details.txt" {
		t.Fatalf("unexpected output %q", got)
	}
}
