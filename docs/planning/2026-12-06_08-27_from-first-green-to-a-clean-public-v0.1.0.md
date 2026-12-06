# From first green to a clean, public v0.1.0

> **Status:** plan of record for finishing the library, written 2026-12-06 08:27 CET on
> top of `HEAD` `b882a6c` plus the uncommitted tree. Supersedes the open items of
> `2026-12-06_00-28_every-rating-algorithm-in-go-verified.md`; that plan's contract and
> conventions still apply and are not repeated here.
> **Owner rulings this plan executes:** the GitHub repository `LarsArtmann/go-rating` is
> public; `v0.1.0` is tagged only after everything below is done AND
> `buildflow --fix --build-mode=full --budget 15m --log-level warn --max-time 15m` runs
> without an error or a warning line; subagents run on Z.ai only, four at a time.
> **Working mode:** the manager plans, dispatches, runs single commands (lint, one test
> package, generate, git) and verifies. Every other item is one subagent prompt with one
> file, one verification command and a five-line report. No numbered lists in prompts.
> **Owner rule that still holds:** the repository never names the application it was
> seeded from; the manager runs the name gate before every commit.

## 1. Where we are (verified 08:03 to 08:11 CET)

| Area                       | State                                                                                                                     | Evidence                                    |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------- |
| Packages                   | 11 build, 10 green, `ratingtest` red (`TestSystems_Recover` panics in the half-rewritten `systems_test.go`)               | `go test -cover` per package                |
| Coverage of green packages | 91.7% to 100%                                                                                                             | same                                        |
| Committed                  | core, Elo, Glicko, Glicko-2, TrueSkill, OpenSkill, plan                                                                   | `git log`, 5 commits                        |
| Uncommitted but green      | `bradleyterry` 96.7%, `plackettluce` 96.7%, `davidson` 97.2%, core examples, seven community and CI files                 | `git status`                                |
| Missing files              | `.golangci.yml`, `flake.nix`, `README.md`, `AGENTS.md`, `STACK.md`, `CHANGELOG.md`, domain language, ADRs, inventory docs | `ls`                                        |
| Lint with the fleet config | 1,430 findings in 49 files                                                                                                | `golangci-lint run --config <fleet config>` |
| BuildFlow dry run          | 1 critical, 6 errors, about 110 warnings, 5 preflight warnings, exit 69                                                   | `buildflow --dry-run --format finding`      |
| Reference material         | `/tmp/go-rating-refs` is gone; vectors are hardcoded in the tests                                                         | `ls`                                        |

### 1.1 Lint findings by linter (the measured starting set)

| Linter                                                                                                                        | Count | Kind of fix                                      |
| ----------------------------------------------------------------------------------------------------------------------------- | ----- | ------------------------------------------------ |
| `wsl_v5`                                                                                                                      | 630   | blank-line rules, manual                         |
| `nlreturn`                                                                                                                    | 347   | blank line before `return`, manual               |
| `paralleltest`                                                                                                                | 226   | `t.Parallel()` in every test and subtest, manual |
| `varnamelen`                                                                                                                  | 48    | longer names, manual                             |
| `exhaustruct_v5`                                                                                                              | 33    | all struct fields set, manual                    |
| `golines`, `gofumpt`, `gci`                                                                                                   | 31    | auto-fix                                         |
| `nonamedreturns`, `thelper`, `intrange`, `unparam`, `prealloc`, `exhaustive`                                                  | 42    | small edits                                      |
| `wrapcheck`, `mnd`, `ireturn`, `embeddedstructfieldcheck`, `err113`, `godoclint`, `gochecknoglobals`, `unused` and singletons | 43    | real findings, listed in work order R1           |

### 1.2 BuildFlow findings and how each class is cleared

