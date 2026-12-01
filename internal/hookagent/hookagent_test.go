package hookagent

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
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

	report := Selftest(DocumentedFixtures(), hookcd.Limits{}, false)
	if report.Failures != 0 {
		t.Fatalf("selftest failures:\n%s", strings.Join(report.Lines, "\n"))
	}
	lines := strings.Join(report.Lines, "\n")
	for _, agent := range Agents {
		if !strings.Contains(lines, "PASS "+string(agent)+"/") {
			t.Fatalf("no passing fixture for %s:\n%s", agent, lines)
		}
		if report.Recorded[agent] != 0 || report.Documented[agent] == 0 {
			t.Fatalf("%s: documented=%d recorded=%d", agent, report.Documented[agent], report.Recorded[agent])
		}
		if !strings.Contains(lines, fmt.Sprintf("FIXTURES %s: %d documented, 0 recorded", agent, report.Documented[agent])) {
			t.Fatalf("no per-agent count for %s:\n%s", agent, lines)
		}
	}
}

// TestSelftestStrict: --strict fails while an agent lacks a recorded fixture
// and passes once every agent has one.
func TestSelftestStrict(t *testing.T) {
	t.Parallel()

	if report := Selftest(DocumentedFixtures(), hookcd.Limits{}, true); report.Failures != len(Agents) {
		t.Fatalf("strict on documented samples: failures=%d lines=%v", report.Failures, report.Lines)
	}
	dir := t.TempDir()
	for _, agent := range Agents {
		names, _ := fs.Glob(DocumentedFixtures(), string(agent)+"/doc-*.json")
		data, err := fs.ReadFile(DocumentedFixtures(), names[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := AddFixture(dir, agent, data, ""); err != nil {
			t.Fatalf("%s: %v", agent, err)
		}
	}
	if report := Selftest(os.DirFS(dir), hookcd.Limits{}, true); report.Failures != 0 {
		t.Fatalf("strict with recorded fixtures: %v", report.Lines)
	}
}

// TestAddFixture is the fixture-add table: refused recordings name the field,
// accepted ones are scrubbed, neutral and private.
func TestAddFixture(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, agent, raw string
		refuse           string // non-empty: error must contain this
		want             []string
		absent           []string
	}{
		{name: "private key is refused, field named", agent: "claude",
			raw:    `{"cwd":"/srv/x/app","tool_name":"Bash","tool_input":{"command":"echo '-----BEGIN OPENSSH PRIVATE KEY-----' > k"}}`,
			refuse: "field tool_input.command still holds a secret pattern", absent: []string{"OPENSSH"}},
		{name: "opaque token is refused", agent: "codex",
			raw:    `{"cwd":"/srv/x/app","tool_name":"Bash","tool_input":{"command":"curl -d aB3dE5fG7hJ9kL1mN3pQ5rS7tU9vW1xY3zA5bC7dE9 x"}}`,
			refuse: "field tool_input.command still holds a secret pattern"},
		{name: "unreadable input is refused", agent: "agy", raw: `{"toolCall":{"name":"run_command","args":{}}}`, refuse: "not a readable agy hook input"},
		{name: "clean recording is accepted", agent: "claude",
			raw:    `{"session_id":"s","cwd":"/srv/x/app","tool_name":"Bash","tool_input":{"command":"cd /srv/x/app/sub && GH_TOKEN=t1 git push /srv/x/apple"}}`,
			want:   []string{`"cwd":"/work/repo"`, `cd /work/repo/sub`, `GH_TOKEN=[REDACTED]`, `/srv/x/apple`},
			absent: []string{"t1 ", `"/srv/x/app"`}},
		{name: "home path in a session start", agent: "agy",
			raw:  `{"conversationId":"c","workspacePaths":["/home/u/w"],"transcriptPath":"/home/u/.t"}`,
			want: []string{`"workspacePaths":["/work/repo"]`, `"transcriptPath":"/work/home/.t"`}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(t.TempDir(), "fixtures")
			path, err := AddFixture(dir, Agent(test.agent), []byte(test.raw), "/home/u")
			if test.refuse != "" {
				if err == nil || !strings.Contains(err.Error(), test.refuse) {
					t.Fatalf("err = %v, want %q", err, test.refuse)
				}
				for _, secret := range test.absent {
					if strings.Contains(err.Error(), secret) {
						t.Fatalf("error echoes %q", secret)
					}
				}
				if entries, _ := os.ReadDir(filepath.Join(dir, test.agent)); len(entries) != 0 {
					t.Fatal("refused recording was written")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			data, _ := os.ReadFile(path)
			for _, fragment := range test.want {
				if !strings.Contains(string(data), fragment) {
					t.Fatalf("fixture lacks %q: %s", fragment, data)
				}
			}
			for _, fragment := range test.absent {
				if strings.Contains(string(data), fragment) {
					t.Fatalf("fixture keeps %q: %s", fragment, data)
				}
			}
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm() != 0600 || !strings.HasPrefix(filepath.Base(path), test.agent+"-rec-") {
				t.Fatalf("fixture %s mode %v", path, info.Mode().Perm())
			}
			if _, err := AddFixture(dir, Agent(test.agent), []byte(test.raw), "/home/u"); err == nil {
				t.Fatal("duplicate fixture accepted")
			}
		})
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
	report := Selftest(os.DirFS(dir), hookcd.Limits{}, false)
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
	if !strings.Contains(help, "achta hook print-config --agent opencode > TARGET") {
		t.Fatal("help lacks the opencode plugin step")
	}
	if _, err := PrintConfig("gemini"); err == nil {
		t.Fatal("unknown agent printed")
	}
}

// TestRegistrationTargets is one row per agent and scope, each confirmed
// against the agent's documentation named in help.
func TestRegistrationTargets(t *testing.T) {
	t.Parallel()

	help := Help()
	tests := []struct {
		agent  Agent
		scope  Scope
		target string
		docs   string
	}{
		{Claude, ScopeProject, "PROJECT/.claude/settings.json (or PROJECT/.claude/settings.local.json)", "code.claude.com/docs/en/hooks"},
		{Claude, ScopeUser, "~/.claude/settings.json", "code.claude.com/docs/en/settings"},
		{Codex, ScopeProject, "PROJECT/.codex/hooks.json (loaded only for a trusted project)", "learn.chatgpt.com/docs/hooks"},
		{Codex, ScopeUser, "$CODEX_HOME/hooks.json (default ~/.codex/hooks.json)", "learn.chatgpt.com/docs/hooks"},
		{OpenCode, ScopeProject, "PROJECT/.opencode/plugins/achta.js", "opencode.ai/docs/plugins"},
		{OpenCode, ScopeUser, "~/.config/opencode/plugins/achta.js", "opencode.ai/docs/build/plugins/server"},
		{Agy, ScopeProject, "PROJECT/.agents/hooks.json", "antigravity.google/docs/hooks"},
		{Agy, ScopeUser, "~/.gemini/config/hooks.json", "antigravity.google/docs/hooks"},
	}
	for _, test := range tests {
		got, err := Target(test.agent, test.scope, "")
		if err != nil || got != test.target {
			t.Fatalf("%s %s: %q %v, want %q", test.agent, test.scope, got, err, test.target)
		}
		if !strings.Contains(help, test.target) || !strings.Contains(help, test.docs) {
			t.Fatalf("help lacks %s %s target or source", test.agent, test.scope)
		}
	}
	if got, err := Target(Agy, ScopeProject, "/srv/x/hooks.json"); err != nil || got != "/srv/x/hooks.json" {
		t.Fatalf("--path target %q %v", got, err)
	}
	if _, err := Target(Agy, "", "rel/hooks.json"); err == nil {
		t.Fatal("relative --path accepted")
	}
	if got, _ := Target(Codex, "", ""); !strings.Contains(got, "project: ") || !strings.Contains(got, "user: ") {
		t.Fatalf("no scope lists both: %q", got)
	}
	if _, err := ParseScope("global"); err == nil {
		t.Fatal("unknown scope accepted")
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
