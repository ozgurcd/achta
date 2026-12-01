# Achta release notes

Release changes are recorded under their exact version, newest first.

## v0.5.26 — 2026-12-01

`achta hook` is fully project-agnostic:

- `achta hook journal` finds its root from `--workspace`, `ACHTA_WORKSPACE`, a
  marker named in an optional `.achta-hook.json`, or the git top-level of the
  session directory; the decision file is a setting too (`--decisions`,
  `ACHTA_JOURNAL_DECISIONS`, `journal.decisions`). Behaviour change: with no
  settings, no decision file is read; `achta hook --help` shows the order and
  how to reproduce the earlier default;
- `achta hook fixture add --agent AGENT --fixtures ABS_DIR FILE` turns a
  recording into a scrubbed fixture and refuses one that still holds a secret,
  naming the field;
- `achta hook --selftest` shows documented and recorded fixtures per agent;
  `--strict` fails while an agent has no recorded fixture;
- `achta hook print-config` takes `--scope project|user` or `--path ABS`;
  `--help` lists both locations for every agent with the documentation they
  were confirmed from.

## v0.5.25 — 2026-12-01

`achta hook cd` and `achta hook journal` work with more coding agents:

- `--agent claude|codex|opencode|agy` selects the agent's hook format. The
  default is claude, so existing registrations keep working; an unknown agent
  exits 2. The location rule and the journal rule are the same for every agent;
- behaviour change: hook input that cannot be read (not JSON, no tool, or a
  shell or write-capable tool without its command or path) is now denied, naming
  the tool. A command the shell rule cannot parse still warns and allows;
- `achta hook --help` prints the registration for each agent, `--record ABS_DIR`
  saves one raw input as a fixture and allows, and `achta hook --selftest`
  replays fixtures against the verdict table;
- `achta hook print-config --agent AGENT` prints one registration; for opencode
  it prints a generic plugin file shipped with achta, ready for
  `.opencode/plugins/achta.js`;
- `--record` scrubs secrets and home paths before writing; `hook journal
  --workspace ABS` sets the journal root;
- the hook code names no project or user path; the codex format follows its
  documentation, but no agent has a recorded fixture yet: record one session per
  agent before relying on codex, opencode or agy.

## v0.5.24 — 2026-11-11

`witness summarize` now says which targets failed and which did not run, not
only how many:

- `achta.witness-summary.v1` gains `failed_target_names` (each planned target
  with a non-zero recorded exit code) and `missing_target_names` (each planned
  target with no recorded result). Both arrays are in plan order, are always
  present, and are empty when they have nothing to name. `failed_targets` and
  `missing_targets` always equal their lengths. The summary inside
  `achta.witness-check.v1` carries the same two arrays;
- human output names the targets after each count, for example
  `1 failed (vet)/2 missing (test, lint)`, and is byte-identical when nothing
  failed and nothing is missing;
- status, completeness, freshness, the counts and the exit codes do not change,
  and the schema stays v1. Both keys are optional additions: an older Achta
  omits them, so a consumer must treat an absent key as "not reported", never
  as "nothing failed" or "nothing missing".

## v0.5.23 — 2026-11-04

The cd hook now expands variables and stops refusing its own advice (ACH-05):

- a variable assigned earlier in the same command to a literal absolute path
  by an unconditional, top-level statement of its own
  (`D=/abs/repo; git -C "$D" add .`, `R=/abs/repo; nohup make -C "$R" verify &`)
  is expanded when the use is double-quoted, so redirects, `-C`, `--repo` and
  file targets through it are judged by their real path. Expansion is
  fail-closed: an assignment after `&&`/`||` or inside `if`/`while`/`case`, a
  function, a group or a subshell, an unquoted use, `IFS`, arithmetic (`(( ))`,
  `let`), `export`, `eval`, `source`, `read`, `unset`, `for`, `printf -v`,
  `NAME+=` and similar words deny exactly as before. The shell assigns left
  to right, so a statement that assigns a name it also reads, or assigns two or
  more names (`D= E="$D"`), forgets every name it assigns or reads. The anchor rule is
  unchanged: a value outside the leading cd, a relative or unknown value, a
  single-quoted or escaped reference and a prefix assignment still deny;
- the table is bounded by `ACHTA_HOOK_CD_MAX_VARIABLES` (default 64) and
  `ACHTA_HOOK_CD_MAX_VALUE_BYTES` (default 4096), so `A="$A$A"` cannot grow;
- a denial's `fix:` line no longer suggests `git -C` or `make -C` for a
  relative redirect or file target, which a selector cannot fix. It names the
  accepted form, and separates an absolute selector outside the leading cd and
  a write after a later `cd` from the missing-anchor case.

Writes that can reach a repository are still denied. A second `cd` outside the
leading one still loses the anchor.

