# go-rating: the module-boundary work reviewed and its open items harvested, status of 2026-12-25

> **Scope.** Written 2026-12-25 at 10:10 CET in two sittings: the first began at 09:29 and was cut by the length of the session at about 09:41, the second resumed at 09:42. It reports this session only, from the closeout of the go-modularize run of 2026-12-24 through the self-review of that work on 2026-12-25 to the harvest this report sits in, at `ac95199` (10:0x) plus the edits this report makes. Verified in this session, with the artifact named: `nix flake check --no-write-lock-file` "all checks passed" and `buildflow` exit 0 with 28 findings (`art-dupl` 14, `govulncheck` 14) on `244cdc5` and again on `e60e94d`, both outputs under `~/.cache/go-rating/modularize/review/final-<hash>.txt`; `go test ./... -race -count=1` and `GOWORK=off go test ./... -count=1`, 17 packages `ok` each; `GOWORK=off go build ./...` and `go vet ./...` silent; `go mod tidy -diff` empty; `golangci-lint run ./...` "0 issues."; `erraudit lint ./... --max` exit 0; `gitleaks git . --redact` "no leaks found"; no Go file over 300 lines; `gh run list --limit 6` read at 09:4x (the last run is `51635287872`, success, 2026-12-24 at 17:33 UTC); `gh run list --workflow "Dependabot Updates"`, four successful runs; `check-rows --strict` over every live report (one complete); `docs-gates freshness . --pre-flight` SAFE on four candidate lines; `docs-gates purge . --apply` twice, exit 0; `docs-gates run .` PASS after each step of the second sitting. NOT verified: CI on any commit after `9c3be97` (23 commits were still unpushed at 09:35 and more followed), the gate battery on the tree this report itself creates (it runs after this file lands, and its result is not in this file), the pkg.go.dev rendering and the release (not attempted), the counts of the review (291 public declarations, 42 imports), which were measured on 2026-12-25 at `39dd9f4` and are quoted here, not re-run, and why the pusher has not pushed since 2026-12-24 at 17:33 UTC.

## Time facts

| Event                                                                  | CET                        |
| ---------------------------------------------------------------------- | -------------------------- |
| The go-modularize run: proposal, ADR 0006, execution plan              | 2026-12-23 to 2026-12-24   |
| The layer guard lands (`39dd9f4`)                                      | 2026-12-24                 |
| Three pushes of a red tree; CI red until the push at 17:14 UTC         | 2026-12-24, 08:37 to 18:14 |
| The self-review session: the stale BuildFlow result healed             | 2026-12-25, 05:28          |
| The self-review report written                                         | 2026-12-25, 06:40          |
| The review's last battery green at `e60e94d`                           | 2026-12-25, 07:14          |
| This report requested; first sitting                                   | 2026-12-25, 09:29          |
| The first sitting cut by the length of the session                     | 2026-12-25, about 09:41    |
| Second sitting: two rows purged, three rows added, one report archived | 2026-12-25, 09:42 to 10:05 |
| This report written                                                    | 2026-12-25, 10:10          |

## a) FULLY DONE

