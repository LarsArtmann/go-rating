# go-rating: closeout of the doc gates, the health audit and the lessons, status of 2026-12-24

> **Scope.** Written 2026-12-24 15:35 CET. This report covers the whole manager session from 2026-12-23 21:46 CET to 2026-12-24 15:35 CET at `4eb1f14` (15:0x) plus the edits this report makes, with the earlier half detailed in the closeout of 04-50 (`docs/status/2026-12-24_04-50-manager-closeout-fuzz-gates-status.md`). Verified in this session, with the artifact named: build, vet and `go test ./... -count=1` (17 packages `ok`) on the clean tree at `6044d42`; the same suite with `-race` (17 `ok`) in the final battery; `gofmt -l .` empty; `go mod tidy -diff` empty; `erraudit lint ./... --max` exit 0; `golangci-lint run ./...` "0 issues."; `dprint check` exit 0 after one fmt pass; `docs-gates run .` PASS (all doc gates, after the two reds named in d were fixed); `nix flake check --no-write-lock-file -L` "all checks passed" (treefmt 187 files, 0 changed); `buildflow` "findings gate green" with 1 accepted baseline and exit 0; `docs-gates freshness . --audit-all` FRESH (19 reports replayed, 0 unharvested); `check-rows --strict` on the closeout of 20-29 "1 file(s) complete"; the writer's own shape-verified outputs for 31 row verdicts and 2 prose items; per-file landing hashes read back from `git log`. NOT verified: the GitHub-side CI runs (no push; the fuzz matrix's nine jobs have never run on a runner), the individual struck rows of the older archived reports (trusted to the strict row checker and the freshness binding, not re-read), the annotator's T101 output (in flight at report time), the Glickman primary PDFs as bytes (research agent transcriptions, three-plus independent corroborations each, named in the 04-50 report), and the BuildFlow timing regressions it printed (not triaged, absolute times of milliseconds).

## Time facts

| Event                                                                                          | CET              |
| ---------------------------------------------------------------------------------------------- | ---------------- |
| Session start (the owner order after the 12-15 report)                                         | 2026-12-23 21:46 |
| First closeout written; its own landing breaks the cadence gate                                | 2026-12-24 04:50 |
| The annotator dies a second time on the rolling limit (stated reset "14:09:42", zone unstated) | 2026-12-24 04:35 |
| The 20-29 closeout fully annotated (31 rows, 2 prose items, strict pass)                       | 2026-12-24 13:2x |
| TODO purge: 16 rows out, 6 orphaned historical items re-annotated, FRESH                       | 2026-12-24 13:3x |
| Final gate battery, all green at `e37e986`                                                     | 2026-12-24 14:5x |
| The annotator resumed a third time, with its archaeology session intact                        | 2026-12-24 15:00 |
| This report written                                                                            | 2026-12-24 15:35 |

## a) FULLY DONE

