# Changelog

All notable changes. Format: Keep a Changelog; versioning: semantic.

## [Unreleased]

## [0.1.0-alpha.4]

### Added
- Reuse identical context requests within one MCP session by returning a compact
  pack reference instead of sending the same context again. `refresh: true`
  requests a new pack; changed tasks and request scope resolve independently.
- Clarify that agents should reuse task context and call Be Me only when needed.

## [0.1.0-alpha.3]

### Added
- Guided rules-only setup for user-authored working instructions, with a
  bounded interview and the same reviewed answers-file apply and refresh flow.
- Refuse to apply rules when no harness is selected or detected, rather than
  silently leaving a new user with no installed instructions.
- Support up to 32 custom rules of 240 characters each; back up previous
  answers and entries before replacing a ruleset.
- Includes the previously unreleased alpha.2 runtime changes and the guided
  setup, working-rule checker and benchmark budget merged after the alpha.2 tag.
  Agent compliance and project-specific rulesets remain unverified or unsupported.

## [0.1.0-alpha.2]

Integrated alpha delivery. This section identifies the package's source changes;
the GitHub tag, release and successful release workflow establish publication.
Live-model benefit and assured harness use remain unmeasured.

### Added
- MCP initialize usage instructions telling agents when and how to call the
  resolver (ADR-044).
- `beme brain stop-check`: optional Claude Code Stop-hook capture reminder
  (ADR-044). It prompts once three weighted edits accumulate since the last
  capture or reminder (a commit after uncaptured edits completes a unit), acts
  only in registered projects, and the installed hook command always exits 0.
- Build-provenance attestations for the five release archives (ADR-045), signed
  by a separate least-privilege `attest` job over the verified `SHA256SUMS`;
  the publisher runs only after attestation succeeds.
- Verified alpha-release automation (ADR-041): immutable tag/CLI/changelog/source
  binding, reusable exact-source CI, native archive checks for five targets,
  four-command bundles with manifests and checksums, and readback-verified
  publication of a pre-created owner draft. Existing published releases and
  mismatched assets are never overwritten. PR CI exercises packaging without
  publishing; `make release-check` runs the synthetic helper regressions.
- Pre-tag PR smoke uses all five release runner/target pairs, including native
  Linux arm64 and Darwin amd64, so those targets are exercised before committing
  to an immutable version tag.
- Effectiveness remediation (ADR-036–038): strict frozen corpus/split binding,
  immutable retrieval evidence, independent offline grade import/adjudication,
  paired quality/high-risk/safety gates, and pending generation rather than
  automatic behavioral success. Synthetic judgments never establish benefit.
- Generated personal/work-safe/cache-failure schema regressions, parent RF01/RF02
  controls, complete-request evaluator integration and shared-doc drift guards.
- Existing V2 brain functionality integrated into the newer runtime's `beme`
  executable: capture gate, Doctor, Markdown vault, bounded briefing, modes,
  log/snapshots/restore/freeze and optional harness integration (ADR-033–035).
  V1 privacy enforcement, purge, diagnostics, relevance and evaluation arms
  remain intact. Brain notes are not injected into V1 ContextPacks.
- Same-binary synthetic continuity/runtime regression and ADR-collision doc
  check. Historical deployment and model results are not candidate acceptance.
- **Upgrade/downgrade:** legacy keys and schema-2 ledgers migrate in place on
  the next ledger write. Downgrading to a pre-schema-3 binary afterwards is
  unsupported — it fails closed on the upgraded ledger, and no downgrade
  preserves the purge and revocation state recorded since. Keep
  `ledger/tombstones.json` and `ledger/purge.key` together and newest.
- Verified enforcement state (ADR-030): `ledger/purge.key` and
  `ledger/tombstones.json` carry a key ID and a generation and prove each
  other, and the ledger carries an authentication tag over its entry set, so
  tombstones edited out in place are detected. A missing, mismatched,
  rolled-back, tampered, or malformed file fails every surface closed with an
  error naming both files; a pending purge journal that the ledger cannot
  explain fails closed too; an interrupted first write recovers; legacy
  bare-hex keys and schema-2 ledgers migrate in place.
- Observation anti-resurrection: a purge tombstones the observation IDs it
  erases, so copies restored from a data-dir backup stay hidden on list,
  inspect, review, family counts, feedback dedup, and the rejection
  tombstone index. `beme build` erases them; `beme doctor` reports how many
  without naming them.
