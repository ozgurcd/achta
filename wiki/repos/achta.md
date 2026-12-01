---
title: achta
category: repo
status: authoritative
sources: PROJECT_SPEC.md, README.md, Makefile, RULE-FLOOR.md, RELEASE_NOTES.md
updated: 2026-12-01
verified: 2026-11-03
co_versioned: true
---

# Achta

Achta is the public, fail-closed Go CLI for deterministic workspace
bookkeeping. It edits only explicitly selected canonical artifacts and does not
infer prose, fetch, or mutate Git. Explicit `gate run` wraps caller-authorized
commands, whose own effects remain the caller's responsibility.

## Canonical facts

- A1 source adds `policy read` and the closed registered-repository schemas.
  Missing policy projects off without creating state; present policy requires
  exact authenticated registry/policy bytes and checkout identity. The CLI has
  no production verifier and refuses present policy. Legacy per-worktree
  claims stay unchanged; fixture epoch floors are not protected-history proof.
- Journal briefs report live claim and repository evidence in seven lines; private
  claim-owned notes retain 200 lines and the resume hook is silent on errors.

- Current release line: v0.5.20.
- `gate run` captures complete output in private per-checkout Git metadata,
  retains 20 logs, prints a bounded summary and preserves the child's exit code.
- `claim take/status/check/release` coordinates a local checkout through private
  per-worktree Git metadata, reports tracked paths and local upstream commits,
  preserves forced-release actor/reason history, and supports `achta.claim.v1`.
  Human output shows current checkout evidence and only the latest release;
  `--history` shows all releases. JSON and stored history stay complete.
- `wiki check` reports generator-header version-only drift as an explicit note;
  other derived changes fail, and `wiki derive --write` retains the running version.
- `decision add --body-file -` reads bounded stdin through the same body
  validator as file input; check mode writes nothing. File confinement stays
  enforced. `--prefix` selects an ID series and its existing section; help and
  capabilities name the stdin form.
- Module: `github.com/ozgurcd/achta`; Go 1.27.2; `CGO_ENABLED=0` release builds.
- Stable command families cover version/capabilities, wiki pin/status/derive,
  decision insertion, witness recording/checking, reachability, toolchain
  parity, amendment workflows, and landed-slice checks.
- Public GitHub releases publish checksummed macOS and Linux archives for
  amd64 and arm64. Homebrew downloads those public release URLs without headers
  or installer tokens. The release helper rejects API URLs and prepares
  structured postflight steps; publication still checks version and checksums,
  refuses downgrades, and verifies the remote cask copy.
- A release is complete only after source push, tag and release publication,
  Homebrew cask commit and push, and installation through Homebrew prove the
  installed version and newly shipped capability. Release tags are annotated;
  the workflow rejects lightweight tags before publication.
- Achta-specific wiki material is co-versioned under `wiki/` in this
  repository and is not duplicated in the parent workspace wiki.
- `wiki check --only NAME[,NAME...]` evaluates and reports exactly the selected
  checks under the unchanged exit contract; an empty, unknown, or repeated name
  is exit 2 with nothing evaluated. `achta.wiki-check.v1` names the resolved
  `wiki_dir`.
- Since v0.5.10: `wiki check --repo NAME` and `--exclude NAME=REASON` scope both
  checks with explicit NOT judged evidence. Freshness enforces by default;
  `--report-only` labels non-enforcement while retaining drift and unavailable
  evidence statuses. Derive defaults to a read-only before/after preview;
  `--write` names written pages and headers identify Achta/version. Pinning
  advances both dates and the pin without touching DERIVED or lead text.
  Recipe consumers opt into order-sensitive expectations with `--expect-order`.
- `recipe check` refuses neutralized make recipe lines (a `-` prefix, a pipe, a
  trailing `&`, a swallowed exit, with `--forbid-noop` a no-op command) and
  matches `--expect-line` / `--expect-file` byte for byte. `ledger census`
  recounts a markdown ledger table against its totals and against files
  (`--dir`) or directories (`--tree --ext`) on disk. Both read only, both
  workspace-confined, both `cannot_evaluate` on unreadable input.
