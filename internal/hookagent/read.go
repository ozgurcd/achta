package hookagent

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// MaxInput bounds one hook input document.
const MaxInput = 1 << 20

// ReadError is a read-layer failure. Tool is empty when the input does not
// name a tool.
type ReadError struct {
	Tool   string
	Reason string
}

func (e ReadError) Error() string {
	if e.Tool == "" {
		return e.Reason
	}
	return fmt.Sprintf("%s: %s", e.Tool, e.Reason)
}

// toolSpec maps one agent tool name to a kind and the input field that holds
// its command (shell), its file path (edit, write, multi_edit) or its patch
// (patch). An empty field on a patch tool only requires an input object. A
// field may list alternatives separated by "|" (an agent version renamed it);
// the first one present in the input is read.
type toolSpec struct {
	kind  Kind
	field string
}

// fields returns the alternative input field names of a tool.
func (s toolSpec) fields() []string {
	if s.field == "" {
		return nil
	}
	return strings.Split(s.field, "|")
}

// format describes one agent's hook input as paths of JSON object keys.
type format struct {
	tool      []string
	input     []string
	event     []string
	session   []string
	source    []string
	toolCWD   [][]string
	startCWD  [][]string
	workspace []string
	tools     map[string]toolSpec
	// bareShell accepts input without a tool name whose input object has a
	// command string as the shell tool (registrations before --agent).
	bareShell string
}

var claudeTools = map[string]toolSpec{
	"Bash":         {Shell, "command"},
	"Edit":         {Edit, "file_path"},
	"Write":        {Write, "file_path"},
	"MultiEdit":    {MultiEdit, "file_path"},
	"NotebookEdit": {Edit, "notebook_path"},
	"Read":         {Read, ""},
	"Glob":         {Read, ""},
	"Grep":         {Read, ""},
	"LS":           {Read, ""},
	"WebFetch":     {Read, ""},
	"WebSearch":    {Read, ""},
	"TodoWrite":    {Other, ""},
	"Task":         {Other, ""},
}

var formats = map[Agent]format{
	Claude: {
		tool: []string{"tool_name"}, input: []string{"tool_input"}, event: []string{"hook_event_name"},
		session: []string{"session_id"}, source: []string{"source"},
		toolCWD: [][]string{{"cwd"}}, startCWD: [][]string{{"cwd"}},
		tools: claudeTools, bareShell: "Bash",
	},
	// Codex hooks (learn.chatgpt.com/docs/hooks): the shell tool (and unified
	// exec) report tool_name "Bash"; Bash and apply_patch carry their text in
	// tool_input.command; SessionStart reports source.
	Codex: {
		tool: []string{"tool_name"}, input: []string{"tool_input"}, event: []string{"hook_event_name"},
		session: []string{"session_id"}, source: []string{"source"},
		toolCWD: [][]string{{"cwd"}}, startCWD: [][]string{{"cwd"}},
		tools: map[string]toolSpec{
			"Bash":        {Shell, "command"},
			"apply_patch": {Patch, ""},
		},
		bareShell: "Bash",
	},
	// opencode has no command hooks; the shipped plugin template passes
	// opencode's own tool name, session and args, and its own journal source
	// and directory. Tool names cover opencode 2 (shell, path) and 1 (bash,
	// filePath) per opencode.ai/docs/tools and docs/build/plugins/migrate-v1.
	OpenCode: {
		tool: []string{"tool"}, input: []string{"args"},
		session: []string{"sessionID"}, source: []string{"source"},
		toolCWD:  [][]string{{"args", "workdir"}, {"directory"}},
		startCWD: [][]string{{"directory"}, {"cwd"}},
		tools: map[string]toolSpec{
			"shell":          {Shell, "command"},
			"bash":           {Shell, "command"},
			"edit":           {Edit, "path|filePath"},
			"write":          {Write, "path|filePath"},
			"multiedit":      {MultiEdit, "path|filePath"},
			"patch":          {Patch, ""},
			"apply_patch":    {Patch, ""},
			"read":           {Read, ""},
			"glob":           {Read, ""},
			"grep":           {Read, ""},
			"list":           {Read, ""},
			"webfetch":       {Read, ""},
			"websearch":      {Read, ""},
			"todoread":       {Read, ""},
			"todowrite":      {Other, ""},
			"task":           {Other, ""},
			"subagent":       {Other, ""},
			"question":       {Other, ""},
			"skill":          {Other, ""},
			"generate_image": {Other, ""},
		},
	},
	// agy hooks.json (antigravity.google/docs/hooks): toolCall.name and
	// toolCall.args with PascalCase argument names; no session source field.
	Agy: {
		tool: []string{"toolCall", "name"}, input: []string{"toolCall", "args"}, event: []string{"hookEventName"},
		session:   []string{"conversationId"},
		toolCWD:   [][]string{{"toolCall", "args", "Cwd"}, {"cwd"}},
		startCWD:  [][]string{{"cwd"}},
		workspace: []string{"workspacePaths"},
		tools: map[string]toolSpec{
			"run_command":                {Shell, "CommandLine"},
			"write_to_file":              {Write, "TargetFile"},
			"replace_file_content":       {Edit, "TargetFile"},
			"multi_replace_file_content": {MultiEdit, "TargetFile"},
			"view_file":                  {Read, ""},
			"list_dir":                   {Read, ""},
			"find_by_name":               {Read, ""},
			"grep_search":                {Read, ""},
			"search_web":                 {Read, ""},
			"read_url_content":           {Read, ""},
		},
	},
}

