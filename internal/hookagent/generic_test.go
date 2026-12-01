package hookagent

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// guardFile is this file. It is the one place that names the projects which
// must not appear anywhere else in the hook code, fixtures or help.
const guardFile = "generic_test.go"

// forbiddenNames are adopting projects and owner-specific names (lower case).
var forbiddenNames = []string{"identuum", "nuntius", "puiqu", "odemir"}

// userPath matches an absolute macOS or Linux user home path (where a path
// starts, so /work/home/x is neutral) and its user.
var userPath = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.~-])/(?:Users|home)/([^/\s"'\\` + "`" + `)]+)`)

// placeholderUsers are the neutral user names the scrub tests feed in.
var placeholderUsers = map[string]bool{"u": true, "u2": true, "someone": true}

// TestHookCodeIsGeneric proves the hook code, tests, fixtures, plugin template
// and help name no project and carry no absolute user path: only placeholders
// and neutral sample paths such as /work/repo.
func TestHookCodeIsGeneric(t *testing.T) {
	t.Parallel()

	texts := map[string]string{"achta hook --help": Help()}
	for _, agent := range Agents {
		text, err := PrintConfig(agent)
		if err != nil {
			t.Fatal(err)
		}
		texts["print-config "+string(agent)] = text
	}
	var files []string
	for _, root := range []string{".", filepath.Join("..", "hookcd")} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && path != guardFile {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"hook.go", "hook_test.go", "journal.go", "journal_test.go"} {
		files = append(files, filepath.Join("..", "cli", name))
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		texts[path] = string(data)
	}
	if len(texts) < 20 {
		t.Fatalf("scanned only %d texts", len(texts))
	}
	for source, text := range texts {
		lower := strings.ToLower(text)
		for _, name := range forbiddenNames {
			if strings.Contains(lower, name) {
				t.Errorf("%s names %q", source, name)
			}
		}
		for _, match := range userPath.FindAllStringSubmatch(text, -1) {
			if !placeholderUsers[match[1]] {
				t.Errorf("%s carries the user path %q", source, match[0])
			}
		}
	}
}