- `floor census` recounts a fenced completeness census against itself and
  against `rulefloor covers --json` (executed as an argument vector); the
  census vocabulary is the caller's, every piece a flag, nothing built in. It
  refuses to judge whether a cited rule is armed and says so in its document.
- `mirror check` compares exact SHA-256 bytes from one master to explicit
  mirrors and, optionally, to the unique canonical digest record selected by
  exact master basename or explicit `--digest-name`. It reports both digest
  hexes and the selected record; disagreements fail while absent or ambiguous
  evidence is `cannot_evaluate`.
- `parts lock` writes the Achta-owned `achta.parts-lock.v1` artifact for a
  direct `.txt` set, preserving or explicitly bumping `VERSION`; `parts verify`
  names edited, absent, and unlocked parts under the 0/1/2 exit contract. Live
  canonical-document heading references remain caller-owned.
- `ledger rows` applies caller-supplied cell indexes and exact state, identity,
  completion, exemption, condition, and quote markers. It catches open rows
  with explicit completion literals and closed conditional rows without a
  verbatim repeated quote, while refusing prose-meaning and satisfaction
  judgements.
- `count check` reconciles caller-patterned breakdown sums, repeatable claim
  and citation counts, caller-selected last-section scope and exemptions, and
  bounded claim/proof counts. Caller-patterned counted targets and assertions
  can compose within one paragraph using the smallest positive target count.
  It replaces `wiki/tools/count-claim-check.sh` only under the README's
  dash-excluding count-v2 vocabulary, whose 17 selftest exits all agree in the
  pinned v0.5.6 replay. Fixture g deliberately differs diagnostically: count-v2
  reports target 22 while the script reports 4, with both exiting 1. Achta still
  refuses prose-claim and proof meaning.
- `declared-route check` parses explicit files and deterministic direct workflow
  directories. Its compatibility default requires one route per file; opt-in
  per-file-any permits zero or many while every file remains ban-scanned and
  every designated-route user needs the caller-named key exactly once in the
  selected scope and once across the document. Comment-only files are evaluated
  as zero live scalars. It replaces `wiki/tools/rulefloor-install-gate.sh`
  under the README's declared-route-v2 four-ban vocabulary: the digest-pinned
  v0.5.6 replay records all 10 selftest fixtures agreeing, including the
  document-wide duplicate in fixture 07.
- `replacement check` validates the canonical `replacement-claims.json` gate.
  A v2 replacement or retirement status requires a selftest citation plus a
  matching exact-vocabulary citation and a workspace-confined, SHA-256-pinned
  `achta.replacement-replay.v1` artifact; verb/script identity, citations, and
  the complete fixture set must agree row-for-row. Legacy v1 claims are
  attestations and candidates make no claim.
- `hook cd` and `hook journal` take `--agent claude|codex|opencode|agy`
  (default claude; unknown exits 2). `internal/hookagent` reads each agent's
  input into one common event and writes the shared decision in the agent's
  format; `--record ABS_DIR` saves raw input as a fixture, `hook --selftest`
  replays fixtures against the verdict table, and `hook --help` prints each
  agent's registration. Unreadable hook input denies, naming the tool. The
  codex format is unverified and no agent has a recorded fixture.
- `hook cd` is a workspace-independent shell PreToolUse guard. It strips
  heredoc bodies, keeps pipelines together, and denies committed-table writes
  unless each writer has a leading absolute/home `cd`, its own absolute
  repository selector, or absolute file targets. Redirects and pipeline writers
  are checked independently; explicit targets cannot escape a leading cd.
  Relative or outside cd loses that anchor. Paths are checked lexically without
  Git, environment reads or symlink resolution. A stripped cd is never inferred;
  use an absolute writer selector or target. Denials name a working retry.
  Unknown verbs are not writes;
  a command the rule cannot parse warns and allows. File-descriptor duplication and exact
  `/dev/null` output are read-only, while numeric and combined redirects to
  files remain writes. Its stable contract is `achta.hook-cd.v1`.
  Git config reads, Achta help flags and derive previews need no selector;
  config writes, explicit derive writes, redirects and chained writes retain
  their write checks. Help-looking option values remain data.
  Literal file targets beneath the scratch roots `/tmp`, `/var/tmp`,
  `/var/folders` and their `/private` forms are anchored; selectors never use
  them. Git `branch`/`tag` listing invocations (including a descending
  `--sort` key) are read-only, and `go install` with a literal scratch `GOBIN`,
  including a root such as `/tmp`, is not a writer. Denials add a `why:` line
  classifying the unanchored write and name an unexpandable variable, never
  echoing command arguments (TOOL-FAULTS-1103 ACH-02).