1. **The self-review of the module-boundary work**: eleven findings, nine fixed, one corrected in the review only (F8: planted imports fail by file and import, not by line, left as is on purpose), one accepted with a habit (F11). The report is `docs/reviews/2026-12-25_06-40_brutal-self-review.html` (`48ade41`).
2. **A new public package now fails with the lines to paste** (F3): `TestPublicSurfaceMatchesOracle` walks the layer table and `TestOracleListsEveryPublicPackage` names a public package that no oracle names (`internal/architecture/surface_test.go`). Proven on a scratch copy: a package with a table entry and no oracle fails with `myalgo: the package exports a line the oracle lacks: "func Hello() string",`, and passes once its oracle lists that line.
3. **"No production code in the guard package" has a gate** (F4): `TestPackageHoldsNoProductionCode` fails for any Go file of `internal/architecture` that is neither a test nor `doc.go`, with a planted control (`internal/architecture/package_test.go`). The package is 11 files and 1,627 lines, 15 top-level tests.
4. **The stale BuildFlow result is healed** (F6): `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` at 05:28, and every run since prints the same 28 findings with exit 0. The guide's cache sentence and the row T89 are corrected.
5. **The guide tells the truth about its layers** (F5, F7, F10): the module bullet is a pointer plus three invariants; line 9 says the 30-line budget is for production code; the import count is 42, of which 32 from the nine algorithms down to the contract or a helper; the function-budget row carries one count. Step 5 of CONTRIBUTING was rewritten from a run.
6. **"Nothing was pushed" is corrected where it stood** (F1, F2): the execution plan carries dated corrections, T128 holds the question of the pusher, and the guide's gotcha names the three pushes.
7. **The unused helper is gone** (F9): `position` no longer sits in `internal/fit/roster_test.go`.
8. **The bookkeeping of the wave**: the FEATURES rows, the CHANGELOG bullet of `internal/architecture`, ADR 0006, the ROADMAP count and the `docs/reviews/` row of the guide's table.
9. **T115 closed**: the first CI run after `2ee0df5` was green (the push of `701921b`, 2026-12-23 at 19:52 UTC, success). The purge wrote the row into CHANGELOG.
10. **T127 closed as already on**: `.github/dependabot.yml` carries weekly schedules for `gomod` and `github-actions` since `7cfefd6`, and `gh run list --workflow "Dependabot Updates"` shows four successful runs, two on 2026-12-16 and two on 2026-12-23.
11. **Three rows added**: T129 (the second docs-purge gap), T130 (the CI run of the next push) and T131 (the cadence deadline of 2026-12-29). T128 was added in the first task.
12. **One open item found a real owner**: item 44 of the report of 2026-12-08 13-58, the history cleanup before the push, had been harvested by coincidence through the row T115. The open question of `ROADMAP.md` on the commit messages of the daemon now carries it.
13. **The report of 2026-12-23 20-29 archived**: banner, `git mv` unstaged at once, manifest row, index row. The live count stays at 15 with this report.
14. **The full gate battery green twice** on the last two commits of the review, `244cdc5` and `e60e94d`: the gates named in the scope line.

## b) PARTIALLY DONE

| Item           | State                                                                                                 | What remains                                                                                               | Blocker    | Effort |
| -------------- | ----------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------- | ------ |
| T101           | The report of 2026-12-07 22-40 is complete: 72 strikes and the strict check passes                    | The reports of 2026-12-09 12:37 and 15:56 carry items that the freshness gate counts as harvested by words | none       | M      |
| The corpus     | 14 live reports older than this one, and none of them passes `check-rows --strict`                    | Annotate each as its items resolve, then archive it                                                        | none       | L      |
| CI on the wave | 23 commits waited for the pusher at 09:35, among them the oracle test and the gate on production code | The push, and a read of its run (T130)                                                                     | the pusher | S      |
| F8             | The review says the import guard reports a file and an import, without a line                         | Decide whether a line number is wanted; nothing is built                                                   | none       | S      |
| This report    | Written in two sittings                                                                               | The battery after landing, which this file cannot cite                                                     | none       | S      |

## c) NOT STARTED

Everything here waits on the owner or on an external event, and nothing of it was started in this session.

1. **The release path**: T06 (the `trueskill` name), T07 (`v0.1.0`), T106 (the seeding-name grep).
2. **The owner's answers**: T72 (the open questions of `ROADMAP.md`), T124 (the size of the module), T128 (the pusher), T34 (parallel sessions), T32 (the `art-dupl` standard), T105 (the catalogue program).
3. **External**: T112 (Go 1.27.5 in nixpkgs), T122 (a remote builder), T03 (the BuildFlow binary).
4. **Mine to do, not begun**: T89, T93, T125 and T129 (the upstream notes), T67 (five notes in other repositories), T126 (the health audit after a doc wave), T131 (the deadline of 2026-12-29), T08 (the fleet inventory), T19 (the backlog of the seeding platform).

