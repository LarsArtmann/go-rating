# Manager closeout: fuzz wave, gates and corrections, status of 2026-12-24

> **Live remainder:** none open as of 2027-01-01: every item is struck or carries its verdict, and the strict row check says complete

> **Scope.** This report covers the manager stretch from 2026-12-23 21:46 CET (`1bd7b11`) to 2026-12-24 04:50 CET, on a tree the daemon kept committing file by file through the night; the code state at the code checks below is `6044d42` (04:30) plus the edits of this report. It resumes the run whose closeout is the report of 2026-12-23 20:29 and executes its section f. Verified with: `date`; `git log`, `git status`, per-file `git log`; build, vet and `go test ./... -count=1` (16 packages `ok`) on the clean tree at `6044d42`; per-package test, lint and gofmt runs after every edit; `nix build .#checks.x86_64-linux.function-budget`; `art-dupl` at `-t 5` with and without `--include-tests`; `docs-gates cadence .`; the cache probes `volmargin` and the overlay boundary probe; and the Glickman documents through a research agent with the sources named in section a, item 9.

## Time facts

<!-- check-rows:ledger -->

| Event                                                                                                                                       | CET                       |
| ------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------- |
| Stretch start (owner order after the 12-15 status report)                                                                                   | 2026-12-23 21:46          |
| Z.ai five-hour limit, second run of the day: the ADR annotator and the Glickman search die                                                  | 2026-12-23 ~23:20         |
| Daemon commits the whole stretch, tree clean                                                                                                | 2026-12-24 04:19 to 04:30 |
| The resumed annotator dies again on the same rolling limit (reset stated "2026-12-24 14:09:42", zone unstated, Singapore reading 07:09 CET) | 2026-12-24 ~04:35         |
| This report written                                                                                                                         | 2026-12-24 04:50          |

## Verified at report time

- `GOWORK=off go build ./...` exit 0, `go vet ./...` exit 0, `go test ./... -count=1` 16 packages `ok` on the clean tree at `6044d42`.
- Every edited file passed its own gofmt, lint and package tests at the moment of the edit; the per-file landing commits are named in the strike list of section f.
- `nix build --no-link -L '.#checks.x86_64-linux.function-budget'` exits 0, and the same parser program over the test files exits 1 with 21 findings: the gate fails when it should.
- `docs-gates cadence .`: ARCHIVE-HEALTHY with 15 live reports; `docs/status/README.md` is not counted as a report.
- dprint check green on every touched document.

## a) FULLY DONE