- `internal/durable`: durability, erasure (zeroize → flush → unlink →
  directory flush), and an exclusive inter-process maintenance lock that
  serializes forget, purge, build, and learning writes.
- Positive controls for every threat case; supplementary case S4 (restored
  backup across every read surface, fail-closed without the key).
- `TestReadSurfacesUseLedgerFilter`, durable-write primitives,
  `Summary.ExitCode`, mutation-tested regression suites for every fix below,
  and docs checks D13 (MCP tool table), D14 (no unqualified crash-safety
  claims), D15 (single Unreleased section).
- Failure-injection tests for every purge stage; provenance tests with
  multiple and nonconventional IDs; ledger minimality and key tests.
- Shared threat-case registry `privacycorpus.NewSuite` (the empty
  `AllCases()` placeholder is gone), runner `cmd/beme-threat-corpus` (exit
  0/1/3) run in CI on Linux, macOS, and Windows, and supplementary cases
  S1–S3.
- Docs checks D10 (threat matrix matches the registry), D11 (runner claim
  backed by the shared registry), D12 (docs keep the ledger content-free).
- `beme purge` / `app.PhysicalPurge` (FR-055, ADR-027): RED physical purge
  with typed confirmation and dry run. Erases the record from both
  projection stores (files rewritten), persisted traces, and restating
  observations; optionally deletes the source file; reports Git history and
  external backups as residuals.
- Durable tombstone ledger under the canonical root (ADR-027): forget and
  purge survive rebuild, corrupt-store recovery, migration rollback, and
  backup restore. Purges store fingerprints only.
- Privacy corpus: threat cases 18 and 30 now execute; no case is `not_run`.
- `internal/benchmark`, `cmd/beme-bench`, `make bench` (NFR-008) and the
  measured `evals/benchmarks/seed-baseline.json`.
- Retrieval recall/precision in `internal/evalrunner` (ACCEPTANCE §5
  mechanism), with explicit `not_run` when refs are unavailable.
- Opt-in installed-harness integration tests for Claude Code and Codex with
  four separately reported verification levels (docs/INTEGRATIONS.md).
- CI `test-windows` job (build, vet, full test suite).
- Docs-consistency checks D7 (requirements counts derived from rows), D8
  (runner readiness), D9 (referenced Go tests exist); D1 now also catches
  "Contracts-phase".
- `TestMCPClientEndToEnd`: a real MCP client (official Go SDK) drives the
  real stdio server — initialize, tools/list (exactly four tools),
  resolve_context under work-safe, status (private sources hidden),
  quarantined feedback persisted, and a `profile` elevation attempt
  rejected at the protocol layer (threat case 1, strongest position).
- `TestCorruptStoreRecovery` + rebuild-recovery in `BuildProfile`: an
  unusable (corrupt) projection store is deleted and rebuilt from
  registered sources; canonical sources verified byte-identical (FR-065).
- `TestRebuildDoesNotResurrectForgotten`: forget/rebuild semantics pinned.
- `TestAdapterInstallRemoveByteExact` + real-config verification: the
  adapter install→remove cycle is now byte-exact on real harness configs
  (found and fixed a separator-newline residue bug in the process).
- `scripts/test_docs_consistency.py` (D1–D6, CI-gated): phase
  contradictions, stale hard-coded counts, public/private validation
  semantics, bootstrap documentation presence, link integrity, and the
  canonical status anchor.
- ADR-024: binding record of the failed documentation gate, remediation,
  and reopen condition.
- `internal/learning`: the observation → candidate → batch-review pipeline
  (blueprint §14). Observations carry hypothesis, evidence family, family
  count, inherited sensitivity, and candidate scopes from creation.
- Evidence-family dedup: repeated feedback from one model/session/workflow
  increments a family count instead of creating independent observations
  (§14.4 anti-self-training; FR-052).
- Rejected-proposal tombstones with normalized fingerprints: equivalent
  re-proposals (case/whitespace-insensitive) are refused, not re-filed
  (§14.5; FR-053, threat case 13).