`slice check` now resolves a linked Git worktree to its main repository: a
worktree branch with no upstream of its own is compared with the main
repository's upstream, and the wiki page is found by the main repository's
name instead of the worktree directory's. New `--upstream REF` and
`--repo-name NAME` flags set both explicitly, and both are validated:
`--repo-name` must equal the repository's own identity (the main repository's
directory name), and `--upstream` must be a remote-tracking ref or a commit id
that is neither HEAD nor a descendant of it, so a check never passes trivially.
Checks that cannot be resolved remain `cannot_evaluate`. The wiki pin is always
compared with the HEAD of the checkout being checked, taken from its own git
dir, so a worktree whose directory is named like the repository (also through
a symlink, or with a detached HEAD) is no longer judged against the main
checkout's HEAD.

## v0.5.22 — 2026-11-03

`declared-route check`, `count check` and `ledger rows` end their human output
with what they deliberately do not infer. These lines now read
`not inferred (by design) — …` instead of `refused — …`, so a passing
`lictor route` no longer prints lines that look like failures. JSON output keeps
the same statements in its `refused` list, and exit codes are unchanged.

## v0.5.21 — 2026-11-03

The cd hook no longer denies commands that cannot write into a repository:

- read-only `git branch` and `git tag` listings, such as `--contains`, `--list`,
  `--show-current`, `-vv` and a descending `--sort -committerdate`;
- literal write targets under `/tmp`, `/private/tmp`, `/var/tmp`, and the macOS
  temporary tree `/var/folders` that holds the default `$TMPDIR`, even after a
  leading `cd` into a repository;
- `go install` with a literal scratch `GOBIN`, including `GOBIN=/tmp`.

Writes that can reach a repository are still denied. A denial now adds a `why:`
line, such as "the > target is relative and the command has no leading
absolute cd", and names a shell variable it cannot expand. Denials still never
echo command arguments.

## v0.5.20 — 2026-11-03

Human `claim take`, `claim status`, `claim check` and `claim release` output now
shows only the latest release event, with its force flag and reason. Add
`--history` to print the complete human history. All four commands show tracked
and unpushed paths. The `achta.claim.v1` JSON document and stored history are
unchanged.

## v0.5.19 — 2026-10-10

Use an absolute file target, `git -C`, `make -C`, or a writer's `--repo` selector
when the harness removes a redundant cd. Intact absolute-cd chains also work
with exports, claims and heredocs. Each redirect and pipeline writer needs its
own anchor; explicit targets outside a leading cd are refused. Denials name
a working retry. A stripped cd followed only by a relative target still needs
an explicit location. The hook never infers that missing instruction.

Repository-owned wiki selection was re-measured for lictor, scrinium, legattus
and gograph on v0.5.18 and passes; no selection change is required.

## v0.5.18 — 2026-10-09

Slice checks find repository-owned wiki and llm-wiki records before parent records. They keep the same pin, co-versioned metadata, append-only log, identity and clean-tree checks. Ambiguous or unreadable local pages are refused.

## v0.5.17 — 2026-10-09

Read `achta journal brief` after a session resumes. It shows current claims,
repository state, gate results, witness commits, today's decision IDs and recent
owner notes. Save an answer with `achta journal note`; notes stay in private Git
metadata, with the newest 200 retained. The optional `achta hook journal` adds
the brief on compact or resume and stays silent on errors. Build with Go 1.27.2
and a checksum-pinned Staticcheck build that reads its export data.

## v0.5.16 — 2026-10-09

Run a long check with `achta gate run`. Keep its full output in a private log
inside Git metadata and read a short result in the terminal. The last 20 logs
remain. The command keeps the check's exit code and supports JSON output.
The existing absolute `cd` followed by a chained claim command is covered by
a regression test; it already passes on v0.5.15.

## v0.5.15 — 2026-10-06

Read Git settings, request Achta help, and preview wiki changes without a
working-directory refusal. Commands that change files still need an explicit
location. The release configuration check now runs the exact GoReleaser version
used by the release workflow through Go, without a separate global install.

## v0.5.14 — 2026-10-06

Claim a checkout before you write, so another slice can see who holds it and
how long it has been held. Claims stay in the checkout's Git directory and
work separately for linked worktrees. Status lists changed tracked files and
local commits that are not on the local upstream branch, without file contents
or a network call. Check before writing, release your claim when done, or record
a reason when you force another slice's release. All four commands support JSON.

## v0.5.13 — 2026-10-05

Wiki checks now report a changed Achta version in a generated header as a note when all other bytes match. Changed facts, wording, spacing, and malformed versions still fail. Derive previews remain exact, and explicit writes use the running version.

## v0.5.12 — 2026-10-05

- Install or upgrade Achta with Homebrew without a GitHub token. The cask now
  downloads all macOS and Linux archives from public release links.
- Reject download headers and private API links before publishing the cask.
  Keep checks for the version, archive checksums, older versions, and the copy
  published in the tap. Keep the macOS quarantine step in Homebrew's current format.

## v0.5.11 — 2026-10-05

- Read decision bodies from stdin with `decision add --body-file -`, using the
  same size limit and body checks as files. Empty input is refused and `--check`
  still writes nothing. Outside-workspace body files remain refused; the error
  points callers to stdin.
- Explain that `--prefix` selects an ID series and the section already holding
  it, including Identity and Platform examples. Help, README and capabilities
  now name stdin input.