## d) TOTALLY FUCKED UP

1. **A red tree reached GitHub and CI stayed red for nine hours and a half** (F1), on three pushes of 2026-12-24, and **the report of that run said nothing was pushed** (F2). Severity: the public history carries three red runs; no data lost. Root cause: the oracle files landed empty, and I wrote the sentence about the push from my own inaction instead of from `gh run list`. Mitigation: the oracle test fails before such a landing, T128 asks the owner about the pusher, and the plan carries the correction.
2. **Three claims were written without a run or a gate** (F3, F4, F6). Severity: a newcomer following CONTRIBUTING saw a failure the guide did not describe, and the guard package accepted production code. Root cause: sentences written from reading the code. Mitigation: two gates added, the guide rewritten from runs, the rule in `AGENTS.md`.
3. **In the second sitting I purged a row before routing the item it carried.** The words of T115 had harvested item 44 of the report of 2026-12-08 13-58 by coincidence; the purge answered SAFE, and `docs-gates run .` went red on one unharvested item from 09:39 to about 09:58. Severity: a red gate for twenty minutes, in the tree and in two commits. Root cause: I did the opposite of the gotcha I had read that morning, and the tool's pre-flight judges only the drafted bullets, never the removal. Mitigation: the ROADMAP line, the row T129, and `docs-gates run .` after every purge.
4. **Two broken intermediate states were committed.** A one-line perl edit read its candidate file as one line and pasted three rows of the TODO table into `ROADMAP.md` (`beb0768`, 09:52) and three blank lines into `TODO_LIST.md` (`54766f0`, 09:54). The daemon committed both before the repair. Severity: none beyond the local history, unpushed at report time. Root cause: a slurping one-liner on living documents in a tree that commits every state. Mitigation: repaired within ten minutes; line edits go through the edit tool from now on.
5. **T127 was false for nineteen days.** It said that no Dependabot run was on record while the weekly runs exist since 2026-12-16. Severity: a blocked row for something already on. Root cause: its verification read the workflow and pull-request lists, not the run list of Dependabot. Mitigation: closed, with the run ids in CHANGELOG.
6. **The session ran too long and was interrupted.** This report had to be written in two sittings. Severity: the owner had to repeat the request. Root cause: the first task used most of the context, and the report came after a compaction.
7. **Nothing of 2026-12-25 has run on a CI runner.** The last run is on `9c3be97`.

## e) WHAT WE SHOULD IMPROVE

1. **A "nothing happened" claim needs the record of the system.** `gh run list` is one command; a sentence in a report is not evidence. Impact: one false report, and a red CI nobody saw for nine hours. Fix: the gotcha is in `AGENTS.md`; the habit is to read the run list at the end of every wave.
2. **Load the owning skill before a sentence about its tool.** The BuildFlow cache gotcha was written from one experiment. Impact: a wrong statement stood in the guide for a day. Fix: the rule is in `AGENTS.md` since today.
3. **Route the item, then purge the row, then run the gates.** Impact today: a red gate for twenty minutes. Fix: `docs-gates run .` right after every purge, and the row T129 for the tool.
4. **A row that says that nothing is on record names the list it read.** Impact: T127 sat blocked for nineteen days for something already on. Fix: the command goes into the evidence cell.
5. **One sitting, one report.** A status report written after a compaction loses the detail of the run and grows long. Fix: write it while the run is still in context.
6. **Edit a living document one file at a time, with the edit tool.** Impact: two broken commits today. Fix: no one-line slurping edits on `TODO_LIST.md` or `ROADMAP.md`.
7. **Every "only", "never" or "no" in a living document names its gate.** F4 was claimed three times and gated by nothing. Fix: applied for the guard package; read FEATURES for the next claim without a test.

## f) Next things, in execution order (each binds to a living row or a living line)

