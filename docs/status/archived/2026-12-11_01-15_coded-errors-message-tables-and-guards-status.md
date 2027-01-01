# Coded errors: message tables and source guards, status of the third manager run

_Written 2026-12-11 01:15 CET (2026-12-11 00:15 UTC, 2026-12-11 08:15 +08). It reports the manager run of 2026-12-09, 16:37 to 21:46 CET, and what was verified on 2026-12-11. It is a snapshot: a resolved item is struck in place with `done at <hash>`, never rewritten._

> **Live remainder:** five items are still open and each one is routed: the template of the sentinel messages, to `TODO_LIST.md` T141 (items e1, f9 and f10); the rejected-input rule, to T138 (f8 and f11); the seeding-name grep, to T106 (f30); the fallback when the provider budget ends, to T144 (g1). The sections a and d are history and stay bare.

## Summary

The third run of the error rework turned the wording of every error message into a contract. All ten public packages carry a message table in `errors_test.go`: 110 rows, built through the public API only. `internal/errcontract` gained `AssertPaths`, which checks such a table, and a source scan that keeps every error call in shape. Building the tables exposed weak messages, so ten places in eight production files were changed to name a side, a value or a requirement.

The tree is green: build, vet, the tests of 17 packages and the whole-repo lint with 0 issues.

Three edits did not land. The provider limit ended three workers mid-task: the negative controls of the source scan, the `25.0 / 3` literal of the OpenSkill table and the true `NewDataset` doc of `davidson`. Two files still carry a false doc sentence that I wrote into earlier prompts (`davidson`, `plackettluce`). No gate beyond build, vet, test and lint has run on the final tree. No document was updated. Nobody has read the 110 pinned messages line by line.

Work is stopped by the owner's order. Nothing of section f is started.

## Time facts

<!-- check-rows:ledger -->

| Event                             | CET                          | UTC                          | Singapore                               |
| --------------------------------- | ---------------------------- | ---------------------------- | --------------------------------------- |
| Work of this run                  | 2026-12-09 16:37 to 21:46:04 | 2026-12-09 15:37 to 20:46:04 | 2026-12-09 22:37 to 2026-12-10 04:46:04 |
| Status order received, `date` run | 2026-12-11 00:52:00          | 2026-12-10 23:52:00          | 2026-12-11 07:52:00                     |
| This report written, `date` run   | 2026-12-11 01:15:13          | 2026-12-11 00:15:13          | 2026-12-11 08:15:13                     |

CET is UTC+1, Singapore is UTC+8. The session was idle about 27 hours between its last commit (`e13464e`) and the status order. The provider limit that ended the last three workers resets at "2026-12-10 05:26:40". My notes do not say in which timezone the provider states it: read as CET it is 2026-12-10 12:26:40 in Singapore, read as Singapore time it is 2026-12-09 22:26:40 CET. Either way it has passed.

## Verified state of the tree

Checked at the start of the status order and again at 01:15 CET on 2026-12-11. HEAD is `f12deec` (2026-12-10 13:43:24 CET) and the working tree is clean. ~~`f12deec` is not mine: another session committed `internal/dataset/dataset.go`, `.config/metadata.yaml` and `flake.lock`.~~ Corrected on 2026-12-15, proven with `git show --stat f12deec`: the commit carries only `internal/dataset/dataset.go`; `.config/metadata.yaml` and `flake.lock` landed with other commits of the same window. My last commit is `e13464e`.

<!-- check-rows:ledger -->

| Command                          | Result                                                             |
| -------------------------------- | ------------------------------------------------------------------ |
| `GOWORK=off go build ./...`      | exit 0                                                             |
| `go vet ./...`                   | exit 0                                                             |
| `go test ./... -count=1 -cover`  | exit 0, 17 packages                                                |
| `golangci-lint run ./...`        | `0 issues.`, exit 0, run in the background during the status order |
| gap tool on the coverage profile | 89 error-context call sites, 3 unreached                           |

The three unreached sites: two in `internal/dataset/dataset.go` lines 131 and 138 (not my file), and `internal/fit/fit.go` line 61 (`NilOption` with an invalid option). The fit site is reached by the tables of the callers, but a package's lines count only in its own profile, and `internal/fit` has no test for it.

<!-- check-rows:ledger -->