## Verification surface

- `make verify` is canonical: format, unit tests, vet, Staticcheck,
  govulncheck, module tidiness, precise Gograph, Rulefloor execute mode, the
  repository-owned wiki check and replacement check; test and vet compile every
  package, so there is no separate build. CI runs it once per change, on the
  pull request; pushes to main and release tags do not repeat it (P-081).
- The single release job invokes `release-notes-check` once, before
  publishing; an optional `## Unreleased` section is rejected when empty.
- `make test-fuzz` covers the five bounded parser families named by the project
  specification.
- `slice check` can combine its discovered log file with an explicit,
  caller-named directory in deterministic filename order while preserving
  per-file append-only heading history.
- `make release-check` invokes GoReleaser v2.17.0 through `go run`, matching
  the release workflow pin; the workflow does not repeat it, since its
  GoReleaser release validates the same configuration.
- `RULE-FLOOR.md` carries 61 armed invariants with recorded red proofs on the current
  source line, including digest-pinned closed-set replay evidence, annotated
  release tags, and the closed working-directory hook writer table.

## Known limitations

- The owner selected R3 Q2(a) on 2026-10-14 at 12:20Z. The sole charter
  exception, PROJECT_SPEC.md §3.1, authorizes future closed registered-repo
  settings, owner-authenticated mode/epoch/drain, fenced writer/resource
  reservations, amendment reconciliation and verified receipt/census bindings.
  A1 implements the read-only source contract in PROJECT_SPEC.md §7.1.2;
  production trust, setters, reservations and receipts remain unimplemented.
  No extension is released or activated. Legacy claims and explicit `gate run` remain
  unchanged. Rulefloor owns floor semantics/writing, Nuntius workflow/queue,
  Lictor native observation/admission, and ISO host custody/mediation.
  General expressions, Git/queue management, implicit execution and prose-truth
  inference remain banned. A1 requires independent final-SHA charter approval;
  W1 is separate. R3 Q1(b) keeps approved isolated source-only prep moving and
  holds new shared DB/Docker work until safety checks pass. This charter grants
  no implementation, activation, host setup, installation or publication.
- Achta establishes structural consistency and freshness, not prose truth or
  author honesty.
- Outside explicit `gate run`, it does not run arbitrary commands, create
  product commits or fetch remotes. It does not replace product-specific analyzers.
- Co-versioned pages have no external SHA pin; the containing checkout is their
  version boundary, while `verified:` records the last claim review.

## Commit ledger