1. **The five fuzz targets, end to end** (T121): `elo`, `bradleyterry`, `plackettluce`, `davidson`, `whr` each carry a `Fuzz...` target that returns an error or a finite result on NaN, infinities and extreme inputs, each ran a 20-second fuzz job without a finding, and the CI matrix runs all nine targets (`4e41927`).
2. **The function-budget gate** (T114): the flake check fails on any production function over 30 lines, with a passing negative control over the test files (`258ce54`).
3. **T113, the idle caps against Glickman**: glicko's cap of 350 matches the paper and is pinned by `glicko.TestDefault_Constant`; Glicko-2's paper is uncapped, the package's band is documented as an extension in `glicko2/period.go` (`ef35071`), and the keep-or-follow decision is an Open questions entry in ROADMAP for the owner.
4. **The negative-zero fix** (T118): `trueskill.drawMargin` pins zero at exactly zero (`36a54bb`), probe-verified before and after.
5. **The volatility bound, probed and documented** (T120): the collapse sits at the float64 limit region, rating and deviation still update, no error; the doc landed (`dc03e2d`), and the row's "709.78" claim is struck as wrong.
6. **Seven files read line by line** (T123): five real defects found and fixed, among them the `limits_test.go` reference re-pinned from Python's `NormalDist` (`a249daa`) and the openskill Partial benchmark widened to six sides (`f77dd11`).
7. **ADR 0005 decision 12** (T117): the five `zero_test.go` files stay as owned declarations (`2a6dc0a`).
8. **The two AGENTS rules** (T116): the strike-then-freshness rule and the probes-live-in-the-cache rule (`4dde755`).
9. **The deduplication numbers** (T49, T53): BuildFlow's semantic step includes tests where the CLI excludes them, 14 findings = 7 groups of 2, documented in AGENTS.md (`4dde755`).
10. **The status index** (T71): `docs/status/README.md` lists the live reports and the archive (`dfe2425`).
11. **T119 closed as already-done**: `Restore`'s provenance doc has existed since `6ad0211`; the row was stale.
12. **The bookkeeping of the wave**: FEATURES rows 83 and 85, the glossary fuzz row, the CHANGELOG entries, the AGENTS dedup numbers (`6044d42`, `fd55457`).
13. **The closeout of 20-29 fully annotated**: 15 rows struck with landing hashes, 16 rows given routed or done verdicts, 2 prose items struck; `check-rows --strict` passes.
14. **The TODO purge**: 16 finished rows struck and purged, the CHANGELOG updated by the tool, 33 rows down to 17.
15. **The six orphaned historical items re-annotated** (the index and health-report items of the 12-07 to 12-11 reports): freshness goes FRESH.
16. **Two archives completed** (the 12-07 18-05 second-execution report, then the 12-07 22-42 docs-health audit): banner, `git mv`, MANIFEST row, index row, counts updated; cadence green at 15 live reports.
17. **The full gate battery green once** on one tree: the twelve gates named in the scope line.
18. **T66, the inline health report**: delivered in the conversation (never a file), Accuracy 7.25 and Fitness 8.03 with visible substitution math on the as-found frame.

## b) PARTIALLY DONE

| Item | State                                                                                                                                                                  | What remains                                                                 | Blocker                            | Effort |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------- | ------ |
| T101 | The annotator holds a 71-call session of git archaeology for the 45 rows of the archived migration report; it died twice on the rolling limit and was resumed at 15:00 | Its report, then the strict row check, dprint and a spot-check of its hashes | The Z.ai rolling window (now past) | S      |

## c) NOT STARTED

Everything here waits on the owner or on the tag; none of it is started in this session.

1. **The name gate and the push** (T106, T06): the seeding-platform grep before the first push.
2. **The tag** (T07): `v0.1.0` through the release skill, then the pkg.go.dev rendering check.
3. **The BuildFlow binary rebuild** (T03, owner).
4. **The fleet inventory registration** (T08, owner).
5. **The art-dupl standard** (T32, owner), the **session-concurrency rule** (T34, owner), the **catalogue program** (T105, owner), the **nixpkgs Go 1.27.5** (T112, external), the **remote builder** (T122, owner), the **seeding-platform backlog entry** (T19, owner).
6. **The ROADMAP themes** (T72), tag-gated: the rating-rule presets, the TrueSkill 2 and Elo-MMR research, the OpenSkill scores and balance, the documentation website.
7. **The new docs-purge defect** (T125): filed as a row in this session, no upstream contact yet.

## d) TOTALLY FUCKED UP

