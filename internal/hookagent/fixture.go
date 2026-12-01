package hookagent

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// NeutralRepo replaces the recorded session directory in a fixture.
const NeutralRepo = "/work/repo"

// leftoverSecret matches secret shapes that Scrub does not rewrite, so a
// recording holding one is refused rather than silently altered.
var leftoverSecret = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----` +
	`|\bAIza[0-9A-Za-z_-]{35}` +
	`|\bnpm_[A-Za-z0-9]{36}` +
	`|\bglpat-[A-Za-z0-9_-]{20,}`)

// longToken matches runs that may be an opaque credential; highEntropy keeps
// only those mixing upper case, lower case and digits (not hex digests).
var longToken = regexp.MustCompile(`[A-Za-z0-9+_=-]{40,}`)

func highEntropy(s string) bool {
	for _, token := range longToken.FindAllString(s, -1) {
		upper := strings.ContainsAny(token, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
		lower := strings.ContainsAny(token, "abcdefghijklmnopqrstuvwxyz")
		digit := strings.ContainsAny(token, "0123456789")
		if upper && lower && digit {
			return true
		}
	}
	return false
}

// AddFixture turns one recording into a fixture under dir/<agent>/: it
// re-scrubs secrets and home paths, replaces the session directories the read
// layer reports with NeutralRepo, refuses input the agent's read layer cannot
// read or that still holds a secret pattern (naming the field, never the
// value), and writes <agent>-rec-<digest>.json with mode 0600.
func AddFixture(dir string, agent Agent, raw []byte, home string) (string, error) {
	if _, err := Parse(string(agent)); err != nil {
		return "", err
	}
	if !filepath.IsAbs(dir) {
		return "", errors.New("fixture directory must be absolute")
	}
	if len(raw) == 0 || len(raw) > MaxInput {
		return "", errors.New("recording is empty or exceeds the input bound")
	}
	scrubbed := Scrub(raw, home)
	document, err := decode(scrubbed)
	if err != nil {
		return "", fmt.Errorf("recording is not a hook input: %v", err)
	}
	roots := sessionDirs(agent, scrubbed)
	if len(roots) == 0 {
		return "", fmt.Errorf("recording is not a readable %s hook input", agent)
	}
	neutral := neutralize(document, roots)
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(neutral); err != nil {
		return "", errors.New("cannot encode the fixture")
	}
	if len(sessionDirs(agent, out.Bytes())) == 0 {
		return "", fmt.Errorf("fixture is not a readable %s hook input", agent)
	}
	if field, what := leftover(neutral, ""); field != "" {
		return "", fmt.Errorf("refusing the recording: field %s still holds %s", field, what)
	}
	return writeFixture(dir, agent, out.Bytes())
}

// sessionDirs returns the absolute directories the read layer reports for one
// input (tool or session), or nil when the agent cannot read it.
func sessionDirs(agent Agent, payload []byte) []string {
	event, err := ReadTool(agent, payload)
	if err != nil {
		if event, err = ReadSession(agent, payload); err != nil {
			return nil
		}
	}
	found := map[string]bool{}
	if filepath.IsAbs(event.CWD) {
		found[filepath.Clean(event.CWD)] = true
	}
	document, _ := decode(payload)
	f := formats[agent]
	for _, path := range append(append([][]string{}, f.toolCWD...), f.startCWD...) {
		if s := text(document, path); filepath.IsAbs(s) {
			found[filepath.Clean(s)] = true
		}
	}
	if value, ok := lookup(document, f.workspace); ok && len(f.workspace) > 0 {
		list, _ := value.([]any)
		for _, item := range list {
			if s, _ := item.(string); filepath.IsAbs(s) {
				found[filepath.Clean(s)] = true
			}
		}
	}
	dirs := []string{}
	for dir := range found {
		if dir != "/" && dir != NeutralRepo && !strings.HasPrefix(dir, NeutralRepo+"/") && dir != NeutralHome {
			dirs = append(dirs, dir)
		}
	}
	if len(dirs) == 0 && len(found) > 0 {
		return []string{NeutralRepo}
	}
	// Longest first, so a nested directory is replaced before its parent.
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	return dirs
}

func neutralize(value any, roots []string) any {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			v[key] = neutralize(item, roots)
		}
		return v
	case []any:
		for i, item := range v {
			v[i] = neutralize(item, roots)
		}
		return v
	case string:
		for _, root := range roots {
			if root == NeutralRepo {
				continue
			}
			bounded := regexp.MustCompile(regexp.QuoteMeta(root) + `($|[/\s"'\\:;|&)])`)
			v = bounded.ReplaceAllString(v, NeutralRepo+"${1}")
		}
		return v
	default:
		return v
	}
}

// leftover returns the first field (dotted path) that still holds a secret or
// a user home path, and what it holds; "" when the fixture is clean.
func leftover(value any, field string) (string, string) {
	switch v := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			child := key
			if field != "" {
				child = field + "." + key
			}
			if s, isText := v[key].(string); isText && secretKey.MatchString(key) && s != Redacted {
				return child, "a secret-named value"
			}
			if f, what := leftover(v[key], child); f != "" {
				return f, what
			}
		}
	case []any:
		for i, item := range v {
			if f, what := leftover(item, field+"["+strconv.Itoa(i)+"]"); f != "" {
				return f, what
			}
		}
	case string:
		switch {
		case secretValue.MatchString(v) || leftoverSecret.MatchString(v) || highEntropy(v):
			return field, "a secret pattern"
		case unredactedAssign(v):
			return field, "a secret assignment"
		case userHome.MatchString(v):
			return field, "a user home path"
		}
	}
	return "", ""
}

func unredactedAssign(s string) bool {
	for _, match := range secretAssign.FindAllStringSubmatch(s, -1) {
		if match[5] != Redacted {
			return true
		}
	}
	return false
}

func writeFixture(dir string, agent Agent, data []byte) (string, error) {
	agentDir := filepath.Join(dir, string(agent))
	for _, d := range []string{dir, agentDir} {
		if err := os.Mkdir(d, 0700); err != nil && !os.IsExist(err) {
			return "", errors.New("cannot create the fixture directory")
		}
		info, err := os.Lstat(d)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("fixture directory is not a plain directory")
		}
	}
	sum := sha256.Sum256(data)
	path := filepath.Join(agentDir, fmt.Sprintf("%s-rec-%s.json", agent, hex.EncodeToString(sum[:6])))
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if os.IsExist(err) {
		return "", errors.New("this fixture is already in the tree")
	}
	if err != nil {
		return "", errors.New("cannot create the fixture file")
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		return "", errors.New("cannot write the fixture file")
	}
	return path, nil
}