- Add regression tests and a mutation-proved rule. Update release version
  fixtures and the decision-help expectation; decision allocation and insertion
  rules remain unchanged.

## v0.5.10 — 2026-09-17

- Scope `wiki check` with repeatable `--repo NAME` and `--exclude NAME=REASON`;
  explicitly report NOT judged pages without changing selected judgements.
- Enforce `wiki freshness` by default; label opt-in `--report-only` results.
- Default `wiki derive` to a read-only before/after preview; require `--write`
  for mutation, report written pages, and identify Achta/version in block headers.
- Pin only `verified_against`, `verified` and `updated`; preserve DERIVED and
  lead bytes and state that new lead prose belongs to the PM.
- Add `recipe check --expect-order` for ordered, occurrence-sensitive expectations.
- Prove explicit wiki selection isolates reads and writes. No routing defect
  reproduced at v0.5.9; `--wiki-dir` continues selecting a canonical direct wiki.

## v0.5.9 — 2026-09-08

### Fixed

- `hook cd` no longer treats file-descriptor duplication (`>&N` or `N>&M`) as
  a filesystem write, so common read-only pipelines such as `go test ./...
  2>&1 | tail` are allowed without a directory selector.
- Output redirected exactly to `/dev/null`, including `&>/dev/null`, is also
  read-only. A redirection whose next token is a file remains a write:
  `2>err.log`, `&>out`, and `1>>log` still require the unchanged directory
  rule.
- Eight new verdict cases were captured red against v0.5.8 and green after the
  target-aware fix. HOOK-CD-WORKDIR-1 was rehashed from `0d4b2bdb6bbb` to
  `e1f6f8c31790`; the declared Rulefloor stays 49/49.
- Source and exact version fixtures advance to v0.5.9. The stable hook contract
  remains `achta.hook-cd.v1`.

## v0.5.8 — 2026-09-08

### Added

- `achta hook cd` reads Bash PreToolUse JSON from stdin and blocks a
  committed-table writing statement unless the command first changes to an
  absolute or home-based directory, or every writing statement carries an
  absolute or home-based `-C` selector.
- Heredoc bodies are stripped, pipelines stay intact, and newline, semicolon,
  `&&`, and `||` form statement boundaries. Relative selectors deny; malformed
  or unsupported input warns and allows; unknown verbs are not writes.
- The committed table covers Git write verbs, `make`, write-mode Go and text
  tools, filesystem writers and redirections, `rulefloor rehash`, and every
  advertised Achta writer. The stable contract is `achta.hook-cd.v1`.
- A 46-case verdict table plus CLI integration tests cover the classification,
  selector, stdin, exit, diagnostic, and capability contracts.
- HOOK-CD-WORKDIR-1 raises the executable Rulefloor from 48 to 49. Removing
  `make` from the committed table made five wrong-directory cases fail before
  the source was restored byte-identically.
- Source and exact version fixtures advance to v0.5.8. This is a patch because
  it adds an opt-in hook without removing or changing an existing interface.

## v0.5.7 — 2026-09-06

### Changed

- Every v2 named-script replacement claim now cites the exact caller
  vocabulary used by its replay. `replacement check` requires that citation to
  match the digest-pinned replay record byte-for-byte.
- The new v0.5.6 replay evidence is vendored with its source-page SHA-256.
  `declared-route check` replaces `wiki/tools/rulefloor-install-gate.sh` only
  under declared-route-v2, cited at
  `../wiki/contracts/replacement-replay-2026-09-06-v0.5.6.md:124-156`. All 10
  exits agree, including fixture 07's document-wide second declaration.
- REPLACEMENT-VOCAB-CITATION-1 raises the executable Rulefloor from 46 to 47.
- The README's replacement command now documents count-v2, whose counted token
  cannot touch another digit or a dash. That correction prevents the `08` in a
  date from becoming a claim count and earns 17-of-17 exit parity for `count
  check` against `wiki/tools/count-claim-check.sh`, cited at
  `../wiki/contracts/replacement-replay-2026-09-06-v0.5.6.md:57-107`.
- Fixture g remains an explicit diagnostic difference: count-v2 reports target
  22 while count-v1 and the script report 4; all exit 1. The replacement claim
  is exit parity, not a claim of identical human diagnostics.
- COUNT-REPLACEMENT-VOCAB-1 raises the executable Rulefloor from 47 to 48.
- Source and exact version fixtures advance to v0.5.7. This is a patch because
  the release strengthens replacement evidence without removing a command or
  changing a stable schema identifier or exit contract.

## v0.5.6 — 2026-09-06

### Fixed

- `make verify` now runs `release-notes-check`, the exact Make target used by
  both release workflow stages. A release-note file accepted locally therefore
  reaches the same checked-in extractor path in CI.
- `cmd/release-notes` uses the source version when no explicit version is
  supplied, so the shared local and CI target needs no second version parser.

### Changed

- One optional leading `## Unreleased` section is accepted only while it
  contains substantive content. An empty section is forbidden and must be
  removed after its entries are folded into an exact version section.
- RELEASE-NOTES-LOCAL-PARITY-1 raises the executable Rulefloor from 45 to 46.

