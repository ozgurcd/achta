package hookcd

import (
	"encoding/json"
	"testing"
)

// RULE: HOOK-CD-WORKDIR-1
func TestVerdictTable(t *testing.T) {
	t.Parallel()

	for _, test := range VerdictTable {
		t.Run(test.Name, func(t *testing.T) {
			t.Parallel()
			payload, err := json.Marshal(map[string]any{
				"tool_name":  "Bash",
				"tool_input": map[string]any{"command": test.Command},
			})
			if err != nil {
				t.Fatal(err)
			}
			got := Evaluate(payload)
			if got.Verdict != test.Want {
				t.Fatalf("verdict = %q, want %q; result = %#v", got.Verdict, test.Want, got)
			}
			if test.Verb != "" && got.Verb != test.Verb {
				t.Fatalf("verb = %q, want %q", got.Verb, test.Verb)
			}
		})
	}
}

func TestCommittedGitWriteVerbTable(t *testing.T) {
	t.Parallel()

	want := []string{
		"add", "am", "apply", "bisect", "branch", "checkout", "cherry-pick", "clean", "clone",
		"commit", "config", "fetch", "gc", "init", "merge", "mv", "notes", "pull", "push",
		"rebase", "remote", "reset", "restore", "revert", "rm", "stash", "submodule", "switch",
		"tag", "worktree",
	}
	if len(gitWriteVerbs) != len(want) {
		t.Fatalf("git write table has %d entries, want %d", len(gitWriteVerbs), len(want))
	}
	for _, verb := range want {
		if _, ok := gitWriteVerbs[verb]; !ok {
			t.Fatalf("git write table is missing %q", verb)
		}
	}
}

func TestMalformedPreToolUseInputWarnsAndAllows(t *testing.T) {
	t.Parallel()

	for _, payload := range [][]byte{
		[]byte("not json"),
		[]byte(`{"tool_input":{"command":42}}`),
		[]byte(`{"tool_input":{}}`),
		[]byte(`{"tool_input":{"command":"make"}} trailing`),
	} {
		if got := Evaluate(payload); got.Verdict != Warn {
			t.Fatalf("Evaluate(%q) = %#v, want warning allowance", payload, got)
		}
	}
}
