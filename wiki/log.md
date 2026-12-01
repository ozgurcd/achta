# Achta Wiki Log

## [2026-09-04] release | achta-v0.2.0

Achta `3c4fc7a` completes the v0.2.0 native workspace workflows, expands the
repository floor to 13 armed mutation-proved rules, and adds authenticated
Homebrew Cask publication after private GitHub releases.


## [2026-09-04] fix | achta-v0.2.1

Achta `9349056` replaces private release browser URLs with authenticated GitHub
asset API URLs before publishing its Homebrew Cask, arms the invariant at a
14-rule floor, and rejects invalid derived-marker ordering found by fuzzing.


## [2026-09-04] fix | achta-v0.2.2-ci

Achta `af08a03` installs pinned Gograph v1.6.10 in release CI so Rulefloor can
evaluate the authenticated asset invariant's exact structural reach before
publishing v0.2.2.


## [2026-09-04] fix | achta-v0.2.3-ci

Achta `7b0e9ff` corrects the pinned Gograph installer to
`github.com/ozgurcd/gograph/cmd/gograph@v1.6.10`, matching the executable
package validated in isolation before the v0.2.3 tag.


## [2026-09-04] fix | achta-v0.2.4-ci

Achta `29e5c49` makes canonical verification build a current precise Gograph
index before Rulefloor exact-reach evaluation; an isolated clean-clone tool
installation plus `make verify` passed before tagging v0.2.4.


## [2026-09-04] release | achta-v0.2.4

Achta v0.2.4 published five private release assets and an authenticated
Homebrew Cask whose four API asset URLs and checksums match the GitHub release;
the release workflow completed successfully.


## [2026-09-04] fix | achta-v0.2.5-homebrew-evaluation

Achta `a23e0c9` makes Cask evaluation non-throwing when
`HOMEBREW_GITHUB_API_TOKEN` is absent while retaining the bearer header for
authenticated private release downloads; the Rulefloor rises to 15 armed,
mutation-proved invariants.


## [2026-09-04] release | achta-v0.2.5

Achta v0.2.5 published five private release assets and a verified Cask at
`ozgurcd/homebrew-tap`; token-less Ruby evaluation succeeds and all four
download checksums match the release manifest.


## [2026-09-04] tooling-adoption | achta-wiki-close

The wiki half of the close ran on hand-written heredocs. Under the owner ruling
that Achta v0.2.5 is the tool, each step was measured against its Achta command
on the same tree before anything moved.

Freshness agreed exactly: eleven fresh, none behind, none unpinned, none
unreadable, from both. Derive agreed: six pages scanned, none changed, from
both. Unpushed agreed on the counts and the commits, and Achta additionally
reports a behind counter ours never had.

The pin moved, and the measurement is the reason. The fear was that a canonical
writer would flatten the narrative these pin lines carry, since that line is
the durable record of what a slice proved. It does not. Run against a page whose
pin is a full paragraph, Achta changed exactly one token — the short sha to the
full forty-character one — and left every word intact. It is also stricter than
the heredoc it replaces: it refuses a sha that is not the repository HEAD, and
it requires an explicit attestation flag, so a pin cannot move just because a
command knew the sha. Our freshness gate accepts its form, Achta's agrees, and
a second run reports unchanged.

What stayed, stayed for reasons rather than inertia. The narrative sentence has
no Achta equivalent and is now written with the Edit tool instead of a heredoc.
Ledger rows, log entries and queue rows have no Achta command at all. The
freshness and derive scripts are not merely called but WIRED as named gate
targets, one of them inside another repo's verify, and replacing a gate is not
adopting a tool.

Deleted: the unpushed check. Its own header said it was wired into nothing, and
that was true — zero callers and no rule binding it. One stale mention survives
in a comment in the idp-oss Makefile, named rather than fixed because that repo
is out of scope here and a comment is not worth an appliance mint.

Two refusals, both recorded as findings rather than worked around. Achta
rejects a body file outside the workspace, which is a containment rule worth
having and was satisfied by moving the file inside. And it resolves that path
from the workspace ROOT, not the wiki, which cost a second attempt. Witness and
amendments were left alone by ruling: Achta's record carries no cross-repo pin
and our ledger rules are armed to our own tools, so adopting either would drop
the two-repo tie or strand a rule. This decision is P-058, and Achta wrote it.


## [2026-09-04] release | achta-v0.3.0

Achta `2a545cd` publishes v0.3.0 with cross-repository witness pins,
reachability-aware staleness, CI provenance, earned-cycle refusal, and
declarative toolchain parity; the GitHub release, Homebrew Cask, and installed
binary were verified at v0.3.0.


## [2026-09-05] governance | repository-owned-wiki

Achta-specific current facts, decisions, history, and release records moved
from the parent workspace wiki into this co-versioned repository wiki. The
parent governance now routes repositories with owned wikis locally and forbids
duplicate central records. Two mutation-proved rules raise the Rulefloor from
20 to 22 for co-versioned freshness and repository-owned log precedence.


## [2026-09-05] release | achta-v0.4.0

Achta v0.4.0 adds the explicit `--wiki-dir PATH` selector for repository-owned
wiki authority, rejects conflicts with `--workspace`, and raises the executable
Rulefloor from 22 to 23 with a measured parser mutation proof. The release
workflow publishes the matching private archives and Homebrew Cask metadata.


## [2026-09-05] release-fix | v0.4.0-source-version

The first v0.4.0 tag run stopped before publication because the source version
and exact machine fixtures still reported v0.3.0. They now advance together to
v0.4.0 so the tag, release binary, and toolchain version agree.


## [2026-09-05] feature | wiki-check-selection

A caller measured against v0.4.0 that no command enforces pin freshness on a
dirty working tree: `wiki check` couples freshness with derive, whose block
records `Working tree vs HEAD`, and `wiki freshness` only reports. `wiki check
--only NAME[,NAME...]` now evaluates and reports exactly the selected checks in
canonical order under the unchanged exit contract; an empty, unknown, or
repeated name is exit 2 with nothing evaluated, and naming every check is the
composed check. Selection is a set, not a per-check exit code (P-061).
Independently, `achta.wiki-check.v1` carries `wiki_dir` and the text output
prints it first, so a pass against the wrong wiki is no longer silent. Both
behaviors are armed with mutation proofs (WIKI-CHECK-SELECTION-1,
WIKI-CHECK-WIKI-DIR-1), raising the executable floor from 23 to 25. The
decisions register gained its missing `## Decisions` section because `decision
add` refused the page without one.


## [2026-09-05] release | achta-v0.4.1

The source version, exact machine contracts, human goldens, current release
facts, changelog, and release notes advance together to v0.4.1. The wiki-check
selection and resolved-wiki reporting entries move unchanged in substance from
Unreleased to the exact v0.4.1 heading. The executable Rulefloor remains 25.


## [2026-09-05] release-fix | structured-homebrew-postflight

Achta's cask publisher now fail-closed converts GoReleaser's deprecated
`postflight` hook into structured `postflight_steps` while retaining private
asset authentication and macOS quarantine handling. A mutation-proved rule
raises the executable Rulefloor from 25 to 26.


## [2026-09-05] feature | recipe-check-and-ledger-census

Owner ruling: new workspace tooling is an Achta command, never a new script
(P-062). Two identuum wiki gates were shell only because Achta had no verb for
them. `recipe check` reads one Makefile target's recipe as text and refuses
neutralizers — a `-` prefix whose exit make ignores, a pipe, a trailing `&`, a
swallowed exit, and with `--forbid-noop` a command that cannot fail — and
matches `--expect-line` / `--expect-file` by byte-for-byte equality, because a
prefix match let anything appended pass. The measured cause behind it is
macOS make 3.81 silently ignoring `.SHELLFLAGS := -o pipefail -c`. `ledger
census` recounts a markdown ledger table against its totals rows and against
files (`--dir`) or directories (`--tree --ext`) on disk: a row added with the
totals untouched, a stale size, a RETIRED subject still present, or an
unrowed entry all fail; the measured cause is exactly that first case passing
every gate a workspace had. Both are read-only, workspace-confined, and exit 2
when they cannot evaluate. Refused as outside the boundary: a rule that every
wiki script implementing `--selftest` has a check entry (it inspects other
scripts for a workspace convention) and gate-witness entry semantics (an
identuum Makefile convention) — `--expect-file` covers the latter byte-exactly.
RECIPE-CHECK-1 and LEDGER-CENSUS-1 are armed with mutation proofs; the
executable Rulefloor rises from 26 to 28. Both machine interfaces have exact
fixtures and the capabilities documents advertise them.