- Batch-review CLI `beme candidate list|inspect|review` with all §14.5
  actions: approve, edit, merge, reject, defer, situational, scope_limit,
  counterexample. Approve records the decision; the canonical knowledge write
  remains the owning repository's proposal path (Be Me has no
  canonical-write API by design, FR-051).
- `beme.report_feedback` (MCP) now writes through the learning store:
  durable data dir, family dedup, tombstone enforcement, capability-derived
  inherited sensitivity (FR-054).

### Fixed
- `beme brain status` no longer prints zero live notes when the bounded
  live-note scan is incomplete; it reports the count as unknown with the reason.
- Secondary evaluation instructions now require the single reviewer-packet JSON,
  never the owner bundle. Continuation/examples follow current implementation
  status, and documented temporary allocations respect the chosen scratch root;
  documentation regressions guard these fresh-reader findings.
- Adapter guides no longer advertise a managed Cursor/Hermes installer or
  automatic skill/prompt-hook effects the V1 CLI does not implement. The docs
  gate includes tracked adapter/template guides and checks literal targets
  against the CLI's actual selector.
- Evaluation-contract approval prose distinguishes the completed original
  WP2B freeze from historical design procedures and later owner-owned changes;
  it no longer sends a new reader back to re-approve or rebuild the seed corpus.
- Evaluation artifact names are now portable wire identifiers rather than host
  path spellings; malformed identifiers still fail closed. Immutable-bundle
  output protection recognizes filesystem aliases, including alternate casing.
  Native `--out` tests compare exact directory identities (ADR-042).
- Windows occupied intent directories no longer block unused accounting slots.
  Refused atomic replacements clean temporary files without removing the prior
  destination; bounded session-lock refusals are distinguished from lost
  successful writes. Native path fixtures and Windows command-exit controls no
  longer assume POSIX behavior or permit false-green smoke tests (ADR-042).
- Windows accounting-lock acquisition retries only the specific access/sharing
  denials within its existing deadline, preserving permanent errors and never
  retrying callbacks or treating a failed create as ownership (ADR-043).
- Brain correctness: restore preserves material note changes, paged recapture
  keeps the newest capture chronology, global warnings withhold unrelated IDs,
  malformed/newer schema markers refuse writes, and long-lived metadata stays
  within the production reader's bounds. Generated wrapper commands retain the
  executable and deployment identity (ADR-036, ADR-039).
- Overlapping accepted captures no longer erase each other's bookkeeping
  uncertainty. Independent bounded obligations preserve accepted notes, suppress
  false silence nudges and reconcile completed publications safely; ordinary
  status and briefing reads remain write-free (ADR-039).
- Runtime evidence: Markdown selection respects matching fence markers, visible
  provenance order is stable, budgets cover the complete compact JSON pack,
  partial-source failures remain visible, and explain uses the actual persisted
  trace (ADR-037).
- Evaluation no longer treats generation or contradictory evidence as a passed
  behavioral result. Corpus/split/population/arm evidence is reconciled before
  grading; reviewers receive a content-only shuffled packet, not the owner
  directory with revealing metadata (ADR-038, ADR-040).
- Packs contained every eligible record whatever the task, and reported
  nothing when none applied. Stage B now retrieves (ADR-032): constraints and
  unscoped principles always apply; other records need task evidence; each
  exclusion is traced; and a pack with no supporting evidence carries the
  unknown "No recorded preference, precedent or guidance addresses this task".
- A registered source that failed to ingest only printed a "skipped" line:
  `beme build` exited 0 and `beme doctor` reported healthy. `beme build` now
  names failed sources and exits 1, the failures are persisted, and `beme
  doctor` stays degraded until they ingest; an unbuilt projection with a
  registered source is degraded too.
- Ingestion counted every file under a source root toward the 5,000-file
  limit before applying `include`, so a narrow include over an ordinary
  repository aborted the whole source with zero records. Only selected files
  count now; traversal has its own 200,000-entry cap (ADR-031).
- Purge durability: traces, observations, and canonical files are erased
  through zeroize → flush → unlink → directory flush, and a retry completes
  flushes an interrupted attempt could not; projections are compacted with
  `synchronous=FULL` and flushed — all before the purge journal is removed.
  A canonical file with other hard links is reported as a residual instead
  of being zeroized.
- Concurrent `forget`, `purge`, and `build` no longer lose each other's
  ledger updates.
