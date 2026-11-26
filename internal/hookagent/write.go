package hookagent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// WriteTool is the PreToolUse write layer. It returns the process exit code.
//
//   - claude, codex, opencode: allow exits 0 silently; a warning goes to stderr
//     and exits 0; a denial goes to stderr and exits 2 (the opencode plugin
//     throws with stderr when the exit code is not 0).
//   - agy: always exits 0 with {"decision":"allow"|"deny","reason":...} on
//     stdout (antigravity.google/docs/hooks).
func WriteTool(agent Agent, d Decision, stdout, stderr io.Writer) int {
	lines := d.Lines()
	if agent == Agy {
		answer := struct {
			Decision string `json:"decision"`
			Reason   string `json:"reason,omitempty"`
		}{Decision: "allow", Reason: strings.Join(lines, "\n")}
		if d.Blocks() {
			answer.Decision = "deny"
		}
		var out bytes.Buffer
		encoder := json.NewEncoder(&out)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(answer); err != nil {
			fmt.Fprintln(stderr, "achta hook cd: cannot encode the agy decision")
			return 2
		}
		_, _ = stdout.Write(out.Bytes())
		return 0
	}
	for _, line := range lines {
		fmt.Fprintln(stderr, line)
	}
	if d.Blocks() {
		return 2
	}
	return 0
}

// ContextOutput is the session-start write layer: the bytes that add text to
// the agent's context.
//
//   - claude, codex: hookSpecificOutput.additionalContext (SessionStart).
//   - opencode: the text itself; the plugin injects it.
//   - agy: injectSteps with one systemMessage (antigravity.google/docs/hooks).
func ContextOutput(agent Agent, text string) ([]byte, error) {
	var document any
	switch agent {
	case Claude, Codex:
		document = map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "SessionStart", "additionalContext": text}}
	case OpenCode:
		return []byte(text), nil
	case Agy:
		document = map[string]any{"injectSteps": []any{map[string]any{"systemMessage": map[string]string{"systemMessage": text}}}}
	default:
		return nil, UnknownAgentError{Name: string(agent)}
	}
	// The default encoder keeps the Claude output byte-identical to before.
	var out bytes.Buffer
	if err := json.NewEncoder(&out).Encode(document); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