1. **My closing report broke the gate it cited.** Written at 04:50 with "cadence ARCHIVE-HEALTHY, 15 live reports" in its verified section, and its own landing pushed the count to 16, so the 08:53 gate run went red. Severity: gate red, no data lost. Root cause: I ran the gate battery before the last document existed and never re-ran it after. Mitigation applied in this session: the 18-05 and 22-42 reports are archived and cadence is green; the rule is now that the battery runs once, after the final doc write. Mitigation not yet possible: none needed beyond the ordering rule.
2. **I resumed a worker into a rolling limit window.** The 04:35 resume re-armed the five-hour window and cost a second worker death plus roughly ten hours of T101 delay; the reset timestamps ("09:06:34", "14:09:42") carry no zone, so I could not tell whether the window was hours or minutes away. Severity: schedule only. Mitigation: the 15:00 resume happened only after the earliest possible reset had passed by hours.
3. **The purge false positive is a real tool defect.** `docs-gates purge` reads a strike marker quoted inside a row's evidence prose as a strike and refuses a legitimate purge. Severity: blocked the purge once (workaround: rewording). Root cause: the marker scan is not scoped to the struck cells. Mitigation applied twice, including to my own new row, which initially reproduced the same defect in its own evidence text, an irony I caught only on re-read.
4. **The doc sync ran six hours behind the code wave.** The fuzz files landed from 22:24 to 00:38 and the FEATURES, glossary and CHANGELOG rows followed at 08:3x to 13:2x, so the as-found corpus carried five stale accuracy claims that the health audit then scored (Accuracy 7.25). Severity: doc-trust only. Root cause: I treated doc updates as a bookkeeping phase instead of part of each landing batch.
5. **Three edit attempts bounced on "modified since last read".** FEATURES.md, TODO_LIST.md and MANIFEST.md had all been touched by the daemon or dprint between my read and my edit. Severity: three wasted round trips. Root cause: this tree changes underneath every session continuously; my in-context copies go stale within minutes.
6. **Carried from the 04-50 report, still unfixed as lessons**: the first T41 loop built 19 of 38 commits in two seconds on a shared extraction directory (a verification loop that ends too fast is wrong until proven otherwise), and the first T120 probe probed a period that the package rejects before the step under test ever ran.

## e) WHAT WE SHOULD IMPROVE

1. **Land docs with the code.** Every batch that ships a feature updates its FEATURES row, its glossary entry and its CHANGELOG line in the same sitting. Impact: removes the whole class of stale-accuracy findings that the health audit spends its budget on. Fix: a session checklist line, then a rule in AGENTS.md.
2. **Gate battery once, last.** Run the twelve gates after the final write of the session, and let a report's verified section cite only gates that ran on the pinned tree. Impact: no self-invalidating reports, no surprise reds. Fix: order the closing steps as write, archive, purge, battery, report-last.
3. **Archive before adding.** When a session's report will be the sixteenth live file, archive the oldest report before the gate sees the breach. Impact: cadence never dips red. Fix: fold the ritual into the report-writing step.
4. **Time worker waves to the provider window.** After one limit death, no resume until the stated reset has passed in a confirmed timezone, and prefer ending the turn to burning a dispatch. Impact: saves worker slots and hours of latency. Fix: a dispatch-rule line in AGENTS.md once the owner names the zone policy.
5. **A probe proves it reached the path under test.** Assert on the error's code before reading data off a probe; the T120 probe read data off a rejected period. Impact: probe time drops from minutes of confusion to one assertion. Fix: keep the rule in the probe gotcha that T116 already added.
6. **Run the health audit per wave, not per stretch.** A two-minute audit after each doc-sync batch keeps Accuracy near 10 and makes the end-of-stretch scoring a formality. Impact: the corpus never accumulates a finding debt. Fix: fold `docs-gates run .` plus a spot audit into the batch checklist.
7. **Quote tool output with its tokens neutralized.** Any row, report or TODO that quotes a marker token (`~~`, `done at`) must paraphrase the token, because three different tools scan for it. Impact: the purge and the freshness gates stop lying. Fix: an AGENTS gotcha line beside the T125 upstream row.

## f) Next things, in execution order (each binds to a living TODO row, so HARVEST needs no new rows beyond T125, which this session added)

