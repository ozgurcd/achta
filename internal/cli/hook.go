package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ozgurcd/achta/internal/hookagent"
	"github.com/ozgurcd/achta/internal/hookcd"
)

const (
	hookMaxVariablesEnv  = "ACHTA_HOOK_CD_MAX_VARIABLES"
	hookMaxValueBytesEnv = "ACHTA_HOOK_CD_MAX_VALUE_BYTES"
)

// hookLimits reads the variable-table limits from the environment. An unset
// value takes the hookcd default; an invalid one warns and takes it too.
func hookLimits(stderr io.Writer) hookcd.Limits {
	read := func(name string) int {
		raw, set := os.LookupEnv(name)
		if !set {
			return 0
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value <= 0 {
			fmt.Fprintf(stderr, "achta hook cd: WARNING — %s must be a positive integer; using the default\n", name)
			return 0
		}
		return value
	}
	return hookcd.Limits{MaxVariables: read(hookMaxVariablesEnv), MaxValueBytes: read(hookMaxValueBytesEnv)}
}

type hookArgs struct {
	sub      string
	agent    hookagent.Agent
	record   string
	fixtures string
	// workspace is the journal root (hook journal only); empty discovers it.
	workspace string
	selftest  bool
	help      bool
}

// parseHookArgs reads `hook` arguments in any order. It keeps parsing after
// the first error, so the subcommand is known even when a flag is wrong.
func parseHookArgs(args []string) (hookArgs, error) {
	parsed := hookArgs{agent: hookagent.Claude}
	var first error
	keep := func(err error) {
		if first == nil {
			first = err
		}
	}
	value := func(i *int, name string) string {
		arg := args[*i]
		if v, ok := strings.CutPrefix(arg, name+"="); ok {
			return v
		}
		if *i+1 >= len(args) {
			keep(fmt.Errorf("%s requires a value", name))
			return ""
		}
		*i++
		return args[*i]
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--agent" || strings.HasPrefix(arg, "--agent="):
			agent, err := hookagent.Parse(value(&i, "--agent"))
			if err != nil {
				keep(err)
			}
			parsed.agent = agent
		case arg == "--record" || strings.HasPrefix(arg, "--record="):
			parsed.record = value(&i, "--record")
		case arg == "--fixtures" || strings.HasPrefix(arg, "--fixtures="):
			parsed.fixtures = value(&i, "--fixtures")
		case arg == "--workspace" || strings.HasPrefix(arg, "--workspace="):
			parsed.workspace = value(&i, "--workspace")
		case arg == "--selftest":
			parsed.selftest = true
		case arg == "--help" || arg == "-h":
			parsed.help = true
		case (arg == "cd" || arg == "journal" || arg == "print-config") && parsed.sub == "":
			parsed.sub = arg
		default:
			keep(fmt.Errorf("unexpected argument %q", arg))
		}
	}
	if first == nil && parsed.selftest && (parsed.sub != "" || parsed.record != "") {
		first = errors.New("--selftest takes no subcommand and no --record")
	}
	if first == nil && parsed.fixtures != "" && !parsed.selftest {
		first = errors.New("--fixtures requires --selftest")
	}
	if first == nil && parsed.workspace != "" && (parsed.sub != "journal" || !filepath.IsAbs(parsed.workspace)) {
		first = errors.New("--workspace requires hook journal and an absolute directory")
	}
	if first == nil && parsed.sub == "print-config" && parsed.record != "" {
		first = errors.New("print-config takes no --record")
	}
	return parsed, first
}

// hookJournalRequested reports whether hook arguments select `journal`, whose
// errors stay silent and which therefore runs before global parsing.
func hookJournalRequested(args []string) bool {
	parsed, _ := parseHookArgs(args)
	return parsed.sub == "journal"
}

// recordHookInput writes one raw input for fixtures and always allows.
func recordHookInput(parsed hookArgs, stdin io.Reader, stderr io.Writer) int {
	payload, err := io.ReadAll(io.LimitReader(stdin, hookagent.MaxInput+1))
	if err == nil {
		_, err = hookagent.Record(parsed.record, parsed.agent, payload, time.Now())
	}
	if err != nil {
		fmt.Fprintf(stderr, "achta hook: WARNING — not recorded: %v; allowing\n", err)
	}
	return 0
}

// runHookJournal keeps `hook journal` silent with exit 0 on every error except
// an unknown agent, which is a registration mistake and exits 2.
func runHookJournal(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	parsed, err := parseHookArgs(args)
	var unknown hookagent.UnknownAgentError
	if errors.As(err, &unknown) {
		fmt.Fprintf(stderr, "achta hook journal: %v\n", err)
		return 2
	}
	if err != nil || parsed.selftest {
		return 0
	}
	if parsed.help {
		fmt.Fprint(stdout, hookagent.Help())
		return 0
	}
	if parsed.record != "" {
		return recordHookInput(parsed, stdin, stderr)
	}
	return runJournalHook(parsed.agent, parsed.workspace, stdin, stdout)
}

func runHook(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	parsed, err := parseHookArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "achta hook: %v\n", err)
		return 2
	}
	switch {
	case parsed.help:
		fmt.Fprint(stdout, hookagent.Help())
		return 0
	case parsed.selftest:
		fixtures := hookagent.DocumentedFixtures()
		if parsed.fixtures != "" {
			info, err := os.Stat(parsed.fixtures)
			if !filepath.IsAbs(parsed.fixtures) || err != nil || !info.IsDir() {
				fmt.Fprintln(stderr, "achta hook: --fixtures requires an absolute directory")
				return 2
			}
			fixtures = os.DirFS(parsed.fixtures)
		}
		report := hookagent.Selftest(fixtures, hookLimits(stderr))
		for _, line := range report.Lines {
			fmt.Fprintln(stdout, line)
		}
		if report.Failures != 0 {
			fmt.Fprintf(stdout, "selftest: %d failure(s)\n", report.Failures)
			return 1
		}
		fmt.Fprintln(stdout, "selftest: OK")
		return 0
	case parsed.sub == "print-config":
		text, err := hookagent.PrintConfig(parsed.agent)
		if err != nil {
			fmt.Fprintf(stderr, "achta hook: %v\n", err)
			return 2
		}
		fmt.Fprint(stdout, text)
		return 0
	case parsed.record != "":
		return recordHookInput(parsed, stdin, stderr)
	case parsed.sub == "journal":
		return runHookJournal(args, stdin, stdout, stderr)
	case parsed.sub != "cd":
		fmt.Fprintln(stderr, "achta hook: missing subcommand cd or journal (see achta hook --help)")
		return 2
	}
	payload, err := io.ReadAll(io.LimitReader(stdin, hookagent.MaxInput+1))
	var event hookagent.Event
	if err != nil {
		err = hookagent.ReadError{Reason: "cannot read hook input"}
	} else {
		event, err = hookagent.ReadTool(parsed.agent, payload)
	}
	decision := hookagent.Decide(event, err, hookLimits(stderr))
	return hookagent.WriteTool(parsed.agent, decision, stdout, stderr)
}