- `beme doctor` keeps the most severe health state instead of letting a
  later, milder finding downgrade `policy_blocked`.
- `beme explain` maps failures to their classes: unavailable trace exits 4,
  unusable ledger exits 3 (policy blocked), everything else exits 1.
- `beme candidate --config DIR` no longer ignores the override and fall back
  to the operator's real deployment.
- Purge planning ignored observation-store read failures and could finish
  while matching observations remained; unreadable trace directories,
  canonical paths, and projections were likewise reported done. Each now
  aborts the purge (resumable) and no step is reported done over data that was
  not inspected.
- `beme export`, `beme explain`, MCP status counts, and
  `beme.get_context_item` read projection stores without the durable ledger,
  so a restored pre-purge backup exposed purged and revoked records. Every
  read surface now applies the ledger and fails closed (exit 3 /
  `policy_blocked`) when the ledger or purge key cannot be read (ADR-027).
- `beme.get_context_item` returned any stored record — including revoked and
  purged ones — whenever an unrelated resolution succeeded. It now requires a
  `pack_id` + `record_id` from a pack issued by the same session (ADR-029).
- Evaluation runner: a zero-score (prohibited) generation was reported
  `passed`; generated text was missing from results and raw/blinded
  artifacts; no-scope and canonical-only ablations graded the full pack.
- Threat corpus: the secret fixture was never written (unchecked writes),
  case 12 could panic, case 16 used a global `/tmp` marker, and cases 2, 3, 15,
  17, 22, 23, 24, 26, and 29 could pass without exercising their threat.
- `**` patterns followed by a multi-segment tail (`a/**/b/*.md`) never
  matched, so such includes and excludes were silently ignored.
- Ledger, key, and journal writes did not flush the parent directory, and the
  docs overstated the crash durability of the ledger-first ordering.
- `benchmark.Run` with an empty or unsafe `WorkDir` deleted `scale-N`
  directories under the working directory; `beme-bench` leaked its temp dir
  on error exits and ignored report write failures.
- An existing `ledger/.gitignore` was left without the `purge.key` and
  `pending/` rules.
- `beme build` omitted purge-blocked counts in human output; a failed
  `beme purge` hid its partial report; explain accepted trace IDs containing
  path separators.
- Projection purge deleted provenance by a convention-derived ID; it now
  removes every ref in the record payload, the refs in the purge plan, and
  rows matching the record's source identity.
- A purge that failed part-way could not be re-run (the second run reported
  not-found and stranded traces, observations, and canonical files). Purge is
  now resumable through a content-free journal and idempotent (`already
  purged`); `beme doctor` reports interrupted purges.
- The purge ledger stored unkeyed digests of source content and statement
  text — a dictionary oracle for low-entropy private data. Entries are now
  keyed HMAC fingerprints of record identity only, with the key in
  `ledger/purge.key` (git-ignored); a missing key fails closed (ADR-027).
- CLI and MCP output printed a literal `\n` instead of newlines.
- `beme forget` swallowed every tombstone error (the check compared an error
  with itself).
- Ingestion on Windows ingested nothing: relative paths used backslashes, so
  include globs never matched. Paths and locators are now slash-separated.
- Linux and Windows default directories used the macOS `~/Library` layout
  (ADR-028: XDG on Linux, `%AppData%`/`%LocalAppData%` on Windows).
- Requirements matrix: FR-055 carried a non-canonical status cell, which hid
  one of the four `partial` rows from counts; statuses are now canonical and
  the summary line is CI-checked.
- Adapter install/remove byte-exactness (FR-043): install previously left
  separator newlines behind after removal; the managed-region design now
  makes removal the exact inverse of installation.
- Corrupt projection stores no longer brick `beme build`: the build path
  recreates them (derived data only; canonical sources untouched).
- Removed stale lifecycle claims that failed the first fresh-agent
  documentation test: "contracts phase / pre-implementation" (README),
  "production implementation gated behind WP2B" (PROJECT_CONTEXT),
  "WP2B blocked on user" and "WP4–WP11 not authorized" (ROADMAP), stale
  fixture/test counts, and DEVELOPMENT.md's pre-ADR-023 description of
  private-corpus coupling in the public validation path.
- `docs/HANDOFF.md` §1 is now the single canonical current-status section;
  every other lifecycle statement derives from it.