## [2026-09-05] release | achta-v0.4.2

The source version, exact machine contracts, human goldens, current release
facts, changelog, and release notes advance together to v0.4.2. The `recipe
check` and `ledger census` entries move unchanged in substance from Unreleased
to the exact v0.4.2 heading. The release workflow will publish the matching
Homebrew cask after the tag passes its independent verification job. The
executable Rulefloor remains 28.


## [2026-09-05] feature | floor-census

`floor census` gives the identuum wiki's last non-witness shell gate a verb.
It recounts a fenced completeness census against itself — an out-of-scope row
naming a rule, a covered row with no citation or citing a rule the covers
document does not know, a citation repeated in one row, a bucket-led line
outside the fence, a stated count the table contradicts — and against
`rulefloor covers --json`, executed as an argument vector the way `amendments
reconcile` executes Rulefloor: a mutation-proven pair no census row cites, an
unqualified covers entry, an absence not on the frozen allowlist. Rulefloor
absent is `cannot_evaluate`, exit 2, naming the resolved executable;
`rulefloor.covers.v1` joins the consumed input schemas.

The vocabulary decision (P-063): every piece of the census's vocabulary is a
flag — buckets, covered bucket, fence heading, marker, count patterns,
allowlist prefix — with no defaults; a canonical Achta-owned format was
rejected because it would make Achta the owner of a taxonomy it does not judge
and force a 1285-row rewrite; hardcoding identuum's tokens was rejected as the
same ownership mistake. Refused, and reported in the document: whether a cited
rule is ARMED, which lives in RULE-FLOOR.md's columns — Rulefloor's format.

Measured live against identuum's census with the real rulefloor: 1285 rows
(COVERED 227, OOS-L 9, OOS-O 6, OOS-P 953, OOS-T 90), frozen 26, plain 201,
covers 252 rules with 157 mapped, 45 absences all allowlisted, zero
violations — the same numbers the shell gate prints. FLOOR-CENSUS-1 is armed
with a mutation proof; the executable Rulefloor rises from 28 to 29.


## [2026-09-05] release | achta-v0.4.3

The source version, exact machine contracts, human goldens, current release
facts, changelog, and release notes advance together to v0.4.3. The `floor
census` entries move unchanged in substance from Unreleased to the exact
v0.4.3 heading; the executable Rulefloor remains 29.

Owner standing rule P-064 now makes the release boundary explicit: a release
is not complete at a local commit or green build. Source push, tag and private
release publication, Homebrew tap commit and push, and installation through
Homebrew are all required, with the installed binary's exact version and new
capability as the final proof.


## [2026-09-05] feature | slice-log-directory

`slice check --log-dir RELATIVE_PATH` combines the discovered frozen log file
with regular files recursively read from an explicit repository-relative
directory. The file is first and directory paths follow in deterministic
bytewise filename order; old filenames must remain a prefix, and old headings
must remain a prefix inside each existing file. A lexically earlier file,
removal or reordering, or a heading inserted before an old heading therefore
fails. `--entries` counts appends across both sources. Explicit missing, linked,
unreadable, or overlapping directories are `cannot_evaluate`, exit 2; only no
log file plus no flag skips. The verb keeps direct argument-vector Git reads and
does not invoke a shell or mutate Git.

Decision P-065 keeps the directory name caller-owned, parallel to P-063's census
vocabulary: auto-detecting `log/` would make Achta own an Identuum migration
convention and could silently widen another workspace's evidence. The new
SLICE-LOG-DIRECTORY-1 invariant is mutation-proved: disabling the filename-order
guard made a lexically earlier file pass, so the bound test failed; restoring
the guard returned it green. The executable Rulefloor rises from 29 to 30.


## [2026-09-05] release | achta-v0.4.4

The source version, exact machine contracts, human goldens, current release
facts, changelog, and release notes advance together to v0.4.4. The `slice check
--log-dir` entries move unchanged in substance from Unreleased to the exact
v0.4.4 heading; the executable Rulefloor remains 30. A lexically later tracked
directory fixture joins this release commit, allowing the installed Homebrew
binary to prove that it counts the release's frozen-file heading plus the
directory heading and fails when an additional expected heading is nowhere.


## [2026-09-05] feature | mirror-check

`mirror check --master PATH --mirror PATH...` replaces three repeated
master/copy comparisons with one read-only, workspace-confined surface. It
computes SHA-256 over exact bytes in caller order and reports `match`, `differs`
with both digests, or `absent` per mirror. No newline, whitespace, encoding, or
semantic normalization exists. With `--wiki-dir WORKSPACE/wiki`, the retained
workspace root permits a root-level master and wiki-contained mirrors.

Decision P-066 makes the old fail-open explicit and rejects it: an absent master
has no reference bytes and is always `cannot_evaluate`, exit 2, without an
allowance flag. An absent mirror is an evaluated non-identity, exit 1. The verb
invokes no shell or Git command and mutates nothing. MIRROR-BYTE-IDENTITY-1 is
armed after inversion of the digest-equality branch made identical inputs fail
both the domain and CLI tests; restoration returns green. The executable
Rulefloor rises from 30 to 31.


## [2026-09-05] release | achta-v0.4.5

The source version, exact machine and human fixtures, current wiki facts,
changelog, and release notes advance together to v0.4.5. The `mirror check`
entries move unchanged in substance from Unreleased to the exact v0.4.5
heading; the executable Rulefloor remains 31. The committed master, identical,
and one-byte-changed fixtures support final proof through the Homebrew-installed
binary after the authorized source, tag, release, and tap publication steps.


## [2026-09-05] feature | parts-lock-and-verify

`parts lock --dir DIR --lock FILE [--bump]` writes the canonical
`achta.parts-lock.v1` schema marker, `VERSION vN`, and one exact SHA-256 record
per direct `.txt` part in bytewise filename order. `parts verify` recomputes the
closed set, names edited, absent, and unlocked files, returns exit 1 for drift,
and preserves exit 2 for missing, malformed, unsafe, or concurrently changing
evidence. Neither command invokes a shell or Git.

P-067 records the ownership boundary: Achta owns the format it writes, while
the canonical document and heading vocabulary behind section references remain
the caller's semantic analyzer. PARTS-LOCK-1's mutation disabled unlocked-file
detection; the bound CLI test then observed an extra part passing at exit 0.
Restoration returned green and raised the executable floor from 31 to 32. The
source remains v0.4.5 and the changelog and release-note entries stay under
Unreleased; no release or remote action belongs to this slice.


## [2026-09-05] feature | ledger-row-rules

`ledger rows` reads caller-selected ID and prose cells using exact, required
open, closed, identity-end, completion, condition, and quote markers plus
optional exemption markers. An open row with an explicit completion marker and
no exemption fails. A closed conditional row fails unless the quote marker is
followed by a non-empty double-quoted string whose bytes occur elsewhere in the
same prose cell. Violations name line, rule, row identity, and text under
`achta.ledger-rows.v1`; invalid, unsafe, ambiguous, or vocabulary-free input is
`cannot_evaluate`, exit 2.

P-068 records the line Achta will not cross: no natural-language completion
inference, quote normalization, or claim that a repeated condition was actually
satisfied. The command invokes no shell or Git process and writes nothing.
LEDGER-ROWS-1 is armed after disabling the open-completion branch made the
real-ledger-shaped completion fixture pass at exit 0; the CLI and domain tests
both went red, and restoration returned them green. The executable floor rises
from 32 to 33. Version remains v0.4.5, entries stay under Unreleased, and no
remote or release action belongs to this slice.

## [2026-09-05] release | achta-v0.5.0

The source version, exact machine and human fixtures, current wiki facts,
changelog, and release notes advance together to v0.5.0. The two unreleased
conversion entries move unchanged in substance under the exact v0.5.0 heading,
and the complete caller-migration baseline names `recipe check`, `ledger
census`, `floor census`, `mirror check`, `parts lock`, `parts verify`, and
`ledger rows`. The executable Rulefloor remains 33.


## [2026-09-06] feature | mirror-recorded-digest

`mirror check --digest FILE` compares the SHA-256 of the master's exact bytes
with a canonical lowercase `sha256  name` record. It reports the digest file,
selected line and exact basename, recorded hex, and computed master hex. A
valid disagreement is exit 1; absent, malformed, or ambiguous digest evidence
is `cannot_evaluate`, exit 2. Mirrors are optional when the digest is present,
and the command remains workspace-confined, read-only, and free of shell or Git
invocation.

