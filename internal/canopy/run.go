package canopy

import (
	"context"
	"fmt"
	"io"
	"time"
)

func scriptHelp(ctx context.Context, runner *scriptRunner, rule rule, script script, format string, out io.Writer) error {
	output, err := runner.invoke(ctx, "help", script, helpRequest{Command: "help"})
	if err != nil {
		return fmt.Errorf("%s / %s (%s): %w", rule.Name, script.Name, script.Path, err)
	}
	help, err := readHelp(output)
	if err != nil {
		return fmt.Errorf("%s / %s (%s): %w", rule.Name, script.Name, script.Path, err)
	}
	return writeHelp(out, help, format)
}

func executeRules(ctx context.Context, runner *scriptRunner, command string, rules []rule, files []string) runReport {
	start := time.Now()
	report := runReport{Status: "pass", Rules: make([]ruleReport, 0, len(rules))}
	for _, rule := range rules {
		entry := ruleReport{Name: rule.Name, Scripts: make([]scriptReport, 0, len(rule.Scripts))}
		values := rule.Values
		if values == nil {
			values = map[string]any{}
		}
		var selected []string
		if command == "run" {
			selected = selectFiles(files, rule.Filters)
		}
		for _, script := range rule.Scripts {
			settings := validateRequest{Command: command, Version: script.Version, Values: values}
			var request any = settings
			if command == "run" {
				request = runRequest{validateRequest: settings, Rule: rule.ruleMetadata, Files: selected}
			}
			result := runner.execute(ctx, command, script, request)
			report.record(result)
			entry.Scripts = append(entry.Scripts, result)
		}
		report.Rules = append(report.Rules, entry)
	}
	report.DurationMs = time.Since(start).Milliseconds()
	if report.exitCode() != 0 {
		report.Status = "fail"
	}
	return report
}

func (r *scriptRunner) execute(ctx context.Context, command string, script script, request any) scriptReport {
	entry := scriptReport{Name: script.Name, Path: script.Path}
	output, err := r.invoke(ctx, command, script, request)
	if err != nil {
		return entry.withError(err)
	}
	result, err := readScriptResponse(output, command, script.Version)
	if err != nil {
		return entry.withError(err)
	}
	if err := r.validateReports(result.Reports); err != nil {
		return entry.withError(err)
	}
	entry.Reports = result.Reports
	if result.Status == "invalid" {
		entry.Status = "invalid"
		entry.Version = result.Version
		entry.Issues = result.Issues
		return entry
	}

	entry.Status = "pass"
	checks := result.Checks
	if checks == nil {
		checks = []checkResult{}
	}
	entry.Checks = &checks
	for _, check := range checks {
		if check.Action == "fail" {
			entry.Status = "fail"
			break
		}
	}
	return entry
}

func (s scriptReport) withError(err error) scriptReport {
	s.Status = "error"
	s.Error = err.Error()
	return s
}