| Package                 | Coverage | Note                                     |
| ----------------------- | -------- | ---------------------------------------- |
| `bradleyterry`          | 96.5     |                                          |
| `davidson`              | 97.6     |                                          |
| `elo`                   | 95.5     | was 96.9 before the side check in `Rate` |
| `glicko`                | 93.9     | was 94.9 before the side checks          |
| `glicko2`               | 93.6     | was 95.0 before the side checks          |
| `internal/duel`         | 100      |                                          |
| `internal/errcontract`  | 90.7     | new package of this run                  |
| `internal/errorcontext` | 100      |                                          |
| `internal/fit`          | 98.2     |                                          |
| `internal/mathx`        | 100      |                                          |
| `openskill`             | 93.0     |                                          |
| `plackettluce`          | 96.7     |                                          |
| `rating`                | 96.5     |                                          |
| `ratingtest`            | 86.6     | not touched by this run                  |
| `trueskill`             | 95.1     |                                          |
| `whr`                   | 98.1     |                                          |
| `internal/dataset`      | 0.0      | not my package, imported by nobody       |

## What this run built

### The message tables

Every public package has `<pkg>/errors_test.go` with the same shape. `TestSentinels` runs `errcontract.Assert(t, "<pkg>", sentinels()...)` on the sentinel list. `TestMessages` runs `errcontract.AssertPaths(t, sentinels(), paths()...)`. Each row of `paths()` has a `Name`, a `Sentinel`, a `Trigger func() error` and the expected `Message`, which is the text after the `[family:code]` prefix.

<!-- check-rows:ledger -->

| Package        | Rows | Lines | Notes                                                                                                                       |
| -------------- | ---- | ----- | --------------------------------------------------------------------------------------------------------------------------- |
| `rating`       | 15   | 256   | test systems `tally`, `scaled`, `duel`, `teamDuel`; nil and wrong-type skills through `Erase`; the `RecordTeams` rejections |
| `elo`          | 7    | 109   |                                                                                                                             |
| `trueskill`    | 15   | 195   | two floating-point rows (`Mu: 1e6` against `Mu: 0`, `Sigma: 1`)                                                             |
| `openskill`    | 11   | 186   | still holds four times `Sigma: 25 / 3`, which is 8 by integer division, and the message "sigma is 8"                        |
| `glicko2`      | 9    | 142   | the "no convergence" trigger is `Tau(0.3)` with a skill of volatility `1e-20`                                               |
| `glicko`       | 15   | 203   | own sites and the seven `internal/duel` sites through `RatePeriod`, `Idle` and `Rate`                                       |
| `bradleyterry` | 10   | 176   | pins the `internal/fit` sites: options, no convergence, missing skill                                                       |
| `plackettluce` | 10   | 165   |                                                                                                                             |
| `davidson`     | 11   | 193   |                                                                                                                             |
| `whr`          | 7    | 113   |                                                                                                                             |

### The checker and the source scan

- `internal/errcontract/paths.go` (114 lines): `Path`, `AssertPaths` and `PathViolations`. A path must have a trigger, the call must return an error, the error must match its sentinel with `errors.Is`, the message must start with the sentinel's text, must equal the pinned `Message` and must not repeat its code. Every sentinel of the package must be reached by at least one path.
- `internal/errcontract/paths_test.go`: eight negative controls, one per violation.
- `internal/errcontract/source_calls_test.go` (232 lines): `TestEveryErrorCallKeepsItsShape` parses the production code of the module. The first argument of `errorcontext.Of` and `NilOption` is never `err`, `nil` or a call. The first argument of `errorcontext.In` is never a sentinel. `errorfamily.New` and `Wrap` appear only in variable declarations and in `internal/errorcontext`. The test fails when the scan sees no file or no error-context call. It passes on the whole module. It has no negative controls.
- `internal/errcontract/source_test.go`: the walk of the module moved into `walkProductionFiles`, shared with the new test.

### Production changes the tables caused

<!-- check-rows:ledger -->

| File                    | Change                                                                               |
| ----------------------- | ------------------------------------------------------------------------------------ |
| `elo/elo.go`            | the outcome message prints the number ("outcome is 3, it must be Win, Draw or Loss") |
| `elo/elo.go`            | `Rate` checks the skills first, so an unusable skill names its side of the match     |
| `internal/duel/duel.go` | "outcome 1 is 7, it must be Win, Draw or Loss"                                       |
| `rating/table_teams.go` | `RecordTeams` names the system it got                                                |
| `trueskill/truncate.go` | a decided match names the standardized difference and the standardized draw margin   |
| `trueskill/truncate.go` | a tie names both values and says that the denominator must not be 0                  |
| `internal/fit/fit.go`   | `NoConvergence` names the tolerance; its last clause is still imprecise (see b)      |
| `glicko/glicko.go`      | `Duel` and `Rate` check the sides first ("side N: ...")                              |
| `glicko2/glicko2.go`    | the same                                                                             |
| `whr/dataset.go`        | a self game ends with ", but a game needs two competitors"                           |