## v0.5.5 — 2026-09-06

### Corrected

- Reverted `count check` and `declared-route check` from `replaces` to
  `candidate`. The v0.5.4 manifest recorded equal exits for six rows whose
  cited replay records unequal exits; a citation that contradicts a claim is
  not parity evidence.

### Added

- `achta.replacement-claims.v2` turns replay citations into checkable inputs.
  Each replacement or retirement claim names a workspace-confined
  `achta.replacement-replay.v1` artifact, pins its SHA-256, and must match its
  verb/script identity, selftest citation, and complete fixture set row for
  row. Legacy v1 claim rows fail as uncheckable attestations.
- The committed replay evidence is vendored with its source path, source commit,
  and source digest as provenance. The frozen v0.5.4 manifest now fails on the
  six rows it contradicted: count `g` and declared-route `02`, `03`, `04`, `07`,
  and `10`. No replay was rerun and neither candidate was promoted.
- Release validation now requires an annotated tag object and still requires
  its dereferenced commit to equal HEAD. v0.5.4 remains untouched; future
  releases cannot repeat its lightweight-tag inconsistency.
- Two mutation-proved rules raise the executable floor from 43 to 45.

## v0.5.4 — 2026-09-06

### Changed

- `declared-route check` now treats a comment-only or whitespace-only workflow
  as an evaluated document with zero live scalars. With `per-file-any` it can
  pass; with the default exact-one route cardinality it is an evaluated exit 1.
- A workflow using the designated route must contain the exact caller-named
  required key once across the whole YAML document and once in the selected
  scope. A second job-level declaration can no longer hide beside a valid
  workflow-level declaration.
- `replacement-claims.json` records full 10-of-10 parity with
  `wiki/tools/rulefloor-install-gate.sh`, citing the script selftest and the
  frozen dual-replay table. Two mutation-proved rules raise the floor to 42.
- `count check` accepts repeatable caller-owned `--claim-target-pattern` and
  `--claim-assertion-pattern`. When both match within one blank-line-delimited
  paragraph, the smallest positive target count is checked against the exact
  distinct citations in that paragraph. This captures split assertion prose
  without inferring its vocabulary.
- `replacement-claims.json` records full 17-of-17 parity with
  `wiki/tools/count-claim-check.sh`, citing its selftest and the frozen replay
  table. COUNT-PARAGRAPH-COMPOSITION-1 raises the floor from 42 to 43.

## v0.5.3 — 2026-09-06

### Added

- `replacement check --file MANIFEST --claim-status STATUS
  [--claim-status STATUS]... [--json]` makes principle 10 executable. The
  caller declares which exact statuses assert replacement or retirement; for
  every matching verb-to-named-script entry Achta requires the script's own
  selftest-fixture citation, a dual-replay citation, and agreeing script and
  verb exit codes for every recorded fixture.
- `achta.replacement-claims.v1` is the canonical replacement-claim artifact.
  Candidate entries carry no replacement claim. Missing required evidence or
  exit disagreement is exit 1; malformed or unavailable evidence is exit 2.
  Achta does not run either implementation or infer replacement claims from
  prose.
- `make verify` now checks `replacement-claims.json`. A frozen v0.5.1 manifest
  names `count check`, `declared-route check`, and `mirror check --digest` as
  replacements without script-side replay; it fails with nine evidence
  violations and prevents regression to the two-release parity gap.
- `achta.replacement-check.v1` is advertised in capabilities, and
  REPLACEMENT-PARITY-CITATION-1 raises the executable Rulefloor from 39 to 40
  with a mutation proof.

## v0.5.2 — 2026-09-06

### Added

- `count check` now accepts repeatable `--claim-pattern`, repeatable
  `--proof-claim-pattern` and `--proof-pattern` with
  `--proof-within-lines`, optional `--claim-section-pattern`, and repeatable
  `--exempt-pattern`. These reproduce caller-classified CLAIM-vs-PROOF,
  last-matching-`## `-section, and next-nonblank-paragraph exemption mechanics
  without giving Achta ownership of the caller's prose vocabulary or proof
  meaning.
- `declared-route check` now accepts repeatable `--dir` and
  `--route-cardinality per-file-any`. Direct lowercase `.yml` and `.yaml`
  files are bytewise ordered. Under `per-file-any`, each workflow may contain
  zero or many configured routes, every workflow is still ban-scanned, and
  every file using the designated route must declare its required key exactly
  once at the selected YAML scope.
- `mirror check --digest-name NAME` selects one canonical digest record by its
  exact caller-supplied name, so records such as
  `tools/rulefloor-install-gate.sh` are supported. Omitting the flag preserves
  exact-basename selection. Record names and master bytes are never normalized.
- Three independent mutation proofs raise the executable Rulefloor from 36 to
  39. The stable machine schemas and 0/1/2 exit contracts are unchanged.

## v0.5.1 — 2026-09-06

### Added