| Class              | Examples                                                                                                                       | Cleared by                                                                    |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------- |
| Missing files      | `AGENTS.md` (critical), `.golangci.yml`, `README.md`, `CHANGELOG.md`                                                           | wave D                                                                        |
| Workflow policy    | `cue-vet`: `ci.yml` violates the workflow policy on `GOTOOLCHAIN`                                                              | work order R2                                                                 |
| Docs gates         | `audit-all`, `cadence`, `freshness` red: no living docs, the status report is not harvested                                    | `TODO_LIST.md`, `ROADMAP.md`, `CHANGELOG.md`, then `docs-gates`               |
| Real code warnings | `art-dupl` duplicates, `SPLIT_BRAIN_INTERFACE` on `rating.Any`, two `FLAG_PARAM`                                               | work orders R1 and R3                                                         |
| Heuristic warnings | about 60 `INDEX_OUT_OF_RANGE`, 40 `erraudit generic_return`, `DUPLICATE_TYPE` across the batch models, `stdlib2lo` suggestions | triage (G44), then fix what is real and baseline the rest with a reason (G53) |
| Preflight warnings | no git remote, `GOEXPERIMENT` set, stale BuildFlow binary, 1.26 GB state DB, `skip_steps` names an update tool                 | M14, M15, G41                                                                 |

## 2. Definition of done

Every item of this plan is done or explicitly moved to the roadmap. Then: `go test -race
./...` is green; every package has at least 80% coverage; golangci-lint reports zero
findings with the fleet config; `nix flake check` is green; `go mod tidy -diff` and
`GOWORK=off go build ./...` are clean; the BuildFlow command named above exits 0 and
prints no error or warning line, preflight included; the name gate is clean; the public
repository is pushed with README, license and docs; and only then is `v0.1.0` tagged
through the release skill.

## 3. Findings that shape this plan

- **Seventy percent of the remaining effort is lint.** The fleet config is strict and
  none of the code has seen it. Most of it is mechanical (`wsl`, `nlreturn`,
  `paralleltest`), which flash models do well when the verification command is the lint
  run of that one package.
- **Split before linting.** `glicko.go` (302 lines) and `glicko2.go` (301) are over the
  budget; four production files sit at 299 with compressed comments and merged imports.
  Splitting first means the lint fixes land once, on final files.
- **`rating.Any` is `System[Skill]`.** BuildFlow flags the hand-written interface as a
  split brain; a type alias removes code and the warning together.
- **BuildFlow's lint auto-configure only rewrites an existing file.** The config must be
  seeded from the fleet standard first (G02), then refined (M03).
