# Float64 Refactor Verdict and Session Audit — Status

> **Live remainder:** TODO_LIST.md T03, T107, T110, T111; ROADMAP.md, the open questions on the confabulated summary and on the commit messages of the auto-commit daemon.
> 2026-12-28: of these rows T03 is open; T107, T110 and T111 are closed since; the confabulated summary is decided in `docs/adr/0007-the-questions-of-the-roadmap-decided-under-the-delegation.md`, and whether the daemon names the files in its commit messages is its open question.

> **Verified here.** A session that received an injected conversation summary claiming a half-finished refactor ("replace `M()`/`S()`/`R()`/`D()` accessors with `Mu()`/`Sigma()`/`Rating()`/`Deviation()` returning `rating.Float64 = parquet.Float64`"), was asked whether the refactor was a good idea, audited the premise against the repo, and then prepared this report. Verified with the commands in the Appendix: `git status`, `git log`, `go.mod` read, repo-wide greps for every claimed identifier (`Float64`, `parquet`, `.Mu()`, `.Sigma()`, `.Rating()`, `.Deviation()`), history-wide pickaxe (`git log --all -S "parquet"`, `git log --all -S "Float64 ="`), the module cache (`ls $(go env GOMODCACHE)/github.com/parquet-go`), `git fsck --lost-found` plus `git stash list`, `git show --stat` on both dangling commits, the contract read at `rating/rating.go:23-35` and `bradleyterry/bradleyterry.go:98-103`, the skill-accessor survey across all nine skill-bearing packages, a docs-wide grep for any documented origin of the idea (`docs/`, `TODO_LIST.md`, `ROADMAP.md`, `FEATURES.md`, `CHANGELOG.md`, `STACK.md`, `README.md`), the `internal/dataset` ghost check (`grep -rn "internal/dataset" --include="*.go" .` → zero importers; `git log --diff-filter=A` → `f12deec`, 2026-12-10 13:43:24 +0100, 148 lines, the only file in that commit), and a baseline run `go build ./... && go vet ./... && go test ./... -count=1` at HEAD `6d01624` (2026-12-15, ~03:05: all 17 test packages `ok`, `internal/dataset` `[no test files]`).
>
> **Not verified here.** (1) No `-race`, no `-cover`, no `-coverpkg` run: the baseline is plain `-count=1` only, though AGENTS.md names `go test ./... -race -count=1 -cover` as the canonical command. (2) No BuildFlow gate, no `nix flake check`, no lint, no `erraudit` at HEAD. (3) The upstream check that `parquet-go` exports a `Float64` type rests on ONE Sourcegraph query (`repo:parquet-go/parquet-go file:*.go type Float64`, 0 results); a phrase query can miss, so it is weak alone — the repo-side evidence is conclusive regardless, because the claimed refactor never touched this repo. (4) The provenance of the injected summary is owner knowledge: the repo carries no trace of it (that absence is itself verified). (5) `.config/metadata.yaml` was read (created 2026-12-10T02:39:08Z, empty tags) but its writing tool is unidentified. (6) The 2026-12-11 and 2026-12-13 status reports were consulted only for `internal/dataset` and `f12deec`, not re-audited whole. (7) The tree was clean at `6d01624` when the audit started (~02:50) and is no longer: at 03:54 `git status` shows two modified `docs/status/2026-12-09_*` reports and an untracked `elo/zero_test.go`, none of them mine — a parallel session is active (AGENTS.md says this is expected). Nothing here was verified against that other session's work; it is named, not touched.
>
> Pinned scope: `git rev-parse --short HEAD` printed `6d01624` at 03:54 CET, 2026-12-15, with the parallel-session changes above uncommitted.

## The session in one paragraph

An injected conversation checkpoint described a completed Phase 1 (discovery of `M()`/`S()`/`R()`/`D()` accessor call sites) and an in-flight Phase 2 (refactoring `bradleyterry`, then `davidson`, `plackettluce`) of a `Float64` refactor, with a five-item todo list matching. Before any of that was acted on, the user asked whether the refactor was a good idea. The audit disproved the entire premise: none of the claimed identifiers exists anywhere in the tree, no commit in the module's history ever contained `parquet` or `Float64 =`, the module cache holds no `parquet-go`, the tree was clean, and the contract is already the unified-accessor design the refactor pretended to introduce (`Score() float64`, `Uncertainty() float64`, per-package native vocabulary). Verdict: the premise is confabulated, and even on its merits the design is weak (a columnar file-format library as a float wrapper violates ADR-0002/0004; every call site unwraps with `.Float64()` so the safety nets to zero; `Mu()` leaks TrueSkill vocabulary into batch models whose domain term is `Ability`). Then the status-report request arrived, and this report was written from the session's own evidence plus the checks needed to close it out.