| Date | Commit | Slice |
|---|---|---|
| 2026-09-04 | `3c4fc7a` | Complete v0.2.0 native workflows, release contracts, executable Rulefloor floor, and authenticated Homebrew Cask publication. |
| 2026-09-04 | `9349056` | Route private Homebrew downloads through authenticated GitHub asset API URLs and reject invalid derived-marker ordering. |
| 2026-09-04 | `af08a03` | Install pinned Gograph in release CI so exact Rulefloor structural reach can be evaluated before publication. |
| 2026-09-04 | `7b0e9ff` | Correct the pinned Gograph installer to the module's executable `cmd/gograph` package. |
| 2026-09-04 | `29e5c49` | Build a current precise graph in canonical verification before Rulefloor exact-reach evaluation. |
| 2026-09-04 | `a23e0c9` | Make token-less Homebrew Cask evaluation safe while retaining authenticated private asset downloads. |
| 2026-09-04 | `2a545cd` | Add v0.3.0 cross-repository witness pins, reachability-aware staleness, CI provenance, earned-cycle refusal, and toolchain parity. |
| 2026-09-05 | `co-versioned` | Move all Achta-specific wiki information into this repository and enforce local wiki freshness and history selection with two new armed invariants. |
| 2026-09-05 | `co-versioned` | Add explicit, fail-closed repository wiki selection and prepare the v0.4.0 release and Homebrew update. |
| 2026-09-05 | `co-versioned` | Advance the source and exact machine version contracts to v0.4.0 after the release gate rejected the stale v0.3.0 pin. |
| 2026-09-05 | `co-versioned` | Add fail-closed `wiki check --only` selection and the resolved `wiki_dir` field, both mutation-proved, raising the executable floor from 23 to 25. |
| 2026-09-05 | `co-versioned` | Advance the release surfaces to v0.4.1 and move the wiki-check selection notes under their exact release heading without changing the 25-rule floor. |
| 2026-09-05 | `co-versioned` | Publish only structured Homebrew postflight steps while preserving authenticated private-asset rewriting and macOS quarantine handling. |
| 2026-09-05 | `co-versioned` | Add `recipe check` (byte-exact recipe expectations, neutralizer refusal) and `ledger census` (a ledger table recounted against its totals and disk), both mutation-proved, raising the executable floor from 26 to 28. |
| 2026-09-05 | `co-versioned` | Advance source, exact version fixtures, release notes, current wiki facts, and Homebrew publication metadata together for v0.4.2 without changing the 28-rule floor. |
| 2026-09-05 | `co-versioned` | Add `floor census` (a fenced completeness census recounted against itself and rulefloor covers, vocabulary by flags, armed state refused), mutation-proved, raising the executable floor from 28 to 29. |
| 2026-09-05 | `co-versioned` | Prepare v0.4.3 and record that every release completes only after source, tag, release, and tap publication culminate in an installed Homebrew binary proving its version and new capability. |
| 2026-09-05 | `co-versioned` | Add explicit caller-owned `slice check --log-dir`, deterministic filename ordering, and strict per-file append-only headings, mutation-proved, raising the executable floor from 29 to 30. |
| 2026-09-05 | `co-versioned` | Advance source, exact machine and human fixtures, current wiki facts, changelog, and release notes together for v0.4.4, retaining the 30-rule floor and adding the installed directory-proof fixture. |
| 2026-09-05 | `co-versioned` | Add workspace-confined, exact-byte `mirror check`, make absent master fail closed, add its stable machine contract and mutation proof, and raise the executable floor from 30 to 31. |
| 2026-09-05 | `co-versioned` | Advance source, exact machine and human fixtures, current wiki facts, changelog, and release notes together for v0.4.5, retaining the 31-rule floor and adding installed exact-byte proof fixtures. |
| 2026-09-05 | `co-versioned` | Add Achta-owned `parts lock` and exact closed-set `parts verify`, keep section-reference semantics caller-owned, and raise the mutation-proved floor from 31 to 32 without releasing. |
| 2026-09-05 | `co-versioned` | Add caller-shaped `ledger rows`, enforce exact completion and closure-quote structure while refusing prose meaning, and raise the mutation-proved floor from 32 to 33 without releasing. |
| 2026-09-05 | `co-versioned` | Release the complete conversion batch as v0.5.0, advancing source and exact fixtures while retaining the 33-rule floor for caller migration. |
| 2026-09-06 | `co-versioned` | Add exact recorded-master-digest verification to `mirror check`, refuse absent or ambiguous evidence, and raise the mutation-proved floor from 33 to 34 without releasing. |
| 2026-09-06 | `co-versioned` | Add caller-patterned breakdown and citation-count reconciliation, refuse implicit prose and proof meaning, and raise the mutation-proved floor from 34 to 35 without releasing. |
| 2026-09-06 | `co-versioned` | Add true-YAML `declared-route check` with caller-owned route, ban, key, and scope flags, and raise the mutation-proved floor from 35 to 36 without releasing. |
| 2026-09-06 | `co-versioned` | Release the second additive conversion batch as v0.5.1, advance exact version fixtures, record Achta's first external Go module dependency, and retain the 36-rule floor. |
| 2026-09-06 | `co-versioned` | Close the three measured script-retirement gaps, add exact caller-shaped count, route-cardinality, and digest-record controls, release v0.5.2, and raise the mutation-proved floor from 36 to 39. |
| 2026-09-06 | `co-versioned` | Make principle 10 executable with a structured named-script replacement-claim gate, freeze the uncited v0.5.1 state as red, release v0.5.3, and raise the mutation-proved floor from 39 to 40. |
| 2026-09-06 | `co-versioned` | Close all five measured declared-route replay differences, record 10-of-10 script parity and the mirror refusal boundary, flip declared-route to replaces, and raise the mutation-proved floor from 40 to 42. |
| 2026-09-06 | `co-versioned` | Add generic counted-target plus assertion paragraph composition, close fixture g, record 17-of-17 script parity, flip count check to replaces, and raise the mutation-proved floor from 42 to 43. |
| 2026-09-06 | `co-versioned` | Advance source and exact version fixtures, fold the two parity entries under v0.5.4, and prepare the patch release without changing the 43-rule floor. |
| 2026-09-06 | `co-versioned` | Retract the count and declared-route named-script replacement claims to candidate because their cited replay contradicts six manifest rows. |
| 2026-09-06 | `co-versioned` | Make replacement citations checkable through digest-pinned vendored replay evidence, reject all six v0.5.4 contradictions, require annotated release tags, and raise the floor from 43 to 45. |
| 2026-09-06 | `co-versioned` | Release v0.5.5 with checked replay evidence, retracted replacement claims, annotated-tag enforcement, and the 45-rule floor. |
| 2026-09-06 | `co-versioned` | Fix forward to v0.5.6 by making local and release validation share the release-note extractor, forbidding empty Unreleased sections, and raising the floor from 45 to 46. |
| 2026-09-06 | `co-versioned` | Require exact caller-vocabulary citations in replacement claims, vendor the v0.5.6 replay, flip only declared-route under its documented 10-of-10 vocabulary, and raise the floor from 46 to 47. |
| 2026-09-06 | `co-versioned` | Document the dash-excluding count-v2 pattern, flip count check only on its 17-of-17 replay, record the fixture-g 22-versus-4 diagnostic difference, and raise the floor from 47 to 48. |
| 2026-09-06 | `co-versioned` | Release v0.5.7 with vocabulary-pinned declared-route and count replacement claims, exact version fixtures, and the 48-rule floor. |
| 2026-09-08 | `co-versioned` | Add and release v0.5.8 `hook cd` with its committed writer table, 46-case verdict contract, stable capability, and mutation-proved floor 49. |
| 2026-09-08 | `co-versioned` | Correct v0.5.8 redirect false positives, add eight target-aware verdict cases, rehash HOOK-CD-WORKDIR-1, and release v0.5.9 with floor 49 unchanged. |
| 2026-09-17 | `co-versioned` | THE-WIKI-TOOL-THAT-SAYS-WHAT-IT-DOES: explicit per-repository scope, enforcing freshness, read-only derive previews, metadata-only pins, ordered recipes and selected-wiki isolation proofs. |
| 2026-09-17 | `co-versioned` | Release v0.5.10 from b56021a: advance source and exact version fixtures; owner-authorized annotated tag, fast-forward publication, workflow-owned cask update and local installation verification. |
| 2026-10-05 | `co-versioned` | Prepare v0.5.11 with bounded decision stdin, prefix help and capability input forms, owner-authorized release and help expectations, and mutation-proved DECISION-STDIN-1. |
| 2026-10-05 | `co-versioned` | Release v0.5.12 with public header-free Homebrew downloads, an explicit version URL template, generated-cask refusal checks, and unchanged publication safeguards. |
| 2026-10-05 | `co-versioned` | Release v0.5.13: explicit header-only generator drift notes, exact content and write controls, WIKI-DERIVE-HEADER-VERSION-1 red/green proof; public Homebrew publication and installation authorized. |
| 2026-10-06 | `co-versioned` | Release v0.5.14 checkout claims with fixed-clock ownership, worktree, concurrency and state-report tests; CLAIM-OWNERSHIP-1 raises the armed floor to 52; public cask publication and installation authorized. |
| 2026-10-06 | `co-versioned` | ACHTA-0.5.15: allow proven read-only hook forms, retain write checks, and run the workflow-pinned GoReleaser check through Go; two red-proved invariants raise the floor to 54; authorized release and Homebrew installation. |
| 2026-10-09 | `co-versioned` | ACHTA-GATE-RUN: private gate logs, bounded summaries, child exits and retention; GATE-RUN-LOG-1 raises the armed floor to 55; chained absolute-cd claim regression already passes on v0.5.15; prepare authorized v0.5.16 release. |
| 2026-10-09 | `co-versioned` | ACHTA-JOURNAL-2 toolchain: Go 1.27.2 and checksum-pinned Homebrew-equivalent Staticcheck 2026.2.1 with export-data support. |
| 2026-10-09 | `co-versioned` | ACHTA-JOURNAL-2: v0.5.17 live journal, private notes and silent resume hook; three baseline-red journal rules raise the armed floor to 58. |