P-069 binds the record to the master's exact basename. Multi-record files are
accepted only when every line is canonical and exactly one record applies;
differently named or duplicate applicable records cannot evaluate. Achta
refuses case, whitespace, line-ending, path, and content normalization. The
new MIRROR-RECORDED-DIGEST-1 invariant is mutation-proved and raises the
executable Rulefloor from 33 to 34. The source remains v0.5.0, the release notes
stay under Unreleased, and no remote or release action belongs to this slice.

## [2026-09-06] feature | count-relationship-check

`count check` accepts explicit Markdown files and caller-named directories of
direct Markdown files. Caller-supplied total and part patterns drive
line-scoped breakdown arithmetic; caller-supplied claim and citation patterns
drive distinct exact citation counts within blank-line-delimited paragraphs.
Count-bearing patterns expose one named `count` capture, and explicit aliases
are the only non-decimal vocabulary.

P-070 accepts both structural halves while refusing the semantic leap: Achta
does not infer that unconfigured prose claims a fix or that a matched citation
proves a disposition. Bad sums and citation undercounts fail, missing or
ambiguous inputs cannot evaluate, and correct fixtures remain clean. The
CLAIM-COUNT-RELATIONSHIPS-1 mutation proof raises the executable Rulefloor from
34 to 35. The source remains v0.5.0, all release entries stay under Unreleased,
and no remote or release action belongs to this slice.

## [2026-09-06] feature | declared-route-check

`declared-route check` reads explicit workflow YAML files, counts exactly one
caller-patterned route alternative, rejects caller-patterned banned text, and
when the caller-designated route is selected requires an exact caller-named key
once in a caller-selected JSON-Pointer mapping scope. YAML comments and
comment-only scalar lines do not count.
Malformed, multi-document, absent, unsafe, or ambiguous input cannot evaluate.

P-071 accepts YAML syntax because mapping scope is portable structure, not
caller meaning. The stable `go.yaml.in/yaml/v3` node parser is the measured
correctness exception to the standard-library preference; line-level scope
inference and all default route vocabulary are refused. A mutation that let a
nested job key satisfy absent workflow `/env` made both domain and CLI tests
red because the job-level fixture passed at exit 0. Restoration returned green,
and DECLARED-ROUTE-YAML-SCOPE-1 raises the executable floor from 35 to 36. The
source remains v0.5.0, entries stay under Unreleased, and no remote or release
action belongs to this slice.

## [2026-09-06] release | achta-v0.5.1

The source version, exact machine and human fixtures, current wiki facts,
changelog, release notes, and project specification advance together to
v0.5.1. The recorded-digest, count-check, and declared-route entries move
unchanged in substance from Unreleased to the exact v0.5.1 heading. The
specification records `go.yaml.in/yaml/v3 v3.0.5` as Achta's first external Go
module dependency and the measured correctness exception for true YAML scope.
The executable Rulefloor remains 36.

## [2026-09-06] release | achta-v0.5.2-retirement-gaps

Three measured script-retirement failures are covered without importing caller
meaning. `count check` gains additive claim patterns, explicit claim/proof
comparison, last-matching-section scope, and caller-patterned next-paragraph
exemptions. `declared-route check` gains deterministic direct workflow
directories and opt-in per-file-any cardinality while retaining all-file ban
scanning and one scoped declaration in every route-using file. `mirror check
--digest-name` selects one exact opaque record name, including path-shaped
names, without normalization.

P-072 through P-074 record the boundaries. Achta still refuses to infer prose
claims, proof truth or relevance, route vocabulary, and normalized mirror
identity. Separate mutations made each new rule's focused test red; byte-exact
restoration returned the focused suite green. COUNT-RETIREMENT-PARITY-1,
DECLARED-ROUTE-PER-FILE-ANY-1, and MIRROR-DIGEST-NAMED-RECORD-1 raise the
executable Rulefloor from 36 to 39. Source, exact fixtures, changelog, release
notes, current wiki facts, and the release line advance together to v0.5.2.

## [2026-09-06] release | achta-v0.5.3-replacement-parity-gate

Principle 10 is now executable. `replacement check` reads the canonical
`achta.replacement-claims.v1` manifest and requires every caller-designated
verb-to-named-script replacement or retirement claim to cite the script's own
selftest fixtures, cite a recorded replay of both implementations, and record
agreeing exit codes for each fixture. Achta refuses natural-language claim
inference; exact claim statuses are caller flags with no default and candidate
entries make no claim.

The frozen v0.5.1-shaped claims for `count check`, `declared-route check`, and
`mirror check --digest` fail with nine missing-evidence violations. Disabling
the selftest citation branch made the focused rule test red with two violations
instead of three; restoration returned green. P-075 records the boundary,
REPLACEMENT-PARITY-CITATION-1 raises the executable floor from 39 to 40, and
source, fixtures, release documents, and current wiki facts advance together
to v0.5.3.

## [2026-09-06] feature | declared-route-full-replay-parity

The frozen replay at
`../wiki/contracts/replacement-replay-2026-09-06.md:117-128` now agrees on all
10 `rulefloor-install-gate.sh` selftest fixtures. Comment-only workflows are
evaluated as zero live scalars, so `per-file-any` passes them while exact-one
reports an evaluated mismatch. A designated-route workflow must carry the
caller-named key exactly once across its whole YAML document and exactly once
in the selected scope, closing the job-level second-declaration gap.

Both mechanics went red independently: restoring the empty-document refusal
made `TestCheckTreatsCommentOnlyDocumentsAsEmpty` fail with `empty YAML
document`; disabling the document-wide disagreement made
`TestCheckRejectsDocumentKeyDuplicates` pass the two-version fixture. Exact
restoration returned both tests green. DECLARED-ROUTE-EMPTY-DOC-1 and
DECLARED-ROUTE-DOCUMENT-KEY-1 raise the executable floor from 40 to 42, and
`replacement-claims.json` flips only `declared-route check` to `replaces`.

Mirror remains a candidate. An absent digest is missing required evidence and
therefore exit 2, while a valid disagreeing record is exit 1. A path-form
record name is opaque caller vocabulary and requires exact `--digest-name`;
there is no path normalization fallback. Two vendored-copy cases remain
unreplayed, so no mirror replacement claim is made.

## [2026-09-06] feature | count-full-replay-parity

`count check` now composes two caller-owned, repeatable pattern families: a
count-bearing target and an assertion anywhere in the same blank-line-delimited
paragraph. When both occur, the smallest positive target count becomes one
citation-backed claim. This is a generic mechanic with no target-noun or
assertion-verb defaults; it does not infer prose meaning and does not use a
paragraph-spanning expression fitted to replay fixture g.

The frozen table at
`../wiki/contracts/replacement-replay-2026-09-06.md:53-71` consequently agrees
on all 17 `count-claim-check.sh` selftest fixtures. Disabling assertion
recognition made both domain and CLI tests red: the four-target paragraph
returned pass with zero claims. Restoration returned green.
COUNT-PARAGRAPH-COMPOSITION-1 raises the executable floor from 42 to 43, and
`replacement-claims.json` flips `count check` to `replaces`. Declared-route
remains `replaces`; mirror remains `candidate`.

## [2026-09-06] release | achta-v0.5.4-claim-flip

Source, exact version fixtures, project status, changelog, release notes, and
current wiki facts advance together to v0.5.4. The declared-route and count
parity entries move unchanged in substance from Unreleased to the exact
v0.5.4 headings. The release is a patch because it closes measured gaps in two
existing verbs and adds caller-opted pattern vocabulary without removing or
renaming a command, changing a default, or changing a stable machine schema.
The executable Rulefloor remains 43.

## [2026-09-06] correction | retract-contradicted-replacement-claims

`replacement-claims.json` returns `count check` and `declared-route check` to
`candidate`. Their v0.5.4 rows asserted equal exits where the cited committed
replay records six differences, so neither named-script replacement claim is
currently supportable. Current specification and repository facts are corrected
without rewriting the historical v0.5.4 release record.

## [2026-09-06] feature | check-replacement-citations

`replacement check` now requires v2 claims to cite a workspace-confined
`achta.replacement-replay.v1` artifact, pin its exact SHA-256, and match its
complete verb/script fixture record. The committed v0.5.3 replay table is
vendored without rerunning either implementation; the frozen v0.5.4 claim state
fails on count `g` and declared-route `02`, `03`, `04`, `07`, and `10`. Legacy
v1 claims are explicitly attestations, both live dispositions remain
`candidate`, and a second armed rule makes future release workflows reject
lightweight tags. The executable Rulefloor rises from 43 to 45.

