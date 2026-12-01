package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ozgurcd/achta/internal/hookagent"
)

// Settings of `hook journal`. Nothing here names a project layout: every
// project-specific choice is a flag, an environment variable or the optional
// config file.
const (
	hookWorkspaceEnv  = "ACHTA_WORKSPACE"
	hookDecisionsEnv  = "ACHTA_JOURNAL_DECISIONS"
	hookConfigEnv     = "ACHTA_HOOK_CONFIG"
	hookConfigName    = ".achta-hook.json"
	hookConfigMaxSize = 64 << 10
)

// hookJournalOptions are the `hook journal` flags.
type hookJournalOptions struct {
	workspace string // --workspace ABS
	decisions string // --decisions REL
	config    string // --config ABS
}

// hookJournalConfig is the optional project config file.
type hookJournalConfig struct {
	Journal struct {
		WorkspaceMarker string `json:"workspace_marker"`
		Decisions       string `json:"decisions"`
	} `json:"journal"`
}

// relativeSetting accepts a clean relative path that stays below its base.
func relativeSetting(name, value string) error {
	clean := filepath.Clean(filepath.FromSlash(value))
	if value == "" || filepath.IsAbs(value) || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%s must be a relative path below the root", name)
	}
	return nil
}

// gitTop returns the nearest directory at or above dir that contains .git.
func gitTop(dir string) (string, bool) {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return d, true
		}
		if filepath.Dir(d) == d {
			return "", false
		}
	}
}

// loadHookConfig reads the config file. An explicit path must exist; the
// default path is optional.
func loadHookConfig(path string, explicit bool) (hookJournalConfig, error) {
	var config hookJournalConfig
	info, err := os.Lstat(path)
	if os.IsNotExist(err) && !explicit {
		return config, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > hookConfigMaxSize {
		return config, errors.New("config file is missing, not a regular file or too large")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return config, errors.New("cannot read the config file")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&config) != nil || decoder.Decode(new(any)) != io.EOF {
		return config, errors.New("config file is not one valid JSON object")
	}
	if m := config.Journal.WorkspaceMarker; m != "" {
		if err := relativeSetting("journal.workspace_marker", m); err != nil {
			return config, err
		}
	}
	if d := config.Journal.Decisions; d != "" {
		if err := relativeSetting("journal.decisions", d); err != nil {
			return config, err
		}
	}
	return config, nil
}

// resolveHookJournal selects the journal root and decision file for a session
// directory. Root: --workspace, ACHTA_WORKSPACE, the config marker (outermost
// directory at or above the session directory containing it), the nearest
// .git directory, the session directory. Decisions: --decisions,
// ACHTA_JOURNAL_DECISIONS, the config file, none.
func resolveHookJournal(opts hookJournalOptions, getenv func(string) string, session string) (string, string, error) {
	if !filepath.IsAbs(session) {
		return "", "", errors.New("session directory is not absolute")
	}
	base := session
	if top, ok := gitTop(session); ok {
		base = top
	}
	configPath, explicit := filepath.Join(base, hookConfigName), false
	for _, candidate := range []string{opts.config, getenv(hookConfigEnv)} {
		if candidate != "" {
			if !filepath.IsAbs(candidate) {
				return "", "", errors.New("config path must be absolute")
			}
			configPath, explicit = candidate, true
			break
		}
	}
	config, err := loadHookConfig(configPath, explicit)
	if err != nil {
		return "", "", err
	}
	root := ""
	for _, candidate := range []string{opts.workspace, getenv(hookWorkspaceEnv)} {
		if candidate != "" {
			if !filepath.IsAbs(candidate) {
				return "", "", errors.New("workspace must be absolute")
			}
			root = filepath.Clean(candidate)
			break
		}
	}
	if marker := config.Journal.WorkspaceMarker; root == "" && marker != "" {
		for dir := session; ; dir = filepath.Dir(dir) {
			if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(marker))); err == nil {
				root = dir
			}
			if filepath.Dir(dir) == dir {
				break
			}
		}
	}
	if root == "" {
		root = base
	}
	decisions := config.Journal.Decisions
	for _, candidate := range []string{getenv(hookDecisionsEnv), opts.decisions} {
		if candidate != "" {
			decisions = candidate
		}
	}
	if decisions != "" {
		if err := relativeSetting("decisions", decisions); err != nil {
			return "", "", err
		}
	}
	return root, decisions, nil
}

// runJournalHook bounds all work, including input reading, to two seconds.
// Only a completed result is published, so errors and timeouts cannot emit
// partial context.
func runJournalHook(agent hookagent.Agent, opts hookJournalOptions, stdin io.Reader, stdout io.Writer) int {
	done := make(chan string, 1)
	go func() {
		defer func() {
			if recover() != nil {
				done <- ""
			}
		}()
		data, err := io.ReadAll(io.LimitReader(stdin, 65537))
		if err != nil || len(data) > 65536 {
			done <- ""
			return
		}
		event, err := hookagent.ReadSession(agent, data)
		if err != nil || !hookagent.WantsContext(event) {
			done <- ""
			return
		}
		root, decisions, err := resolveHookJournal(opts, os.Getenv, event.CWD)
		if err != nil {
			done <- ""
			return
		}
		doc, err := collectJournal(root, decisions, time.Now())
		if err != nil {
			done <- ""
			return
		}
		out, err := hookagent.ContextOutput(agent, journalText(doc))
		if err != nil {
			done <- ""
			return
		}
		done <- string(out)
	}()
	select {
	case result := <-done:
		fmt.Fprint(stdout, result)
	case <-time.After(2 * time.Second):
	}
	return 0
}
