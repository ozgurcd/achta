package hookagent

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ozgurcd/achta/internal/hookcd"
)

// TestReadLayer is the read-layer table: agent input to the common event, or
// the read error that the shared rule denies.
func TestReadLayer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		agent   Agent
		payload string
		want    Event
		errTool string // non-empty: a ReadError naming this tool
		err     bool   // a ReadError without a tool
	}{
		{name: "claude bash", agent: Claude, payload: `{"cwd":"/w","session_id":"s","tool_name":"Bash","tool_input":{"command":"make"}}`,
			want: Event{Tool: "Bash", Kind: Shell, Command: "make", CWD: "/w", Session: "s"}},
		{name: "claude bare command keeps old registrations", agent: Claude, payload: `{"tool_input":{"command":"make"}}`,
			want: Event{Tool: "Bash", Kind: Shell, Command: "make"}},
		{name: "claude edit", agent: Claude, payload: `{"tool_name":"Edit","tool_input":{"file_path":"/w/a.go"}}`,
			want: Event{Tool: "Edit", Kind: Edit, Paths: []string{"/w/a.go"}}},
		{name: "claude write without path denies", agent: Claude, payload: `{"tool_name":"Write","tool_input":{}}`, errTool: "Write"},
		{name: "claude bash command not a string denies", agent: Claude, payload: `{"tool_name":"Bash","tool_input":{"command":42}}`, errTool: "Bash"},
		{name: "claude unknown tool is other", agent: Claude, payload: `{"tool_name":"mcp__x__y","tool_input":7}`,
			want: Event{Tool: "mcp__x__y", Kind: Other}},
		{name: "claude not json denies", agent: Claude, payload: `not json`, err: true},
		{name: "claude trailing data denies", agent: Claude, payload: `{"tool_input":{"command":"make"}} {}`, err: true},
		{name: "codex bash", agent: Codex, payload: `{"cwd":"/w","tool_name":"Bash","tool_input":{"command":"git status"}}`,
			want: Event{Tool: "Bash", Kind: Shell, Command: "git status", CWD: "/w"}},
		{name: "codex patch without input object denies", agent: Codex, payload: `{"tool_name":"apply_patch","tool_input":"x"}`, errTool: "apply_patch"},
		{name: "codex patch is a patch", agent: Codex, payload: `{"tool_name":"apply_patch","tool_input":{"command":"*** Begin Patch"}}`,
			want: Event{Tool: "apply_patch", Kind: Patch}},
		{name: "opencode 2 shell", agent: OpenCode, payload: `{"tool":"shell","args":{"command":"make","workdir":"/w"},"directory":"/d"}`,
			want: Event{Tool: "shell", Kind: Shell, Command: "make", CWD: "/w"}},
		{name: "opencode 2 edit path, cwd from directory", agent: OpenCode, payload: `{"tool":"edit","args":{"path":"/w/a"},"directory":"/d"}`,
			want: Event{Tool: "edit", Kind: Edit, Paths: []string{"/w/a"}, CWD: "/d"}},
		{name: "opencode edit path not a string denies", agent: OpenCode, payload: `{"tool":"edit","args":{"path":7,"filePath":"/w/a"}}`, errTool: "edit"},
		{name: "opencode write without path denies", agent: OpenCode, payload: `{"tool":"write","args":{"content":"x"}}`, errTool: "write"},
		{name: "opencode bash with workdir", agent: OpenCode, payload: `{"tool":"bash","sessionID":"s","args":{"command":"make","workdir":"/w"}}`,
			want: Event{Tool: "bash", Kind: Shell, Command: "make", CWD: "/w", Session: "s"}},
		{name: "opencode write", agent: OpenCode, payload: `{"tool":"write","args":{"filePath":"/w/a"}}`,
			want: Event{Tool: "write", Kind: Write, Paths: []string{"/w/a"}}},
		{name: "opencode read is allowed without args", agent: OpenCode, payload: `{"tool":"read"}`,
			want: Event{Tool: "read", Kind: Read}},
		{name: "opencode no tool denies", agent: OpenCode, payload: `{"args":{"command":"make"}}`, err: true},
		{name: "agy run_command", agent: Agy, payload: `{"conversationId":"c","workspacePaths":["/ws"],"toolCall":{"id":"1","name":"run_command","args":{"CommandLine":"npm test","Cwd":"/w"}}}`,
			want: Event{Tool: "run_command", Kind: Shell, Command: "npm test", CWD: "/w", Session: "c"}},
		{name: "agy cwd falls back to the workspace", agent: Agy, payload: `{"workspacePaths":["/ws"],"toolCall":{"name":"view_file","args":{}}}`,
			want: Event{Tool: "view_file", Kind: Read, CWD: "/ws"}},
		{name: "agy multi replace", agent: Agy, payload: `{"toolCall":{"name":"multi_replace_file_content","args":{"TargetFile":"/w/a"}}}`,
			want: Event{Tool: "multi_replace_file_content", Kind: MultiEdit, Paths: []string{"/w/a"}}},
		{name: "agy run_command without args denies", agent: Agy, payload: `{"toolCall":{"name":"run_command"}}`, errTool: "run_command"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := ReadTool(test.agent, []byte(test.payload))
			var readErr ReadError
			if test.err || test.errTool != "" {
				if !errors.As(err, &readErr) || readErr.Tool != test.errTool {
					t.Fatalf("err = %v, want ReadError for tool %q", err, test.errTool)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			test.want.Agent, test.want.Event = test.agent, PreToolUse
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("event = %#v, want %#v", got, test.want)
			}
		})
	}
}

