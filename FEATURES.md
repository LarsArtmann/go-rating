# Features

> Honest inventory of what this project does, by status. Every row was written from the code, not from the plans, and names the file or the test that proves its status. Updated as features ship, change or break.

## Status legend

Every label answers one question: does working code exist, and if not, why not?

| Status                 | Meaning                                                                                           |
| ---------------------- | ------------------------------------------------------------------------------------------------- |
| `FULLY_FUNCTIONAL`     | Code present and working; exercised by the tests.                                                 |
| `PARTIALLY_FUNCTIONAL` | Ships but has known gaps, edge-case bugs or missing pieces.                                       |
| `BROKEN`               | Code exists but fails. Zero `BROKEN` rows is itself information about the project's health.       |
| `DISABLED`             | Code exists but its execution is switched off from outside; an unblock, not a fix, flips the row. |
| `PLANNED`              | No code yet; genuinely next on the build path.                                                    |

## Core contract

The `rating` package defines what every system implements. A concrete system supplies only its skill type and its update rule.

| Feature                                                                                                         | Status             | Evidence                                                           | Notes                                                                                        |
| --------------------------------------------------------------------------------------------------------------- | ------------------ | ------------------------------------------------------------------ | -------------------------------------------------------------------------------------------- |
| Skill values and outcomes: `Skill`, `Score`, `Uncertain`, `Uncertainty`, `Outcome` with `Points` and `Opposite` | `FULLY_FUNCTIONAL` | `rating/rating.go`; `rating/rating_test.go`                        | Every algorithm owns its concrete skill type, so a wrong skill type is a compile-time error. |
| Match description and validation: `Match`, `Tie`, `CheckMatch` and the sentinel errors                          | `FULLY_FUNCTIONAL` | `rating/rating.go`; `rating/rating_test.go`                        | Ranks per side, weights per member; a nil field is a documented default.                     |
| Ranking helpers `Conservative` and `Confidence`                                                                 | `FULLY_FUNCTIONAL` | `rating/rating.go`; `rating/rating_test.go`                        | The pessimistic ranking key and a newcomer-relative confidence.                              |
| The interfaces `System`, `Duel`, `TeamSystem`, `Predictor` and `WinPredictor`                                   | `FULLY_FUNCTIONAL` | `rating/system.go`; exercised by every system through `ratingtest` | Abilities beyond `System` are optional interfaces a system may satisfy.                      |

## Adapters and ledger

