package hookagent

import "strings"

// Help is the `achta hook --help` text: usage, the per-agent registration, and
// the format source of each agent.
func Help() string {
	var b strings.Builder
	b.WriteString(`achta hook cd      [--agent AGENT] [--record ABS_DIR]   location rule for writing tool calls
achta hook journal [--agent AGENT] [--record ABS_DIR]   journal context after compact/resume
achta hook --record ABS_DIR [--agent AGENT]            record one raw input and allow
achta hook --selftest [--fixtures ABS_DIR]             replay fixtures against the verdict table

AGENT is claude (default), codex, opencode or agy; any other value exits 2.
--record writes the raw input to ABS_DIR/<agent>-<UTC time>.json (dir 0700,
file 0600) and allows the call without evaluating it. --selftest replays
ABS_DIR/<agent>/*.json, or the built-in documented samples, and exits 1 on a
failure. A shell or write-capable tool call that cannot be read is denied with
the tool's name; unknown other tools are allowed. Journal errors stay silent
with exit 0.

Registration (the owner installs these; achta never edits agent settings):
`)
	for _, agent := range Agents {
		b.WriteString("\n")
		b.WriteString(registrations[agent])
	}
	return b.String()
}

var registrations = map[Agent]string{
	Claude: `claude — ~/.claude/settings.json (format: Claude Code hooks; deny = exit 2 + stderr)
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
	Codex: `codex — ~/.codex/config.toml (format: Claude-like PreToolUse per the brief; NOT verified
against Codex documentation and no recorded fixture; record one session first)
[[hooks.PreToolUse]]
matcher = "^Bash$"
[[hooks.PreToolUse.hooks]]
type = "command"
command = "achta hook cd --agent codex"

[[hooks.SessionStart]]
matcher = "compact|resume"
[[hooks.SessionStart.hooks]]
type = "command"
command = "achta hook journal --agent codex"
`,
	OpenCode: `opencode — plugin (opencode has no command hooks). Contract the plugin follows:
  hook cd stdin:      {"tool": input.tool, "sessionID": input.sessionID, "args": output.args}
                      (bash args: command, workdir); exit 2 = deny, reason on stderr
  hook journal stdin: {"source": "compact"|"resume", "directory": ABS, "sessionID": ID}
                      stdout is the context text; empty = nothing to add
  // tool.execute.before
  const cd = await $` + "`" + `achta hook cd --agent opencode < ${new Response(JSON.stringify({tool: input.tool, sessionID: input.sessionID, args: output.args}))}` + "`" + `.nothrow().quiet()
  if (cd.exitCode !== 0) throw new Error(cd.stderr.toString())
  // on session.compacted (source "compact") or resume (source "resume")
  const j = await $` + "`" + `achta hook journal --agent opencode < ${new Response(JSON.stringify({source: "compact", directory, sessionID}))}` + "`" + `.nothrow().quiet()
  const context = j.stdout.toString()
`,
	Agy: `agy — .agents/hooks.json or ~/.gemini/config/hooks.json (format: antigravity.google/docs/hooks;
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
