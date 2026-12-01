package hookagent

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/ozgurcd/achta/internal/hookcd"
)

// documented holds one sample per agent event, written from each agent's
// documented format rather than recorded. Recorded fixtures replace them.
//
//go:embed fixtures
var documented embed.FS

// DocumentedFixtures returns the embedded samples as <agent>/<file>.json.
func DocumentedFixtures() fs.FS {
	sub, err := fs.Sub(documented, "fixtures")
	if err != nil {
		panic(err)
	}
	return sub
}

// SelftestReport is the outcome of replaying a fixture tree.
type SelftestReport struct {
	Lines    []string
	Failures int
	// Documented counts samples written from documentation (names starting
	// with "doc-"); Recorded counts every other fixture, per agent.
	Documented map[Agent]int
	Recorded   map[Agent]int
}

// Selftest replays every <agent>/*.json fixture. A PreToolUse shell fixture is
// replayed once per hookcd.VerdictTable row with the row's command substituted
// into the agent's command field, through read, decide and write. Other tool
// fixtures must read; session fixtures must read and produce context. With
// strict, an agent without a recorded fixture is a failure.
func Selftest(fsys fs.FS, limits hookcd.Limits, strict bool) SelftestReport {
	report := SelftestReport{Documented: map[Agent]int{}, Recorded: map[Agent]int{}}
	fail := func(format string, args ...any) {
		report.Failures++
		report.Lines = append(report.Lines, "FAIL "+fmt.Sprintf(format, args...))
	}
	for _, agent := range Agents {
		names, err := fs.Glob(fsys, string(agent)+"/*.json")
		if err != nil || len(names) == 0 {
			report.Lines = append(report.Lines, fmt.Sprintf("NONE %s: no fixtures", agent))
			continue
		}
		sort.Strings(names)
		for _, name := range names {
			if strings.HasPrefix(path.Base(name), "doc-") {
				report.Documented[agent]++
			} else {
				report.Recorded[agent]++
			}
			data, err := fs.ReadFile(fsys, name)
			if err != nil {
				fail("%s: unreadable", name)
				continue
			}
			if event, err := ReadTool(agent, data); err == nil {
				if event.Kind != Shell {
					report.Lines = append(report.Lines, fmt.Sprintf("PASS %s: tool %s reads as %s", name, event.Tool, event.Kind))
					continue
				}
				failed := 0
				for _, row := range hookcd.VerdictTable {
					if problem := replay(agent, event.Tool, data, row, limits); problem != "" {
						failed++
						fail("%s: %s: %s", name, row.Name, problem)
					}
				}
				if failed == 0 {
					report.Lines = append(report.Lines, fmt.Sprintf("PASS %s: tool %s, %d verdicts", name, event.Tool, len(hookcd.VerdictTable)))
				}
				continue
			}
			event, err := ReadSession(agent, data)
			if err != nil {
				fail("%s: neither a tool call nor a session start (%v)", name, err)
				continue
			}
			if out, err := ContextOutput(agent, "selftest"); err != nil || len(out) == 0 {
				fail("%s: no context output", name)
				continue
			}
			report.Lines = append(report.Lines, fmt.Sprintf("PASS %s: session source %s, context %t", name, event.Source, WantsContext(event)))
		}
	}
	for _, agent := range Agents {
		report.Lines = append(report.Lines, fmt.Sprintf("FIXTURES %s: %d documented, %d recorded", agent, report.Documented[agent], report.Recorded[agent]))
	}
	if strict {
		for _, agent := range Agents {
			if report.Recorded[agent] == 0 {
				fail("%s: no recorded fixture (--strict)", agent)
			}
		}
	}
	return report
}

// replay runs one verdict row through an agent's whole pipeline and returns a
// problem description, or "" when the verdict and the agent output agree.
func replay(agent Agent, tool string, fixture []byte, row hookcd.VerdictCase, limits hookcd.Limits) string {
	payload, err := withCommand(fixture, commandPath(agent, tool), row.Command)
	if err != nil {
		return err.Error()
	}
	event, readErr := ReadTool(agent, payload)
	d := Decide(event, readErr, limits)
	if d.Verdict != row.Want {
		return fmt.Sprintf("verdict %s, want %s", d.Verdict, row.Want)
	}
	if row.Verb != "" && d.Result.Verb != row.Verb {
		return fmt.Sprintf("verb %q, want %q", d.Result.Verb, row.Verb)
	}
	var stdout, stderr bytes.Buffer
	code := WriteTool(agent, d, &stdout, &stderr)
	if agent == Agy {
		var answer struct {
			Decision string `json:"decision"`
		}
		if code != 0 || json.Unmarshal(stdout.Bytes(), &answer) != nil || (answer.Decision == "deny") != d.Blocks() {
			return fmt.Sprintf("agy output %q exit %d does not match %s", stdout.String(), code, d.Verdict)
		}
		return ""
	}
	if (code == 2) != d.Blocks() || (code != 0 && code != 2) || stdout.Len() != 0 {
		return fmt.Sprintf("exit %d stdout %q does not match %s", code, stdout.String(), d.Verdict)
	}
	return ""
}

// withCommand replaces the string at keys in a fixture object.
func withCommand(fixture []byte, keys []string, command string) ([]byte, error) {
	document, err := decode(fixture)
	if err != nil || len(keys) == 0 {
		return nil, fmt.Errorf("fixture cannot carry a command")
	}
	object := document
	for _, key := range keys[:len(keys)-1] {
		next, ok := object[key].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("fixture has no %s object", key)
		}
		object = next
	}
	object[keys[len(keys)-1]] = command
	return json.Marshal(document)
}
