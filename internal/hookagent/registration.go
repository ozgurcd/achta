package hookagent

import (
	_ "embed"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// OpenCodePlugin is the generic opencode plugin template shipped with achta.
//
//go:embed templates/opencode-achta.js
var OpenCodePlugin string

// Scope selects where an agent registration is installed.
type Scope string

const (
	ScopeProject Scope = "project"
	ScopeUser    Scope = "user"
)

// ParseScope returns the named scope.
func ParseScope(name string) (Scope, error) {
	switch Scope(name) {
	case ScopeProject, ScopeUser:
		return Scope(name), nil
	}
	return "", fmt.Errorf("unknown scope %q (want project, user)", name)
}

// registration is one agent's install text: the documented locations per
// scope (PROJECT is the adopting project's root), the documentation the
// format and locations were confirmed from, and the content to install.
type registration struct {
	project, user, docs, notes string
	content                    func() string
}

var registrations = map[Agent]registration{
	Claude: {
		project: "PROJECT/.claude/settings.json (or PROJECT/.claude/settings.local.json)",
		user:    "~/.claude/settings.json",
		docs:    "code.claude.com/docs/en/hooks, code.claude.com/docs/en/settings",
		notes:   "deny = exit 2 + stderr; context = hookSpecificOutput.additionalContext; merge into an existing \"hooks\" object",
		content: func() string {
			return `{
  "hooks": {
    "PreToolUse": [
      {"matcher": "Bash", "hooks": [{"type": "command", "command": "achta hook cd --agent claude"}]}
    ],
    "SessionStart": [
      {"matcher": "compact|resume", "hooks": [{"type": "command", "command": "achta hook journal --agent claude"}]}
    ]
  }
}
`
		},
	},
	Codex: {
		project: "PROJECT/.codex/hooks.json (loaded only for a trusted project)",
		user:    "$CODEX_HOME/hooks.json (default ~/.codex/hooks.json)",
		docs:    "learn.chatgpt.com/docs/hooks",
		notes:   "shell tool_name \"Bash\", tool_input.command; deny = exit 2 + stderr; context = hookSpecificOutput.additionalContext; review and trust new hooks with /hooks",
		content: func() string {
			return `{
  "hooks": {
    "PreToolUse": [
      {"matcher": "^Bash$", "hooks": [{"type": "command", "command": "achta hook cd --agent codex"}]}
    ],
    "SessionStart": [
      {"matcher": "compact|resume", "hooks": [{"type": "command", "command": "achta hook journal --agent codex"}]}
    ]
  }
}
`
		},
	},
	OpenCode: {
		project: "PROJECT/.opencode/plugins/achta.js",
		user:    "~/.config/opencode/plugins/achta.js",
		docs:    "opencode.ai/docs/plugins, opencode.ai/docs/build/plugins/server",
		notes:   "opencode has no command hooks; the content is achta's generic plugin file, saved as is",
		content: func() string { return OpenCodePlugin },
	},
	Agy: {
		project: "PROJECT/.agents/hooks.json",
		user:    "~/.gemini/config/hooks.json",
		docs:    "antigravity.google/docs/hooks",
		notes:   "decision on stdout {\"decision\":\"allow\"|\"deny\",\"reason\":...}; context via injectSteps; agy reports no session source, so the journal is added on every SessionStart",
		content: func() string {
			return `{
  "achta-cd": {
    "PreToolUse": [
      {"matcher": "run_command", "hooks": [{"type": "command", "command": "achta hook cd --agent agy"}]}
    ]
  },
  "achta-journal": {
    "SessionStart": [{"type": "command", "command": "achta hook journal --agent agy"}]
  }
}
`
		},
	},
}

// Target returns where the registration of an agent goes: path when given
// (it must be absolute), else the documented location of scope.
func Target(agent Agent, scope Scope, path string) (string, error) {
	r, ok := registrations[agent]
	if !ok {
		return "", UnknownAgentError{Name: string(agent)}
	}
	switch {
	case path != "":
		if !filepath.IsAbs(path) {
			return "", errors.New("--path must be absolute")
		}
		return filepath.Clean(path), nil
	case scope == ScopeProject:
		return r.project, nil
	case scope == ScopeUser:
		return r.user, nil
	}
	return "project: " + r.project + "; user: " + r.user, nil
}

// PrintConfig returns the content to install for one agent: the hooks block,
// or for opencode the plugin file itself. It is the same for every scope.
func PrintConfig(agent Agent) (string, error) {
	r, ok := registrations[agent]
	if !ok {
		return "", UnknownAgentError{Name: string(agent)}
	}
	return r.content(), nil
}

// Help is the `achta hook --help` text: usage, the journal root order, the
// fixture workflow, and each agent's locations, sources and content.
func Help() string {
	var b strings.Builder
	b.WriteString(`achta hook cd      [--agent AGENT] [--record ABS_DIR]   location rule for writing tool calls
achta hook journal [--agent AGENT] [--record ABS_DIR] [--workspace ABS]
                   [--decisions REL] [--config ABS]   journal context after compact/resume
achta hook --record ABS_DIR [--agent AGENT]            record one raw input and allow
achta hook fixture add --agent AGENT --fixtures ABS_DIR FILE
                                                       add a recording as a scrubbed fixture
achta hook --selftest [--fixtures ABS_DIR] [--strict]  replay fixtures against the verdict table
achta hook print-config --agent AGENT [--scope project|user] [--path ABS]
                                                       print one agent's registration

AGENT is claude (default), codex, opencode or agy; any other value exits 2.
A shell or write-capable tool call that cannot be read is denied with the
tool's name; unknown other tools are allowed.

Journal root, first match wins:
  1. --workspace ABS
  2. ACHTA_WORKSPACE (absolute)
  3. the config file's journal.workspace_marker: the outermost directory at or
     above the session directory that contains that relative path
  4. the nearest directory at or above the session directory that contains
     .git, else the session directory
Today's decision IDs come from --decisions REL, else ACHTA_JOURNAL_DECISIONS,
else the config file's journal.decisions (a path relative to the root); with
none, no decision file is read. The config file is --config ABS, else
ACHTA_HOOK_CONFIG, else .achta-hook.json in the directory step 4 selects; it is
optional, e.g. {"journal":{"workspace_marker":"REL","decisions":"REL"}}.
Journal errors stay silent with exit 0.

Fixtures: --record ABS_DIR writes the input, scrubbed of secret-like values
and home paths, to ABS_DIR/<agent>-<UTC time>.json (dir 0700, file 0600) and
allows. fixture add re-scrubs one recording, replaces its session directory
with /work/repo, refuses it while a secret pattern remains (naming the field)
or when the agent's read layer cannot read it, and writes
ABS_DIR/<agent>/<agent>-rec-<digest>.json (0600). --selftest replays
ABS_DIR/<agent>/*.json, or the built-in documented samples, reports documented
(doc-*) and recorded fixtures per agent, and exits 1 on a failure; --strict
also fails for an agent with no recorded fixture.

Registration (the owner installs these; achta never edits agent settings).
print-config writes the content to stdout and its target location to stderr;
--path ABS names any other target. Both documented locations are listed;
neither is preferred.
`)
	for _, agent := range Agents {
		r := registrations[agent]
		fmt.Fprintf(&b, "\n%s\n  project: %s\n  user:    %s\n  source:  %s\n  %s\n", agent, r.project, r.user, r.docs, r.notes)
		if agent == OpenCode {
			b.WriteString("  content: achta hook print-config --agent opencode > TARGET\n")
			continue
		}
		b.WriteString(r.content())
	}
	return b.String()
}