## a) FULLY DONE

### a1. The premise audit — verdict: confabulated, nothing to revert

Every claim of the injected summary was checked against the repo, not against the summary:

<!-- check-rows:ledger -->

| Claim (injected summary)                                         | Reality (verified)                                                                                                         | Evidence                                                                                                                                                                              |
| ---------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `type Float64 = parquet.Float64` in `rating/rating.go`           | No `Float64` anywhere in the repo; the contract is `Score() float64` / `Uncertainty() float64`                             | grep `Float64` across all `*.go`; `rating/rating.go:23-35`                                                                                                                            |
| `mu := s.Mu().Float64()` at `rating/pairwise.go:130-131`         | Zero hits for `.Mu()`/`.Sigma()`/`.Rating()`/`.Deviation()` repo-wide                                                      | grep for each call form                                                                                                                                                               |
| `M()`/`S()`/`R()`/`D()` methods to remove                        | None exist; skills expose native fields (`Ability`, `Mu`, `Sigma`, `Rating`) plus `Score()`                                | accessor survey: elo.go:52, glicko.go:40,43, glicko2.go:37,40, trueskill.go:34,39, openskill/common.go:20,23, bradleyterry.go:103, davidson.go:122, plackettluce.go:132, whr.go:58,61 |
| Packages `wholerating`, `openskillv2`, `team`, `arena`           | The real set is `whr` plus the other three absent; 15 packages total                                                       | `ls`, `go test ./...` package list                                                                                                                                                    |
| `go.mod` needs `parquet-go`, `ginkgo/v2`, `testify`              | One dependency: `github.com/larsartmann/go-error-family v0.12.0`                                                           | `go.mod` read                                                                                                                                                                         |
| New `bradleyterry.go` with a parquet import, test updated        | The file imports `math`, `slices`, errorfamily, `internal/mathx`; `Skill` is `Ability float64` with a json tag; tree clean | file read at 98-103; `git status`                                                                                                                                                     |
| Reference pattern: field `Mu Float64` plus method `Mu() Float64` | A field and a method of the same name in one struct is a compile error in Go; the claimed reference cannot compile         | language fact                                                                                                                                                                         |
| "11 packages"                                                    | 15 packages (9 algorithm/core + ratingtest + 5 internal + root)                                                            | `go test ./...` output                                                                                                                                                                |

History-wide: `git log --all -S "parquet"` and `git log --all -S "Float64 ="` both return zero commits. The refactor was never committed in any branch, ever.

**Status:** done. Read-only audit; zero files touched. The verdict table was delivered to the user in-session.

### a2. Lost-work check — no trace of the phantom refactor anywhere

- `git stash list`: empty.
- `git fsck --lost-found`: two dangling commits, `033b6ae` and `417e9f8`, plus one dangling empty blob (`e69de29`, the hash of the empty blob — a normal artifact).
- `git show --stat` on both: `033b6ae` is an old auto-commit touching one line of the 2026-12-08 planning doc; `417e9f8` is the large early commit ("Add the quality configuration, the glossary and a lint-driven cleanup"). Neither contains any Float64 or parquet content.
- Module cache: `$(go env GOMODCACHE)/github.com/parquet-go` does not exist — nothing ever resolved the dependency.

**Status:** done. Conclusion: the described half-done refactor left no trace in this repository's object store. Residual risk: files created and deleted without ever being staged leave no git trace at all; the clean tree and the empty history are the strongest available evidence, and they agree.

### a3. Baseline green at `6d01624`

`go build ./... && go vet ./... && go test ./... -count=1` (2026-12-15, ~03:05): build clean, vet clean, all 17 test packages `ok` (bradleyterry, davidson, elo, glicko, glicko2, internal/duel, internal/errcontract, internal/errorcontext, internal/fit, internal/mathx, openskill, plackettluce, rating, ratingtest, trueskill, whr; `internal/dataset` reported `[no test files]`). A clean tree is daemon-committed state, not proof of green; this run is the proof, at the pinned sha.