## [2026-09-06] release | achta-v0.5.5-checkable-replay

Source and exact version fixtures advance to v0.5.5. The correction and
checkable replay-evidence entries move unchanged in substance under the exact
release headings, while both named-script dispositions remain `candidate`.
The release workflow now requires an annotated tag, and the executable
Rulefloor remains 45.

## [2026-09-06] release | achta-v0.5.6-release-notes-parity

`make verify` and both release workflow stages now invoke one
`release-notes-check` target backed by the checked-in extractor. An optional
Unreleased section must be non-empty, the v0.5.5 tag remains untouched, source
and exact fixtures advance to v0.5.6, and RELEASE-NOTES-LOCAL-PARITY-1 raises
the executable Rulefloor from 45 to 46.

## [2026-09-06] feature | declared-route-earned-flip

`replacement check` now requires every claimed v2 row to name the exact caller
vocabulary and match that citation against the digest-pinned replay record.
The v0.5.6 replay is vendored and `declared-route check` becomes `replaces`
only under declared-route-v2 at the cited source lines, where all 10 selftest
fixtures agree and fixture 07 preserves THE-SECOND-INSTALL. Count and mirror
remain candidates. REPLACEMENT-VOCAB-CITATION-1 raises the executable floor
from 46 to 47.

## [2026-09-06] feature | count-check-earned-flip

The README's counted-target pattern advances to count-v2, excluding decimal
digits that touch another digit or a dash. The pinned v0.5.6 replay records all
17 `count-claim-check.sh` selftest exits agreeing under that vocabulary, so only
that named claim becomes `replaces`. Fixture g remains an explicit human-output
difference: count-v2 reports 22 where the script reports 4, while both exit 1.
COUNT-REPLACEMENT-VOCAB-1 raises the executable floor from 47 to 48; mirror
remains candidate.

## [2026-09-06] release | achta-v0.5.7-earned-replacements

Source, exact version fixtures, project status, changelog, release notes, and
current wiki facts advance together to v0.5.7. The declared-route and count
claims ship separately earned on their named replay vocabularies; mirror stays
candidate, the fixture-g 22-versus-4 diagnostic difference remains explicit,
and the executable Rulefloor remains 48.

## [2026-09-08] release | achta-v0.5.8-cd-hook

`achta hook cd` adds the workspace-independent `achta.hook-cd.v1` Bash
PreToolUse contract. It strips heredoc bodies, preserves pipelines, splits only
the declared statement operators, and denies committed-table writes without an
initial absolute or home `cd` or an absolute or home `-C` on every writer.
Unknown verbs are non-writes and unparseable input warns and allows. The
46-case verdict table covers the complete committed vocabulary;
HOOK-CD-WORKDIR-1 is mutation-proved by removing `make`, raising the executable
Rulefloor from 48 to 49. Source, exact fixtures, release documents, and current
co-versioned wiki facts advance together to v0.5.8.

## [2026-09-08] release | achta-v0.5.9-cd-hook-redirect

The v0.5.8 hook classified every output-redirection token as a file write,
blocking descriptor duplication and `/dev/null` sinks in ordinary read-only
commands. Eight new verdict cases reproduce the shipped defect before the
target-aware correction: `>&N`, `N>&M`, and exact `/dev/null` output now allow,
while numeric and combined redirects to real files still deny. The leading
absolute `cd` rule is unchanged. HOOK-CD-WORKDIR-1 was rehashed without a new
declaration, so Rulefloor remains 49/49; source, exact fixtures, release
documents, and current co-versioned wiki facts advance to v0.5.9.


## [2026-09-17] change | THE-WIKI-TOOL-THAT-SAYS-WHAT-IT-DOES

Measured the v0.5.9 source at 6a6e7df using fixture workspaces. Added explicit
repository selection/exclusion with reasons, aligned freshness enforcement,
made derive preview read-only by default with explicit writes and versioned
headers, confined pin edits to the pin and both dates, and added opt-in ordered
recipe expectations. Updated command help, specification and consumer migration
directions. No consumer repository was modified and no release is made here.

The brief overstates three claims at this head: derive already has --check;
pin already preserves lead text; --wiki-dir routing already selects the canonical
wiki for writes. Regression fixtures retain those truths. Existing expectations
for rewriting DERIVED Repo HEAD and naming a retired script are replaced with
byte-preservation and current-producer assertions. Detailed red/green evidence,
assertion counts, and open boundaries are recorded in docs/wiki-behavior.md.


## [2026-09-17] release | v0.5.10

The owner authorized the next patch from b56021a: annotated tag, fast-forward
main/tag push, repository Release workflow, archive checksum verification and
Homebrew upgrade with installed-byte comparison. Source and exact version
fixtures advance to v0.5.10; the Unreleased notes become this release's notes.
The existing workflow publishes and verifies only Casks/achta.rb in the tap,
including its single commit and ordinary main push. The release requires full
local validation before publication and comparison of the installed executable
with its published archive. No consumer repository is part of this release.


## [2026-10-05] release preparation | ACHTA-0.5.11

Prepare bounded stdin decision bodies, prefix help, and capability input forms
for v0.5.11. The baseline de3395b returned a missing-file error for stdin;
new regressions reproduce it and pass with the change. A disabled stdin branch
turns four success/check cases red again; restoration is green. Rulefloor owns
the new DECISION-STDIN-1 row (50 armed, mutation-proved rules). Owner RESUME 2 authorizes the release testVersion and four version/capability
fixtures to advance to v0.5.11, and only the decision-help case to check the
global help prefix and required flags. Other existing test cases stay unchanged.
The first full verification failed on these now-authorized expectations; this
is retained as a measured failure, not a successful verification. Source Version
is v0.5.11.

See docs/achta-0.5.11.md for measurements, invocation corrections and the complete
read-only consumer-reference census. No consumer pin is moved. Filing those
references in the read-only parent queue is declined because this brief permits
writes only in Achta; the open list remains in that evidence document. The
existing outside-path and filename restrictions remain; stdin shares the existing
body validator, not a new secret-content classifier. The stale v0.5.9 specification
status is corrected to this release. Full repository verification precedes the
commit, annotated tag, single tag-triggered Release workflow and cask installation.


Owner RESUME 3 authorized one compliant retry after the identity-read hook
refusal; it succeeded. Verification after RESUME 2 exited 0, including all
50 Rulefloor bindings and owned wiki checks. The parent-only postcheck is not
applicable to this independently owned wiki: its required parent page/log would
violate Achta's AGENTS.md, so no duplicate record is created. Release completion
still requires published-archive and installed-binary evidence in the final report.

## [2026-10-05] release | ACHTA-0.5.12 public Homebrew downloads

Owner-authorized v0.5.12 replaces private API download rewriting with public
release URLs and removes installer headers. An anonymous v0.5.11 checksum
download returned HTTP 200. The helper remains necessary for structured
postflight conversion and now refuses headers, API URLs, and missing, duplicate
or foreign downloads. Existing checksum, version, downgrade, idempotency and
remote-copy publication checks remain.

The public contract tests failed on the previous configuration and passed after
the change. A real GoReleaser snapshot initially exposed a configuration gap:
its version was 0.5.11-SNAPSHOT-3f2bae2 but its URLs used the literal v0.5.11 tag.
Owner RESUME 1 authorized repair. An explicit url.template now preserves Ruby's
version interpolation; the rebuilt snapshot passed all four URL/checksum pairs,
and the old token cask remained refused. Rulefloor amendments preserve all 50
rows and supersede changed proofs with measured observations.

Source version, the CLI test constant and four version/capability fixtures move
only from v0.5.11 to v0.5.12. Live private-distribution claims are corrected;
historical entries remain. Gograph individual reviews passed; whole-change
review cannot traverse deleted declarations, so its complete historical change
census records those deletions. Hook refusals were resumed or retried only in
owner-authorized compliant forms. Full make verify precedes the commit; the
annotated tag triggers one release workflow, whose publication and local brew
installation evidence belong in the final report. No adjacent item is deferred.

## [2026-10-05] release | ACHTA-0.5.13 generator header comparison

