package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// RULE: HOOK-CD-RETRY-1
func TestHookCDPreToolUseContract(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		payload    string
		wantCode   int
		wantStderr string
	}{
		{
			name:       "deny names statement and fix",
			payload:    `{"tool_input":{"command":"make verify"}}`,
			wantCode:   2,
			wantStderr: "statement 1 (make)",
		},
		{
			name:       "deny names newline cd retry",
			payload:    `{"tool_input":{"command":"cat > relative-file"}}`,
			wantCode:   2,
			wantStderr: "put the absolute cd on its own line",
		},
		{
			name:       "deny names git selector retry",
			payload:    `{"tool_input":{"command":"git fetch origin"}}`,
			wantCode:   2,
			wantStderr: "use git -C <abs>",
		},
		{
			name:     "leading absolute cd allows",
			payload:  `{"tool_input":{"command":"cd /repo && make verify"}}`,
			wantCode: 0,
		},
		{
			name:       "unparseable input denies closed",
			payload:    `not json`,
			wantCode:   2,
			wantStderr: "cannot read the tool call",
		},
		{
			name:       "unparseable command warns open",
			payload:    `{"tool_input":{"command":"make 'verify"}}`,
			wantCode:   0,
			wantStderr: "WARNING",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer
			code := runWithInput([]string{"--workspace", "/does/not/exist", "hook", "cd"}, strings.NewReader(test.payload), &stdout, &stderr, testVersion)
			if code != test.wantCode {
				t.Fatalf("code = %d, want %d; stderr = %q", code, test.wantCode, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), test.wantStderr) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), test.wantStderr)
			}
			if test.wantCode == 2 && !strings.Contains(stderr.String(), "fix:") {
				t.Fatalf("stderr = %q, want fix", stderr.String())
			}
		})
	}
}

func TestHookCDTracksAdvertisedAchtaWriters(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	if code := runCapabilities([]string{"--json"}, &stdout, &stderr, globalOptions{}, testVersion); code != 0 {
		t.Fatalf("capabilities code = %d, stderr = %q", code, stderr.String())
	}
	var document struct {
		Commands []capabilityCommand `json:"commands"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	for _, command := range document.Commands {
		if !command.Writes {
			continue
		}
		t.Run(command.Name, func(t *testing.T) {
			invocation := "achta " + command.Name
			if command.Name == "wiki derive" {
				invocation += " --write"
			}
			payload, err := json.Marshal(map[string]any{"tool_input": map[string]any{"command": invocation}})
			if err != nil {
				t.Fatal(err)
			}
			var out, diagnostics bytes.Buffer
			if code := runWithInput([]string{"hook", "cd"}, bytes.NewReader(payload), &out, &diagnostics, testVersion); code != 2 {
				t.Fatalf("hook code = %d for advertised writer %q; stderr = %q", code, command.Name, diagnostics.String())
			}
		})
	}
}

// The --agent, --record and --selftest surface of `achta hook`.
func TestHookAgentCommandLine(t *testing.T) {
	t.Parallel()

	record := filepath.Join(t.TempDir(), "rec")
	tests := []struct {
		name   string
		args   []string
		input  string
		code   int
		stdout string
		stderr string
	}{
		{name: "agy denies on stdout", args: []string{"hook", "cd", "--agent", "agy"}, input: `{"toolCall":{"name":"run_command","args":{"CommandLine":"make verify"}}}`, code: 0, stdout: `{"decision":"deny"`},
		{name: "opencode allows a leading cd", args: []string{"hook", "cd", "--agent", "opencode"}, input: `{"tool":"bash","args":{"command":"cd /r && make verify"}}`, code: 0},
		{name: "unknown agent refuses", args: []string{"hook", "cd", "--agent", "gemini"}, input: `{}`, code: 2, stderr: `unknown agent "gemini"`},
		{name: "record allows without evaluating", args: []string{"hook", "cd", "--agent", "codex", "--record", record}, input: `{"tool_input":{"command":"make verify"}}`, code: 0},
		{name: "selftest passes on documented samples", args: []string{"hook", "--selftest"}, code: 0, stdout: "PASS claude/"},
		{name: "help prints registrations", args: []string{"hook", "--help"}, code: 0, stdout: "achta hook cd      [--agent AGENT]"},
		{name: "missing subcommand refuses", args: []string{"hook"}, code: 2, stderr: "missing subcommand"},
		{name: "opencode 2 shell denies a bare make", args: []string{"hook", "cd", "--agent", "opencode"}, input: `{"tool":"shell","args":{"command":"make verify"},"directory":"/r"}`, code: 2, stderr: "DENY"},
		{name: "print-config prints the codex block", args: []string{"hook", "print-config", "--agent", "codex"}, code: 0, stdout: "achta hook cd --agent codex"},
		{name: "print-config prints the opencode plugin", args: []string{"hook", "print-config", "--agent", "opencode"}, code: 0, stdout: `ctx.tool.hook("execute.before"`},
		{name: "print-config refuses an unknown agent", args: []string{"hook", "print-config", "--agent", "gemini"}, code: 2, stderr: `unknown agent "gemini"`},
		{name: "workspace only on journal", args: []string{"hook", "cd", "--workspace", "/r"}, input: `{}`, code: 2, stderr: "--workspace requires hook journal"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := runWithInput(test.args, strings.NewReader(test.input), &stdout, &stderr, testVersion)
			if code != test.code || !strings.Contains(stdout.String(), test.stdout) || (test.stdout == "") != (stdout.Len() == 0) || !strings.Contains(stderr.String(), test.stderr) {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
		})
	}
	names, err := filepath.Glob(filepath.Join(record, "codex-*.json"))
	if err != nil || len(names) != 1 {
		t.Fatalf("recorded files %v %v", names, err)
	}
}
