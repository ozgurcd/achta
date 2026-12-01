package hookagent

import (
	_ "embed"
	"strings"
)

// OpenCodePlugin is the generic opencode plugin template shipped with achta.
//
//go:embed templates/opencode-achta.js
var OpenCodePlugin string

// Help is the `achta hook --help` text: usage, the per-agent registration, and
// the format source of each agent.
func Help() string {
	var b strings.Builder
	b.WriteString(`achta hook cd      [--agent AGENT] [--record ABS_DIR]   location rule for writing tool calls
achta hook journal [--agent AGENT] [--record ABS_DIR] [--workspace ABS]
                                                       journal context after compact/resume
achta hook --record ABS_DIR [--agent AGENT]            record one raw input and allow
achta hook --selftest [--fixtures ABS_DIR]             replay fixtures against the verdict table
achta hook print-config --agent AGENT                  print one agent's registration

AGENT is claude (default), codex, opencode or agy; any other value exits 2.
--record writes the raw input to ABS_DIR/<agent>-<UTC time>.json (dir 0700,
file 0600) and allows the call without evaluating it; secret-like values and
the home directory are scrubbed first. --selftest replays ABS_DIR/<agent>/*.json,
or the built-in documented samples, and exits 1 on a failure. A shell or
write-capable tool call that cannot be read is denied with the tool's name;
unknown other tools are allowed. --workspace sets the journal root; without it
the journal uses the outermost directory above the session directory that has
wiki/platform/decisions.md, else the session directory. Journal errors stay
silent with exit 0.

Registration (the owner installs these; achta never edits agent settings).
PROJECT is the adopting project's root; achta must be on PATH.
`)
	for _, agent := range Agents {
		b.WriteString("\n")
		b.WriteString(registrations[agent])
	}
	return b.String()
}

// PrintConfig returns the registration text of one agent; for opencode it is
// the plugin file itself, ready to redirect into place.
func PrintConfig(agent Agent) (string, error) {
	text, ok := registrations[agent]
	if !ok {
		return "", UnknownAgentError{Name: string(agent)}
	}
	if agent == OpenCode {
		return OpenCodePlugin, nil
	}
	return text, nil
}

var registrations = map[Agent]string{
	Claude: `claude — PROJECT/.claude/settings.json or ~/.claude/settings.json
(format: Claude Code hooks; deny = exit 2 + stderr; context = hookSpecificOutput.additionalContext)
{
  "hooks": {
    "PreToolUse": [
      {"matcher": "Bash", "hooks": [{"type": "command", "command": "achta hook cd --agent claude"}]}
    ],
    "SessionStart": [
      {"matcher": "compact|resume", "hooks": [{"type": "command", "command": "achta hook journal --agent claude"}]}
    ]
  }
}
`,
	Codex: `codex — PROJECT/.codex/hooks.json (trusted project) or ~/.codex/hooks.json
(format: learn.chatgpt.com/docs/hooks; shell tool_name "Bash", tool_input.command;
deny = exit 2 + stderr; context = hookSpecificOutput.additionalContext; review and
trust new hooks with /hooks)
{
  "hooks": {
    "PreToolUse": [
      {"matcher": "^Bash$", "hooks": [{"type": "command", "command": "achta hook cd --agent codex"}]}
    ],
    "SessionStart": [
      {"matcher": "compact|resume", "hooks": [{"type": "command", "command": "achta hook journal --agent codex"}]}
    ]
  }
}
`,
	OpenCode: `opencode — PROJECT/.opencode/plugins/achta.js or ~/.config/opencode/plugins/achta.js
(opencode has no command hooks; achta ships a generic plugin: write it with
  achta hook print-config --agent opencode > PROJECT/.opencode/plugins/achta.js
Format: opencode.ai/docs/build/plugins/server;
the plugin sends hook cd {"tool","sessionID","args","directory"} (exit 2 = block, reason on
stderr) and hook journal {"source":"compact"|"resume","directory","sessionID"} (stdout = context).)
`,
	Agy: `agy — PROJECT/.agents/hooks.json or ~/.gemini/config/hooks.json (format: antigravity.google/docs/hooks;
decision on stdout {"decision":"allow"|"deny","reason":...}; context via injectSteps;
agy reports no session source, so the journal is added on every SessionStart)
{
  "achta-cd": {
    "PreToolUse": [
      {"matcher": "run_command", "hooks": [{"type": "command", "command": "achta hook cd --agent agy"}]}
    ]
  },
  "achta-journal": {
    "SessionStart": [{"type": "command", "command": "achta hook journal --agent agy"}]
  }
}
`,
}