- `declared-route check --file WORKFLOW [--file WORKFLOW]...
  --route-pattern REGEX [--route-pattern REGEX]...
  --ban-pattern REGEX [--ban-pattern REGEX]...
  --required-route-pattern REGEX --required-key KEY
  --required-scope JSON_POINTER [--json]` evaluates an
  explicit workflow set. Exactly one configured route alternative must occur
  per file and configured banned patterns must occur zero times. When the
  designated route is selected, its required key must occur exactly once in
  the selected YAML mapping.
- `--required-scope` is a caller-owned JSON Pointer such as `/env`, resolved
  through a real YAML syntax tree. A key under `/jobs/verify/env` does not
  satisfy `/env`; malformed, multi-document, missing, unsafe, or structurally
  ambiguous YAML is `cannot_evaluate`, exit 2. YAML comments and comment-only
  scalar lines are excluded from route and ban counts.
- `achta.declared-route-check.v1` reports each file's per-pattern counts and
  lines, the structurally scoped key count, and every 0/1 disagreement.
  Route, designated-route, banned-command, key, and scope vocabulary have no defaults. The
  command reads only confined regular files and invokes neither shell nor Git.
- A measured correctness requirement adds the stable
  `go.yaml.in/yaml/v3 v3.0.5` AST parser. A mutation-proved Rulefloor
  invariant raises the executable floor from 35 to 36.

- `count check --file MD [--file MD]... [--dir DIR]...
  [--total-pattern REGEX --part-pattern REGEX]
  [--claim-pattern REGEX --citation-pattern REGEX]
  [--count-alias TOKEN=N]... [--json]` checks two caller-declared structural
  relationships. Breakdown parts must sum to the stated total on their line;
  a configured count claim needs at least that many distinct exact citation
  matches in its blank-line-delimited paragraph. At least one complete pattern
  pair is required, and each count-bearing pattern exposes exactly one named
  `count` capture.
- Explicit files are evaluated before explicit directories; direct `.md` or
  `.MD` directory entries are evaluated in bytewise filename order. Achta owns
  decimal arithmetic, paragraph scope, and exact distinct-match counting. The
  caller owns every token and regular expression; non-decimal count tokens need
  explicit `--count-alias TOKEN=N` declarations.
- `achta.count-check.v1` reports every violation's file, line, rule,
  claimed count, observed count, and text. Achta refuses to infer that
  unconfigured prose makes a claim or that a matched citation proves a
  disposition. Exit 0 is clean, exit 1 is a structural disagreement, and
  unsafe, absent, malformed, ambiguous, or incomplete input is exit 2.
- A mutation-proved Rulefloor invariant raises the executable floor from 34 to
  35.

- `mirror check --master PATH --digest FILE [--mirror PATH]...` verifies that
  the SHA-256 recorded for the master's exact basename equals the digest of
  the master's exact bytes. Its additive `achta.mirror-check.v1` digest result
  names the digest file, selected line and basename, recorded digest, computed
  master digest, and `match` or `differs` status.
- Achta accepts a multi-record digest file only when exactly one canonical
  lowercase `sha256  name` record names the master's basename byte-for-byte.
  It refuses whitespace, line-ending, case, path, or content normalization.
  Digest disagreement is exit 1; absent, malformed, or ambiguous evidence is
  `cannot_evaluate`, exit 2.
- A mutation-proved Rulefloor invariant raises the executable floor from 33 to
  34.

## v0.5.0 — 2026-09-05

### Added

- v0.5.0 is the conversion-batch baseline intended for caller migrations. Its
  released capability surface includes `recipe check`, `ledger census`, `floor
  census`, `mirror check`, `parts lock`, `parts verify`, and `ledger rows`.
- `parts lock --dir DIR --lock FILE [--bump]` writes the canonical
  `achta.parts-lock.v1` artifact from direct `.txt` files, preserving its
  `VERSION` unless `--bump` explicitly increments it. `parts verify --dir DIR
  --lock FILE` recomputes exact SHA-256 bytes, requires every locked name at
  its digest, and rejects every unlocked `.txt` neighbor. Its stable
  `achta.parts-verify.v1` result names each `match`, `differs`, `absent`, or
  `unlocked` part; drift is exit 1 and unsafe, missing, malformed, or
  concurrently changing evidence is `cannot_evaluate`, exit 2.
- Achta owns the lock grammar because it writes the artifact: schema marker,
  `VERSION vN`, then unique bytewise filename-sorted `name sha256` records.
  Caller-specific section-heading references remain outside Achta.
- A mutation-proved Rulefloor invariant raises the executable floor from 31 to
  32.
- `ledger rows --file MD --id-cell N --prose-cell N --open-marker TEXT
  --closed-marker TEXT --identity-end-marker TEXT --completion-marker TEXT...
  --condition-marker TEXT... --quote-marker TEXT [--exempt-marker TEXT]...`
  checks caller-shaped Markdown ledger rows. An open ID cell conflicts with a
  configured completion literal unless an explicit exemption literal is
  present. A closed row containing a configured condition literal must carry
  exactly one quote marker followed by a double-quoted string whose bytes also
  appear elsewhere in the selected prose cell. `achta.ledger-rows.v1` reports
  line, rule, row identity, and text per violation under the 0/1/2 contract.