// decode reads exactly one bounded JSON object.
func decode(payload []byte) (map[string]any, error) {
	if len(payload) == 0 || len(payload) > MaxInput {
		return nil, errors.New("input is empty or exceeds the input bound")
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	var document map[string]any
	if err := decoder.Decode(&document); err != nil || document == nil {
		return nil, errors.New("input is not one JSON object")
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, errors.New("input contains trailing JSON data")
	}
	return document, nil
}

func lookup(document map[string]any, path []string) (any, bool) {
	var value any = document
	for _, key := range path {
		object, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		if value, ok = object[key]; !ok {
			return nil, false
		}
	}
	return value, true
}

func text(document map[string]any, path []string) string {
	if len(path) == 0 {
		return ""
	}
	value, _ := lookup(document, path)
	s, _ := value.(string)
	return s
}

func firstText(document map[string]any, paths [][]string) string {
	for _, path := range paths {
		if s := text(document, path); s != "" {
			return s
		}
	}
	return ""
}

// firstWorkspace returns the first string of a workspace path array.
func firstWorkspace(document map[string]any, path []string) string {
	if len(path) == 0 {
		return ""
	}
	value, _ := lookup(document, path)
	list, _ := value.([]any)
	if len(list) == 0 {
		return ""
	}
	s, _ := list[0].(string)
	return s
}

// ReadTool is the PreToolUse read layer. A shell or write-capable tool whose
// input cannot be parsed is a ReadError naming the tool; a tool the agent's
// table does not know is returned with kind Other.
func ReadTool(agent Agent, payload []byte) (Event, error) {
	f, ok := formats[agent]
	if !ok {
		return Event{}, UnknownAgentError{Name: string(agent)}
	}
	document, err := decode(payload)
	if err != nil {
		return Event{}, ReadError{Reason: err.Error()}
	}
	event := Event{Agent: agent, Event: PreToolUse, Session: text(document, f.session)}
	event.CWD = firstText(document, f.toolCWD)
	if event.CWD == "" {
		event.CWD = firstWorkspace(document, f.workspace)
	}
	value, named := lookup(document, f.tool)
	tool, isString := value.(string)
	switch {
	case named && (!isString || tool == ""):
		return event, ReadError{Reason: "tool name is not a non-empty string"}
	case !named && f.bareShell != "":
		if _, ok := lookupString(document, append(append([]string{}, f.input...), f.tools[f.bareShell].field)); !ok {
			return event, ReadError{Reason: "input names no tool and has no command string"}
		}
		tool = f.bareShell
	case !named:
		return event, ReadError{Reason: "input names no tool"}
	}
	event.Tool = tool
	spec, known := f.tools[tool]
	if !known {
		event.Kind = Other
		return event, nil
	}
	event.Kind = spec.kind
	if !spec.kind.writeCapable() {
		return event, nil
	}
	input, ok := lookup(document, f.input)
	if _, isObject := input.(map[string]any); !ok || !isObject {
		return event, ReadError{Tool: tool, Reason: "tool input is not an object"}
	}
	names := spec.fields()
	if len(names) == 0 {
		return event, nil
	}
	var field string
	for _, name := range names {
		path := append(append([]string{}, f.input...), name)
		if _, present := lookup(document, path); present {
			field, ok = lookupString(document, path)
			break
		}
		ok = false
	}
	if !ok || (spec.kind != Shell && field == "") {
		return event, ReadError{Tool: tool, Reason: strings.Join(names, " or ") + " is missing or not a string"}
	}
	if spec.kind == Shell {
		event.Command = field
	} else {
		event.Paths = []string{field}
	}
	return event, nil
}

func lookupString(document map[string]any, path []string) (string, bool) {
	value, ok := lookup(document, path)
	s, isString := value.(string)
	return s, ok && isString
}

// ReadSession is the session-start read layer. Agents without a source field
// report SourceUnspecified. The working directory must be absolute.
func ReadSession(agent Agent, payload []byte) (Event, error) {
	f, ok := formats[agent]
	if !ok {
		return Event{}, UnknownAgentError{Name: string(agent)}
	}
	document, err := decode(payload)
	if err != nil {
		return Event{}, ReadError{Reason: err.Error()}
	}
	if name := text(document, f.event); name != "" && name != "SessionStart" {
		return Event{}, ReadError{Reason: "not a SessionStart event"}
	}
	event := Event{Agent: agent, Event: SessionStart, Session: text(document, f.session), Source: SourceUnspecified}
	if len(f.source) > 0 {
		event.Source = text(document, f.source)
	}
	event.CWD = firstText(document, f.startCWD)
	if event.CWD == "" {
		event.CWD = firstWorkspace(document, f.workspace)
	}
	if !filepath.IsAbs(event.CWD) {
		return event, ReadError{Reason: "session directory is missing or not absolute"}
	}
	return event, nil
}

// commandPath is where the named shell tool of an agent carries its command;
// selftest substitutes verdict-table commands there.
func commandPath(agent Agent, tool string) []string {
	f := formats[agent]
	spec, ok := f.tools[tool]
	if !ok || spec.kind != Shell || len(spec.fields()) == 0 {
		return nil
	}
	return append(append([]string{}, f.input...), spec.fields()[0])
}