The CLI fixture fails on 602769e v0.5.12 with exit=1 want=0 and derive fail
for LF and CRLF version-only drift. The check-only wrapper reports both versions
as an explicit note; fact, wording, spacing and invalid-version controls remain
red, while exact derive previews and running-version writes are preserved.
WIKI-DERIVE-HEADER-VERSION-1 adds the observed red proof; existing tests change
only their release-version constant. Full verification precedes publication.
The source and four version/capability fixtures advance to v0.5.13.

The parent wiki is read-only. Its make check records GATE-RUN.txt on a clean
tree, so its proof requires the existing dirty-tree non-minting path or an
owner-authorized read-only alternative. No parent wiki content is changed here.
Lictor consumer pins are a separately authorized follow-up after installation.

## [2026-10-06] release | ACHTA-CLAIM

Baseline `5407b0a` was clean, equal to origin/main, and reported v0.5.13.
The new CLI fixture first failed with `claim check exit=2 want=0: achta:
unknown command "claim"`; help lacked the explicit checkout selector. The
implemented take, status, check and release lifecycle now passes. Fixed-clock
fixtures cover holder/age refusal, retained forced-release actor and reason,
tracked paths with and without claims, reverted local commits, missing upstream,
worktree isolation, concurrent takes and safe refusal without state changes.

New safety tests first found `malformed state accepted`, `linked Git directory
accepted for claim writes`, and `filename changed: ["leading newline.txt"]`.
The corrected decoder, metadata check and NUL-delimited diff-tree reader pass.
Disabling the other-holder guard made TestOwnershipAtFixedClock fail with
`take: status=pass error=<nil> reason=`; restoration passed. Rulefloor records
CLAIM-OWNERSHIP-1, increasing its armed, proved rows from 51 to 52. The existing
advertised-writer test exposed missing take/release entries in the hook's table;
adding those entries passes without altering the existing rules.

The source version, CLI test constant and four exact version/capability fixtures
advance from v0.5.13 to v0.5.14. Capability fixtures additionally enumerate the
four new commands and their two schemas. The old human fixture failed with
`want: achta v0.5.13` versus `got: achta v0.5.14`; revised fixtures pass.
Race-enabled claim and CLI tests pass. Complete verification precedes the release
commit; the annotated tag triggers publication once. The installed-binary proof
reuses the lifecycle and input-refusal tests through ACHTA_CLAIM_BINARY.

Claims are advisory, have no expiry and remain in private per-worktree Git
metadata. A missing upstream is unknown and refuses an unclaimed check; no fetch
or tracked-file write is performed. Release history is retained within the
bounded state artifact. All claim writes in this work use temporary fixtures.
No consumer gate or parent wiki is changed. The brief's baseline is correct;
no adjacent item is deferred. The release pin check's existing v0.4.4 consumer
warning is outside this task's scope; filing a duplicate parent queue entry is
declined because the parent wiki is read-only here.

The first full verification passed tests and vet, then staticcheck reported
`internal/gitstate/checkout.go:28:15: error strings should not be capitalized
(ST1005)`. Lowercasing that new error message is an in-scope correction under
P-076; staticcheck and the full gate are rerun before publication.

## [2026-10-06] release | ACHTA-0.5.15

Baseline `9eee610` matched origin/main and was clean; installed Achta was
v0.5.14 with module agreement pass. The new read-only fixture failed on the
old classifier: `verdict=deny want=allow; statement 1 (git config)` for reads,
with equivalent denials for Achta help and derive previews. All 54 original
verdict-table cases, including its 30 denial cases, remain unchanged. The
advertised-writer fixture now supplies `wiki derive --write` so it continues
to exercise the actual writer. Git config mutations, redirects, pipelines,
chained writers, and help-looking option values remain refused without a
selector. The additional preserved-write fixture passed on the old logic too.

The old release command failed with `zsh:2: command not found: goreleaser`.
TestPinnedReleaseCheck then failed with `No rule to make target release-check`.
The new shared Make target runs GoReleaser v2.17.0 through Go, matching
release.yml:12, and the workflow invokes it before artifact creation.
The real invocation reported `1 configuration file(s) validated`.
HOOK-CD-READS-1 and RELEASE-PINNED-CHECK-1 record these red observations;
Rulefloor's armed floor increases from 52 to 54 without removing any rule.

The source version, CLI test constant and four exact fixtures change only
v0.5.14 to v0.5.15: testdata/human/version.txt, human/capabilities.txt,
machine/version.json and machine/capabilities.json. The release recipe,
README, specification and current local wiki claims describe the new behavior.
The README and specification writer lists had omitted claim take/release,
although hookcd.go already classified both; their live lists are corrected.

Gograph source calls initially omitted the active session's required intention;
each returned `requires an intention. Please supply the --intention (-i) flag
stating your technical rationale.` Corrected calls succeeded. No permission,
owner or PreToolUse hook refused an action. Whole-change review and session
audit precede full verification. The authorized annotated tag triggers one
release workflow; published artifact, cask and installed-hook proofs are
reported at the close. Lictor's pin update is separately authorized; no claims
are taken and no other checkout is written. The parent pin check passed with
its existing v0.4.4-behind-v0.4.5 warning. Filing that warning again is declined:
the parent wiki is read-only and the consumer pins are outside this brief.

Brief detail: the existing repository has no release-check target or documented
bare goreleaser recipe; the PATH-dependent check was the measured prior manual
command. The new Make target and documented release procedure close that gap.

## [2026-10-09] release | ACHTA-GATE-RUN

Prepare v0.5.16 with explicit gate output capture. Make and CI keep their plans
and verdicts; gate run keeps the full combined log inside checkout Git metadata,
retains 20 logs, preserves child exit codes and returns one bounded summary or
one versioned JSON document. Arguments and potentially sensitive lines are
withheld. The full log remains private raw output. Linked worktrees retain their
own logs, and concurrent runs refuse rather than delete an active log.

Red at cd1bfef: TestGateRunFullLogAndExit (exit 2 instead of 7),
TestGateRunSummaryAndRetention (exit 2 instead of 3),
TestGateRunChildFlagsAndWorktree and TestGateRunHelpAndCapabilities failed.
The focused tests then passed, including fresh-record preference, stale-record
fallback and linked-directory refusal. GATE-RUN-LOG-1 records the observed red.
The baseline hook package passed 171 tests, including 54 original verdict cases.
No original hook verdict changes; the newly advertised gate writer is guarded.

Brief correction: the exact absolute-cd && claim command already passes on
v0.5.15, as does its newline form. Regression coverage preserves both; there
is no justified parser relaxation. A separate help-only rulefloor rehash call
was denied by achta hook cd; its named absolute-cd retry was used.

Decisions: arguments are withheld rather than echoed, log directories are 0700
and logs 0600, summaries ignore unchanged records, and a nonblocking checkout
lock protects active logs during retention. The explicit child may have the
effects the caller authorizes; the wrapper does not mint a witness.

Version-only fixtures: internal/cli/run_test.go testVersion,
testdata/human/version.txt and testdata/machine/version.json. The two capability
fixtures also add gate run and its schema and clarify the explicit-child limit.
Release publication, cask verification and installed proofs remain required
and are reported separately after the authorized annotated tag.

## [2026-10-09] toolchain | ACHTA-JOURNAL-2

Advance Go to 1.27.2 in the module and both workflows. CI installs the
Homebrew-equivalent Staticcheck 2026.2.1 source plus the two checksum-pinned
patches from the OSS CI recipe at af46403; no OSS file changes. Local
Staticcheck reports Go 1.27.2 and x/tools v0.51.0. The install-tools recipe
checks that version instead of replacing it with incompatible v0.8.0.
TestGo1272ToolchainPins was red on the prior module directive and is the
regression for the new pins. This commit contains no journal implementation.

## [2026-10-09] release | ACHTA-JOURNAL-2

Resume the uncommitted ACHTA-JOURNAL work on c2df508. The failed evidence test
used result PASS; the existing witness grammar accepts green or red. Correct
that fixture and its expectation, preserving the production parser. The owner
clarifies that failures in the slice's own new tests are development, not a stop.

TestJournalBriefLive, TestJournalNoteRetention and TestJournalHookSilent were
red on c2df508 before implementation and are green after it. Additional tests
cover fixed-date decision IDs, witness identity, both claimed linked worktrees
and linked-note refusal. The suite can run the same CLI proofs through
ACHTA_JOURNAL_BINARY against the installed release. The three journal rule
bindings carry those observed baseline reds; existing assertions stay intact.