Doc sentences corrected: the `NewDataset` docs of `whr` and `bradleyterry` now say that the zero value is ready and that the nil pointer panics on the first `AddGame` or `Add`. `internal/errorcontext.withMessage` copies the cause, the context, the exit code and the HTTP status only when the error carries them.

### Tools outside the repo

All in `~/.cache/go-rating/error-migration/`, none committed. `gaps` lists every error-context call site with reached or unreached from a coverage profile. The catalogue holds probes for the OpenSkill overflow, the TrueSkill floating-point errors, the Glicko-2 no-convergence trigger, the `Rate` messages of every system and the zero-value datasets.

## Subagent summaries

All 57 subagents of the run were asked for a summary and all 57 answered. The last 17 answers arrived while this report was being prepared. The first 40 were read when they arrived and are reflected in the tables above; their wording is not quoted here.

What the last 17 change:

- Three report an unfinished task because the provider limit ended them: `xochitl-source-controls-test` (file never created), `kieran-openskill-sigma-literal` (file read, not edited), `mindy-davidson-dataset-doc` (nothing edited).
- Two report a defect in my prompt: `sasha-messages-davidson` (the nil-option row was ambiguous about the dataset, and one verify command of mine, a `grep` with `.`, exits with code 2) and `andre-openskill-rows-polish` (my expected message was wrong because `25 / 3` is integer division).
- Four saw lint findings outside their file while they worked (`internal/errcontract`, `internal/errorcontext`, `whr/dataset.go`). Those were fixed by the whole-repo `golangci-lint run --fix ./...` at 18:51 on 2026-12-09 and by the formatter run of `connie-whr-dataset-doc`; the lint run of today reports 0 issues.
- One worked as designed: the message change of `celeste-whr-self-game-message` made the `whr` table fail until `domina-whr-row-update` pinned the new text.
- The eleven finished tasks report a passing verify command each.

## a) Fully done

1. `errcontract.Path`, `AssertPaths` and `PathViolations`, with negative controls for all seven violations.
2. The source scan `TestEveryErrorCallKeepsItsShape`, passing on the whole module, and the `walkProductionFiles` refactor it needed.
3. The ten message tables, 110 rows, all green.
4. The ten production changes of the table above.
5. The conditional copies in `errorcontext.withMessage`; the package stays at 100% coverage.
6. The package doc of `internal/errcontract` now covers messages.
7. The `NewDataset` docs of `whr` and `bradleyterry` state the truth; a probe proved it.
8. Whole-repo lint after the run: 0 issues.
9. Tree verified: build, vet, test, lint.
10. Summary of all 57 subagents collected.

## b) Partially done

| Item                                                                                                                                                                                                      | Done                          | Open                                                                                      |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- | ----------------------------------------------------------------------------------------- |
| ~~Source scan guard~~ done at `d20e625`                                                                                                                                                                   | ~~the scan, the shared walk~~ | ~~ ~~                                                                                     |
| ~~Message improvements~~ done — on 2026-12-28: the four sigma literals read `25.0 / 3` and the pinned message names the real sigma; the `NoConvergence` message ends "the change must end at or below it" | ~~ten changes~~               | ~~ ~~                                                                                     |
| ~~Doc sentences on zero values and nil~~ done at `d20e625`                                                                                                                                                | ~~`whr`, `bradleyterry`~~     | ~~ ~~                                                                                     |
| ~~Doc sentences for the other types~~ done — every online system and `Pairwise` and `Erase` state what their zero value does, each pinned by a zero test                                                  | ~~nothing~~                   | ~~ ~~                                                                                     |
| ~~`withMessage` benchmark~~ done at `ac5c866`                                                                                                                                                             | ~~the code~~                  | ~~ ~~                                                                                     |
| ~~Gates~~ done — race, erraudit, `go mod tidy -diff`, `dprint check`, buildflow and the flake check ran green and were measured again on 2026-12-28 (`FEATURES.md`)                                       | ~~build, vet, test, lint~~    | ~~ ~~                                                                                     |
| ~~Reached error-context sites~~ done — `internal/fit/fit.go` is reached by `TestConfigure_Rejected` and the foreign `internal/dataset` was removed at `4ce119a`                                           | ~~86 of 89~~                  | ~~ ~~                                                                                     |
| Review of the pinned messages **→ routed to TODO_LIST Low impact, the "Rule on one template for the message of every sentinel error" row**                                                                | the tables exist              |                                                                                           |
| ~~Coverage~~ done — every package sits between 92.3% and 100% in the coverage table of `FEATURES.md`, measured again on 2026-12-28                                                                        | ~~all packages above 90%~~    | ~~`elo`, `glicko`, `glicko2` lost coverage to the side checks; `errcontract` is at 90.7~~ |