| #     | Task                                                                                                                                                                                                        | Impact     | Effort | Category       | Row                                           |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ------ | -------------- | --------------------------------------------- |
| 1     | Verify the resumed annotator's T101 output: strict check, dprint, spot-check three of its hashes                                                                                                            | High       | S      | Documentation  | T101                                          |
| 2     | Run the name gate on the tree, then push, once the owner names the platform and rules on the name                                                                                                           | High       | S      | Release        | T106                                          |
| 3     | Cut `v0.1.0` through the release skill; check the pkg.go.dev rendering of the `Game` type alias                                                                                                             | High       | M      | Release        | T07                                           |
| 4     | Decide the glicko2 idle band before the tag: keep the extension or follow the uncapped paper                                                                                                                | High       | S      | Correctness    | T72                                           |
| 5     | Rule on the `trueskill` package name before the repository is public                                                                                                                                        | High       | S      | Release        | T72                                           |
| 6     | Take up the ROADMAP themes after the tag, theme by theme: presets, TrueSkill 2 and Elo-MMR, OpenSkill balance, the docs website                                                                             | High       | L      | Feature        | T72                                           |
| 7     | Rebuild the installed BuildFlow binary and re-run the gate                                                                                                                                                  | Medium     | S      | Tooling        | T03                                           |
| ~~8~~ | ~~Register the project in the fleet inventory~~ done — already on: `.config/metadata.yaml` landed at `8b33516` on 2026-12-10 and `meta get --project go-rating` answers with the record, read on 2026-12-25 | ~~Medium~~ | ~~S~~  | ~~Tooling~~    | ~~T08~~                                       |
| 9     | Rule the art-dupl standard behind the 14 findings: fix or baseline with reasons                                                                                                                             | Medium     | S      | Quality        | T32                                           |
| 10    | Write the session-concurrency rule the owner chooses into AGENTS.md                                                                                                                                         | Medium     | S      | Process        | T34                                           |
| 11    | File the docs-purge marker false positive upstream after reading the scan's source                                                                                                                          | Medium     | S      | Bug            | T125                                          |
| 12    | File the docs-gates strike-merge defect upstream (the tool bug the strike form works around)                                                                                                                | Medium     | S      | Bug            | T93                                           |
| 13    | Bump the flake's nixpkgs to Go 1.27.5 when unstable carries it, re-run govulncheck                                                                                                                          | Medium     | S      | Dependency     | T112                                          |
| 14    | Build the flake checks on the other two systems through a remote builder                                                                                                                                    | Medium     | M      | Infrastructure | T122                                          |
| 15    | Rule on the catalogue program under the cache: delete, commit or trash with its outputs                                                                                                                     | Low        | S      | Cleanup        | T105                                          |
| 16    | Enter the follow-up in the seeding platform's own backlog about its in-house rating package                                                                                                                 | Low        | S      | Documentation  | T19                                           |
| 17    | File the five upstream notes, each after a source-level check (go-error-family, go-cqrs-lite, cmdguard and two more)                                                                                        | Medium     | M      | Bug            | T67                                           |
| 18    | File the BuildFlow notes upstream: the 1.28 GB state DB and the rest of the list                                                                                                                            | Low        | M      | Bug            | T89                                           |
| 19    | Triage the BuildFlow timing regressions it printed today (io-surface, library-policy, nix-fmt): accept or investigate                                                                                       | Low        | S      | Tooling        | new, bind to T03's next visit                 |
| 20    | Close T125's sibling class: sweep the tree for marker tokens quoted in prose evidence                                                                                                                       | Low        | S      | Cleanup        | T125                                          |
| 21    | Re-run the health audit after the next doc wave and compare Accuracy and Fitness against 7.25 and 8.03                                                                                                      | Low        | S      | Documentation  | T126                                          |
| 22    | Verify the nine fuzz jobs stay green on the first pushed CI run (never yet executed on a runner)                                                                                                            | High       | S      | Quality        | T121's follow-up, fold into the push of row 2 |
| 23    | Decide whether the module wants a size policy (the owner question the parallel session filed as T124)                                                                                                       | Low        | S      | Architecture   | T124                                          |
| 24    | Keep the parallel-session discipline: name the one file a row touches in every prompt, per the AGENTS gotcha                                                                                                | Medium     | S      | Process        | standing rule, no row                         |

## g) Three questions I cannot answer myself

1. **Which timezone are the Z.ai reset timestamps rendered in?** The two deaths stated "2026-12-24 09:06:34" and "2026-12-24 14:09:42" with no zone; I scheduled a resume by guessing Singapore time and waiting past the earliest reading. Your answer sets the dispatch policy: wait out the reset, or a hard no-resume rule with the window in CET.
2. **The glicko2 idle band: keep the extension or follow the uncapped paper before the tag?** Glickman's document grows the idle deviation without a cap; the package keeps an idle player's uncertainty from ever shrinking. Both are defensible; the paper-faithful variant changes pinned behavior, so the doctrine call is yours (it sits in ROADMAP, Open questions).
3. **Does the public library keep the `trueskill` package name?** The reference implementation's licence states Microsoft permits only Xbox Live games or non-commercial projects to use the trademark. A rename before the first push is cheap; after the tag it is a breaking change. I cannot rule on the trademark exposure.
