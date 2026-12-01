package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestHookJournalRootOrder is one row per root-selection step, the decision
// file order, the refusals, and the row that reproduces the earlier built-in
// default (outermost directory holding a marker file, decisions read from
// it) by explicit settings only.
func TestHookJournalRootOrder(t *testing.T) {
	t.Parallel()

	top := t.TempDir()
	outer := filepath.Join(top, "outer")
	repo := filepath.Join(outer, "repo")
	session := filepath.Join(repo, "sub")
	plain := filepath.Join(top, "plain", "dir")
	for _, dir := range []string{filepath.Join(outer, "notes"), filepath.Join(repo, "notes"), session, plain} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, repo, "init", "-b", "main")
	runGit(t, repo, "config", "user.name", "Fixture")
	runGit(t, repo, "config", "user.email", "fixture@example.invalid")
	runGit(t, repo, "commit", "--allow-empty", "-m", "initial")
	today := time.Now().UTC().Format("2006-01-02")
	writeTestFile(t, filepath.Join(outer, "notes", "log.md"), "### P-7 — Choice ("+today+")\n")
	writeTestFile(t, filepath.Join(repo, "notes", "log.md"), "### P-8 — Inner ("+today+")\n")
	markerConfig := filepath.Join(top, "marker.json")
	writeTestFile(t, markerConfig, `{"journal":{"workspace_marker":"notes/log.md","decisions":"notes/log.md"}}`)
	writeTestFile(t, filepath.Join(top, "bad-marker.json"), `{"journal":{"workspace_marker":"../x"}}`)
	writeTestFile(t, filepath.Join(top, "unknown.json"), `{"journal":{"root":"/x"}}`)
	defaultConfigRepo := filepath.Join(top, "cfg")
	if err := os.MkdirAll(filepath.Join(defaultConfigRepo, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(defaultConfigRepo, hookConfigName), `{"journal":{"decisions":"d.md"}}`)

	tests := []struct {
		name      string
		opts      hookJournalOptions
		env       map[string]string
		session   string
		root      string
		decisions string
		err       bool
	}{
		{name: "1 --workspace wins over the environment", opts: hookJournalOptions{workspace: "/w/flag"}, env: map[string]string{hookWorkspaceEnv: "/w/env"}, session: session, root: "/w/flag"},
		{name: "2 ACHTA_WORKSPACE", env: map[string]string{hookWorkspaceEnv: "/w/env"}, session: session, root: "/w/env"},
		{name: "3 config marker, outermost match (old default by explicit settings)", opts: hookJournalOptions{config: markerConfig}, session: session, root: outer, decisions: "notes/log.md"},
		{name: "3 config from ACHTA_HOOK_CONFIG", env: map[string]string{hookConfigEnv: markerConfig}, session: session, root: outer, decisions: "notes/log.md"},
		{name: "4 git top-level", session: session, root: repo},
		{name: "4 default config file at the git top-level", session: defaultConfigRepo, root: defaultConfigRepo, decisions: "d.md"},
		{name: "5 session directory without git", session: plain, root: plain},
		{name: "3 marker absent falls through to step 5", opts: hookJournalOptions{config: markerConfig}, session: plain, root: plain, decisions: "notes/log.md"},
		{name: "decisions: flag over environment over config", opts: hookJournalOptions{config: markerConfig, decisions: "f.md"}, env: map[string]string{hookDecisionsEnv: "e.md"}, session: session, root: outer, decisions: "f.md"},
		{name: "decisions: environment over config", opts: hookJournalOptions{config: markerConfig}, env: map[string]string{hookDecisionsEnv: "e.md"}, session: session, root: outer, decisions: "e.md"},
		{name: "relative --workspace refused", opts: hookJournalOptions{workspace: "rel"}, session: session, err: true},
		{name: "relative ACHTA_WORKSPACE refused", env: map[string]string{hookWorkspaceEnv: "rel"}, session: session, err: true},
		{name: "decisions outside the root refused", opts: hookJournalOptions{decisions: "../d.md"}, session: session, err: true},
		{name: "marker outside the root refused", opts: hookJournalOptions{config: filepath.Join(top, "bad-marker.json")}, session: session, err: true},
		{name: "unknown config field refused", opts: hookJournalOptions{config: filepath.Join(top, "unknown.json")}, session: session, err: true},
		{name: "missing explicit config refused", opts: hookJournalOptions{config: filepath.Join(top, "absent.json")}, session: session, err: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			getenv := func(name string) string { return test.env[name] }
			root, decisions, err := resolveHookJournal(test.opts, getenv, test.session)
			if test.err {
				if err == nil {
					t.Fatalf("root=%q decisions=%q, want an error", root, decisions)
				}
				return
			}
			if err != nil || root != test.root || decisions != test.decisions {
				t.Fatalf("root=%q decisions=%q err=%v, want %q %q", root, decisions, err, test.root, test.decisions)
			}
		})
	}

	// The old default reproduced: a session inside the tree, a marker that is
	// also the decision file, gives the outermost marker directory and its
	// decision IDs.
	root, decisions, err := resolveHookJournal(hookJournalOptions{config: markerConfig}, func(string) string { return "" }, session)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := collectJournal(root, decisions, time.Now())
	if err != nil || root != outer || len(doc.Decisions) != 1 || doc.Decisions[0] != "P-7" {
		t.Fatalf("root=%q decisions=%v err=%v", root, doc.Decisions, err)
	}
}