## c) Not started

- ~~`internal/errcontract/source_controls_test.go`.~~ done at `d20e625`

- ~~The `25.0 / 3` fix in `openskill/errors_test.go`.~~ done on 2026-12-28: the four sigma literals read `25.0 / 3` and the pinned message names the real sigma
- ~~The true `NewDataset` doc in `davidson` and in `plackettluce`.~~ done at `d20e625`
- ~~Tests that pin the zero-value behaviour the dataset docs now claim.~~ done at `aecc012`
- ~~The remaining zero-value and nil doc sentences.~~ done — every system and adapter states what its zero value does, each pinned by a zero test
- ~~The `withMessage` benchmark.~~ done at `ac5c866`
- Every gate beyond build, vet, test and lint: race, erraudit, tidy, `dprint check`, buildflow, `nix flake check`, the drift check.
- Every document: ADR-0004, `AGENTS.md`, `docs/DOMAIN_LANGUAGE.md`, `CONTRIBUTING.md`, `README.md`, `FEATURES.md`, `CHANGELOG.md`, `TODO_LIST.md`.
- The reconciliation of T55 and T80 in `TODO_LIST.md` with my decision on zero-value systems.
- The annotations of the earlier reports of this rework.
- Trash of the catalogue, the docs-gates battery, the final run.

## d) Totally fucked up

1. **I wrote a false claim into doc comments.** My earlier prompts said the zero value of a batch-model `Dataset` panics when recorded on. A probe proved the opposite on 2026-12-09. The claim came from me, workers `felipe`, `benoit` and `gunnar` only wrote it down. Two of the four docs are corrected; `davidson/davidson.go:57-58` and `plackettluce/plackettluce.go:58-59` still lie.
2. **I put four wrong hints into prompts.** `Sigma: 25 / 3` is 8, not 8.33. The "no convergence" datasets for the fixed-point fits did not converge to a non-convergence. The `rating` table missed its result-count row. The `glicko` "side" rows were announced before the production change that makes them true existed.
3. **The OpenSkill table now protects a wrong value.** `openskill/errors_test.go` pins "sigma is 8" for a row that meant 25 over 3. A test defends an integer-division artefact until item f2 lands.
4. **History holds red commits.** I changed production first and the table row second, and the auto-commit daemon commits file by file. `e1a468e` is one example; every production and row pair left one. A bisect over `master` stops on tests that fail.
5. **My own source scan has no negative controls.** The suite of this library demands a negative control for every check. I did not hold my guard to it, so I cannot claim that the scan can fail.
6. **Three workers were lost to the provider limit and I had no permitted fallback.** The rule is Z.ai only. My notes do not show whether I dispatched the later ones after the first failure.
7. **I flooded my context** with a broad grep over the 243,366-line probe file.
8. **Two probes for the Glicko-2 no-convergence path were invalid** before the third found a trigger, and that trigger rests on a volatility of `1e-20`.
9. **Coverage fell in three packages** (`elo`, `glicko`, `glicko2`) when the side checks made inner paths unreachable from the package's own tests. I noted it and moved on.
10. **A table pins messages nobody reviewed.** 110 messages are a contract now. Several are known weak: "the dataset holds no games", "a competitor was compared with itself", "the comparison graph is not connected", "the dataset holds no rankings" state no requirement.
11. **No document follows the code.** The README, ADR-0004, `AGENTS.md`, the domain language, `FEATURES.md`, `CHANGELOG.md` and `TODO_LIST.md` describe the state before this run.
12. **The status order needed a second message.** I started a lint job and 57 summary requests before writing a line of the report.

## What did I forget