| #  | Task                                                                                                                                                                   | Impact | Effort | Category       | Row                          |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | -------------- | ---------------------------- |
| 1  | Decide whether an automatic push waits for a green tree before the pusher runs (T128)                                                                                  | High   | S      | Process        | T128                         |
| 2  | Read the CI run of the push that carries the commits after `9c3be97`, among them the oracle test and the gate on production code (T130)                                | High   | S      | Quality        | T130                         |
| 3  | Answer the module size question: ratify a size policy, a limit of packages per module or of public declarations per package, or accept one module on the record (T124) | Medium | S      | Architecture   | T124                         |
| 4  | Rule on the `trueskill` name, then run the name gate before the first tag (T06)                                                                                        | High   | S      | Release        | T06                          |
| 5  | Answer the open questions behind T72: the BuildFlow baseline, parallel sessions, the public `InputRanks` and `RankOrder` (T72)                                         | High   | S      | Process        | T72                          |
| 6  | Write the session-concurrency rule into `AGENTS.md` once the owner has chosen one (T34)                                                                                | Medium | S      | Process        | T34                          |
| 7  | Run the seeding-name grep at push time, once the owner names the platform (T106)                                                                                       | Medium | S      | Release        | T106                         |
| 8  | Cut `v0.1.0` through the release skill and check how pkg.go.dev renders the `Game` alias (T07)                                                                         | High   | M      | Release        | T07                          |
| 9  | Rule the `art-dupl` standard behind the 14 findings: fix them or baseline them with reasons (T32)                                                                      | Medium | S      | Quality        | T32                          |
| 10 | Rebuild the installed BuildFlow binary and clear the two preflight warnings (T03)                                                                                      | Medium | S      | Tooling        | T03                          |
| 11 | Take Go 1.27.5 into the flake once `nixos-unstable` carries it, then re-run `govulncheck` (T112)                                                                       | Medium | S      | Dependency     | T112                         |
| 12 | Build the checks of the flake on the two other systems through a remote builder (T122)                                                                                 | Medium | M      | Infrastructure | T122                         |
| 13 | Register the project in the fleet inventory with `meta set --project go-rating` (T08)                                                                                  | Medium | S      | Tooling        | T08                          |
| 14 | Take the BuildFlow notes upstream after a source-level check: the state DB, the `--format` line, the result cache (T89)                                                | Low    | M      | Tooling        | T89                          |
| 15 | File the second docs-purge gap upstream: the pre-flight never judges the removal of the row (T129)                                                                     | Low    | S      | Bug            | T129                         |
| 16 | File the docs-purge false positive upstream: a strike marker quoted in prose (T125)                                                                                    | Low    | S      | Bug            | T125                         |
| 17 | File the docs-gates strike-merge defect upstream (T93)                                                                                                                 | Low    | S      | Bug            | T93                          |
| 18 | Write the five notes in other repositories, each after a source-level check (T67)                                                                                      | Low    | M      | Documentation  | T67                          |
| 19 | Annotate the reports of 2026-12-09 12:37 and 15:56 in place; the report of 2026-12-07 is complete (T101)                                                               | Low    | M      | Documentation  | T101                         |
| 20 | Before 2026-12-29, annotate and archive the oldest live report (T131)                                                                                                  | Medium | M      | Documentation  | T131                         |
| 21 | Re-run the health audit after this doc wave and compare the scores with 7.25 and 8.03 (T126)                                                                           | Medium | S      | Documentation  | T126                         |
| 22 | Rule on the catalogue program under the cache: delete it, commit it, or trash it with its outputs (T105)                                                               | Low    | S      | Cleanup        | T105                         |
| 23 | Enter the follow-up in the backlog of the seeding platform about its in-house rating package (T19)                                                                     | Low    | S      | Documentation  | T19                          |
| 24 | Decide the idle band of `glicko2` before the tag: keep the extension or follow the uncapped paper                                                                      | High   | S      | Correctness    | `ROADMAP.md`, Open questions |
| 25 | Build the rating-rule presets (FIDE, USCF, five-thirty-eight) on top of `elo`, after the tag                                                                           | Medium | L      | Feature        | `ROADMAP.md`, theme 1        |
| 26 | Research TrueSkill 2, the published successor of TrueSkill                                                                                                             | Medium | L      | Feature        | `ROADMAP.md`, theme 1        |
| 27 | Research Elo-MMR, a rating system built for massive multiplayer competitions                                                                                           | Medium | L      | Feature        | `ROADMAP.md`, theme 1        |
| 28 | Build the Glicko-2 rating-period batching helper that groups games by period                                                                                           | Medium | M      | Feature        | `ROADMAP.md`, theme 1        |
| 29 | Build the N-sided TrueSkill prediction, an expected score for more than two sides                                                                                      | Medium | M      | Feature        | `ROADMAP.md`, theme 1        |
| 30 | Build OpenSkill's scores and balance, the extra outputs for ranking and matchmaking                                                                                    | Medium | L      | Feature        | `ROADMAP.md`, theme 2        |
| 31 | Make OpenSkill's draw margin and pairing window options                                                                                                                | Medium | M      | Feature        | `ROADMAP.md`, theme 2        |
| 32 | Rule the absolute weights question of OpenSkill: participation or the relative reading of the reference                                                                | Medium | M      | Feature        | `ROADMAP.md`, theme 2        |
| 33 | Build the documentation website, a pkg.go.dev companion with the verification story per algorithm                                                                      | Medium | L      | Documentation  | `ROADMAP.md`, theme 3        |
| 34 | Write the what, why and fix templates and the structured context for the codes of the library                                                                          | Low    | M      | Documentation  | `ROADMAP.md`, theme 4        |
| 35 | Close the consumer that imports only `elo`: 210 linked packages instead of 63, through go-error-family                                                                 | Low    | M      | Quality        | `ROADMAP.md`, theme 4        |
| 36 | Write one rule for rejected input: every value is rejected at the call that receives it                                                                                | Medium | L      | Quality        | `ROADMAP.md`, theme 5        |
| 37 | Give the result of a fit one shape                                                                                                                                     | Medium | M      | Refactor       | `ROADMAP.md`, theme 5        |
| 38 | Give the errors the four datasets share one home                                                                                                                       | Medium | M      | Refactor       | `ROADMAP.md`, theme 5        |
| 39 | Decide the public data model before `v0.1.0`: the games of a rating period as pairs, the errors of `Add` and `AddTie`, one sentinel for an unusable skill              | High   | S      | Architecture   | `ROADMAP.md`, Open questions |
| 40 | Say whether the daemon can name the files it commits, and whether the history cleanup is still wanted                                                                  | Low    | S      | Process        | `ROADMAP.md`, Open questions |
| 41 | Rule the confabulated-summary question: an injected summary is checked against the repository before a session acts on it                                              | Low    | S      | Process        | `ROADMAP.md`, Open questions |
| 42 | If the oracle is dropped at `v0.1.0`: delete its six files and update ADR 0006, FEATURES and CONTRIBUTING in one batch                                                 | Low    | S      | Cleanup        | follows row 3 (T124)         |

## g) Three questions I cannot answer myself

1. **Should an automatic push wait for a green tree, or must a session land green before the pusher runs?** (T128.) I cannot see the design of the pusher or the intent behind it, and no session of this tree changes it. The opposite happened since yesterday: nothing was pushed after 2026-12-24 at 17:33 UTC while 23 and more commits wait, and I do not know whether that pause is meant. Your answer decides whether I add a rule for sessions or you change the pusher.
2. **Do you accept my recommendation on the size of the module: keep the layer guard, keep the oracle until `v0.1.0`, and ratify no size policy now?** (T124.) It is a doctrine call. The oracle costs six files of pinned lines, and a size policy would need a number that I should not choose.
3. **Is a grouped history still wanted?** The history cleanup planned before the first push never ran, and the pushes carry the per-file commits of the daemon. Grouping them now needs a force push, which I will never do without your explicit approval. If the history is accepted as it is, the open question closes.