// TestReadSessionLayer maps each agent's session start to the common source.
func TestReadSessionLayer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		agent   Agent
		payload string
		source  string
		context bool
		err     bool
	}{
		{name: "claude compact", agent: Claude, payload: `{"source":"compact","cwd":"/w"}`, source: SourceCompact, context: true},
		{name: "claude startup adds nothing", agent: Claude, payload: `{"source":"startup","cwd":"/w"}`, source: "startup"},
		{name: "claude relative cwd fails", agent: Claude, payload: `{"source":"resume","cwd":"w"}`, err: true},
		{name: "codex resume", agent: Codex, payload: `{"hook_event_name":"SessionStart","source":"resume","cwd":"/w"}`, source: SourceResume, context: true},
		{name: "codex other event fails", agent: Codex, payload: `{"hook_event_name":"PreToolUse","source":"resume","cwd":"/w"}`, err: true},
		{name: "opencode compact", agent: OpenCode, payload: `{"source":"compact","directory":"/w"}`, source: SourceCompact, context: true},
		{name: "agy start has no source", agent: Agy, payload: `{"conversationId":"c","workspacePaths":["/w"]}`, source: SourceUnspecified, context: true},
		{name: "agy without workspace fails", agent: Agy, payload: `{"conversationId":"c"}`, err: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := ReadSession(test.agent, []byte(test.payload))
			if test.err {
				if err == nil {
					t.Fatalf("event = %#v, want an error", got)
				}
				return
			}
			if err != nil || got.Source != test.source || got.CWD != "/w" || WantsContext(got) != test.context {
				t.Fatalf("event = %#v err = %v, want source %q context %t", got, err, test.source, test.context)
			}
		})
	}
}