Decisions: seven category lines preserve the selected repository set; origin
means local remote-tracking refs; dirty counts include untracked entries; dates
use UTC; note appends share ownership locks; hook work is bounded to two seconds
and publishes only complete context. Notes are independent atomic appends, not
a multi-repository transaction. No settings file is changed.

Version-only fixtures: internal/cli/run_test.go testVersion,
testdata/human/version.txt and testdata/machine/version.json. Capabilities
fixtures also advertise the new commands and schemas. No release history is
rewritten. Source push, annotated v0.5.17 tag, workflow cask and installed proof
are authorized and are reported after publication. Lictor and parent wiki work
is conditional on their claims; no other claim is disturbed.

The repository page's armed-floor claim was stale at 54 while the baseline
ledger carried 55; this release updates the live count to 58. Queue filing for
the fixture failure is declined because it is corrected here, not open work.

ACHTA-JOURNAL-3 resumes publication independently of the parent wiki close.
The live brief exposed a missing make-check witness; TestJournalCheckWitness
was red before adding a journal-only history lookup and green after it.
Existing gate acceptance remains unchanged. The toolchain commit is pushed
separately before the journal release, as the owner requested.

## [2026-10-09] maintenance | TOOL-WIKI-1

Close TOOLCHAIN-1 records: `e699a0c` asserts immutable shared-action references, and `fb57ba6` uses the action in verification and both release stages. CI 37955896206 passed. Caller go.mod owns Go; action `d35a8ad` owns checksum-verified Staticcheck setup.

TOOL-WIKI-1 also prepares v0.5.18: TestSliceOwnedWiki was red on the original lookup for both owned layouts, then green with malformed metadata and linked-page refusal controls. Existing slice/freshness tests remain unchanged. No gate result is bypassed. Release and installed proof are reported at close.

## [2026-10-10] fix | ACHTA-HOOK-CD-2

The intact cd/redirect, cd/claim, cd/export/fetch and cd/heredoc forms already
pass the baseline 2fb02db parser. The live hook denied a standalone absolute
claim selector; its named newline-cd retry succeeded. The hook cannot infer a
cd that the harness removes. Absolute file targets and writer-owned selectors
now survive that removal; an unanchored relative heredoc still denies.

TestAnchoredWriteChains and the retry assertions were red before implementation
in private log 20261010T105024.885442000Z-go-3278206316. Extended formatter/copy
controls were red in 20261010T105253.523345000Z-go-85384589. Relative selectors
under an absolute cd and trailing Make selectors were red in
20261010T105658.145052000Z-go-283142435. The final affected suites passed in
20261010T105711.170112000Z-go-3483477852. Existing writer denial cases remain;
the help-looking claim value controls use relative --repo values so they still
prove denial. Their absolute counterparts now have explicit acceptance tests.
Rulefloor alone amended the old rule and armed the two baseline-red rules;
FLOOR and RED-PROOFS are both 60.

Decisions: check redirects and pipeline writers independently, normalize paths
lexically without environment/Git/symlink reads, and confine explicit writes to
the initial cd. Relative or outside later cd loses the relative-write anchor.
Keep first-statement, unknown-verb and warning contracts; do not trust an absent
cd or a selector embedded in another command's argument value.

On installed v0.5.18, repository page selection passed for lictor ebc66a5,
scrinium 50418a9, legattus deb94b5 and gograph 5759fc8 (private log
20261010T105039.280711000Z-zsh-1037870598). The parent postcheck passed for
scrinium and legattus; lictor failed only clean-tree (owner PROJECT_DESC.md),
in 20261010T105626.046822000Z-zsh-3517573184. Gograph's last commit appended
no log heading, so the one-entry full check fails independently of selection.
No selection fix is needed. Further harness investigation and unrelated
lictor/gograph state are declined for this code goal: they belong to their
owners, and the known lictor dirtiness is already recorded in TOOL_IMPROVEMENTS.
No sibling repository or live installation changes.

## [2026-10-10] release | ACHTA-HOOK-CD-2

Prepare v0.5.19 after implementation ee06f73. Update the source Version,
CLI testVersion and the four exact human/machine version and capability
fixtures. CHANGELOG and RELEASE_NOTES describe the new anchored-writer checks
and the measured existing owned-page selection. The documented package is a
Homebrew cask, rather than a formula. The brief explicitly forbids installation;
source, annotated tag, release and cask publication are judged separately from
the owner's later upgrade. No new automation or release targets are added.

The full local gate and release configuration check run on the final committed
tree; CI and release pipeline IDs are reported at close. Release publication
uses the existing workflow and does not persist local authentication settings.

## [2026-10-10] fix | ACHTA-HOOK-CD-2 validation

The first full gate failed the unchanged safefile mode test because the launch
shell has umask 077: os.WriteFile requested 0640 and created 0600. No safefile
source or assertions changed. A command-local umask 022 passed that test in
20261010T110108.661665000Z-go-3362243901. The following full suite passed tests
and vet, then Staticcheck found the old writingVerb classifier unused (U1000)
in 20261010T110109.052031000Z-make-2942311757. Remove that unused helper in this
separate local fix; unanchoredWriter owns the complete per-writer check now.
No gate or assertion changes. End the new Gograph fix session before rerunning
the native full gate. The prior session ended before gates by contract.

## [2026-10-14] charter | TOOLS-MW-W0-CHARTER

Owner answer R3 Q2(a), 2026-10-14 12:20Z: extend Achta for fixed repository
settings, writer reservations and verified receipts. W0 lands only the closed
future charter exception in PROJECT_SPEC.md §3.1 and aligned README/current
wiki/decision records. No capability is implemented or shipped. R3 Q1(b)
continues approved isolated source-only preparation and holds new shared
DB/Docker work until safety checks pass.

The pre-write live-statement census covered PROJECT_SPEC.md, README.md and
every owned wiki Markdown page. Affected current sites: spec §§1, 3, 6, 9.3;
README charter summary; repository limitations; decision record. Existing
database/service bans and dated initial-release/history statements stay intact.
The future owner-controlled records are bounded, explicit registrations, not a
database service. The permissive future-Git-mutation sentence is replaced with
the standing Git-management ban and unchanged explicit gate-run boundary.

Rulefloor alone owns floor semantics/writing, Nuntius workflow/queue, Lictor
native observation/admission and ISO host custody/mediation. General expressions,
Git/queue management, implicit execution and prose-truth inference remain
forbidden. Existing claims, legacy behavior, gates and floors are unchanged.
Independent final-SHA charter approval precedes A1; unresolved contradiction
parks A1. W1, implementation, activation, custody, installs, runtime experiments
and publication remain separately authorized work. Q2 alone is not evidence.

The containing co-versioned commit anchors this entry and ledger row. Native
doc checks run during drafting; one unchanged make verify runs at the final
committed HEAD with a recorded 1-minute load below 20. The report records exact
verdict and evidence IDs; no push or claim release is inferred. No parent wiki,
foreign repository, PROCESS, settings, memory, code, schema or gate changes.

## [2026-10-14] docs | agent-tools-mw-a1-r4 census and W0 follow-up

E-C1: refreshed clean main bd351192, origin/main a3cec386, ahead 1/behind 0.
W0 independent charter review APPROVE and bilateral AGREE at bd351192 supply
the prerequisite. Named dispatch permits unforced handoff; the W0 claim was
released and agent-tools-mw-a1-r4 taken, without force or push.

Complete A1 discovery census: graph queries for policy/registry returned no
symbols; the claim/gitstate/CLI/safefile controls returned existing code.
Legacy claim.Run uses CheckoutGitDir; TestWorktreeIsolation pins different
Git-directory claims. Neither will change. New registered identity/policy
code and tests belong in internal/repopolicy; additive dispatch/capabilities
and offline CLI tests belong in internal/cli/run.go and policy*.go. The two
capability goldens under testdata/{human,machine} change with that additive
surface. PROJECT_SPEC.md, README.md, wiki/repos/achta.md, decisions and log
own documentation. This is the complete planned write set; no floor, gate,
script, foreign repository, parent wiki, settings or memory edit is planned.
No integration build-tag literal exists in the enumerated Go source; precise
graph build passed. No owned queue file exists. Relevant decisions and recent
claim/hook/charter logs were read before editing.

W0 F1 exact owner record: "R3 Q2 (a) extend achta (repo settings, writer reservations, verified receipts; no general queue/Git mgmt)"
W0 F2 adds queue management to the spec ban sentence. Append-only history,
no amend. W0 review F3 establishes that the parent postcheck is a missing
record, not a wrapper defect; A1 withdraws the prior proposed wrapper delta.
Parent closure and eventual A1 claim release remain separately authorized.