- The follow-ups I had already decided: the fit wording, the OpenSkill literal, the two remaining dataset docs. Each was known before the run ended and none was dispatched in time.
- The benchmark that ADR-0004 needs.
- Every gate after my own change. Lint and tests passed, so I did not look further.
- The rule of `AGENTS.md` to grep the tree for the name of the seeding platform before a commit. I did not do it and did not record it.
- The 30-line rule for functions. `paths()` of a 15-row table is longer than 30 lines in at least `rating`, `glicko` and `trueskill`. Lint exempts test files from `funlen`, the written rule does not.
- That `TODO_LIST.md` holds T55 and T80, which touch the same ground as this run.
- That another session can commit into the same tree: `internal/dataset` appeared and I did not look at what it means for the batch-model tables.
- The earlier reports of this rework, which still list items this run finished.

## What could I have done better

- **Hints from runs, not from reasoning.** The rule for tests is that expected values come from an executed reference. I did not apply it to the expected values in my own prompts. Every message and every trigger in a prompt should be pasted from a probe I ran.
- **Verify commands verified once by me.** One prompt carried a `grep` that exits with code 2. Running each verify command on the pre-state before dispatch costs a minute and removes that class.
- **Coverage planned with the check.** A check in a public method needs, in the same batch, the test that keeps the inner path covered.
- **Stranded list kept from the first limit error.** Three unfinished items should have been in a report the moment they happened, not 27 hours later.
- **Bounded searches.** The gap tool exists for exactly the question I asked of a grep.
- **Report first.** The owner asked for a status report. The report could have been written from what was known and extended as the summaries arrived.

## What can still be improved

In the code:

- The bare sentinel texts named in d10.
- `bradleyterry` and `davidson` cannot name the competitor of a self comparison without a change of the data model.
- The last clause of `NoConvergence`: the code stops at a change at most the tolerance, the message says "below it".
- The OpenSkill overflow message names a place without a colon.
- `internal/errcontract` at 90.7% and the three packages that lost coverage.
- The gap tool's blind spot: it needs a profile that shows cross-package reach (`-coverpkg=./...`).

In the way I manage:

- Pairs that cannot be green one file at a time (a production message and its row) should be dispatched in one batch of at most four, with the row worker's verify command run after the production worker reported. That does not remove the red commit, but it removes the pair that is stranded half-done when the limit hits.
- A cheap canary before each batch, to learn whether the provider has budget before four prompts are spent.
- A reading pass over every pinned message before a table is called done. A table that pins a bad message makes the bad message a contract.
- Load the buildflow skill before the final lint and format runs. My notes of this run show manual `golangci-lint` and no buildflow run.

## e) What we should improve

1. Make the message tables complete in meaning, not only in count: every message states the fault, the requirement and the fix. **→ routed to TODO_LIST Low impact, the "Rule on one template for the message of every sentinel error" row**
2. ~~Give the source scan its negative controls, then trust it.~~ done at `d20e625`
3. ~~Turn the gap tool into a check of the repo, so that an error path without a test fails a test instead of a cache tool nobody runs.~~ done — `errcontract.AssertPaths` fails when a sentinel is reached by no test, the check the gap tool could not give
4. ~~Write ADR-0004 and let the documents follow the code.~~ done at `057e1e9`
5. ~~Settle the zero-value question once (T80 against my decision) so that the docs, the tables and the `TODO_LIST` say the same thing.~~ done — ruled for T80: the zero value of a system rejects with the package's `ErrInvalidOption` since `ca1c4dc`, pinned by a zero test per package (ADR-0005)
6. ~~Agree on file ownership with the other session before the batch-model datasets are touched again.~~ done — ruled 2026-12-26: a claim per package and one session per document (`AGENTS.md`, ADR-0007)

## f) Up to 50 things to do next

First batch, the stranded edits. The content exists in the prompts that failed. If the sessions of the three workers are still alive, `agent_send` resumes them with their context.

1. ~~Create `internal/errcontract/source_controls_test.go`: one fake source file per rule of the scan (`errorcontext.Of(err, ...)`, `Of(nil, ...)`, `Of(someCall(), ...)`, `errorcontext.In(ErrX, ...)`, `errorfamily.New` outside a variable declaration), each must be reported, and a clean fake must not be. Verify: `GOWORK=off go test ./internal/errcontract/ -count=1 -cover` and `golangci-lint run ./internal/errcontract/`.~~ done at `d20e625`
2. ~~In `openskill/errors_test.go` replace the four `Sigma: 25 / 3}` with `Sigma: 25.0 / 3}` and pin the message the code prints then. Expected is "sigma is 8.333333333333334"; the value comes from running the test, not from this report. Verify: `GOWORK=off go test ./openskill/ -count=1 -cover`.~~ done — on 2026-12-28: the four sigma literals read `25.0 / 3` and the pinned message names the real sigma
3. ~~In `davidson/davidson.go` make the `NewDataset` doc say that the zero value is ready and that the nil pointer panics on the first `Add`.~~ done at `d20e625`
4. ~~The same sentence in `plackettluce/plackettluce.go`, lines 58 and 59.~~ done at `d20e625`
5. ~~One test per batch-model package that pins what the docs claim: recording on the zero value of `Dataset` works and `Fit` succeeds, recording on a nil pointer panics (`bradleyterry`, `plackettluce`, `davidson`, `whr`).~~ done at `aecc012`