1. **T121, five fuzz targets.** `elo/fuzz_test.go`, `bradleyterry/fuzz_test.go`, `plackettluce/fuzz_test.go`, `davidson/fuzz_test.go`, `whr/fuzz_test.go`: NaN, infinities, extreme keys, days and rankings return an error or a finite result, never a panic; each ran a 20-second fuzz job without a finding, plackettluce's with a three-rotation dataset so the finite-ability guard is reached, and every reject path of the packages is exercised. `.github/workflows/ci.yml` runs all nine targets (`4e41927`).
2. **T114, the function-budget gate.** The flake check `function-budget` embeds a `go/parser` program that fails on a production function over 30 lines (`258ce54`), with the negative control above. FEATURES.md row 83 is `FULLY_FUNCTIONAL` with the evidence (`6044d42`).
3. **T118, the negative zero.** `drawMargin` pins a zero margin at exactly zero (`36a54bb`); the tie rejection under `DrawProbability(0)` now prints "standardized draw margin 0", verified by the cache probe before and after the fix; the CHANGELOG carries it.
4. **T120, the volatility bound, corrected and documented.** The row's claim was wrong twice over: the step does not fail at 709.78 and does not freeze the whole period. The probe shows the collapse starts where sigma squared meets the float64 limit: from about 1.3e154 the volatility step returns the prior within float precision, no error, while rating and deviation still update. `newVolatility`'s doc states the verified behavior (`dc03e2d`), tied to the existing `a = 2 ln(sigma)` comment.
5. **T123, the seven files read line by line.** The review found five real defects and all are fixed: `limits_test.go` pinned the function's own plateau output as a reference (rewritten against Python's `NormalDist.inv_cdf` as the executed reference, with the true cut at 2^-55 verified by the overlay probe: `-Inf` at 2.75e-17, finite at 2.7756e-17, `a249daa`); `internal/mathx`'s doc understated the same cut (rewritten, `a249daa`); `elo/bench_test.go`'s "ranks name the winner last" was false (`6650edb`); the glicko and glicko2 bench docs said "for a newcomer" while the loops feed posteriors back (rewritten to say the winning streak, `d778a55`, `7094c74`); the openskill Partial benchmark rated four sides, where the window of four covers everything (now six sides, the smallest match the window cuts, re-measured 7.3 microseconds, `f77dd11`).
6. **T113, the idle caps against Glickman.** The research settles it with sources: the original Glicko document caps idle RD at exactly 350 (`min(sqrt(RD0^2 + c^2 t), 350)`), and this package pins that exact rule and derivation in `glicko.TestDefault_Constant`, so glicko matches the paper. Glicko-2's document grows the deviation uncapped; the package's band is an extension, now said so in `grown`'s doc, and the keep-or-follow decision is an open question in ROADMAP.md for the owner. No code changed.
7. **T117, the five zero-value files.** Decision: owned declarations, recorded in ADR 0005 decision 12 (`2a6dc0a`): each file lists its package's own methods against its own sentinel, the check itself is the shared `duel.CheckSystem`, and a shared table would trade public test API for the assert loop it saves.
8. **T116, the two AGENTS rules.** The strike-then-freshness rule and the probes-live-in-the-cache rule are in the gotchas (`4dde755`).
9. **T71, T49, T53.** `docs/status/README.md` indexes the 15 live and 4 archived reports and the cadence gate stays healthy (`dfe2425`). BuildFlow's `art-dupl` step is documented in AGENTS.md: semantic mode, threshold 5 statements, tests included where the CLI excludes them, 14 findings = 7 groups of 2 at `-t 5` on the same tree, compared 2026-12-23 (`4dde755`).
10. **T37, T41, T44, the three verification rows.** The two test-file clones are the same three-newcomer scenario in each package's own vocabulary, with the shared behavior pinned once by `ratingtest.Assert`, accepted as owned. All 38 commits of `91c3834~1..8199728` build with fresh extraction directories and the warm module cache (the first loop's 18 failures were its own artifact: shared extraction directory plus `-mod=vendor` against an untracked vendor directory). `nix flake show` succeeds on the current tree, so the parse failure of 2026-12-08 no longer reproduces, and BuildFlow's nix checker reports only the inlined vendorHash.
11. **T119, already done in code.** `Restore`'s doc carries the provenance sentence ("it undoes the `Record` or `RecordTeams` call that produced the snapshot", `6ad0211`); the row was stale, not the code.
12. **The bookkeeping of the wave.** FEATURES.md rows 83 and 85 (the gate, nine fuzz targets), the glossary's fuzz-target row (nine packages), CHANGELOG entries for the fuzz wave, the gate and the negative-zero fix, AGENTS.md's deduplication numbers, all dprint-clean (`6044d42`, `fd55457`).

## b) PARTIALLY DONE

| Item     | State                                                                                                                                                                                                                                                                            | What remains                                                     |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| ~~T101~~ | ~~The annotator died twice on the rolling Z.ai limit (resets stated 09:06:34 and 14:09:42, zones unstated); the session is kept and the task is unchanged~~ done — closed on 2026-12-27: both archived reports of 2026-12-07 pass the strict row check (the purge entry of T101) | ~~Resume after the reset, then the strict row check and dprint~~ |
| ~~T66~~  | ~~The inline health report is printed with this stretch's final message, grounded in the docs-gates battery and the verified stale-claim list~~ done — the inline health report was delivered in the conversation of 2026-12-24 and never written to a file                      | ~~None; the row closes with the report below~~                   |

## c) NOT STARTED

The owner rows stand as the closeout of 2026-12-23 lists them: the name gate and the push (T106, T115), the tag (T07, T06), the BuildFlow binary rebuild (T03), the fleet inventory (T08), the catalogue ruling (T105), the session-concurrency rule (T34), the art-dupl standard (T32), the nixpkgs Go 1.27.5 (T112), the remote builder (T122), the seeding-platform backlog (T19), and the ROADMAP themes behind T72.