- **Zero BuildFlow warnings is a higher bar than the fleet's default**, which fails on
  errors only. Reaching it needs triage of heuristic warnings and an accepted-noise
  baseline (`buildflow baseline`), plus three fixes outside this repository (BuildFlow
  binary, its state DB, the shell's `GOEXPERIMENT`).
- **Reference material must live under `~/.cache/go-rating/refs`**, because `/tmp` was
  cleaned between sessions.

## 4. Pareto breakdown

| Share         | Delivers | What it is                                                                                                                                                                           |
| ------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **1%**        | **51%**  | T1 and T2: the red package finished and the lint loop running (config, auto-fix, one file per prompt). After that everything else is iteration.                                      |
| **4%**        | **64%**  | Plus the file splits (T4), the three lint waves (T5 to T7) and the README (T12).                                                                                                     |
| **20%**       | **80%**  | Plus the erased-seam simplification (T3), code robustness (T8), Nix (T11), inventory docs (T13), the gates (T16) and the push (T17): a green, lint-clean, documented, public module. |
| **other 20%** | **100%** | Benchmarks and CI fuzz (T9), Whole-History Rating (T10), independent reviews (T14), the accepted-noise baseline (T15), and the release tag (T17).                                    |

## 5. Comprehensive plan (tasks of 30 to 100 minutes, most important first)

| ID  | Task                                                                  | Impact   | Effort  | Customer value           | Depends on |
| --- | --------------------------------------------------------------------- | -------- | ------- | ------------------------ | ---------- |
| T1  | Protect and unblock: commit the green work, finish `systems_test.go`  | critical | 45 min  | suite proves all systems | none       |
| T2  | Lint configuration: seed, auto-configure, formatter auto-fix          | critical | 30 min  | gate exists              | T1         |
| T3  | Simplify the erased seam (`Any` alias) and fix the CI workflow policy | high     | 30 min  | less API, green CI       | T1         |
| T4  | Split six production files under the line budget                      | high     | 60 min  | readable code            | T1         |
| T5  | Lint wave A: core and test-suite files (11 files)                     | critical | 100 min | gate                     | T2, T4     |
| T6  | Lint wave B: online systems (22 files)                                | critical | 100 min | gate                     | T2, T4     |
| T7  | Lint wave C: batch models and test files (22 files)                   | critical | 100 min | gate                     | T2, T4     |
| T12 | README, AGENTS, STACK, domain language                                | high     | 100 min | adoption                 | T7         |
| T16 | Gates: race, coverage, tidy, docs gates, BuildFlow at zero            | critical | 100 min | release ready            | all        |
| T17 | Ship and release: name gate, commits, push, tag                       | critical | 45 min  | delivery                 | T16        |
| T11 | Nix flake and lock                                                    | high     | 45 min  | fleet requirement        | T7         |
| T13 | Decision records and inventory docs                                   | medium   | 60 min  | durable decisions        | T12        |
| T8  | Robustness and code-level documentation fixes                         | medium   | 45 min  | honest limits            | T4         |
| T10 | Whole-History Rating                                                  | medium   | 100 min | breadth                  | G24        |
| T14 | Independent reviews and their fixes                                   | high     | 100 min | catches what tests miss  | T7         |
| T15 | Accepted-noise baseline with reasons                                  | medium   | 45 min  | zero warnings            | T14        |
| T9  | Benchmarks and CI fuzz job                                            | low      | 45 min  | performance evidence     | T7         |

## 6. Fine breakdown (one file or one command per item, at most 12 minutes)

Type: M is a manager command, S is a subagent file. Model: F is `zai/glm-5.3-flash`, G is
`zai/glm-5.4`. A wave holds at most four subagent items. Lint items are listed as the
measured set; M05 re-measures after the splits and adds or drops rows.

| ID         | Wave     | Type | Model  | Item                                                                                                                                                                                                                                                       | Min     | Task |
| ---------- | -------- | ---- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- | ---- |
| M01        | 0        | M    | -      | Name gate, then commit the green packages, community files, the status report and this plan (`ratingtest` stays uncommitted while red)                                                                                                                     | 5       | T1   |
| G01        | 1        | S    | G      | `ratingtest/systems_test.go`: finish the rewrite on `Collect` and `SideAdvantage`, drop the child-process trick                                                                                                                                            | 12      | T1   |
| G02        | 1        | S    | F      | `.golangci.yml`: seed from the fleet standard (sibling `go-branded-id`), no experiment build tags, local prefix this module                                                                                                                                | 8       | T2   |
| G03        | 1        | S    | F      | `rating/erase.go`: `type Any = System[Skill]` replaces the hand-written interface                                                                                                                                                                          | 8       | T3   |
| G04        | 1        | S    | F      | `.github/workflows/ci.yml`: clear the `cue-vet` workflow-policy finding                                                                                                                                                                                    | 8       | T3   |
| M02        | 2        | M    | -      | `go test ./...`, name gate, commit wave 1                                                                                                                                                                                                                  | 4       | T1   |
| M03        | 2        | M    | -      | `buildflow -s golangci-lint-auto-configure --fix`, then `buildflow -s golangci-lint --fix` (formatters), then per-package lint to produce the final file list                                                                                              | 12      | T2   |
| G05        | 3        | S    | G      | `glicko/glicko.go` and new `glicko/period.go`: move period, idle and expected-score code out                                                                                                                                                               | 12      | T4   |
| G06        | 3        | S    | G      | `glicko2/glicko2.go` and new `glicko2/period.go`                                                                                                                                                                                                           | 12      | T4   |
| G07        | 3        | S    | G      | `openskill/openskill.go` and new `openskill/predict.go`: predictions out, imports and comments restored                                                                                                                                                    | 12      | T4   |
| G08        | 3        | S    | G      | `trueskill/trueskill.go` and new `trueskill/validate.go`                                                                                                                                                                                                   | 12      | T4   |
| G09        | 4        | S    | G      | `trueskill/quality.go` and new `trueskill/matrix.go`: dense-matrix helpers out                                                                                                                                                                             | 12      | T4   |
| G10        | 4        | S    | G      | `ratingtest/conformance.go` and new `ratingtest/cases.go`                                                                                                                                                                                                  | 12      | T4   |
| G11        | 4        | S    | F      | `rating/table.go`: reject a system result of the wrong length with `ErrResultCount` instead of indexing it                                                                                                                                                 | 10      | T8   |
| M04        | 4        | M    | -      | Full test run, name gate, commit the splits                                                                                                                                                                                                                | 4       | T4   |
| L01        | 5        | S    | F      | `ratingtest/conformance.go` lint fixes                                                                                                                                                                                                                     | 12      | T5   |
| L02        | 5        | S    | F      | `ratingtest/cases.go` lint fixes                                                                                                                                                                                                                           | 12      | T5   |
| L03        | 5        | S    | F      | `ratingtest/recovery.go` lint fixes                                                                                                                                                                                                                        | 12      | T5   |
| L04        | 5        | S    | F      | `ratingtest/conformance_test.go` lint fixes                                                                                                                                                                                                                | 12      | T5   |
| L05        | 6        | S    | F      | `ratingtest/systems_test.go` lint fixes                                                                                                                                                                                                                    | 12      | T5   |
| L06        | 6        | S    | F      | `rating/rating.go` lint fixes                                                                                                                                                                                                                              | 12      | T5   |
| L07        | 6        | S    | F      | `rating/pairwise.go` lint fixes                                                                                                                                                                                                                            | 12      | T5   |
| L08        | 6        | S    | F      | `rating/erase.go` lint fixes                                                                                                                                                                                                                               | 8       | T5   |
| L09        | 7        | S    | F      | `rating/table.go` lint fixes                                                                                                                                                                                                                               | 12      | T5   |
| L10        | 7        | S    | F      | `rating/table_test.go` lint fixes                                                                                                                                                                                                                          | 12      | T5   |
| L11        | 7        | S    | F      | `rating/rating_test.go`, `pairwise_test.go`, `erase_test.go`, `testduel_test.go`, `example_test.go`: five short files, one prompt each (five dispatches in sequence as slots free)                                                                         | 6 each  | T5   |
| M05        | 8        | M    | -      | Re-lint core packages, commit wave A, re-measure the remaining file list                                                                                                                                                                                   | 8       | T5   |
| L12        | 8        | S    | F      | `elo/elo.go`                                                                                                                                                                                                                                               | 10      | T6   |
| L13        | 8        | S    | F      | `glicko/glicko.go`                                                                                                                                                                                                                                         | 12      | T6   |
| L14        | 8        | S    | F      | `glicko/period.go`                                                                                                                                                                                                                                         | 12      | T6   |
| L15        | 8        | S    | F      | `glicko2/glicko2.go`                                                                                                                                                                                                                                       | 12      | T6   |
| L16        | 9        | S    | F      | `glicko2/period.go`                                                                                                                                                                                                                                        | 12      | T6   |
| L17        | 9        | S    | F      | `glicko2/volatility.go`                                                                                                                                                                                                                                    | 6       | T6   |
| L18        | 9        | S    | F      | `trueskill/schedule.go`                                                                                                                                                                                                                                    | 12      | T6   |
| L19        | 9        | S    | F      | `trueskill/messages.go`                                                                                                                                                                                                                                    | 12      | T6   |
| L20        | 10       | S    | F      | `trueskill/trueskill.go`                                                                                                                                                                                                                                   | 12      | T6   |
| L21        | 10       | S    | F      | `trueskill/validate.go`                                                                                                                                                                                                                                    | 10      | T6   |
| L22        | 10       | S    | F      | `trueskill/quality.go`                                                                                                                                                                                                                                     | 12      | T6   |
| L23        | 10       | S    | F      | `trueskill/matrix.go`                                                                                                                                                                                                                                      | 12      | T6   |
| L24        | 11       | S    | F      | `trueskill/truncate.go` and `gaussian.go`: two short files, one prompt each                                                                                                                                                                                | 8 each  | T6   |
| L25        | 11       | S    | F      | `openskill/openskill.go`                                                                                                                                                                                                                                   | 12      | T6   |
| L26        | 11       | S    | F      | `openskill/predict.go`                                                                                                                                                                                                                                     | 12      | T6   |
| L27        | 11       | S    | F      | `openskill/common.go`                                                                                                                                                                                                                                      | 12      | T6   |
| L28        | 12       | S    | F      | `openskill/plackettluce.go`, `bradleyterryfull.go`, `bradleyterrypart.go`, `thurstonemostellerfull.go`, `thurstonemostellerpart.go`: five files, one prompt each                                                                                           | 10 each | T6   |
| M06        | 12       | M    | -      | Re-lint online packages, commit wave B                                                                                                                                                                                                                     | 8       | T6   |
| L29        | 13       | S    | F      | `bradleyterry/bradleyterry.go`                                                                                                                                                                                                                             | 12      | T7   |
| L30        | 13       | S    | F      | `plackettluce/plackettluce.go`                                                                                                                                                                                                                             | 12      | T7   |
| L31        | 13       | S    | F      | `davidson/davidson.go`                                                                                                                                                                                                                                     | 10      | T7   |
| L32        | 13       | S    | F      | `davidson/fit.go`                                                                                                                                                                                                                                          | 12      | T7   |
| L33        | 14       | S    | F      | Test files of the online systems: `elo_test`, `glicko/golden_test`, `glicko_test`, `glicko2/golden_test`, `glicko2_test`, `trueskill/golden_test`, `quality_test`, `trueskill_test`, `openskill/golden_test`, `openskill_test`: ten files, one prompt each | 12 each | T7   |
| L34        | 16       | S    | F      | Test files of the batch models and helpers: `bradleyterry_test`, `plackettluce_test`, `davidson_test`, `internal/mathx/mathx_test.go`: four files, one prompt each                                                                                         | 12 each | T7   |
| M07        | 16       | M    | -      | Full lint at zero findings, full test run, name gate, commit waves C                                                                                                                                                                                       | 10      | T7   |
| G12        | 17       | S    | F      | `rating/table_test.go`: case for `ErrResultCount`                                                                                                                                                                                                          | 8       | T8   |
| G13        | 17       | S    | F      | `glicko/period.go`: state the period contract in the `RatePeriod` comment                                                                                                                                                                                  | 6       | T8   |
| G14        | 17       | S    | F      | `internal/mathx/mathx.go`: document the inverse's limits                                                                                                                                                                                                   | 6       | T8   |
| G15        | 17       | S    | F      | `ratingtest/conformance_test.go`: positive and negative control for `WinPredictor`                                                                                                                                                                         | 12      | T8   |
| G16        | 18       | S    | F      | `elo/bench_test.go`                                                                                                                                                                                                                                        | 10      | T9   |
| G17        | 18       | S    | F      | `glicko2/bench_test.go`                                                                                                                                                                                                                                    | 10      | T9   |
| G18        | 18       | S    | F      | `trueskill/bench_test.go`                                                                                                                                                                                                                                  | 10      | T9   |
| G19        | 18       | S    | F      | `openskill/bench_test.go`                                                                                                                                                                                                                                  | 10      | T9   |
| G20        | 19       | S    | F      | `glicko/bench_test.go` and `rating/bench_test.go`: two files, one prompt each                                                                                                                                                                              | 10 each | T9   |
| G21        | 19       | S    | F      | `.github/workflows/ci.yml`: short fuzz job                                                                                                                                                                                                                 | 10      | T9   |
| G22        | 19       | S    | F      | `trueskill/trueskill_test.go`: comment on the 1e-5 three-side tolerance                                                                                                                                                                                    | 4       | T8   |
| G23        | 19       | S    | F      | `rating/README` snippet check: the README examples must equal the example tests (runs after README exists; see G33)                                                                                                                                        | 8       | T12  |
| G24        | 20       | S    | G      | Whole-History Rating: fetch the paper and a reference implementation into `~/.cache/go-rating/refs/whr`, execute it for vectors, write `NOTES.md`; ends with go or no-go                                                                                   | 12      | T10  |
| G25        | 21       | S    | G      | `whr/whr.go`: model, games, time steps, public API (only on go)                                                                                                                                                                                            | 12      | T10  |
| G26        | 21       | S    | G      | `whr/update.go`: the per-player iteration (only on go)                                                                                                                                                                                                     | 12      | T10  |
| G27        | 21       | S    | G      | `whr/whr_test.go`: vectors from the executed reference (only on go)                                                                                                                                                                                        | 12      | T10  |
| G28        | 21       | S    | F      | `.buildflow.yml`: resolve the `skip_steps` warning without letting the `go` directive move                                                                                                                                                                 | 6       | T16  |
| G29        | 22       | S    | G      | `flake.nix`: build, test, lint, format checks, dev shell, apps                                                                                                                                                                                             | 12      | T11  |
| G30        | 22       | S    | G      | `README.md`                                                                                                                                                                                                                                                | 12      | T12  |
| G31        | 22       | S    | G      | `AGENTS.md` with the Go-version line the CI trio check reads                                                                                                                                                                                               | 12      | T12  |
| G32        | 22       | S    | F      | `STACK.md`                                                                                                                                                                                                                                                 | 10      | T12  |
| M08        | 22       | M    | -      | `nix flake lock`, then `nix flake check`; record hashes                                                                                                                                                                                                    | 12      | T11  |
| G33        | 23       | S    | F      | `docs/DOMAIN_LANGUAGE.md`                                                                                                                                                                                                                                  | 10      | T12  |
| G34        | 23       | S    | F      | `docs/adr/0001-typed-skill-cores-and-erased-seam.md`                                                                                                                                                                                                       | 8       | T13  |
| G35        | 23       | S    | F      | `docs/adr/0002-zero-dependencies.md`                                                                                                                                                                                                                       | 6       | T13  |
| G36        | 23       | S    | F      | `docs/adr/0003-verified-algorithms-only.md`                                                                                                                                                                                                                | 6       | T13  |
| G37        | 24       | S    | G      | `FEATURES.md` with live verification snapshot                                                                                                                                                                                                              | 10      | T13  |
| G38        | 24       | S    | F      | `TODO_LIST.md`: harvest of the status report and this plan                                                                                                                                                                                                 | 8       | T13  |
| G39        | 24       | S    | F      | `ROADMAP.md`                                                                                                                                                                                                                                               | 8       | T13  |
| G40        | 24       | S    | F      | `CHANGELOG.md` with the 0.1.0 entry                                                                                                                                                                                                                        | 6       | T13  |
| M09        | 24       | M    | -      | `stack-drift-check.sh`, link check, name gate, commit docs                                                                                                                                                                                                 | 8       | T13  |
| G41        | 25       | S    | G      | Review, read-only: core, adapters, ledger, conformance suite                                                                                                                                                                                               | 12      | T14  |
| G42        | 25       | S    | G      | Review, read-only: the nine algorithm packages                                                                                                                                                                                                             | 12      | T14  |
| G43        | 25       | S    | G      | Triage, read-only: every BuildFlow heuristic warning classified as real or noise, with a reason per group                                                                                                                                                  | 12      | T15  |
| X01 to X08 | 26 to 27 | S    | F or G | Fix items from the two reviews: one file each, chosen when the reports arrive                                                                                                                                                                              | 12 each | T14  |
| G44        | 27       | S    | G      | `.buildflow.yml`: accepted-noise baseline with a written reason per group (after the manager learned the `buildflow baseline` commands)                                                                                                                    | 12      | T15  |
| M10        | 28       | M    | -      | `go test -race ./...`; coverage per package at least 80%                                                                                                                                                                                                   | 10      | T16  |
| M11        | 28       | M    | -      | `go mod tidy -diff`, `GOWORK=off go build ./...` and `go test`                                                                                                                                                                                             | 5       | T16  |
| M12        | 28       | M    | -      | `gh repo create LarsArtmann/go-rating --public` without pushing, add the remote                                                                                                                                                                            | 3       | T16  |
| M13        | 28       | M    | -      | Docs gates: run the docs-gates battery and fix what it names                                                                                                                                                                                               | 12      | T16  |
| M14        | 28       | M    | -      | Environmental warnings: run with `GOEXPERIMENT` unset; rebuild and reinstall the BuildFlow binary; vacuum its state DB only when no other BuildFlow process runs                                                                                           | 12      | T16  |
| M15        | 29       | M    | -      | The BuildFlow command from the owner ruling; fix or baseline until no error or warning line remains                                                                                                                                                        | 12      | T16  |
| G45        | 29       | S    | F      | `AGENTS.md`: lessons of this run (shared cache, quota windows, commit per wave)                                                                                                                                                                            | 10      | T17  |
| M16        | 29       | M    | -      | Execution log appended to both plans; name gate; commits with detailed messages                                                                                                                                                                            | 8       | T17  |
| M17        | 29       | M    | -      | `git push -u origin master`; `meta set --project go-rating`                                                                                                                                                                                                | 5       | T17  |
| M18        | 30       | M    | -      | Tag `v0.1.0` through the release skill, only after M15 is clean                                                                                                                                                                                            | 10      | T17  |
| M19        | 30       | M    | -      | Follow-up entry in the seeding platform's backlog (its own repository)                                                                                                                                                                                     | 5       | T17  |

119 items: 19 manager commands and 100 subagent items; eight of those (X01 to X08) are
reserved for review findings.

## 7. Execution graph

```mermaid
flowchart TD
    M01[M01 commit green work] --> W1

    subgraph W1[Wave 1]
        G01[G01 systems test] --> M02[M02 commit]
        G02[G02 lint config seed] --> M03[M03 auto-configure and auto-fix]
        G03[G03 Any alias]
        G04[G04 CI policy]
    end

    W1 --> W3

    subgraph W3[Waves 3 and 4: splits]
        G05[G05 glicko split] & G06[G06 glicko2 split] & G07[G07 openskill split] & G08[G08 trueskill split]
        G09[G09 quality split] & G10[G10 conformance split] & G11[G11 table guard] --> M04[M04 commit]
    end

    W3 --> LINT

    subgraph LINT[Waves 5 to 16: lint, four files at a time]
        LA[Wave A core and test suite] --> M05 --> LB[Wave B online systems] --> M06 --> LC[Wave C batch models and tests] --> M07[M07 zero findings, commit]
    end

    LINT --> POL

    subgraph POL[Waves 17 to 19: robustness, benchmarks, fuzz]
        G12[G12 to G15] & G16[G16 to G22]
    end

    POL --> WHR

    subgraph WHR[Waves 20 and 21]
        G24[G24 WHR reference and vectors] -.->|go| G25[G25 whr.go] --> G26[G26 update.go] --> G27[G27 whr test]
        G24 -.->|no-go| ROADMAP[ROADMAP row]
    end

    WHR --> DOCS

    subgraph DOCS[Waves 22 to 24]
        G29[G29 flake.nix] --> M08[M08 lock and check]
        G30[G30 README] & G31[G31 AGENTS] & G32[G32 STACK] --> G33[G33 to G40 domain language, ADRs, inventory] --> M09[M09 drift check, commit]
    end

    DOCS --> REV

    subgraph REV[Waves 25 to 27]
        G41[G41 review core] & G42[G42 review algorithms] --> X[X01 to X08 fixes]
        G43[G43 triage warnings] --> G44[G44 accepted-noise baseline]
    end

    REV --> GATES

    subgraph GATES[Waves 28 and 29]
        M10[M10 race and coverage] --> M11[M11 tidy] --> M12[M12 public repo and remote] --> M13[M13 docs gates] --> M14[M14 environment] --> M15[M15 BuildFlow clean] --> G45[G45 lessons] --> M16[M16 log and commits]
    end

    GATES --> SHIP

    subgraph SHIP[Wave 30]
        M17[M17 push and meta] --> M18[M18 tag v0.1.0] --> M19[M19 follow-up elsewhere]
    end
```

## 8. Work orders

**Dispatch preamble (every prompt).** Repository path, the one file, the conventions of
the first plan (section 1.3), the private build cache
(`GOCACHE=$HOME/.cache/go-rating/go-build`), never `go clean`, never `git stash`, the
exact verification command, a five-line report.

**Lint items (L01 to L34).** Each prompt names one file and gives the verification command
`golangci-lint run ./<package>/...` plus `go test ./<package>/ -count=1`. The writer fixes
every finding in that file only: adds `t.Parallel()` to tests and subtests, restores the
blank-line rules, lengthens names, sets every struct field, adds `t.Helper()` to helpers,
names magic numbers, wraps foreign errors, replaces dynamic errors with sentinels, and uses
a `//nolint:<linter> // reason` comment only where the finding is a deliberate design
(such as an interface returned from a constructor), never to silence a real problem.
Test behaviour must not change: a test that fails after the fix is reported, not adapted.

**R1. Real lint findings to expect.** `ireturn` on `Pairwise`, `Erase`, `New` and the
model constructors (documented, keep with a reason); `wrapcheck` in `Pairwise` and the
algorithms (wrap with the package's context); `mnd` in the numeric packages (name the
constants); `err113` where a function builds `errors.New` (make it a sentinel);
`gochecknoglobals` on test tables (move them into the test function or document why a
read-only table is package level); `unused` for the dead `btpGamma` helper (delete).

**R2. CI workflow policy.** Run `buildflow -s cue-vet --format finding` to get the exact
policy text, then change `.github/workflows/ci.yml` to satisfy it; the sibling workflow is
the reference for what passes.

**R3. Erased seam.** `type Any = System[Skill]` in `rating/erase.go`; `Erase` keeps its
signature and returns the same value; `rating/erase_test.go` must pass unchanged.

**R4. Splits.** Each split keeps every exported identifier, every unexported name that a
test uses, and the package's behaviour; the new file takes the functionally coherent part
(period logic, predictions, validation, matrix algebra, the conformance cases); both files
end under 300 lines with normal import grouping and unwrapped doc comments; the package's
tests pass unchanged.

**R5. Table guard.** After the system returns, `Record` and `RecordTeams` compare the
number of results with the number of sides and return an error wrapping the new sentinel
`ErrResultCount = errors.New("rating: the system returned a different number of skills")`
before writing anything.

**R6. Benchmarks.** One file per package with `BenchmarkRate` on two and on three
newcomers and `BenchmarkRateTeams` where teams exist; standard testing package only.

**R7. Whole-History Rating.** G24 fetches the paper (Coulom 2008) and a reference
implementation (the C++ or Ruby one), builds or installs it under
`~/.cache/go-rating/refs/whr`, produces vectors for a small history (three players over
several days, with the advantage parameter and without) and records the model equations and
the update loop in `NOTES.md`. The decision rule: implement when at least two vectors come
from an executed reference; otherwise write the roadmap row and stop.

**R8. `flake.nix`.** Model it on `/home/lars/projects/go-branded-id/flake.nix` with one
module and no vendor hash: checks for build and test with `GOWORK=off`, a lint check with
golangci-lint, a treefmt format check (gofumpt, goimports, golines, nixfmt), a dev shell,
and apps `test`, `test-race`, `build`, `vet`, `lint`, `coverage`. The Go package is
`pkgs.go_1_27` through `buildGoModule.override`.

**R9. Documentation.** `README.md` is the sales page: what it is, the algorithm table
(package, model, verified by), quick start copied from the example tests, the conformance
suite, the zero-dependency statement, license. `AGENTS.md` holds commands, layout, rules
and gotchas and the line `**Go version:** 1.27`. `STACK.md` follows the stack-selection
template: profile, chosen foundation (none but the standard library and the fleet tools),
deliberately excluded (`gopter`, `cockroachdb/errors`, `samber/lo`, gopter's replacement
`testing/quick`), wiring order. `FEATURES.md` follows the sibling's honest-inventory
format with a live verification snapshot. `TODO_LIST.md` harvests the status report and
this plan; `ROADMAP.md` carries TrueSkill 2, Elo-MMR, presets, the website and whatever G24
declines.

**R10. Accepted-noise baseline.** The manager first runs `buildflow baseline --help` and
records the commands in the execution log. G44 then adds entries only for groups the
triage (G43) classified as noise, each with a one-line reason: the deliberate duplication
across the self-contained batch models, the zero-dependency refusal of `samber/lo`
suggestions, index accesses that are guarded by construction. A real finding is never
baselined.

## 9. Risks

| Risk                                                          | Mitigation                                                                                                                                                                      |
| ------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Lint fixes change behaviour                                   | every lint item runs the package tests; a failing test is reported, never adapted                                                                                               |
| Quota exhausts again mid-wave                                 | commit after every wave (M02, M04, M05, M06, M07, M09, M16); no wave leaves a broken file committed                                                                             |
| Zero BuildFlow warnings needs changes outside this repository | M14 is listed as such; if the BuildFlow rebuild or the state-DB vacuum cannot be done safely, it is reported as the one remaining environmental warning instead of being forced |
| A heuristic warning is real                                   | triage before baseline (G43 before G44)                                                                                                                                         |
| Whole-History Rating cannot be verified                       | G24 ends in go or no-go; no-go means roadmap, never unverified code                                                                                                             |
| Public push before the gates are green                        | the push is wave 30, after M15                                                                                                                                                  |