- Every vocabulary token is an explicit flag with no default. Achta refuses to
  infer that prose means completion, normalize a quote, or assert that a
  repeated condition was actually satisfied. The local implementation invokes
  no shell, performs no Git operation, and writes nothing.
- A mutation-proved Rulefloor invariant raises the executable floor from 32 to
  33.

## v0.4.5 — 2026-09-05

### Added

- `mirror check --master PATH --mirror PATH [--mirror PATH]...` replaces
  repeated file-copy comparisons with one workspace-confined, read-only verb.
  It computes SHA-256 over the exact bytes of the master and every mirror in
  caller order, reporting `match`, `differs` with both digests, or `absent` per
  mirror through the stable `achta.mirror-check.v1` interface. It never
  normalizes newlines, whitespace, encoding, or document meaning and invokes no
  shell or Git command. A master at the workspace root remains selectable when
  `--wiki-dir WORKSPACE/wiki` is used because that selector retains the parent
  workspace as the confinement root.
- An absent mirror is an evaluated non-identity and returns exit 1. An absent
  master has no reference bytes, is always `cannot_evaluate`, and returns exit
  2; no allowance flag preserves the former fail-open behavior.
- A mutation-proved Rulefloor invariant raises the executable floor from 30 to
  31.

## v0.4.4 — 2026-09-05

### Added

- `slice check --log-dir RELATIVE_PATH` optionally combines the automatically
  discovered frozen log file with regular files recursively found under an
  explicit repository-relative directory. Sources are ordered with the log file
  first and directory files in bytewise filename order. Existing source names
  must remain an exact prefix, and every existing file's headings must retain
  their prior sequence as a prefix, so lexically earlier additions, removals,
  reordering, and mid-file heading insertion fail. `--entries` is the exact sum
  of appended headings across both sources. The flag has no default because the
  caller owns the log-directory vocabulary; an explicitly missing, linked,
  unreadable, or overlapping directory is `cannot_evaluate`, exit 2. The verb
  retains its direct argument-vector Git reads and performs no shell invocation
  or Git mutation.
- A mutation-proved Rulefloor invariant, raising the executable floor from 29
  to 30.

## v0.4.3 — 2026-09-05

### Added

- `floor census --file CENSUS --repo REPO --bucket A,B,… --covered NAME
  --fence-heading TEXT [--marker C] [--count-sum RE] [--count-frozen RE]
  [--count-plain RE] [--allow-prefix TEXT] [--covers FILE] [--rulefloor PATH]`
  recounts a fenced completeness census. Against itself: an out-of-scope row
  naming a rule, a covered row without a citation, a covered row citing a rule
  the covers document does not know, a citation repeated in one row, a
  bucket-led line outside the fence, and a stated count the table
  contradicts. Against `rulefloor covers --json --repo REPO`, executed as an
  argument vector with no shell: a mutation-proven `file:Symbol` whose census
  rows never cite the rule, an unqualified covers entry, and a covers absence
  not on the frozen allowlist. Rulefloor absent or non-JSON is
  `cannot_evaluate`, exit 2, naming the resolved executable. The census
  vocabulary is the caller's: no bucket names, headings, markers or count
  phrases are built in. REFUSED, and reported in the document: whether a cited
  rule is ARMED — that needs RULE-FLOOR.md column parsing, Rulefloor's format.
- `rulefloor.covers.v1` joins the consumed Rulefloor input schemas.
- A mutation-proved Rulefloor invariant, raising the executable floor from 28
  to 29.

## v0.4.2 — 2026-09-05

### Added

- `recipe check --makefile PATH --target NAME [--expect-line S]...
  [--expect-file PATH] [--forbid-noop]` reads one target's recipe as text and
  refuses neutralizers: a line beginning `-` (before or after `@`) whose exit
  make ignores, a pipe (a `||` is not a pipe), a line ending `&`, a swallowed
  exit (`|| true`, `|| :`, `; true`, `exit 0`), and with `--forbid-noop` a
  command that is `true`, `:`, `echo` or `printf`. Expectations are equality,
  byte for byte, on the physical line without its leading tab — anything
  appended fails. Measured cause: macOS make 3.81 silently ignores
  `.SHELLFLAGS := -o pipefail -c`, so a static rule is the only guard there.
- `ledger census --file MD --dir [LABEL=]PATH... --tree [LABEL=]PATH... --ext E`
  recounts a markdown table against itself and against disk: per-mark counts
  and sums against the totals rows (`LABEL-MARK`, `LABEL-total`), the total row
  against every row summed, unique subjects, a present-marked row existing at
  exactly the stated size, a RETIRED row absent, and every file or subdirectory
  under a source rowed. Measured cause: a row added with the totals untouched
  passed every gate a workspace had.
- Two mutation-proved Rulefloor invariants, raising the executable floor from
  26 to 28.

## v0.4.1 — 2026-09-05

### Added

- `wiki check --only NAME[,NAME...]` selects which of `freshness` and `derive`
  to evaluate. The selected checks are the only ones evaluated and the only
  ones reported, in canonical order; the exit contract is unchanged and applies
  to the selection. An empty, unknown, or repeated name is invalid input:
  exit 2, nothing evaluated. This gives callers an enforcing freshness check
  on a working tree they have legitimately dirtied, which no command offered.
