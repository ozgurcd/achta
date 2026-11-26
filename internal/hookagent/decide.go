package hookagent

import (
	"fmt"

	"github.com/ozgurcd/achta/internal/hookcd"
)

// Decision is the agent-independent outcome for one tool call.
type Decision struct {
	Verdict hookcd.Verdict
	// Result holds the shell rule result for shell tools.
	Result hookcd.Result
	// ReadFailure is set when the read layer refused the input.
	ReadFailure string
}

// Decide applies the shared rules. A read-layer error denies (fail closed);
// shell commands go through hookcd; every other parsed tool is allowed.
func Decide(event Event, readErr error, limits hookcd.Limits) Decision {
	if readErr != nil {
		return Decision{Verdict: hookcd.Deny, ReadFailure: readErr.Error()}
	}
	if event.Kind != Shell {
		return Decision{Verdict: hookcd.Allow}
	}
	result := hookcd.EvaluateCommand(event.Command, limits)
	return Decision{Verdict: result.Verdict, Result: result}
}

// Lines is the human diagnostic for a decision; it is empty for allow. Shell
// denials keep the HOOK-CD-RETRY-1 wording and never echo command arguments.
func (d Decision) Lines() []string {
	switch {
	case d.Verdict == hookcd.Allow:
		return nil
	case d.ReadFailure != "":
		return []string{
			"achta hook cd: DENY — cannot read the tool call (" + d.ReadFailure + ")",
			"fix: register the hook with the --agent that matches this agent, or record the input with achta hook cd --record ABS_DIR",
		}
	case d.Verdict == hookcd.Warn:
		return []string{fmt.Sprintf("achta hook cd: WARNING — %s; allowing", d.Result.Reason)}
	case d.Verdict == hookcd.Deny:
		r := d.Result
		lines := []string{fmt.Sprintf("achta hook cd: DENY — statement %d (%s) may write without an absolute repository selector", r.Statement, r.Verb)}
		if r.Problem != "" {
			lines = append(lines, "why: "+r.Problem)
		}
		if r.Hint != "" {
			lines = append(lines, "hint: "+r.Hint)
		}
		return append(lines, "fix: "+r.Fix)
	default:
		return []string{"achta hook cd: WARNING — evaluator returned an unknown verdict; allowing"}
	}
}

// Blocks reports whether the decision stops the tool call. Warnings and
// unknown verdicts allow, as before.
func (d Decision) Blocks() bool { return d.Verdict == hookcd.Deny }

// WantsContext is the shared journal rule: context is added after compaction,
// on resume, and on a session start whose cause the agent does not report.
func WantsContext(event Event) bool {
	switch event.Source {
	case SourceCompact, SourceResume, SourceUnspecified:
		return true
	}
	return false
}
