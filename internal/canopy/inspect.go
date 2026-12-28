package canopy

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type ruleFiles struct {
	Rule  string   `json:"rule"`
	Files []string `json:"files"`
}

type ruleCount struct {
	Rule  string `json:"rule"`
	Count int    `json:"count"`
}

func describeRules(out io.Writer, rules []rule, opts inspectOptions) error {
	metadata := make([]ruleMetadata, 0, len(rules))
	for _, rule := range rules {
		metadata = append(metadata, rule.ruleMetadata)
	}
	if opts.format == "json" {
		if opts.all {
			return writeJSON(out, metadata)
		}
		return writeJSON(out, metadata[0])
	}
	var text strings.Builder
	for i, rule := range metadata {
		if i > 0 {
			text.WriteByte('\n')
		}
		fmt.Fprintf(&text, "%s\nDescription: %s\nPurpose: %s\nArchitecture notes: %s\nResponsibilities:\n",
			rule.Name, rule.Description, rule.Purpose, rule.ArchitectureNotes)
		for _, responsibility := range rule.Responsibilities {
			fmt.Fprintf(&text, "- %s\n", responsibility)
		}
	}
	_, err := io.WriteString(out, text.String())
	return err
}

func filterRules(out io.Writer, files []string, rules []rule, opts inspectOptions) error {
	results := make([]ruleFiles, 0, len(rules))
	for _, rule := range rules {
		results = append(results, ruleFiles{Rule: rule.Name, Files: selectFiles(files, rule.Filters)})
	}
	if opts.count {
		return writeCounts(out, results, opts.format)
	}
	if opts.format == "json" {
		if opts.all {
			return writeJSON(out, results)
		}
		return writeJSON(out, results[0].Files)
	}

	var text strings.Builder
	for i, result := range results {
		if opts.all {
			if i > 0 {
				text.WriteByte('\n')
			}
			fmt.Fprintf(&text, "[%s]\n", result.Rule)
		}
		for _, name := range result.Files {
			if strings.ContainsAny(name, "\r\n") {
				return fmt.Errorf("path %q contains a line break; use --format json", name)
			}
			fmt.Fprintln(&text, name)
		}
	}
	_, err := io.WriteString(out, text.String())
	return err
}

func writeCounts(out io.Writer, results []ruleFiles, format string) error {
	counts := make([]ruleCount, 0, len(results))
	for _, result := range results {
		counts = append(counts, ruleCount{Rule: result.Rule, Count: len(result.Files)})
	}
	if format == "json" {
		return writeJSON(out, counts)
	}
	var text strings.Builder
	for _, count := range counts {
		fmt.Fprintf(&text, "%s\t%d\n", count.Rule, count.Count)
	}
	_, err := io.WriteString(out, text.String())
	return err
}

func writeJSON(out io.Writer, value any) error {
	return json.NewEncoder(out).Encode(value)
}