- README and DEVELOPMENT now document a reproducible clean-checkout
  validation bootstrap: Python 3.11+ requirement, isolated venv creation,
  jsonschema + pyyaml install, behavior when the system Python is older,
  and the exact commands that work from a clean checkout.
- Evidence claims use command-derived references instead of hard-coded
  counts (drift-prone prose).

### Changed
- `beme.get_context_item` input now requires `pack_id` (ADR-029); work-safe
  expansions omit source identity.
- CHANGELOG consolidated into a single Unreleased section.
- Removed stale "Contracts-phase document" banners (ARCHITECTURE,
  THREAT_MODEL); evals/README, ACCEPTANCE, ROADMAP, PRIVACY, OPERATIONS, and
  INTEGRATIONS reconciled with the implemented state.

## [0.1.0-alpha.1] — 2026-09-14

Verification-recovery release for v0.1.0-alpha. No engine behavior changes.

### Fixed
- Public contract validation is repo-local: it no longer reads the
  operator's home directory or any private evaluation-corpus path. On a
  clean checkout or CI runner it previously failed; it now passes with an
  empty HOME (ADR-023).
- Private evaluation is a separate owner-gated gate (`make
  validate-private`, corpus via `BEME_PRIVATE_EVAL_DIR` only) that reports
  an explicit `not_run` (exit 3) when the corpus is unavailable — never a
  silent pass, never a public-CI dependency.
- CI installs Python validation deps in a venv (PEP 668-safe on GitHub's
  Homebrew-managed macOS runners) and pins current action majors (v7),
  removing Node-20 deprecation warnings.
- CI runs a 7-check regression suite reproducing the exact v0.1.0-alpha
  failure and the public/private separation invariants.
- Distribution: release binaries ship as tarballs so the executable bit
  survives download (bare binaries downloaded from the v0.1.0-alpha page
  arrive non-executable; `chmod +x` works around it there).

### Documentation
- Release and handoff claims corrected to match observable evidence:
  19 public fixture checks (private 34 reported separately, owner-run);
  the eval runner is documented as not-yet-implemented; v0.1.0-alpha
  release notes carry a post-publish correction.

## [0.1.0-alpha] — 2026-09-14


First alpha: contracts + engine + narrow MCP surface. Pre-release; no
compatibility commitments.

### Added
- Versioned JSON contracts: source descriptor, workspace identity, normalized
  record, provenance, resolution request, context pack, golden case, run
  manifest (fixture-validated; elevation structurally unrepresentable).
- Two-stage resolver: Stage-A policy (sensitivity, profile, validity, scope,
  trust, revocation) before Stage-B retrieval/ranking/budgeting.
- SQLite/FTS5 projection stores (CGo-free), separate personal/work-safe
  files; work-safe builder reads only the approved safe manifest.
- Safe ingestion: registered roots only, no code execution, hard excludes,
  secret scan, symlink containment, size/depth/time bounds, `**` globs.
- Workspace identity registry: real-path matching, ambiguity fails closed,
  clone-never-inherits-trust.
- ContextPack emission with deterministic ordering, conflict preservation,
  mandatory-content budget protection, unknowns (never invented).
- Quarantined feedback path (observations; promotion is user-owned).
- Admin CLI: status, doctor, build, preview/resolve, forget, adapter
  install/remove/verify, serve (stdio MCP; 4 tools).
- Harness adapters: codex + claude-code (Tier 1), hermes + cursor (Tier 2
  documented); marker-delimited idempotent managed blocks.
- Evaluation contract: 0–4 blind paired rubric, P1–P18 privacy invariants,
  reproducibility manifest; 34-case private golden corpus (ADR-022
  delegation recorded), frozen splits.
- Documentation set: architecture, threat model, acceptance gates, data
  model, operations, integrations, security, privacy.

### Known limitations (honest)
- Advisory-only adapter assurance; no `assured` surface in v1 (no verified
  prompt-bound hook measured at 100%).
- No live-model behavioral evaluation yet (requires paid API runs —
  owner-gated; scoring contract and frozen splits ready; runner not yet
  implemented).
- Learning loop ships observation intake + tombstones; batch review CLI
  (candidate approve/edit/merge/reject) is pending.
- macOS verified; Linux/Windows ported-unverified (NFR-007).