## d) TOTALLY FUCKED UP

1. **The first T41 loop lied.** It built 19 of 38 commits in two seconds: every archive was extracted into the same directory, so `tar -x` mixed trees, and `-mod=vendor` failed instantly because no commit of the range tracks `vendor/`. The rerun with one directory per commit and `-mod=mod GOPROXY=off` built all 38 in nine seconds. A verification loop that finishes too fast is wrong until proven otherwise.
2. **The first T120 probe probed the wrong skill.** The opponent carried `Volatility: 0`, so the package's own validation rejected the period before the volatility step ever ran, and the probe looked like data. The probe needed a valid opponent; the corrected run exposed the real behavior, which the row had also wrong (the bound is not 709.78 and the period does not freeze).
3. **Two provider deaths in one stretch on the same rolling window.** I resumed the annotator into a limit that the resume itself re-armed; the second death's reset is hours away. Two dispatch slots and a resume were spent learning that the window rolls with each burst.
4. **The boundary claim moved twice.** I first wrote the cut at 2.8e-17 from the reviewer's IEEE derivation, then the probe showed 2.7756e-17 finite and 2.75e-17 infinite; the written cut is the probed one (2^-55), but two rewrites of a doc sentence in one night is the cost of writing before the second measurement.

## e) WHAT WE SHOULD IMPROVE

1. ~~**Time dispatch waves to the rolling limit**: after one death, wait out the stated reset before resuming, because a resume inside the window re-arms it.~~ done — superseded by the usage-limit rule: try one resume before the stated reset and stop after one refusal
2. ~~**A verification loop states its expected duration**; a 38-build loop that ends in 2 seconds fails the smell test, and the failure mode (shared extraction directory) is worth a line in the probe gotchas.~~ done — the rule is in the probe gotcha of `AGENTS.md`: a verification loop states how long it expects to take
3. ~~**A probe proves it reached the path under test**: assert on the error's code (here: `rating.invalid_skill` against `opponent 0`) before reading anything else off it.~~ done — a probe asserts the code of the error it expects before it reads any data
4. ~~**Correction chains converge only through execution**: both the volatility bound and the inverse cut were written from derivations and stood corrected by one probe each; the probes ran inside a minute, so the order is derivation, probe, write.~~ done — the rule is the probe gotcha of `AGENTS.md`: derivation, probe, write

## f) Next things, in execution order

1. ~~Resume T101 after the limit reset and finish the archived report's strikes.~~ done — 2026-12-27: both archived reports pass check-rows --strict and bare-rows and the naming items are struck
2. ~~The owner rows of section c, starting with the name gate and the push.~~ done — the tag landed on `3ecff4d` as `v0.1.0` (full release since 2026-12-30) and the owner rows are ruled: T115 done, T03/T105/T34/T32/T122 ruled, T08 closed, T112 done; the name search is the open question "The name of the seeding platform" of ROADMAP.md
3. ~~`docs-gates run .` and BuildFlow on the tree this report lands in, then the tag when the owner's gates pass.~~ done 2026-12-27: the gates ran on `3ecff4d` (the execution log of the plan, section 13.3), and `v0.1.0` is an annotated tag on that commit
4. ~~The ROADMAP themes, theme by theme, after the tag.~~ done — the tag landed at `3ecff4d` and the themes are ruled by ADR-0008 into the feature rows T176 to T190 of TODO_LIST.md
5. ~~The glicko2 idle-band decision of the new ROADMAP question, before or with the tag.~~ done — decided 2026-12-26: kept, an idle player never ends a rating period with less uncertainty than it brought (ADR-0007)

## Limits of this report

The Glickman findings rest on a research agent's transcriptions and cross-checks (glicko.net's index, two independent verbatim transcriptions of the tau passage, the canonical uncapped Step 6 implementation, PlayerRatings' rdmax as the documented extension, Park 2021) because the two primary PDFs would not render as text here; the direction of every finding is corroborated by at least three independent sources named in the agent's report, and the glicko side is additionally pinned by the package's own test against the paper's derivation. The stretch's verification rows (T37, T41, T44) are recorded in this report and in the struck rows they feed; nothing else in the tree changed for them.