- `achta.wiki-check.v1` carries `wiki_dir`, the wiki directory Achta resolved,
  and the text output prints it first, so a pass against the wrong wiki is no
  longer silent.
- Two mutation-proved Rulefloor invariants for check selection and resolved
  wiki reporting, raising the executable floor from 23 to 25.

## v0.4.0 — 2026-09-05

### Added

- A repository-owned wiki under `wiki/`, including current facts, durable
  decisions, release history, and local maintenance rules.
- `co_versioned: true` freshness semantics for a wiki committed in the
  repository it describes, avoiding an impossible self-referential Git SHA.
- Two mutation-proved Rulefloor invariants for co-versioned freshness and
  repository-owned log precedence, raising the floor from 20 to 22.
- A global `--wiki-dir PATH` selector for directly choosing a repository-owned
  wiki. It accepts only the canonical direct `wiki` child with the required
  layout and is mutually exclusive with `--workspace`.
- A mutation-proved Rulefloor invariant for direct wiki selection, raising the
  executable floor from 22 to 23.

### Changed

- Slice checks prefer a repository-owned `wiki/log.md` over a root `log.md`.
- Achta-specific wiki information is no longer owned or duplicated by the
  parent workspace wiki.
- Capability and help output advertise `--wiki-dir` as a stable global option.
- Source version advanced to v0.4.0.

## v0.3.0 — 2026-09-04

### Added

- Parsed, name-singleton sibling repository pins in `gate-run.v1`, with clean
  HEAD and tree-digest capture during finalization and explicit repository
  mappings during checks.
- Reachability-aware witness staleness and `reachability classify`. A fully
  declared no-reach diff is reported as `proven_no_reach`; unmatched paths fail
  closed as `REQUIRED`, catch-all declarations are rejected, and machine output
  records every changed and excluded path.
- CI provenance fields for run URL, attempt, and SHA. Witness checks require a
  green, complete, clean commit tie on local HEAD ancestry and perform no fetch
  or network request.
- `witness earned`, which refuses a new witness cycle when the committed delta
  since the newest accepted witness contains only witness machinery paths.
- Declarative toolchain parity for workspace version pins, CI environment pins,
  and confined script SHA-256 values. Manifests cannot define commands.
- Exact machine fixtures and unit/integration coverage for all new interfaces.

### Changed

- Source version advanced to v0.3.0.
- Capability output now authoritatively lists `witness summarize`, the new
  reachability, earned-cycle, and toolchain commands, and their schemas.
- Existing shell witness implementations remain in compatibility shadow mode;
  retirement requires a later explicit parity-backed slice.

### Deferred

- Published-fix vulnerability policy remains in dedicated vulnerability
  analyzers because it is product- and ecosystem-specific rather than workspace
  bookkeeping.

## v0.2.5 — 2026-09-04

### Fixed

- Homebrew can evaluate the Achta Cask during `brew update` when
  `HOMEBREW_GITHUB_API_TOKEN` is absent. Private release downloads remain
  authenticated when the token is supplied to the install or upgrade command.

### Changed

- Source version advanced to v0.2.5.

## v0.2.4 — 2026-09-04

### Fixed

- The canonical verification gate now builds a current precise Gograph index
  before Rulefloor evaluates exact structural reach in a clean checkout.
- The authenticated Homebrew asset-API rewrite and derived-marker ordering fix
  are carried forward from the fail-closed, unpublished patch tags.

### Changed

- Source version advanced to v0.2.4.

## v0.2.3 — 2026-09-04

The v0.2.3 tag installed Gograph successfully but stopped at verification
before any GitHub release or Homebrew update was published because the clean
checkout had no precise graph yet.

### Fixed

- Release CI now installs Gograph from its executable package at
  `github.com/ozgurcd/gograph/cmd/gograph@v1.6.10`.
- The authenticated Homebrew asset-API rewrite and derived-marker ordering fix
  are carried forward from the two tags whose fail-closed verification gates
  stopped before publication.

### Changed

- Source version advanced to v0.2.3.

## v0.2.2 — 2026-09-04

The v0.2.2 tag stopped during tool installation before any GitHub release or
Homebrew update was published because the Gograph module root is not an
installable command package.

### Fixed

- The release runner now installs pinned Gograph v1.6.10 before Rulefloor
  evaluates exact structural reach, allowing the authenticated private-asset
  invariant to run in CI.
- The authenticated Homebrew asset-API rewrite and derived-marker ordering fix
  first tagged in v0.2.1 are carried into the publishable patch release.

### Changed

- Source version advanced to v0.2.2.

## v0.2.1 — 2026-09-04

The v0.2.1 tag stopped at its verification gate before any GitHub release or
Homebrew update was published because Gograph was absent from the CI tool
bootstrap.

### Fixed

- Homebrew downloads for the private Achta repository now use GitHub's
  authenticated release-asset API URLs instead of browser download URLs that
  return `404` for private assets.