One help-literal rg inspection was denied by gograph-first as a definition
question despite its literal-search comment. That inspection is parked with
no alternate-form resend; existing inspected dispatch/capabilities suffice.
The full native gate omits race; preserve it and run the full race suite once
at final close. No runtime activation or real trust custody is authorized.

## [2026-10-14] implementation | agent-tools-mw-a1-r4

E-R1 baseline red: permissive new-reader scaffold failed every TestPolicyRefusals
case and absent CLI dispatch failed read/help/capability tests. Registered clone
and missing-off controls and unchanged TestWorktreeIsolation passed. E-R2 exposed
encoding/json's case-insensitive field matching; exact policy/registry names
failed before correction. No permissive scaffold is committed.

E-T1 focused package tests passed; E-T2 race passed on changed repopolicy/cli
and direct consumer cmd/achta, measured with gograph dependents. Added focused
race controls pass for authenticated schema/identity negatives, all closed
transition pairs, branch/Nuntius input refusal, and explicit versus absent
worktree registration despite shared common-dir. Existing claim source/tests
and all legacy exits are unchanged. Read/refusal snapshots compare complete
temporary fixture membership, types, modes, size, modification time and regular
file bytes. The initial CLI read-created-state assertion failed on unavailable
dispatch, not on a demonstrated historical filesystem mutation; this scope
of red evidence is explicit. No destructive mutation proof or real custody.

New policy files and additive CLI dispatch/capability goldens implement only
the measured census. Owned docs record strict shape/limits, exact paths and
filesystem identity, authentication injection and explicit future holds.
No floor, Makefile, script, release metadata, parent wiki, foreign repository,
runtime, protected resource, credential, setting or memory changes. A mistakenly
typed unused graph help command exited 127; no product evidence depends on it.
No Legattus project or mint is invented. Native checks prove mechanics and
tests, not production trust/isolation, protected rollback or prose truth.

One native full gate and one full race run are reserved for the final committed
code HEAD, with admission load below 20, after Gograph uncommitted review and
session audit. Exact-final independent review and its bilateral agreement are
required. Gate/review IDs and raw audit are in the named writer report. Parent
postcheck closure, publication and claim release remain held for later named
authority. The W0 wrapper-defect delta is withdrawn per independent W0 F3.

## [2026-10-20] maintenance | CI-PIN-ALL-FINISH

Add the `v0.4.6-6-gd35a8ad` source-snapshot comment to the unchanged shared Go toolchain action SHA. It is an untagged action commit, not the v0.4.6 release target. The existing checkout and GoReleaser SHA pins keep their SHAs and now carry the exact release comments `v7.0.0` and `v7.2.3`, verified online by the judge. No product behavior, toolchain inputs, Go code, gate, release metadata, parent wiki or primary checkout changes. make verify is reported at close.

## [2026-10-20] implementation | TOOL-ACHTA-CLAIM-OUTPUT

Human take/status/check/release now show only the latest release by default;
--history explicitly restores every release in recorded order. Current holder,
age, note, tracked changes and local unpushed paths remain visible. Human
writer commands measure paths before mutation. JSON schema/fields and complete
stored release history are unchanged. README, help and the live specification
state the display contract; no release version or installed binary changes.

E-RED: after correcting a test-fixture note supplied to release, the old source
failed every default golden (extra history; absent writer checkout paths) and
every --history golden (exit 2). E-GREEN: all eight goldens and the JSON/storage,
no-holder, refusal and unknown-upstream controls pass. CLAIM-COMPACT-OUTPUT-1
is declared/armed only through Rulefloor, with manual red evidence; its focused
execute check passes. FLOOR and RED-PROOFS are both 61 (Rulefloor's complete
ledger row count). Gograph precise build, plan and final uncommitted review
succeeded; session claimoutput_20261020_141953_ada87687cf0a9b33 audited grade B.
The ambiguous claim.Run selector was resolved using its exact file selector.
Initial Rulefloor arm lacked its required RULE comment; the corrected tag armed.

The native make verify runs on this committed tree; its private gate ID and
result are recorded in reports/TOOL-ACHTA-CLAIM-OUTPUT.txt at workspace scope.
The work stays on wip/claim-output-compact in the requested isolated worktree.
No pushes, tags, installation, Docker, protected data, sibling source, owner
settings or parent-wiki edits are authorized or performed. No adjacent product
work is proposed. Parent postcheck's extra parent log/ledger requirements are
outside this local tool delivery; any refusal is disclosed in the report.

## [2026-10-20] tests | TOOL-ACHTA-CLAIM-OUTPUT-FIX

F1 adds status goldens after a forced release with two earlier releases: the
default shows no holder and only the forced release with its owner reason;
--history retains all releases. The default golden fails against the prior
origin/main CLI because it prints the two earlier releases. E-F1-RED:
20261020T134044.028906000Z-env-3407092001.log in private gate metadata.

F2 compares complete JSON output for take/status/check/release, both with and
without --history, against fixtures independently captured from origin/main
0b18a235cc7e83189bfbc0ff465607d353e3e551. Only timestamps and elapsed age are
normalized. Historical CLI replay passes all four fixtures; a temporary
status-value mutation fails the new comparison and is restored. E-F2-RED:
20261020T134031.639189000Z-go-1582506726.log in private gate metadata.
Fixture provenance and capture procedure live in testdata/json/README.md.

The Gograph precise build, both plans, both reviews, final uncommitted review
and session audit succeeded. Session claimoutputfix_20261020_143804_ffd3f29e4a521b1f
reports Total Commands 19, Successful 17, Failed 2, Plan Rule Run true,
Review Rule Run true, Grade C; the failed lookups used non-existent symbol
selectors and were resolved with indexed names. The native make verify is run
on this committed tree; its evidence and final result are in the workspace
report reports/TOOL-ACHTA-CLAIM-OUTPUT-FIX.txt.

Only tests, fixtures and required co-versioned accounting change. No product
source, floor, gate, release, installation, fetch, push, tag, parent wiki,
sibling repository, protected resource or credential changes. The previously
parked parent postcheck remains a separate canonical-checkout close; no new
adjacent work is proposed.

## [2026-10-20] tests | TOOL-ACHTA-CLAIM-OUTPUT-FIX binding refresh

The first native make verify at f9f2eab passed its build, tests, analyzers and
wiki checks, then failed the existing CLAIM-COMPACT-OUTPUT-1 binding hash:
18bc84fd5d3b recorded versus cf07f9ce72a3 after the reviewed test extension.
E-VERIFY-RED: 20261020T134133.316666000Z-make-1947858329.log in private gate
metadata. Rulefloor's own rehash command accepts the reviewed test span in this
separate fix-forward commit. The rule, existing red proof, executable floor,
assertions and gate commands remain unchanged. Full verify is rerun at this
commit and its final result is recorded in the requested workspace report.

The cd hook denied a combined help request because rehash lacked an absolute
anchor; its named retry with an absolute leading cd succeeded. No permission
refusal, bypass, amendment, fetch, installation, push or tag occurred.

## [2026-11-03] release | ACHTA-V0520-RELEASE-PREP

Prepare v0.5.20 on release/v0.5.20 from origin/main 9f8ef4b with the three
compact claim output commits cherry-picked (wiki log and repo page conflicts
resolved by keeping both entries). Update the source Version, CLI testVersion
and the four exact human/machine version and capability fixtures. CHANGELOG and
RELEASE_NOTES describe the compact human claim output and --history. The owner
pushes, tags and installs; no push, tag or installation is done here.

## [2026-11-03] fix | TOOL-FAULTS-1103 ACH-02

Complete the cd hook false-positive fix started in 283bad1. `GOBIN` may be a
scratch root itself (`GOBIN=/tmp`); `/var/folders` and `/private/var/folders`,
which hold the macOS default `$TMPDIR`, are scratch roots for file targets; a
`git branch`/`git tag` listing may sort by a descending key; and a denial adds
a `why:` line classifying the unanchored write without echoing its text, as
HOOK-CD-RETRY-1 requires. New false-positive and CLI rows failed on 283bad1
and pass with the change; writers that must stay denied are covered alongside.
Rulefloor check passes with 61 armed rows; no binding changed.

## [2026-11-03] release | ACHTA-V0521-RELEASE-PREP