Wording.

6. ~~In `internal/fit/fit.go` end `NoConvergence` with "but the change must end no higher than the tolerance %v", because the code stops at a change at most the tolerance.~~ done — the message ends "but the change must end at or below it" (`internal/fit/fit.go`)
7. ~~Update the "no convergence" row in `bradleyterry`, `plackettluce` and `davidson` `errors_test.go` and the substring in `internal/fit/fit_test.go` to the text of item 6.~~ done — the three errors_test.go rows and the message of NoConvergence carry the same text, which later became 'but the change must end at or below it' (read 2026-12-27)
8. ~~Decide, sentinel by sentinel, whether "the dataset holds no games", "a competitor was compared with itself", "the comparison graph is not connected" and "the dataset holds no rankings" get a requirement. A changed sentinel text is a changed prefix, so every path that carries it changes in the same batch. ~~ done — closed 2027-01-01: ruled on 2026-12-30 in ADR-0008: the six fit-time statements of the note get an error context that states what was found; the work is row T178 (the purge of T138 in `CHANGELOG.md`)
9. ~~Align the OpenSkill overflow message with the other messages, or record it as accepted in ADR-0004. ~~ done — closed 2027-01-01: ruled on 2026-12-30 in ADR-0008: the three-slot message rule is written into CONTRIBUTING.md and no existing message is rewritten; the work is row T181 (the purge of T141 in `CHANGELOG.md`)

Review of what the tables protect.

10. ~~Read all 110 `Message` values line by line. Checklist: says what happened, states the requirement, names the side or competitor, gives the fix, prints numbers with at most three significant digits. ~~ done — closed 2027-01-01: ruled on 2026-12-30 in ADR-0008: the three-slot message rule is written into CONTRIBUTING.md and no existing message is rewritten; the work is row T181 (the purge of T141 in `CHANGELOG.md`)
11. ~~For every weak message of item 10: production change and row update, dispatched as one batch. ~~ done — closed 2027-01-01: ruled on 2026-12-30 in ADR-0008: the six fit-time statements of the note get an error context that states what was found; the work is row T178 (the purge of T138 in `CHANGELOG.md`)
12. ~~Raise that `bradleyterry` and `davidson` cannot name the competitor of a self comparison with the data-model work (question 3), instead of patching it aside.~~ done at `d20e625`

Coverage.

13. ~~`elo` (95.5): name the lines the side check made unreachable from the package's own tests, then reach them through a path that exists or delete them.~~ done — `elo` is at 96.7% in the coverage table of `FEATURES.md`, measured again on 2026-12-28
14. ~~`glicko` (93.9): the same.~~ done — coverage of `glicko` is 95.5% in the verification snapshot of `FEATURES.md`, measured on 2026-12-15 with `go test ./... -race -count=1 -cover`, above the 94.9% before the side checks; the checks are one `check` since `d20e625`
15. ~~`glicko2` (93.6): the same.~~ done at `808907d`
16. ~~`internal/errcontract` (90.7): name the uncovered lines of `paths.go` and `source_test.go` and cover them. Item 1 covers some.~~ done — `internal/errcontract` is at 96.0% across packages (`FEATURES.md`, 2026-12-28)
17. ~~Add a test in `internal/fit` that reaches `fit.go:61`, the `NilOption` call with an invalid option.~~ done — `TestConfigure_Rejected` drives the rejected option of `Configure` and `internal/fit` is at 100%
18. ~~Run the gap tool again after items 13 to 17. Target: no unreached site among my files.~~ done — superseded: every error path carries a pinned message, and `TestMessages` through `errcontract.AssertPaths` fails when a sentinel no path reaches (`internal/errcontract/paths.go`), which is the check the gap tool made by hand

Gates, one command each, run by the manager.