| Feature                                                                         | Status             | Evidence                                                                | Notes                                                                                                                                                           |
| ------------------------------------------------------------------------------- | ------------------ | ----------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Pairwise`: a two-sided `Duel` as a `System` for any number of sides            | `FULLY_FUNCTIONAL` | `rating/pairwise.go`; `rating/pairwise_test.go`                         | One duel per ordered pair of sides in rank order; full participation only.                                                                                      |
| Type erasure: `Any` and `Erase`                                                 | `FULLY_FUNCTIONAL` | `rating/erase.go`; `rating/erase_test.go`                               | For a system chosen at runtime; a wrongly typed skill is rejected with `ErrSkillType`.                                                                          |
| Keyed `Table`: `Record`, `RecordTeams`, `Restore`, `Standings`                  | `FULLY_FUNCTIONAL` | `rating/table.go`; `rating/table_test.go`; `rating/table_teams_test.go` | Returns the prior `Snapshot`, so a recording can be undone exactly. A competitor that returns after a restore keeps its first-seen position and is listed once. |
| Ledger guard: a wrong result count returns `ErrResultCount` and changes nothing | `FULLY_FUNCTIONAL` | `rating/table_teams_test.go`                                            | A system that returns too few or too many skills used to panic the caller.                                                                                      |

## Online systems

Online systems update skills match by match. Every one passes the conformance suite and the recovery simulation through `ratingtest/systems_test.go`.

| Feature                                                                                                  | Status             | Evidence                                                                                                                 | Notes                                                                                                                                                 |
| -------------------------------------------------------------------------------------------------------- | ------------------ | ------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Elo with the `K`, `Initial` and `HomeAdvantage` options                                                  | `FULLY_FUNCTIONAL` | `elo/elo.go`; closed-form values in `elo/elo_test.go`                                                                    | Duel, many-sided `Rate` and `ExpectedScore`.                                                                                                          |
| Glicko with rating periods, `Idle` and the `C` and `Initial` options                                     | `FULLY_FUNCTIONAL` | `glicko/glicko.go`; `glicko/period.go`; `glicko/golden_test.go`                                                          | Verified against the worked example of the 1999 paper and an independent recomputation.                                                               |
| Glicko-2 with rating periods, volatility, `Idle` and the `Tau` and `Initial` options                     | `FULLY_FUNCTIONAL` | `glicko2/glicko2.go`; `glicko2/period.go`; `glicko2/golden_test.go`                                                      | Verified against the worked example of the 2012 paper.                                                                                                |
| TrueSkill as a factor graph: teams, ties, partial participation, `Quality`, `Expose` and the predictions | `FULLY_FUNCTIONAL` | `trueskill/trueskill.go`; `trueskill/golden_rate_test.go`; `trueskill/golden_teams_test.go`; `trueskill/quality_test.go` | Verified against the published cases of the reference suite, including the Microsoft paper's example. The expected score covers two competitors only. |
| OpenSkill: the five Weng-Lin models with `PredictWin`, `PredictDraw` and `Ordinal`                       | `FULLY_FUNCTIONAL` | `openskill/openskill.go`; `openskill/golden_test.go`; `openskill/golden_pairwise_test.go`; `openskill/window_test.go`    | Matches the pinned reference run at 17 significant digits. The draw margin and the pairing window are the reference's fixed constants, not options.   |

## Batch models

Batch models fit every skill at once from a `Dataset`. None of them is a `System`.

| Feature                                                                                                             | Status             | Evidence                                                                                                                   | Notes                                                                                                        |
| ------------------------------------------------------------------------------------------------------------------- | ------------------ | -------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| Bradley-Terry with `Add`, `Fit`, `LogLikelihood`, `WinProbability` and `Elo`                                        | `FULLY_FUNCTIONAL` | `bradleyterry/bradleyterry.go`; `bradleyterry/fit.go`; `bradleyterry/bradleyterry_test.go`; `bradleyterry/maximum_test.go` | Checked by its closed form, a log-likelihood that never falls and agreement with an independent optimizer.   |
| Plackett-Luce with `AddRanking` for full and partial rankings                                                       | `FULLY_FUNCTIONAL` | `plackettluce/plackettluce.go`; `plackettluce/fit.go`; `plackettluce/plackettluce_test.go`; `plackettluce/maximum_test.go` | Checked the same three ways.                                                                                 |
| Davidson with `AddTie` and one tie parameter per fit                                                                | `FULLY_FUNCTIONAL` | `davidson/davidson.go`; `davidson/fit.go`; `davidson/converge.go`; `davidson/davidson_test.go`; `davidson/maximum_test.go` | A safeguarded fixed-point iteration; checked the same three ways.                                            |
| Whole-History Rating with `AddGame`, the `Drift`, `Iterations` and `PriorWins` options and `Ratings` per played day | `FULLY_FUNCTIONAL` | `whr/whr.go`; `whr/update.go`; `whr/golden_test.go`; `whr/whr_test.go`; `whr/properties_test.go`                           | Verified against the author's C++ implementation, executed for a history of four players over fourteen days. |

## Verification

| Feature                                                                           | Status                 | Evidence                                                                                                    | Notes                                                                                                                                |
| --------------------------------------------------------------------------------- | ---------------------- | ----------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Conformance suite `ratingtest.Assert` with `Sides`, `SideAdvantage` and `Collect` | `FULLY_FUNCTIONAL`     | `ratingtest/conformance.go`; `ratingtest/cases.go`; `ratingtest/conformance_test.go`                        | Nine cases; proven to reject broken systems by its negative controls.                                                                |
| Order-recovery simulation `ratingtest.Recovery`                                   | `FULLY_FUNCTIONAL`     | `ratingtest/recovery.go`; `ratingtest/systems_test.go`                                                      | 3200 matches between 16 competitors of known strength; proven to reject a system that learns nothing and one that rewards the loser. |
| Fuzz targets for Glicko, Glicko-2, TrueSkill and OpenSkill                        | `FULLY_FUNCTIONAL`     | `glicko/glicko_test.go`; `glicko2/glicko2_test.go`; `trueskill/trueskill_test.go`; `openskill/fuzz_test.go` | NaN, infinities and extreme values must give an error or a finite result, never a panic.                                             |
| Runnable examples with asserted output                                            | `FULLY_FUNCTIONAL`     | `rating/example_test.go` and one `Example` in eight algorithm packages                                      | The README copies its code from them.                                                                                                |
| `WinPredictor` control for the conformance suite                                  | `PARTIALLY_FUNCTIONAL` | The case runs in `ratingtest/cases.go`; `ratingtest/conformance_test.go` has no control for it              | No test proves that a wrong probability is reported; `TODO_LIST.md` T10.                                                             |

## Code budgets and quality gates

| Feature                                               | Status                 | Evidence                                                                                                             | Notes                                                                              |
| ----------------------------------------------------- | ---------------------- | -------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| Zero lint findings under the fleet configuration      | `PARTIALLY_FUNCTIONAL` | `golangci-lint run ./...` on 2026-12-07 still reported findings in `openskill` and in the test files of `ratingtest` | `TODO_LIST.md` T02.                                                                |
| File-size budget: every Go file under 300 lines       | `FULLY_FUNCTIONAL`     | Measured 2026-12-07: no file over 300 lines                                                                          | BuildFlow's own check stops at 350 lines, so the project rule is the stricter one. |
| Function-length budget: every function under 30 lines | `PARTIALLY_FUNCTIONAL` | Measured 2026-12-07 with `go/parser`: 56 functions over 30 lines, four of them in production code                    | No gate enforces the rule; `TODO_LIST.md` T16.                                     |
| Benchmarks per system                                 | `PLANNED`              | No `Benchmark` function exists                                                                                       | `TODO_LIST.md` T15.                                                                |
| A short fuzz job in CI                                | `PLANNED`              | `.github/workflows/ci.yml` has no fuzz step                                                                          | `TODO_LIST.md` T14.                                                                |

## Build, CI and release

| Feature                                                  | Status                 | Evidence                                                                        | Notes                                                                                                                                           |
| -------------------------------------------------------- | ---------------------- | ------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| Lint configuration `.golangci.yml`                       | `FULLY_FUNCTIONAL`     | Seeded from the fleet standard and completed by BuildFlow's auto-configure      | The `go:` line moves with `go.mod` and `AGENTS.md`.                                                                                             |
| BuildFlow configuration `.buildflow.yml`                 | `FULLY_FUNCTIONAL`     | Skips the dependency-update step because the module has none                    | The skip is unscoped, which BuildFlow's preflight warns about; `TODO_LIST.md` T17.                                                              |
| CI workflow and Dependabot                               | `DISABLED`             | `.github/workflows/ci.yml`; `.github/dependabot.yml`                            | Written but never executed: the repository has no remote yet, so its first run may still need fixes.                                            |
| Hermetic Nix flake build and checks                      | `PLANNED`              | No `flake.nix` exists                                                           | A fleet requirement; `TODO_LIST.md` T01.                                                                                                        |
| BuildFlow quality gate with no error and no warning line | `PARTIALLY_FUNCTIONAL` | `buildflow --dry-run --format finding` on 2026-12-06: 5 errors and 377 warnings | `TODO_LIST.md` T03.                                                                                                                             |
| Public module release, the `v0.1.0` tag                  | `DISABLED`             | No tag and no remote exist                                                      | Switched off by the owner's ruling: the tag waits until the finishing plan is done and the BuildFlow gate is clean. `TODO_LIST.md` T06 and T07. |

## Documentation

| Feature                                                                                | Status             | Evidence                                                                                                                                  | Notes                                                                                              |
| -------------------------------------------------------------------------------------- | ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `README.md`: what it is, the algorithm table, a quick start and the verification story | `FULLY_FUNCTIONAL` | `README.md`                                                                                                                               | Its code is copied from the runnable examples.                                                     |
| `docs/DOMAIN_LANGUAGE.md`: the glossary of every term the code speaks                  | `FULLY_FUNCTIONAL` | `docs/DOMAIN_LANGUAGE.md`                                                                                                                 | Re-verified against the declarations of the packages on 2026-12-15.                                |
| `AGENTS.md`, `STACK.md`, `CONTRIBUTING.md` and `SECURITY.md`                           | `FULLY_FUNCTIONAL` | The four files in the repository root                                                                                                     | `STACK.md` passes the stack drift check.                                                           |
| Decision records                                                                       | `FULLY_FUNCTIONAL` | `docs/adr/0001-typed-skill-cores-and-the-erased-seam.md` to `docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md` | Five records. The fifth, rejections at the boundary and shared helpers, was written on 2026-12-15. |
| `FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md` and `CHANGELOG.md`                         | `FULLY_FUNCTIONAL` | The four files in the repository root                                                                                                     | Harvested from the status report and both plans on 2026-12-07.                                     |

## Verification snapshot

Measured on 2026-12-15 with `go test ./... -race -count=1 -cover`: every package passes under the race detector, and coverage lies between 86.6% and 100%. `go vet ./...`, `gofmt -l .`, `go mod tidy -diff` and `GOWORK=off go build ./...` were clean.

| Package                 | Coverage | Conformance                  | Expected values from                                                |
| ----------------------- | -------- | ---------------------------- | ------------------------------------------------------------------- |
| `internal/mathx`        | 100.0%   | not a system                 | published high-precision values of the normal distribution          |
| `internal/duel`         | 100.0%   | not a system                 | the duel and `RatePairwise` tests                                   |
| `internal/errorcontext` | 100.0%   | not a system                 | tests of `Of`, `In` and `Count`                                     |
| `internal/fit`          | 98.5%    | not a system                 | the fit and roster tests                                            |
| `internal/errcontract`  | 96.0%    | not a system                 | contract, path and source tests                                     |
| `rating`                | 96.7%    | not a system                 | unit tests and runnable examples                                    |
| `ratingtest`            | 86.6%    | not a system                 | negative controls for `Assert` and `Recovery`                       |
| `elo`                   | 96.2%    | `Assert` and `Recovery` pass | closed-form values                                                  |
| `glicko`                | 95.5%    | `Assert` and `Recovery` pass | Glickman's 1999 worked example and an independent recomputation     |
| `glicko2`               | 94.6%    | `Assert` and `Recovery` pass | Glickman's 2012 worked example                                      |
| `trueskill`             | 95.1%    | `Assert` and `Recovery` pass | the published cases and quality values of the reference suite       |
| `openskill`             | 92.9%    | `Assert` and `Recovery` pass | the pinned reference run at 17 significant digits                   |
| `bradleyterry`          | 96.6%    | not a system                 | closed form, a monotone log-likelihood and an independent optimizer |
| `plackettluce`          | 97.7%    | not a system                 | closed form, a monotone log-likelihood and an independent optimizer |
| `davidson`              | 97.6%    | not a system                 | closed form, a monotone log-likelihood and an independent optimizer |
| `whr`                   | 98.5%    | not a system                 | the author's C++ implementation, executed on this machine           |