- Release publication now fails closed unless all four generated archive URLs
  map exactly once to numeric GitHub asset API endpoints, retain the required
  authentication headers, and match the published checksums.
- Derived-block validation now rejects end-before-start and orphan end markers,
  closing a reproducible delimiter fuzz failure before publication.

### Changed

- Source version advanced to v0.2.1.

## v0.2.0 — 2026-09-04

### Added

- Deterministic `decision add` allocation and section-boundary insertion with
  check mode and the `achta.decision-add.v1` interface.
- Native wiki freshness, derived-block, local-upstream, and composed checks
  with four stable machine interfaces.
- Explicit witness init, step, finalize, and freshness-check operations while
  keeping command execution in Make or CI.
- Read-only landed-slice checks for Git ancestry, commit identity, changed-path
  safety, module boundaries, log appends, and wiki pins.
- Exact machine fixtures for every v0.2.0 interface.
- Exact Phase 1 human fixtures for wiki-pin and witness-summary output, plus
  completion coverage for pin dry-run/no-op, stale witnesses, amendment
  reconciliation, decision headings, and derived delimiters.
- A repository-local `make test-fuzz` target covering all five narrow parser
  families required by the specification.
- A GoReleaser-generated Homebrew cask published to `ozgurcd/homebrew-tap`
  after the private GitHub release succeeds.

### Changed

- `make verify` now runs Rulefloor in execute mode so armed Go-test bindings
  are executed as part of the repository gate.
- Release automation extracts and publishes only the exact version section
  matching the release tag.
- Source version advanced to v0.2.0.
- Command-local `--help` and `-h` now succeed without workspace discovery and
  emit the same stable top-level help as the global form.
- The advertised global `--quiet` option now suppresses successful human detail
  while preserving failures, JSON documents, and explicit timing output.
- Amendment reconciliation now resolves Rulefloor before invocation and reports
  the selected absolute executable in human and machine output.

### Security and compatibility

- Witness writers refuse stale HEADs, dirty initialization, unrelated working
  tree changes, and concurrent record replacement.
- Native wiki status checks use local Git facts only and never fetch.
- Decision insertion now rejects malformed decision-like headings across the
  register instead of silently ignoring them.
- Ledger-header differences now fail amendment reconciliation while remaining
  separately reported in machine output.
- Canonical mutations reparse their complete rendered document before atomic
  replacement, and workspace confinement rejects linked path components.
- Witness initialization validates an existing canonical record before atomic
  replacement and leaves malformed existing bytes unchanged.
- Existing `gate-run.v1`, wiki Markdown, and amendment formats remain
  compatible.
- Latest real-workspace shadow checks agree with the retained scripts: 10 fresh
  pages, six unchanged derived blocks, and 13 local wiki commits ahead.
- Capability limitations now state the precise boundary—no Git mutation—while
  canonical artifact edits remain explicitly advertised per command.
- Lifecycle and amendment commands now preserve the central exit contract by
  distinguishing evaluated refusals from malformed or unsupported input.
- Git subprocesses validate executable discovery first and identify the selected
  executable in bounded failure diagnostics.
- Git measurements pass `--no-optional-locks`, preventing read-only workspace
  checks from refreshing sibling repository index metadata.
- Homebrew publication refuses version downgrades and verifies the tap copy;
  download authentication is supplied at install time through
  `HOMEBREW_GITHUB_API_TOKEN`, so installation remains limited to users
  authorized for the private release. Tap credentials are checked for push
  access before GitHub release creation, preventing a known partial release.

### Deferred

- Unconditional amendment clearing.

## v0.1.0 — 2026-09-04

Initial private MVP release.

### Added

- Workspace-independent `version` and `capabilities` commands with stable,
  versioned JSON interfaces.
- Opt-in global `--timing`, rendered as the final `elapsed: Nms` human line or
  as `elapsed_ms` in the same single JSON document.
- Review-attested `wiki pin` updates with full-HEAD validation, suffix
  preservation, confined atomic replacement, and check mode.
- Strict `gate-run.v1` witness summaries with completeness, freshness, wall
  time, recorded-target time, and deterministic slow-target reporting.
- Deterministic amendment declaration and accepted-witness rebasing.
- Two-way amendment reconciliation through Rulefloor capability discovery and
  `rulefloor.ledger-diff.v1`.
- Exact machine fixtures, fuzz seeds, integration tests, a repository-local
  verification gate, and private release archives for macOS and Linux on amd64
  and arm64.
- Five armed Rulefloor invariants with measured mutation proofs covering
  workspace ambiguity, timed JSON, wiki review attestation, amendment
  reconciliation, and concurrent-write refusal.

### Security and compatibility

- Filesystem mutations are confined to the selected workspace and use
  same-directory atomic replacement with concurrent-change detection.
- Git and Rulefloor are invoked directly without a shell, with bounded output
  and execution time.
- Existing canonical wiki, witness, and amendment formats require no migration.

### Deferred

- Phase 3 `decision add` and broader wiki checks.
- Amendment clearing or automatic intent generation.
- Homebrew configuration, tap publication, and installation.