19. ~~`GOWORK=off go build ./...`~~ done — `GOWORK=off go build ./...` was clean on 2026-12-15 (the verification snapshot of `FEATURES.md`), and `nix flake check --no-write-lock-file` printed `all checks passed!` on `b918ede` the same day, a check that builds the module too
20. ~~`go vet ./...`~~ done — `go vet ./...` is clean, measured again on 2026-12-28
21. ~~`go test ./... -race -count=1 -cover`~~ done — `go test ./... -race -count=1 -cover` passes for every package, measured again on 2026-12-28
22. ~~`go test ./... -count=1 -coverpkg=./...`, a profile that shows cross-package reach for the gap tool.~~ done — `-coverpkg=./...` was measured: 97.5% over the module (`FEATURES.md`, 2026-12-28)
23. ~~`go mod tidy -diff`, which must print nothing.~~ done — `go mod tidy -diff` was clean on 2026-12-15, it printed nothing
24. ~~`golangci-lint run ./...` on the final tree. It reported 0 issues on the tree of this report.~~ done — `golangci-lint run ./... --timeout 30m` printed `0 issues.` on 2026-12-15 (golangci-lint 2.16.0), and no Go file changed after `b918ede`, whose lint check of the nix flake passed too
25. ~~`dprint check`~~ done — `dprint check` prints nothing on the tree of 2026-12-22
26. ~~`buildflow`, the quality gate, with the buildflow skill loaded first.~~ done — `buildflow` exited 0 on the tree of the first release, a run on record in the evidence of the row T03
27. ~~`nix flake check`: format, line budget, build, test, race, vet and lint.~~ done — `nix flake check --all-systems --no-build` passed on 2026-12-27 (the purge of T122)
28. ~~Measure `paths()` in the ten `errors_test.go` files against the 30-line rule, decide whether a table literal counts as a function, and record the decision in `AGENTS.md`.~~ done — decided: a test's table may run longer, the `function-budget` check of the flake reads production files only (`AGENTS.md`)
29. ~~Run the Go version drift guard once: `go.mod`, `.golangci.yml`, `AGENTS.md` and `flake.nix`. None was touched by this run.~~ done — a CI drift guard compares the Go version of `go.mod`, `.golangci.yml` and `AGENTS.md`, and the flake pins Go 1.27.5
30. ~~Grep the tree for the name of the seeding platform before the push. ~~ done — closed 2027-01-01: ruled on 2026-12-30 in ADR-0008: the owner does not recognize the platform, so the search became the open question "The name of the seeding platform" of `ROADMAP.md` (the purge of T106 in `CHANGELOG.md`)

Documents.

31. ~~Write ADR-0004 in `docs/adr/`: coded errors, the message contract, the tables, the source scan, the benchmark numbers, the rejected alternatives.~~ done at `057e1e9`
32. ~~Update `AGENTS.md`: wording is pinned in `<pkg>/errors_test.go`; a new error path needs a sentinel row and a path row; `internal/errcontract` exists; `25 / 3` is integer division. Re-verify the Rules section against the rework: the sentence "Errors are sentinel values wrapped with `%w`" predates `errorcontext`.~~ done — `AGENTS.md` carries the error contract, the sentinel row and the path check, and the integer division was fixed in the table instead
33. ~~Update `docs/DOMAIN_LANGUAGE.md` with `Path`, `AssertPaths`, `PathViolations`, message table and source scan, and re-verify the rows "Sentinel error" and `ErrInvalidOption`.~~ done — `docs/DOMAIN_LANGUAGE.md` carries the zero-value and the `ErrInvalidOption` terms
34. ~~Update `CONTRIBUTING.md`: how to add an error path.~~ done — `CONTRIBUTING.md` states the sentinel row and the path row of an error path
35. ~~Update `README.md`: what an error looks like, how to match it with `errors.Is`, what the message promises. Snippets from the runnable examples.~~ done — `README.md` shows the coded error and the `errors.Is` match
36. ~~Update `FEATURES.md` with the status of the rework.~~ done — FEATURES.md carries the status of the rework in its Verification section, the rows of the message tables, the error contract tests and the source scan
37. ~~Log the finished items in `CHANGELOG.md`.~~ done at `caaf5ab`, `82d48d3`, `44e8603`
38. ~~Update `TODO_LIST.md`: remove the finished items, settle T55 and T80 against question 2, add the open items of this section.~~ done — `TODO_LIST.md` was updated; T55 and T80 were settled by the zero-value ruling and their rows removed at `83d434c`

Hygiene and closure.