// TestWriteLayer is the write-layer table: one decision to each agent's output
// and exit code.
func TestWriteLayer(t *testing.T) {
	t.Parallel()

	deny := Decide(Event{Kind: Shell, Command: "make verify"}, nil, hookcd.Limits{})
	warn := Decide(Event{Kind: Shell, Command: "make 'verify"}, nil, hookcd.Limits{})
	allow := Decide(Event{Kind: Shell, Command: "cd /r && make verify"}, nil, hookcd.Limits{})
	unread := Decide(Event{}, ReadError{Tool: "Write", Reason: "file_path is missing or not a string"}, hookcd.Limits{})
	tests := []struct {
		name     string
		agent    Agent
		decision Decision
		code     int
		stdout   string
		stderr   string
	}{
		{name: "claude allow is silent", agent: Claude, decision: allow, code: 0},
		{name: "claude warn", agent: Claude, decision: warn, code: 0, stderr: "WARNING"},
		{name: "claude deny", agent: Claude, decision: deny, code: 2, stderr: "statement 1 (make)"},
		{name: "claude unreadable names the tool", agent: Claude, decision: unread, code: 2, stderr: "Write: file_path"},
		{name: "codex deny", agent: Codex, decision: deny, code: 2, stderr: "fix: "},
		{name: "opencode deny", agent: OpenCode, decision: deny, code: 2, stderr: "fix: "},
		{name: "opencode allow is silent", agent: OpenCode, decision: allow, code: 0},
		{name: "agy allow", agent: Agy, decision: allow, code: 0, stdout: `{"decision":"allow"}`},
		{name: "agy warn allows with reason", agent: Agy, decision: warn, code: 0, stdout: `{"decision":"allow","reason":"achta hook cd: WARNING`},
		{name: "agy deny", agent: Agy, decision: deny, code: 0, stdout: `{"decision":"deny","reason":"achta hook cd: DENY — statement 1 (make)`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer
			code := WriteTool(test.agent, test.decision, &stdout, &stderr)
			if code != test.code || !strings.HasPrefix(stdout.String(), test.stdout) || (test.stdout == "") != (stdout.Len() == 0) ||
				!strings.Contains(stderr.String(), test.stderr) || (test.stderr == "") != (stderr.Len() == 0) {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
		})
	}
}

// TestContextOutput is the session write layer for each agent.
func TestContextOutput(t *testing.T) {
	t.Parallel()

	want := map[Agent]string{
		Claude:   `{"hookSpecificOutput":{"additionalContext":"brief","hookEventName":"SessionStart"}}` + "\n",
		Codex:    `{"hookSpecificOutput":{"additionalContext":"brief","hookEventName":"SessionStart"}}` + "\n",
		OpenCode: "brief",
		Agy:      `{"injectSteps":[{"systemMessage":{"systemMessage":"brief"}}]}` + "\n",
	}
	for _, agent := range Agents {
		got, err := ContextOutput(agent, "brief")
		if err != nil || string(got) != want[agent] {
			t.Fatalf("%s: %q %v, want %q", agent, got, err, want[agent])
		}
	}
}

// TestSelftestReplaysDocumentedFixtures runs every verdict row through every
// agent with a shell fixture, and every session fixture.
func TestSelftestReplaysDocumentedFixtures(t *testing.T) {
	t.Parallel()

	report := Selftest(DocumentedFixtures(), hookcd.Limits{})
	if report.Failures != 0 {
		t.Fatalf("selftest failures:\n%s", strings.Join(report.Lines, "\n"))
	}
	for _, agent := range Agents {
		if !strings.Contains(strings.Join(report.Lines, "\n"), "PASS "+string(agent)+"/") {
			t.Fatalf("no passing fixture for %s:\n%s", agent, strings.Join(report.Lines, "\n"))
		}
		if report.Recorded[agent] != 0 {
			t.Fatalf("documented samples counted as recorded for %s", agent)
		}
	}
}

