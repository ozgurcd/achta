package hookcd

// VerdictCase is one committed command and the verdict every agent must reach
// for it. The table is shared by the package tests and `achta hook --selftest`,
// which replays it through each agent's read and write layers.
type VerdictCase struct {
	Name    string
	Command string
	Want    Verdict
	Verb    string
}

// VerdictTable is the committed HOOK-CD-WORKDIR-1 verdict table.
var VerdictTable = []VerdictCase{
	{Name: "unknown verb is not a write", Command: "deploy --dry-run", Want: Allow},
	{Name: "git status is read only", Command: "git status --short", Want: Allow},
	{Name: "go test is read only", Command: "go test ./...", Want: Allow},
	{Name: "gofmt diff is read only", Command: "gofmt -d main.go", Want: Allow},
	{Name: "sed without in place is read only", Command: "sed -n '1,5p' README.md", Want: Allow},
	{Name: "rulefloor check is read only", Command: "rulefloor check --repo .", Want: Allow},
	{Name: "achta mirror is read only", Command: "achta mirror check --master a --mirror b", Want: Allow},
	{Name: "quoted separators are data", Command: "printf 'make; git commit'", Want: Allow},
	{Name: "heredoc body is data", Command: "cat <<'EOF'\nmake verify\ngit commit -m hidden\nEOF\necho done", Want: Allow},
	{Name: "multiple heredoc bodies are data", Command: "cat <<ONE <<'TWO'\nmake verify\nONE\ngit commit -m hidden\nTWO\necho done", Want: Allow},
	{Name: "absolute first cd covers make", Command: "cd /repo && make verify", Want: Allow},
	{Name: "tilde first cd covers git", Command: "cd ~/repo; git commit -m ok", Want: Allow},
	{Name: "home first cd covers go mod", Command: "cd $HOME/repo\ngo mod tidy", Want: Allow},
	{Name: "braced home first cd covers touch", Command: "cd ${HOME}/repo && touch marker", Want: Allow},
	{Name: "cd option is not the exact first-statement form", Command: "cd -- /repo && make verify", Want: Deny, Verb: "make"},
	{Name: "git absolute C covers write", Command: "git -C /repo commit -m ok", Want: Allow},
	{Name: "make absolute C covers write", Command: "make -C /repo verify", Want: Allow},
	{Name: "make without cd denies", Command: "make verify", Want: Deny, Verb: "make"},
	{Name: "git commit denies", Command: "git commit -m nope", Want: Deny, Verb: "git commit"},
	{Name: "go mod denies", Command: "go mod tidy", Want: Deny, Verb: "go mod"},
	{Name: "go get denies", Command: "go get example.com/mod", Want: Deny, Verb: "go get"},
	{Name: "go install denies", Command: "go install example.com/tool", Want: Deny, Verb: "go install"},
	{Name: "go generate denies", Command: "go generate ./...", Want: Deny, Verb: "go generate"},
	{Name: "gofmt write denies", Command: "gofmt -w main.go", Want: Deny, Verb: "gofmt -w"},
	{Name: "sed in place denies", Command: "sed -i.bak 's/a/b/' file", Want: Deny, Verb: "sed -i"},
	{Name: "mv denies", Command: "mv a b", Want: Deny, Verb: "mv"},
	{Name: "cp denies", Command: "cp a b", Want: Deny, Verb: "cp"},
	{Name: "rm denies", Command: "rm file", Want: Deny, Verb: "rm"},
	{Name: "mkdir denies", Command: "mkdir out", Want: Deny, Verb: "mkdir"},
	{Name: "touch denies", Command: "touch marker", Want: Deny, Verb: "touch"},
	{Name: "tee in pipeline denies", Command: "printf x | tee out", Want: Deny, Verb: "tee"},
	{Name: "truncate redirect denies", Command: "printf x > out", Want: Deny, Verb: ">"},
	{Name: "append redirect denies", Command: "printf x >> out", Want: Deny, Verb: ">>"},
	{Name: "stderr to stdout duplication allows", Command: "go test ./... 2>&1 | tail", Want: Allow},
	{Name: "dev null and fd duplication allow", Command: "cmd >/dev/null 2>&1", Want: Allow},
	{Name: "stdout to stderr duplication allows", Command: "echo x >&2", Want: Allow},
	{Name: "combined dev null redirect allows", Command: "cmd &>/dev/null", Want: Allow},
	{Name: "numbered stderr file denies", Command: "cmd 2>err.log", Want: Deny, Verb: ">"},
	{Name: "combined output file denies", Command: "cmd &>out", Want: Deny, Verb: ">"},
	{Name: "numbered append file denies", Command: "printf x 1>>log", Want: Deny, Verb: ">>"},
	{Name: "first cd covers mixed redirect and tee", Command: "cd /r && make verify 2>&1 | tee log", Want: Allow},
	{Name: "or separates statements", Command: "true || touch marker", Want: Deny, Verb: "touch"},
	{Name: "rulefloor rehash denies", Command: "rulefloor rehash RULE --repo .", Want: Deny, Verb: "rulefloor rehash"},
	{Name: "achta writer denies", Command: "achta wiki pin repo --sha deadbeef", Want: Deny, Verb: "achta wiki pin"},
	{Name: "relative cd does not count", Command: "cd repo && make verify", Want: Deny, Verb: "make"},
	{Name: "cd must be first", Command: "pwd; cd /repo; make verify", Want: Deny, Verb: "make"},
	{Name: "assignment before cd defeats first statement", Command: "MODE=ci; cd /repo; make verify", Want: Deny, Verb: "make"},
	{Name: "assignment before cd in one statement defeats it", Command: "MODE=ci cd /repo && make verify", Want: Deny, Verb: "make"},
	{Name: "relative C does not count", Command: "git -C repo commit -m nope", Want: Deny, Verb: "git commit"},
	{Name: "every writing statement needs C", Command: "make -C /one verify; git commit -m nope", Want: Deny, Verb: "git commit"},
	{Name: "every writing statement has C", Command: "make -C /one verify; git -C /two commit -m ok", Want: Allow},
	{Name: "heredoc opener redirect still writes", Command: "cat > out <<EOF\nmake verify\nEOF", Want: Deny, Verb: ">"},
	{Name: "unterminated heredoc warns", Command: "cat <<EOF\nmake verify", Want: Warn},
	{Name: "unclosed quote warns", Command: "make 'verify", Want: Warn},
	{Name: "newline cd covers a relative redirect", Command: "cd /repo\nprintf x > out", Want: Allow},
	{Name: "git absolute C covers push", Command: "git -C /repo push origin main", Want: Allow},
	{Name: "write after an allowed read still denies", Command: "git status && git push", Want: Deny, Verb: "git push"},
}