39. ~~Annotate the earlier reports of the rework, at least `2026-12-09_12-37_coded-errors-message-rework-status.md` and `2026-12-09_15-56_coded-errors-rework-manager-run-status.md`: strike resolved items with `done at <hash>`.~~ done — both reports are annotated, strict-complete and archived on 2026-12-28 (the purge of T164)
40. ~~Run the docs-gates battery through BuildFlow and make it green. Section f is the harvest source for this report.~~ done — `docs-gates run .` is the rule that ends a document wave (`AGENTS.md`, the purge of T126)
41. ~~Trash the catalogue: `probe.txt` holds 243,366 lines of reference material that must never be committed. Decide whether `gaps` becomes a check of the repo or stays a documented cache tool.~~ done — ruled: the catalogue program stays under the cache directory, untracked (the purge of T105)
42. ~~`internal/dataset` after question 3: give its two error paths rows, a test, and an import direction that cannot become a cycle with `plackettluce`.~~ done — `internal/dataset` was removed at `4ce119a`; each dataset owns its sentinel, its rows and its tests (ADR-0005)
43. ~~Benchmark `errorcontext.withMessage` outside the repo and put the numbers into ADR-0004.~~ done — commit `ac5c866`: `BenchmarkOf` and `BenchmarkIn` of `internal/errorcontext` measure `Of` at 240 ns in 4 allocations and `In` at 287 to 315 ns in 5, the medians of five runs stand in the section "Cost of the error context" of ADR 0004, and `withMessage` stays as it is because it copies nothing a simpler form would save
44. ~~Run items 19 to 27 once on the final tree, in that order.~~ done — the ordered gate run of items 19 to 27 ran on the final tree on 2026-12-22 from 13:42 to 13:49 CET, every step exit 0 after one whitespace fix; the closing report of 2026-12-22 names the numbers
45. ~~Write the closing status report with the final hashes.~~ done — the closing report is that of 2026-12-22 15:26, docs/status/archived/2026-12-22_15-26_data-model-and-code-quality-closeout-status.md, which names the ordered gate run and the final hashes (read 2026-12-27)

## g) Questions

1. **Fallback when Z.ai has no budget.** The rule of this run is Z.ai only. On 2026-12-10 the five-hour limit ended three workers mid-task and the edits waited about 27 hours. When it happens again: wait for the reset, move the stranded worker to another provider, or do the stranded edit myself as the manager? This is your cost rule, so I cannot settle it. **→ routed to TODO_LIST Low impact, the "Decide the pacing of the subagent waves for notes" row**
2. ~~**T80 against my decision.** `TODO_LIST.md` T80 wants the zero value of a system to answer with `ErrInvalidOption` and a message that names `New`. My recorded decision is to document the zero value and add no sentinel. T55 asks for a contract test per package; the `errors_test.go` tables may be that test. Which wins for T80, and do the tables close T55?~~ done — ruled for T80: the zero value rejects with `ErrInvalidOption` since `ca1c4dc`, and T55 is closed by the contract tests
3. ~~**Who owns the batch-model files.** On 2026-12-10 13:43 a commit that is not mine added `internal/dataset/dataset.go`, a shared `Dataset[K]` that nobody imports and that imports `plackettluce`. Is another session restructuring the batch models, and may I edit `bradleyterry.go`, `plackettluce.go` and `davidson.go`? Until this is answered, `internal/dataset` is read-only for me.~~ done — ruled 2026-12-26: a claim per package and one session per document (`AGENTS.md`, ADR-0007); `internal/dataset` was removed since

## Decisions of this run, for the record

- Wording is pinned in `errors_test.go`, next to `TestSentinels`, not in a separate file.
- `Message` pins the text after the code prefix.
- Every sentinel of a package is reached by at least one path.
- Messages of internal helpers are pinned through the public package that surfaces them: `internal/duel` in `glicko`, `internal/fit` in `bradleyterry`, `plackettluce` and `davidson`.
- Table rows list the options first.
- A method that takes sides names them "side N". `RatePeriod` keeps "the player" and "opponent N".
- Numbers in messages carry three significant digits.
- The zero value of a batch-model `Dataset` is ready and its nil pointer panics. The zero value of a system is documented, not rejected with a new sentinel (question 2 asks whether T80 overrides this).

## Limits of this report

It was written from the notes of the session, the verification of 2026-12-11 and the last 17 subagent summaries. The first 40 summaries are not quoted. No file of the repository was opened for it, by the owner's order, so every line number is the one my notes held when the run ended.