func TestSelftestReportsBrokenFixture(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "agy"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "agy", "agy-1.json"), []byte(`{"toolCall":{"name":"run_command","args":{}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	report := Selftest(os.DirFS(dir), hookcd.Limits{})
	if report.Failures != 1 || report.Recorded[Agy] != 1 {
		t.Fatalf("failures=%d recorded=%d lines=%v", report.Failures, report.Recorded[Agy], report.Lines)
	}
}

func TestRecord(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "rec")
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	first, err := Record(dir, Agy, []byte("raw"), now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Record(dir, Agy, []byte("raw"), now)
	if err != nil || first == second || !strings.HasPrefix(filepath.Base(first), "agy-20261126T100000") {
		t.Fatalf("first=%s second=%s err=%v", first, second, err)
	}
	for path, mode := range map[string]os.FileMode{dir: 0700, first: 0600} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != mode {
			t.Fatalf("%s mode %v, want %v", path, info.Mode().Perm(), mode)
		}
	}
	if data, _ := os.ReadFile(first); string(data) != "raw" {
		t.Fatalf("recorded %q", data)
	}
	scrubbed, err := Record(dir, Codex, []byte(`{"tool_input":{"command":"export GH_TOKEN=abc123"}}`), now)
	if data, _ := os.ReadFile(scrubbed); err != nil || strings.Contains(string(data), "abc123") {
		t.Fatalf("recorded %q err=%v", data, err)
	}
	if _, err := Record("rel", Agy, nil, now); err == nil {
		t.Fatal("relative directory accepted")
	}
	open := t.TempDir()
	if err := os.Chmod(open, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := Record(open, Agy, nil, now); err == nil {
		t.Fatal("shared directory accepted")
	}
}

func TestParseRefusesUnknownAgent(t *testing.T) {
	t.Parallel()

	for _, agent := range Agents {
		if got, err := Parse(string(agent)); err != nil || got != agent {
			t.Fatalf("Parse(%s) = %s, %v", agent, got, err)
		}
	}
	var unknown UnknownAgentError
	if _, err := Parse("gemini"); !errors.As(err, &unknown) {
		t.Fatalf("err = %v", err)
	}
}

// TestPrintConfig is the registration table: each agent's printed config
// registers both hooks, and help carries every registration.
func TestPrintConfig(t *testing.T) {
	t.Parallel()

	help := Help()
	want := map[Agent][]string{
		Claude:   {"achta hook cd --agent claude", "achta hook journal --agent claude", `"matcher": "Bash"`},
		Codex:    {"achta hook cd --agent codex", "achta hook journal --agent codex", `"matcher": "^Bash$"`},
		OpenCode: {`"hook", ...args, "--agent", "opencode"`, `achta(["cd"]`, `achta(["journal"]`, `ctx.tool.hook("execute.before"`, `"tool.execute.before"`},
		Agy:      {"achta hook cd --agent agy", "achta hook journal --agent agy", `"matcher": "run_command"`},
	}
	for _, agent := range Agents {
		text, err := PrintConfig(agent)
		if err != nil {
			t.Fatal(err)
		}
		for _, fragment := range want[agent] {
			if !strings.Contains(text, fragment) {
				t.Fatalf("%s config lacks %q", agent, fragment)
			}
		}
		if agent != OpenCode && !strings.Contains(help, text) {
			t.Fatalf("help lacks the %s registration", agent)
		}
	}
	if !strings.Contains(help, "achta hook print-config --agent opencode > PROJECT/.opencode/plugins/achta.js") {
		t.Fatal("help lacks the opencode plugin step")
	}
	if _, err := PrintConfig("gemini"); err == nil {
		t.Fatal("unknown agent printed")
	}
}

// TestScrub is the recording scrub table.
func TestScrub(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, home, in, want string
	}{
		{"home directory", "/home/u", `{"cwd":"/home/u/src"}`, `{"cwd":"/work/home/src"}` + "\n"},
		{"home outside /home and /Users", "/srv/u", `{"a":"/srv/u","b":"/srv/u2/x"}`, `{"a":"/work/home","b":"/srv/u2/x"}` + "\n"},
		{"other user path", "", `{"p":"/Users/someone/x y"}`, `{"p":"/work/home/x y"}` + "\n"},
		{"secret-named key", "", `{"auth_token":"t1","n":"x"}`, `{"auth_token":"[REDACTED]","n":"x"}` + "\n"},
		{"secret in a command", "", `{"c":"export API_KEY=k1 && curl -H 'Authorization: Bearer abc.def'"}`, `{"c":"export API_KEY=[REDACTED] && curl -H 'Authorization: [REDACTED]'"}` + "\n"},
		{"token shapes", "", `{"c":"ghp_abcdefghijklmnopqrstuvwx sk-abcdefghijklmnopqr"}`, `{"c":"[REDACTED] [REDACTED]"}` + "\n"},
		{"numbers survive", "", `{"n":12345678901234567890}`, `{"n":12345678901234567890}` + "\n"},
		{"not json is scrubbed as text", "/home/u", `cookie=c1 /home/u/a`, `cookie=[REDACTED] /work/home/a`},
	}
	for _, test := range tests {
		if got := string(Scrub([]byte(test.in), test.home)); got != test.want {
			t.Fatalf("%s: %q, want %q", test.name, got, test.want)
		}
	}
}