Prepare v0.5.21 on fix/hook-cd-1103 for the ACH-02 cd hook false-positive
fixes. Update the source Version, CLI testVersion and the four exact human and
machine version and capability fixtures. CHANGELOG and RELEASE_NOTES describe
the allowed read-only, scratch-target and scratch-GOBIN forms and the new
denial explanation. The owner merges, tags and installs; the tag workflow
publishes the Homebrew cask.

## [2026-11-03] fix | TOOL-FAULTS-1103 ACH-03

A passing `lictor route` printed `declared-route check: refused — …` twice per
install call. Those lines are Achta's fixed statements of what the check does
not infer, printed on every run, and read like failures when relayed. Human
output of declared-route check, count check and ledger rows now words them as
`not inferred (by design) — …`; the JSON `refused` lists and exit codes are
unchanged. A new passing-run test fails on the old wording for all three.

## [2026-11-03] release | ACHTA-V0522-RELEASE-PREP

Prepare v0.5.22 for the ACH-03 wording change. Update the source Version, CLI
testVersion and the four exact human and machine version and capability
fixtures; CHANGELOG and RELEASE_NOTES describe the not-inferred wording. The
owner merges, tags and installs; the tag workflow publishes the Homebrew cask.

## [2026-11-04] release | ACHTA-RELEASE-V0523-1104

Prepare v0.5.23 for the ACH-05 cd hook variable expansion and the WIKI-01 slice check worktree identity fixes. Update the source Version, CLI testVersion and the four exact human and machine version and capability fixtures; CHANGELOG and RELEASE_NOTES describe both changes. The owner merges and tags; the tag workflow publishes the Homebrew cask.

## [2026-11-11] feature | ACHTA-WITNESS-FAILED-NAMES

`witness summarize` reported failed targets as a count only, so a consumer had
to parse the gate-run.v1 record again to learn which target failed.
`achta.witness-summary.v1` gains the optional array `failed_target_names`:
each planned target with a non-zero recorded exit code, once, in plan order,
empty when nothing failed. Missing targets are not listed. The embedded summary
of `achta.witness-check.v1` carries the same field. Human output names the
failed targets after the failed count and is byte-identical when nothing
failed. Status, completeness, freshness, counts and exit codes are unchanged;
the schema stays v1. The parser already refuses a repeated target, an unplanned
target and a repeated plan name, so each name appears once. New rule
WITNESS-FAILED-NAMES-1 is armed with a mutation proof; the floor is 66. Source
version stays v0.5.23; the changelog entry belongs to the next release.

## [2026-11-11] feature | ACHTA-WITNESS-FAILED-NAMES missing names

Owner answer to Q1: name the missing targets too, on the same branch.
`achta.witness-summary.v1` gains the optional array `missing_target_names`
after `failed_target_names`: each planned target with no recorded result, once,
in plan order, empty when nothing is missing; `missing_targets` equals its
length. Human output names them after the missing count and stays
byte-identical when none are missing. New rule WITNESS-MISSING-NAMES-1 is armed
with a mutation proof; the floor is 67. CHANGELOG and RELEASE_NOTES gain an
Unreleased section for both arrays and state that an absent key means "not
reported".

## [2026-11-11] release | ACHTA-WITNESS-FAILED-NAMES v0.5.24 prep

Prepare v0.5.24 for the witness summary `failed_target_names` and
`missing_target_names` arrays. Update the source Version, CLI testVersion and
the four exact human and machine version and capability fixtures; CHANGELOG and
RELEASE_NOTES record both arrays under v0.5.24. The newest tag on origin was
v0.5.23. The owner merges and tags; the tag workflow publishes the Homebrew
cask.

## [2026-11-14] ci | ACHTA-CI-ONCE

Owner instruction: CI runs each check once per change (P-081, superseding
P-078). `verify.yml` drops the push-to-main trigger, which repeated the pull
request run on the same tree (every main change since PR #1 is a merge), and
gains `workflow_dispatch`. release.yml becomes one `release` job: tag and
source-version validation, tap credential check, one `release-notes-check`,
the GoReleaser release and the unchanged cask publish and verification; the
re-run `make verify`, `make release-check` and snapshot build are gone.
`make verify` drops `go build ./...` and its `release-notes-check`
prerequisite. RELEASE-NOTES-LOCAL-PARITY-1 and RELEASE-PINNED-CHECK-1 are
amended, rehashed and re-proved by mutation through Rulefloor; the floor and
red-proof count stay 67. README and PROJECT_SPEC describe the new shape.

## [2026-11-26] feature | ACHTA-HOOK-AGENT

`achta hook cd` and `achta hook journal` take `--agent claude|codex|opencode|agy`
(default claude). The new `internal/hookagent` package reads each agent's hook
input into one common event, applies the shared rules (`hookcd.EvaluateCommand`
for shell commands, the journal compact/resume rule) and writes the agent's
output: exit 2 and stderr for claude, codex and opencode; a `decision` JSON for
agy; context as `additionalContext`, plain text or `injectSteps`. Owner
decisions: claude keeps exit 2 and stderr; unreadable hook input denies with the
tool's name while an unparseable command still warns and allows; agents without
recorded fixtures are not refused. The verdict table moved to
`hookcd.VerdictTable` and gained three rows; `hook --selftest` replays it
through every agent's documented sample, and `--record ABS_DIR` saves raw input
for fixtures. The agy format is from antigravity.google/docs/hooks; the codex
format follows the brief and is unverified (its documentation host was not
reachable); no agent has a recorded fixture. HOOK-CD-WORKDIR-1 and
HOOK-CD-RETRY-1 were amended, rehashed and re-proved by mutation; the floor
stays 67.

## [2026-12-01] feature | ACHTA-HOOK-AGENT generic

The revised brief makes achta's hooks project-agnostic. The codex format is now
confirmed from learn.chatgpt.com/docs/hooks (shell `tool_name` "Bash",
`tool_input.command`, exit 2 deny, SessionStart sources
startup/resume/clear/compact/fork); the registration moves to `hooks.json`.
opencode: achta ships a generic plugin template
(`internal/hookagent/templates/opencode-achta.js`, opencode 2 `Plugin.define`
with a v1 fallback) per opencode.ai/docs/build/plugins/server, printed by the new
`achta hook print-config --agent AGENT`; the read layer accepts opencode 2
names (`shell`, `args.path`) and 1 names (`bash`, `args.filePath`). `--record`
scrubs secret-like values and home paths. `hook journal --workspace ABS` sets
the journal root. Documented samples and hookcd tests use neutral paths
(`/work/repo`, `/work/home`), and a guard test keeps project names and user
paths out of the hook code, fixtures, template and help. Still no recorded
fixture for any agent.

## [2026-12-01] release | ACHTA-HOOK-AGENT v0.5.25 prep

Prepare v0.5.25 for the agent hooks (`hook cd` and `hook journal` with
`--agent claude|codex|opencode|agy`, `hook print-config`, the shipped opencode
plugin, scrubbed `--record`, `hook journal --workspace`). Update the source
Version, CLI testVersion, the PROJECT_SPEC status line and the four exact
human and machine version and capability fixtures; CHANGELOG and
RELEASE_NOTES move the Unreleased section to v0.5.25. The newest tag on origin
was v0.5.24. The owner merges and tags; the tag workflow publishes the
Homebrew cask.

## [2026-12-01] release | ACHTA-HOOK-AGENT-FOLLOWUP v0.5.26

Close the remaining project-specific gaps in `achta hook`. Journal root: the
built-in marker path is gone from the hook journal; the order is
`--workspace`, `ACHTA_WORKSPACE`, the optional config file's
`journal.workspace_marker` (outermost match), the nearest `.git` directory,
the session directory; decisions come only from `--decisions`,
`ACHTA_JOURNAL_DECISIONS` or `journal.decisions`, and a test row reproduces the
old default by explicit settings. `journal brief` and `journal note` keep
achta's wiki workspace convention. Fixtures: new `hook fixture add` re-scrubs,
neutralizes session directories to `/work/repo`, refuses leftover secrets by
field, and writes 0600 fixtures; `--selftest` reports documented and recorded
counts per agent and `--strict` fails without a recorded fixture.
Registration: `print-config --scope project|user` and `--path ABS`; help lists
both locations per agent, re-confirmed against code.claude.com (hooks,
settings), learn.chatgpt.com/docs/hooks, opencode.ai (plugins, build/plugins/
server) and antigravity.google/docs/hooks. The guard test now also rejects
project layouts in the hook files. Version, testVersion, PROJECT_SPEC status
and the four exact fixtures advance to v0.5.26; the owner merges and tags.