## Shared CI toolchain (2026-10-09)

Verification and both release stages use `ozgurcd/lictor/.github/actions/go-toolchain@d35a8ad07dc59bd76153f0ed7d3b1ade22c6cf04`; caller go.mod owns Go, and Staticcheck build inputs are checksum verified. TOOLCHAIN-1 changed the workflow test in `e699a0c` and the workflows in `fb57ba6` (CI 37955896206).

| Date | Commit | Change |
|---|---|---|
| 2026-10-09 | co-versioned | TOOL-WIKI-1: close TOOLCHAIN-1 records for `e699a0c` and `fb57ba6`. |
| 2026-10-10 | `co-versioned` | ACHTA-HOOK-CD-2: accept independently anchored writers, reject cd escapes and selector laundering, add retry guidance and baseline-red rules; owned wiki selection re-measured. |
| 2026-10-10 | `co-versioned` | ACHTA-HOOK-CD-2: advance source and exact fixtures to v0.5.19, with changelog and release notes; publish through the annotated-tag cask workflow without installing. |
| 2026-10-10 | `co-versioned` | ACHTA-HOOK-CD-2: remove the unused aggregate classifier reported by Staticcheck; per-writer checks retain classification and denial behavior. |
| 2026-10-14 | `co-versioned` | TOOLS-MW-W0-CHARTER: record owner R3 Q2(a), 12:20Z, as the closed future charter exception; implementation deferred until independent final-SHA approval and separate grants. |
| 2026-10-14 | `co-versioned` | agent-tools-mw-a1-r4: append verbatim owner record and explicit queue-management ban from W0 review F1/F2; record pre-edit A1 census. |
| 2026-10-14 | `co-versioned` | agent-tools-mw-a1-r4: closed registered-repository identity and authenticated read-only policy projection, refusal/clone/worktree fixtures, typed help/capabilities; production trust and activation held. |
| 2026-10-20 | `co-versioned` | CI-PIN-ALL-FINISH: document the unchanged shared-action SHA with its exact source snapshot; exact release comments for the checkout v7.0.0 and GoReleaser v7.2.3 SHA pins. |
| 2026-10-20 | `co-versioned` | TOOL-ACHTA-CLAIM-OUTPUT: compact human claim output, explicit full history, unchanged JSON/storage, checkout evidence on all commands, and red-first golden coverage. |
| 2026-10-20 | `co-versioned` | TOOL-ACHTA-CLAIM-OUTPUT-FIX: test-only forced-release status goldens and complete JSON comparisons against independently captured origin/main output; production behavior unchanged. |
| 2026-10-20 | `co-versioned` | TOOL-ACHTA-CLAIM-OUTPUT-FIX: refresh the reviewed compact-output test binding through Rulefloor after native verification detected the changed test body; invariant and proof unchanged. |
| 2026-11-03 | `co-versioned` | ACHTA-V0520-RELEASE-PREP: advance source and exact fixtures to v0.5.20 with changelog and release notes for compact claim output; owner publishes the annotated tag and installs. |
| 2026-11-03 | `co-versioned` | TOOL-FAULTS-1103 ACH-02: complete the cd hook false-positive fix — scratch GOBIN roots, macOS `/var/folders` temp targets, descending `--sort` listings, and a `why:` denial line that classifies the write without echoing arguments; regression rows prove each case red first. |
| 2026-11-03 | `co-versioned` | TOOL-FAULTS-1103 ACH-02: advance source and exact fixtures to v0.5.21 with changelog and release notes for the cd hook false-positive fixes; the owner publishes the annotated tag, which releases the Homebrew cask. |
| 2026-11-03 | `co-versioned` | TOOL-FAULTS-1103 ACH-03: word the fixed design-limit statements of declared-route check, count check and ledger rows as `not inferred (by design)` in human output; JSON `refused` lists unchanged; a passing-run test fails on the old wording. |
| 2026-11-03 | `co-versioned` | TOOL-FAULTS-1103 ACH-03: advance source and exact fixtures to v0.5.22 with changelog and release notes for the not-inferred wording; the owner publishes the annotated tag, which releases the Homebrew cask. |
| 2026-11-04 | `co-versioned` | ACHTA-RELEASE-V0523-1104: advance source and exact fixtures to v0.5.23 with changelog and release notes for the ACH-05 cd hook variable expansion and the WIKI-01 slice check worktree identity; the annotated tag releases the Homebrew cask. |
| 2026-11-11 | `co-versioned` | ACHTA-WITNESS-FAILED-NAMES: `achta.witness-summary.v1` gains the optional array `failed_target_names` (planned targets with a non-zero recorded exit code, plan order, empty when none); human output names them after the failed count; rule WITNESS-FAILED-NAMES-1 armed with a mutation proof; schema stays v1. |
| 2026-11-11 | `co-versioned` | ACHTA-WITNESS-FAILED-NAMES: `achta.witness-summary.v1` gains the optional array `missing_target_names` (planned targets with no recorded result, plan order, empty when none); human output names them after the missing count; rule WITNESS-MISSING-NAMES-1 armed with a mutation proof; changelog and release notes gain an Unreleased section for both arrays. |
| 2026-11-11 | `co-versioned` | ACHTA-WITNESS-FAILED-NAMES: advance source and exact fixtures to v0.5.24 with changelog and release notes for the witness summary `failed_target_names` and `missing_target_names` arrays; the owner merges and publishes the annotated tag, which releases the Homebrew cask. |
| 2026-11-14 | `co-versioned` | ACHTA-CI-ONCE: owner instruction, CI runs each check once per change. `verify.yml` runs on pull requests and `workflow_dispatch`, not also on push to main; release.yml is one job without the re-run `make verify`, `make release-check` and snapshot build; `make verify` drops `go build ./...` and its `release-notes-check` prerequisite. RELEASE-NOTES-LOCAL-PARITY-1 and RELEASE-PINNED-CHECK-1 amended, rehashed and re-proved by mutation; floor stays 67; P-081 supersedes P-078. |
| 2026-11-26 | `co-versioned` | ACHTA-HOOK-AGENT: `hook cd` and `hook journal` gain `--agent claude\|codex\|opencode\|agy` through `internal/hookagent` read/decide/write layers, `--record ABS_DIR`, `hook --selftest` replaying the shared verdict table (moved to `hookcd.VerdictTable`, three rows added) through every agent, and per-agent registration in `hook --help`; unreadable hook input now denies; HOOK-CD-WORKDIR-1 and HOOK-CD-RETRY-1 amended, rehashed and re-proved by mutation; floor stays 67. |
| 2026-12-01 | `co-versioned` | ACHTA-HOOK-AGENT generic: codex format confirmed from its hooks documentation (registration now `hooks.json`); shipped generic opencode plugin template and `hook print-config --agent AGENT`; opencode 2 tool names read; `--record` scrubs secrets and home paths; `hook journal --workspace ABS`; neutral sample paths and a guard test against project names and user paths in hook code, fixtures and help. |
| 2026-12-01 | `co-versioned` | ACHTA-HOOK-AGENT: advance source and exact fixtures to v0.5.25 with changelog and release notes for the agent hooks; the owner merges and publishes the annotated tag, which releases the Homebrew cask. |
| 2026-12-01 | `co-versioned` | ACHTA-HOOK-AGENT-FOLLOWUP v0.5.26: hook journal root order (`--workspace`, `ACHTA_WORKSPACE`, config marker, git top-level, session dir) and decision file as settings, no built-in project path; `hook fixture add` with secret refusal by field; selftest documented/recorded counts and `--strict`; `print-config --scope project\|user --path ABS` with re-confirmed locations; source and exact fixtures advance to v0.5.26. |