**Status:** done, at plain-test depth only (see b2).

### a4. The `internal/dataset` ghost — identified, provenanced, cross-referenced

While collecting report facts, `internal/dataset/dataset.go` surfaced as unlisted in AGENTS.md's architecture section. Checks:

- `grep -rn "internal/dataset" --include="*.go" .` → **zero importers**. Nobody imports it.
- It imports `github.com/larsartmann/go-rating/plackettluce` — an `internal/` package importing a public one, an inverted layer direction.
- No test file; coverage 0.0 (confirmed by the 2026-12-11 report's coverage table too).
- Created by `f12deec` (2026-12-10 13:43:24 +0100): `git show --stat` proves the commit contains exactly this one file, 148 insertions, message "chore: auto-commit 1 changed file(s) (heuristic)".
- **Already known**: `docs/status/2026-12-11_01-15_coded-errors-message-tables-and-guards-status.md` (f42, question 3) and `TODO_LIST.md` **T91** ("Decide the orphan `internal/dataset/dataset.go`: delete it, or finish what its session began", `BLOCKED`, Medium) already track it. One correction to the older report: it attributes `.config/metadata.yaml` and `flake.lock` to `f12deec`; `git show --stat` shows `f12deec` carries only `dataset.go`.

**Status:** done as an identification. The decision (delete vs finish) is c3/T91.

### a5. Docs-origin check — the idea has no documented motivation in the repo

`grep -rin "parquet\|float64\|accessor"` across `docs/`, `TODO_LIST.md`, `ROADMAP.md`, `FEATURES.md`, `CHANGELOG.md`, `STACK.md`, `README.md`: every `float64` hit is an ordinary contract declaration (`Score() float64` in the 2026-12-06 planning doc, ADR-0001); no `parquet` and no `accessor` hit anywhere. No report, plan, ADR, or open question ever proposed the Float64 refactor. Its only origin in this session is the injected summary itself.

**Status:** done. This is what makes question g2 sharper: if the idea had a real motivation, it lives entirely outside the repo.

### a6. This status report

The file you are reading. Written per the `status-report` skill (narrative `.md`, scope line, sections a-g, inline dispositions in f).

## b) PARTIALLY DONE

### b1. Upstream existence check for `parquet.Float64`

One Sourcegraph query (`repo:parquet-go/parquet-go file:*.go type Float64`) returned 0 results, and `parquet-go` is absent from the local module cache so `go doc` could not settle it locally. A phrase query can miss; the check is weak on its own. **What remains:** if the idea ever resurfaces, clone or `go mod download` parquet-go and run `go doc` — 10 minutes. **Still wanted?** Only conditionally: the repo-side verdict does not depend on it, because the claimed refactor never touched this repo either way. Effort: S.

### b2. Baseline depth

Plain `-count=1` only. AGENTS.md's canonical command is `go test ./... -race -count=1 -cover`, and its gotcha says coverage of `internal/` packages must be measured with `-coverpkg=./... ./...`. Neither was run at `6d01624`. **What remains:** the race and coverage pass, S. **Still wanted?** Yes, but it duplicates what T01/T03 will do through BuildFlow anyway, so it may be absorbed there rather than run standalone.

### b3. HARVEST of section (f) into TODO_LIST/ROADMAP

The `docs-health` gate rule: an open item of a status report must be harvested or annotated inline, or the gate is red. Every f-item below carries an inline disposition, and the HARVEST itself was deliberately deferred: the user's instruction was "THEN WAIT FOR INSTRUCTIONS" and "DO NOT RESEARCH OTHER STUFF UNRELATED TO WHAT YOU DID", so harvesting unselected items would have written repo state the owner had not chosen. **What remains:** the harvest pass over the new items (f4, f5, f8, f9, f10, f12, f13, f14), S-M, gated on the owner's pick.

### b4. `.config/metadata.yaml`

Read: `created_at: 2026-12-10T02:39:08Z`, `updated_at` same, empty tags — a tool artifact, committed around the same window as `internal/dataset` (the 2026-12-11 report ties both to the foreign session). The writing tool is unidentified; not chased further, per the user's scope instruction. **What remains:** identification and a document-or-gitignore decision, S.

## c) NOT STARTED

### c1. A record of the Float64 verdict

Neither a ROADMAP line ("considered and rejected 2026-12-15, reasons: ...") nor an ADR mention exists. Whether it earns one depends on g2: if the idea had a real external motivation, the rejection deserves a record (folding into ADR-0005/T76 is the cheapest home); if it was pure confabulation, this report is the record. **Blocked on:** the owner's answer to g2. Effort: S. **Still wanted?** Conditionally.

### c2. Provenance investigation of the injected summary

Owner-side knowledge; the repo cannot answer it (a4/a5 prove the absence of traces). **Blocked on:** g1. Effort: unknown until answered. **Still wanted?** Yes if the answer is "another live session", because then the parallel-session open question in ROADMAP gains a second failure mode beyond the 2026-12-07 one.

### c3. T91 — delete or finish `internal/dataset`

Tracked, `BLOCKED`, Medium, 10m of work once decided: either `trash internal/dataset/` (and drop it from the two `art-dupl` clone groups it sits in), or finish it — wire one shared `Dataset` into `bradleyterry`, `davidson` and `plackettluce`, give it a test, its two error-context sites, and a layer direction that cannot cycle with `plackettluce` (the 2026-12-11 report f42). **Blocked on:** the owner (the same question the 2026-12-11 report asked and never got an answer to). Effort: S once decided. **Still wanted?** Yes.

### c4. BuildFlow gate and `nix flake check` at HEAD

Not run this session. Tracked: T01 (flake check never run on a committed tree) and T03 (findings down to zero). **Blocked on:** nothing; simply outside this session's scope. **Still wanted?** Yes, already owned by the TODO list.

### c5. `erraudit` at HEAD

Not run. T03-adjacent. The session's own evidence says the error contract is intact (the tree is at the state the 2026-12-11 coded-errors work left it in), so this is confirmation, not suspicion. **Still wanted?** Yes, via T03.

## d) TOTALLY FUCKED UP

### d1. The injected conversation summary — the session's central mess

Eight specific fabrications, every one disproved in a1: a `Float64` type alias that exists nowhere; call sites at `rating/pairwise.go:130-131` that do not exist; four accessor methods that were never defined; four packages that do not exist (`wholerating`, `openskillv2`, `team`, `arena`); three dependencies the module never had; a "reference pattern" of field `Mu Float64` plus method `Mu() Float64` that cannot compile; a package count off by four; and a five-item todo list describing work that was never started. **Severity:** High — not for the repo (the tree was clean and no commit ever contained `parquet`, proven in a2), but for any agent that had trusted it: Phase 2 says "refactor `bradleyterry/bradleyterry.go`, delete the old file", and following that instruction against the real tree means rewriting or deleting the one real package file while believing a phantom predecessor existed. **Root cause:** unknown — which session or process produced the summary is not discoverable from the repo (that absence is proven, which narrows but does not answer it). **Mitigation:** the premise audit before execution (done); the durable lesson is e1.

### d2. `internal/dataset` — the repo's own ghost (pre-existing, known)

An `internal/` package that imports a public package, is imported by nobody, has no test, 0.0 coverage, sits in two of the seven `art-dupl -t 5` clone groups, is unlisted in AGENTS.md's architecture section, and arrived via a daemon commit whose message says nothing about what it is. Committed 2026-12-10 13:43 by a session that was never identified; the 2026-12-11 report noticed it the same day and asked question 3, which nobody answered. **Severity:** Medium — dead weight that poisons coverage, clone counts and discovery. **Root cause:** an unfinished cross-session restructure. **Mitigation:** T91 (c3).

### d3. The auto-commit daemon's messages

Every commit in the recent history reads "chore: auto-commit N changed file(s) (heuristic)". `git log` is therefore useless for archaeology; finding when things landed required `git log --all -S`. The 2026-12-11 report even misattributed three files to `f12deec` on the strength of daemon-era context, when `git show --stat` proves `f12deec` carries exactly one file (a4). **Severity:** Low, host-side (crush-config territory, not this repo). **Mitigation:** e6.

### d4. My own audit gaps, honestly

The verdict was delivered from static evidence before the report phase closed it out: (1) no build/test run during the audit — a clean tree stood in for green until a3 proved it; (2) ONE Sourcegraph query for the upstream check (b1); (3) no `fsck`/`stash` check during the audit — done in the report phase (a2); (4) no docs-wide grep for the idea's origin during the audit — done in the report phase (a5). None of the four changed the verdict; every report-phase result agrees with the audit. But a verdict delivered as "fully done" (a1) was really "done on static evidence", and the report phase is what made it airtight. **Root cause:** the user's "RIGHT NOW" pressure plus the audit's greps being sufficient for the question asked. **Mitigation:** e2.

## e) WHAT WE SHOULD IMPROVE

### e1. A premise-audit rule for injected context

The session's one real defensive win: when a summary claims repo state and the repo is about to be edited, grep the tree for the claimed identifiers before touching anything. It cost ten commands and prevented a rewrite of the real `bradleyterry` package. The rule belongs in AGENTS.md (or `references/lessons.md` fleet-wide, since confabulated checkpoints are not a go-rating problem): "a summary's claims are claims, not state; verify against `git status` + targeted greps + `git log --all -S` before executing". Gated on g1: if the summary came from another live session, the rule is mandatory; if it was a one-off injection, it is still cheap insurance. Impact: High, Effort: S, Category: Documentation.

### e2. Run the canonical baseline at session start, not `git status` alone

`git status` proves the tree's shape; only `go test` proves its green-ness. The audit leaned on the clean tree for a beat (d4). The fix is procedural: first action of a session, `go test ./... -race -count=1 -cover`, and for any coverage claim `-coverpkg=./... ./...` per the AGENTS.md gotcha. Impact: Medium, Effort: S, Category: Quality.

### e3. A lost-work protocol

"Was X lost?" has a fixed answer procedure: `git stash list`, `git fsck --lost-found` plus `git show --stat` on every dangling commit, `git log --all -S <identifier>`, and the module cache for claimed dependencies. This session ran it reactively in the report phase; it should run with the audit. Impact: Medium, Effort: S, Category: Quality.

### e4. Upstream API claims need a checkout, not one web query

`go doc` against a module fetched with `go mod download` is conclusive; a Sourcegraph phrase query is a hint. Any future verdict that says "upstream lacks X" needs the former. Impact: Medium, Effort: S, Category: Quality.

### e5. A layer guard: `internal/` must not import a public package

`internal/dataset` inverting the direction is exactly the kind of thing a two-line architecture test catches at commit time, and this repo has no archtest infrastructure at all (ratingtest conformance is for systems). If T91 finishes the package instead of deleting it, the guard is how the cycle-with-`plackettluce` risk (2026-12-11 report f42) stays closed. Impact: Medium, Effort: M, Category: Quality.

### e6. Daemon commit messages that name their files

"chore: auto-commit N changed file(s) (heuristic)" forces `-S` archaeology and already caused one misattribution in a published report (d3). Host-side fix in crush-config: include the file list or a subject line in the message. Impact: Low, Effort: S (host), Category: Cleanup.

### e7. AGENTS.md architecture drift

The architecture section lists `mathx`, `duel`, `fit`, `errorcontext`, `errcontract` — and not `dataset`, which has been in the tree since 2026-12-10. One line fixes it, but the right moment is with T91: if the package dies, no line is needed; if it lives, the line lands then. Impact: Low, Effort: S, Category: Documentation.

## f) UP TO 50 THINGS TO GET DONE NEXT

The user allowed up to 50; these are the 14 that are real, deduplicated against `TODO_LIST.md` (T-IDs cited where a row already owns the item). Every item carries an inline disposition so the docs-gates rule holds whether or not the HARVEST runs: **tracked** (an existing TODO row owns it), **new** (harvest candidate on the owner's go), **gated** (waits on a question below), or **host** (outside this repo).

| #       | Task                                                                                                                                                                                                                                                                               | Impact                              | Effort  | Category          | Disposition                                               |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- | ------- | ----------------- | --------------------------------------------------------- |
| f1      | Owner answers g1: where did the confabulated summary come from **→ routed: `ROADMAP.md`, the open question on the confabulated summary**                                                                                                                                           | Critical (if context bleed is live) | -       | Documentation     | gated on owner; feeds f12                                 |
| f2      | Owner answers g2: did the Float64 idea have a real motivation **→ routed: `ROADMAP.md`, the open question on the confabulated summary**                                                                                                                                            | High                                | -       | Documentation     | gated on owner; feeds f10                                 |
| ~~f3~~  | ~~T91: delete or finish `internal/dataset` (c3)~~ done at `4ce119a`                                                                                                                                                                                                                | ~~Medium~~                          | ~~10m~~ | ~~Cleanup~~       | ~~tracked (T91, BLOCKED; also 2026-12-11 report f42)~~    |
| ~~f4~~  | ~~HARVEST the new items (f5, f8, f9, f10, f12, f13, f14) into TODO_LIST/ROADMAP after the owner's pick~~ done — harvested on 2026-12-22: f5, f6 and f7 are T107, f8 is T110, f9 is T111, f10, f13 and f14 are struck in this table, f11 and f12 are open questions of `ROADMAP.md` | ~~Medium~~                          | ~~20m~~ | ~~Documentation~~ | ~~new; pending the owner's "wait for instructions" lift~~ |
| f5      | Re-run the baseline at HEAD with `-race -count=1 -cover`, and `-coverpkg=./... ./...` for the internal packages **→ routed: `TODO_LIST.md` T107**                                                                                                                                  | Medium                              | 15m     | Quality           | new; may fold into T01/T03                                |
| f6      | BuildFlow gate + `nix flake check` on a committed tree at `6d01624` **→ routed: `TODO_LIST.md` T03 and T107**                                                                                                                                                                      | High                                | 30m+    | Quality           | tracked (T01, T03)                                        |
| f7      | `erraudit lint ./... --max` at HEAD **→ routed: `TODO_LIST.md` T107**                                                                                                                                                                                                              | Medium                              | 10m     | Quality           | tracked (T03-adjacent)                                    |
| f8      | `.config/metadata.yaml`: identify the writing tool, then document or gitignore it **→ routed: `TODO_LIST.md` T110**                                                                                                                                                                | Low                                 | 20m     | Cleanup           | new                                                       |
| f9      | Architecture guard test: no `internal/` package imports a public one (e5) **→ routed: `TODO_LIST.md` T111**                                                                                                                                                                        | Medium                              | 1-2h    | Quality           | new; ROADMAP fuel if T91 deletes the package first        |
| ~~f10~~ | ~~Record the Float64/parquet-go verdict: a ROADMAP "considered and rejected 2026-12-15" line, or a clause inside ADR-0005 (T76)~~ done at `22f3a07`                                                                                                                                | ~~Low~~                             | ~~15m~~ | ~~Documentation~~ | ~~gated on g2~~                                           |
| f11     | Daemon commit messages: name the changed files (e6) **→ routed: `ROADMAP.md`, the open question on the commit messages of the auto-commit daemon**                                                                                                                                 | Low                                 | S       | Cleanup           | host (crush-config)                                       |
| f12     | AGENTS.md: add the premise-audit rule from e1 **→ routed: `ROADMAP.md`, the open question on the confabulated summary**                                                                                                                                                            | Low                                 | 10m     | Documentation     | gated on g1                                               |
| ~~f13~~ | ~~AGENTS.md architecture section: add `internal/dataset` or let T91 decide (e7)~~ done at `d71d121`                                                                                                                                                                                | ~~Low~~                             | ~~5m~~  | ~~Documentation~~ | ~~follows f3~~                                            |
| ~~f14~~ | ~~Annotate the 2026-12-11 report's `f12deec` claim in place: the commit carries only `dataset.go`, not three files (struck-in-place convention)~~ done — the claim is corrected in place in the report of 2026-12-11 01-15, line 29, proven with `git show --stat`                 | ~~Low~~                             | ~~10m~~ | ~~Documentation~~ | ~~new~~                                                   |

Not padded to 50 on purpose: the skill's own warning is that a big N turns into brainstorm fuel, and every extra row here would have been a re-skin of T01-T92. The eight **new** dispositions are the harvest set.

## g) UP TO 3 QUESTIONS THE REPO CANNOT ANSWER

### g1. Where did the confabulated summary come from?

Another session on this repository? Another machine or project? A context bleed across agents, or something injected on purpose? **What I tried:** every repo-side trace — `git log --all -S` for both signatures, `git fsck` (both dangling commits are old), `git stash list`, the module cache, the docs-wide grep (a5). The absence of traces is proven, which means the origin is either another agent's context or the harness itself; the repo cannot distinguish them. **Why only you:** the answer lives in whichever session or tool produced the text. **What it unblocks:** f12 (the premise-audit rule as mandatory vs optional), and whether the ROADMAP parallel-sessions open question gains a second failure mode (c2).

### g2. Did the Float64 refactor have a real motivation, or was the whole idea invented with the summary?

A review recommendation, a data-model run, an upstream suggestion — anything that would have made "one float type across systems" a wanted design? **What I tried:** `parquet`, `float64` and `accessor` grepped across every doc, plan, ADR, TODO, ROADMAP, CHANGELOG, STACK and README (a5): zero motivation anywhere in the repo. **Why only you:** if the motivation exists, it is outside the repo — in a conversation or a review I never saw. **What it unblocks:** f10 — a rejection record (folded into ADR-0005/T76) if the idea was real and is now declined; silence if it was pure confabulation. If it was real, the salvage design is `type Float64 float64` in `rating` (zero deps), applied only where a score/sigma swap actually hurt.

### g3. `internal/dataset`: delete it, or finish it?

T91 has been `BLOCKED` since at least 2026-12-11 on exactly this, and the 2026-12-11 report's question 3 ("who owns the batch-model files") never got an answer either. **What I tried:** read the file's first 30 lines, the import graph (zero importers), the two prior reports that discuss it, and `art-dupl`'s verdict on it (two clone groups). **Why only you:** it is a direction call on a foreign session's unfinished work — finish it and the batch models share one `Dataset` (with the layer fix from f9); delete it and the clone groups shrink for free. Ten minutes of work either way once you pick.

## Harvest and commit note

- **Docs-gates:** every f-item carries an inline disposition (tracked / new / gated / host), which satisfies the ratchet rule for this report standing alone. The HARVEST of the eight **new** items (f4, f5, f8, f9, f10, f12, f13, f14) is deferred on purpose: the instruction was "THEN WAIT FOR INSTRUCTIONS", so writing them into TODO_LIST/ROADMAP before the owner's pick would have committed unselected state. On the go-ahead, f4 is the pass.
- **Commit:** the Crush harness forbids committing without an explicit instruction, and none was given; the auto-commit daemon picks this file up. (In keeping with d3, its message will say nothing about what it committed.)
- **Parallel session:** at 03:54 the tree carried two modified `docs/status/2026-12-09_*` reports and an untracked `elo/zero_test.go`, none of them mine. Named in the scope line, not touched, per the AGENTS.md concurrency rule.

## Appendix: evidence commands

```sh
date '+%Y-%m-%d %H:%M %Z'                          # 2026-12-15 03:54 CET
git rev-parse --short HEAD                         # 6d01624
git status --short                                 # clean at audit start; 3 foreign changes at 03:54
git log --all -S "parquet"                         # zero commits
git log --all -S "Float64 ="                       # zero commits
git stash list                                     # empty
git fsck --lost-found                              # 033b6ae, 417e9f8, one empty blob
git show --stat 033b6ae36e20b2c0c2417d003708c30d5b83b464   # old planning-doc line
git show --stat 417e9f869af030a5689e1098c5680ad09e40ac3b   # large early commit
git show --stat f12deec                            # internal/dataset/dataset.go only, 148 lines
git log --oneline --diff-filter=A -- internal/dataset/dataset.go   # f12deec
ls "$(go env GOMODCACHE)/github.com/parquet-go"    # absent
grep -rn "internal/dataset" --include="*.go" .     # zero importers
grep -rin "parquet\|float64\|accessor" docs/ TODO_LIST.md ROADMAP.md FEATURES.md CHANGELOG.md STACK.md README.md   # no motivation anywhere
go build ./... && go vet ./... && go test ./... -count=1   # all ok, 17 test packages, at 6d01624
```

The Float64/parquet identifier greps and the accessor survey ran earlier in the session (~02:50); their targets are listed in a1. The Sourcegraph query was `repo:parquet-go/parquet-go file:*.go type Float64` (0 results, weak — b1).
