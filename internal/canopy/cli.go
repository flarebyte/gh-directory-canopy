package canopy

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
)

// Run executes the selected Canopy command and returns its exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "--help" || args[0] == "-h")) {
		fmt.Fprintln(stdout, "Usage: gh directory-canopy [--help]")
		fmt.Fprintln(stdout, "Manage a reference for a project's directory structure.")
		fmt.Fprintln(stdout, "  describe <rule-name>|--all [--format text|json]")
		fmt.Fprintln(stdout, "  filter <rule-name>|--all [--count] [--format text|json]")
		fmt.Fprintln(stdout, "  script-help <rule-name> <script-name> [--format text|json]")
		fmt.Fprintln(stdout, "  validate <rule-name>|--all [--format text|json]")
		fmt.Fprintln(stdout, "  run <rule-name>|--all [--format text|json]")
		return 0
	}

	command := args[0]
	switch command {
	case "describe", "filter", "script-help", "validate", "run":
	default:
		fmt.Fprintf(stderr, "Unexpected argument %q. Run 'gh directory-canopy --help' for usage.\n", command)
		return 2
	}
	opts, err := parseOptions(command, args[1:])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	root, cfg, err := loadConfig(cwd)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	rules, err := opts.selectRules(cfg.Rules)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if opts.format == "" {
		opts.format = cfg.DevOutput.Format
	}
	switch command {
	case "describe":
		err = describeRules(stdout, rules, opts)
	case "filter":
		var files []string
		files, err = discoverFiles(ctx, root)
		if err == nil {
			err = filterRules(stdout, files, rules, opts)
		}
	case "script-help":
		for _, script := range rules[0].Scripts {
			if script.Name == opts.script {
				err = scriptHelp(ctx, newScriptRunner(root, cfg.ScriptTimeoutSeconds, stderr), rules[0], script, opts.format, stdout)
				return finish(stderr, err)
			}
		}
		fmt.Fprintf(stderr, "unknown script %q for rule %q\n", opts.script, opts.rule)
		return 2
	case "run", "validate":
		var files []string
		if command == "run" {
			files, err = discoverFiles(ctx, root)
			if err != nil {
				return finish(stderr, err)
			}
		}
		runner := newScriptRunner(root, cfg.ScriptTimeoutSeconds, stderr)
		report := executeRules(ctx, runner, command, rules, files)
		cfg.DevOutput.Format = opts.format
		if err := writeReport(stdout, report, cfg.DevOutput); err != nil {
			return finish(stderr, err)
		}
		return report.exitCode()
	}
	return finish(stderr, err)
}

func finish(stderr io.Writer, err error) int {
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

type inspectOptions struct {
	rule   string
	script string
	all    bool
	count  bool
	format string
}

func parseOptions(command string, args []string) (inspectOptions, error) {
	var opts inspectOptions
	for i := 0; i < len(args); i++ {
		arg := args[i]
		flag, value, assigned := strings.Cut(arg, "=")
		switch {
		case arg == "--all" && command != "script-help" && !opts.all && opts.rule == "":
			opts.all = true
		case arg == "--count" && command == "filter" && !opts.count:
			opts.count = true
		case flag == "--format" && opts.format == "":
			if !assigned && i+1 < len(args) {
				i++
				value = args[i]
			}
			if value != "text" && value != "json" {
				return opts, fmt.Errorf("--format expects text or json")
			}
			opts.format = value
		case !strings.HasPrefix(arg, "-") && arg != "" && opts.rule == "" && !opts.all:
			opts.rule = arg
		case !strings.HasPrefix(arg, "-") && arg != "" && command == "script-help" && opts.script == "":
			opts.script = arg
		default:
			return opts, fmt.Errorf("unexpected or repeated argument %q", arg)
		}
	}
	if command == "script-help" && (opts.rule == "" || opts.script == "") {
		return opts, fmt.Errorf("script-help requires a rule name and a script name")
	}
	if !opts.all && opts.rule == "" {
		return opts, fmt.Errorf("%s requires a rule name or --all", command)
	}
	if opts.count && !opts.all {
		return opts, fmt.Errorf("--count requires --all")
	}
	return opts, nil
}

func (opts inspectOptions) selectRules(rules []rule) ([]rule, error) {
	if opts.all {
		return rules, nil
	}
	for _, candidate := range rules {
		if candidate.Name == opts.rule {
			return []rule{candidate}, nil
		}
	}
	return nil, fmt.Errorf("unknown rule %q", opts.rule)
}
