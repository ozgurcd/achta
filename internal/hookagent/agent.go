// Package hookagent translates coding-agent hook input and output around the
// agent-independent achta hook rules. Each agent has a read layer (agent input
// to one common Event) and a write layer (decision to the agent's output and
// exit code). The rules themselves live in internal/hookcd and the journal.
package hookagent

import (
	"fmt"
	"strings"
)

// Agent names one supported coding agent.
type Agent string

const (
	Claude   Agent = "claude"
	Codex    Agent = "codex"
	OpenCode Agent = "opencode"
	Agy      Agent = "agy"
)

// Agents lists every supported agent in help and selftest order.
var Agents = []Agent{Claude, Codex, OpenCode, Agy}

// UnknownAgentError reports an --agent value outside Agents.
type UnknownAgentError struct{ Name string }

func (e UnknownAgentError) Error() string {
	names := make([]string, len(Agents))
	for i, agent := range Agents {
		names[i] = string(agent)
	}
	return fmt.Sprintf("unknown agent %q (want %s)", e.Name, strings.Join(names, ", "))
}

// Parse returns the named agent or an UnknownAgentError.
func Parse(name string) (Agent, error) {
	for _, agent := range Agents {
		if string(agent) == name {
			return agent, nil
		}
	}
	return "", UnknownAgentError{Name: name}
}

// Kind classifies a tool call independently of the agent's tool names.
type Kind string

const (
	Shell     Kind = "shell"
	Edit      Kind = "edit"
	Write     Kind = "write"
	MultiEdit Kind = "multi_edit"
	Patch     Kind = "patch"
	Read      Kind = "read"
	Other     Kind = "other"
)

// writeCapable reports whether a tool of this kind can change files.
func (k Kind) writeCapable() bool {
	return k == Shell || k == Edit || k == Write || k == MultiEdit || k == Patch
}

// Event names in the common event.
const (
	PreToolUse   = "pre_tool_use"
	SessionStart = "session_start"
)

// Session sources in the common event. SourceUnspecified means the agent has
// one generic session-start event and does not say why the session started.
const (
	SourceCompact     = "compact"
	SourceResume      = "resume"
	SourceUnspecified = "unspecified"
)

// Event is the common, agent-independent hook event.
type Event struct {
	Agent   Agent
	Event   string
	Tool    string
	Kind    Kind
	Command string
	Paths   []string
	CWD     string
	Session string
	Source  string
}
