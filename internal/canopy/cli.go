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
		return 0
	}

	command := args[0]
	if command != "describe" && command != "filter" {
		fmt.Fprintf(stderr, "Unexpected argument %q. Run 'gh directory-canopy --help' for usage.\n", command)
		return 2
	}
	opts, err := parseInspect(command, args[1:])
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
	if command == "describe" {
		err = describeRules(stdout, rules, opts)
	} else {
		var files []string
		files, err = discoverFiles(ctx, root)
		if err == nil {
			err = filterRules(stdout, files, rules, opts)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

type inspectOptions struct {
	rule   string
	all    bool
	count  bool
	format string
}

func parseInspect(command string, args []string) (inspectOptions, error) {
	var opts inspectOptions
	for i := 0; i < len(args); i++ {
		arg := args[i]
		flag, value, assigned := strings.Cut(arg, "=")
		switch {
		case arg == "--all" && !opts.all && opts.rule == "":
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
		default:
			return opts, fmt.Errorf("unexpected or repeated argument %q", arg)
		}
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
