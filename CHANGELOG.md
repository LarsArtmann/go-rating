# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `bradleyterry`, `plackettluce` and `davidson`: a `BenchmarkFit` over a dataset of one comparison between every two of twenty competitors, a fifth of the rounds as ties for Davidson.
- `openskill`: `BenchmarkRateTeams_EveryModel`, one sub-benchmark per Weng-Lin model on the same four-side match.

### Changed
- TODO_LIST purge (2026-12-27): T06 — closed: closed on the record 2026-12-27: the `trueskill` name was ruled on 2026-12-26 (kept, with a trademark note in the package comment), and the first release was tagged on `3ecff4d` without the seeding-name search, which no session can run until the owner names the platform (ruling under Open questions in `ROADMAP.md`)
- TODO_LIST purge (2026-12-27): T07 — closed: done: `v0.1.0` is an annotated tag on `3ecff4d`, pushed on 2026-12-27; CI run 52033513048 on that commit is green with its nine fuzz jobs, the proxy serves the version and a clean `go get` builds and runs, pkg.go.dev renders `type Game = duel.Game[Skill]` of `glicko2` with its doc comment, and the GitHub release is a pre-release
- TODO_LIST purge (2026-12-27): T93 — closed: filed 2026-12-27 as `Artmann-Technologies/docs-gates#23`, after a check of `internal/docsannotate/items.go` at `0893fc4` and a repro with the installed binary: the number-cell verdict row is merged into the open row above and its path is reported
- TODO_LIST purge (2026-12-27): T125 — closed: filed 2026-12-27 as `Artmann-Technologies/docs-gates#22`, after a check of `internal/docspurge/docspurge_collect.go` at `0893fc4` and a repro with the installed binary: an OPEN row whose evidence cell quotes the marker is refused
- TODO_LIST purge (2026-12-27): T129 — closed: filed 2026-12-27 on `Artmann-Technologies/docs-gates#24`: the purge never replays the removal of a row, so an item the removed words carried comes back as unharvested (the stale-arrow symptom is the issue body, the resurfacing one its comment)
- TODO_LIST purge (2026-12-27): T145 — done 2026-12-27: 45 rows struck with verdicts and five routed, the report of 2026-12-08 13:58 archived with its banner and its manifest row; fifteen live reports remain
- TODO_LIST purge (2026-12-27): T101 — done 2026-12-27: both archived reports of 2026-12-07 pass check-rows --strict and bare-rows, and the items of the reports of 12-09 12:37 and 15:56 that named this row are struck
- TODO_LIST purge (2026-12-27): T135 — done 2026-12-27: seventeen rows of the f table struck with verdicts, row 15 routed to ROADMAP.md, and the Snapshot table marked as a facts table
- TODO_LIST purge (2026-12-27): T143 — done 2026-12-27: the three rules are in AGENTS.md
- TODO_LIST purge (2026-12-27): T146 — done 2026-12-27: the four draft bodies are in the trash
- TODO_LIST purge (2026-12-27): T150 — added 2026-12-27: BenchmarkFit in bradleyterry, plackettluce and davidson and BenchmarkRateTeams_EveryModel in openskill; lint, erraudit and the function budget pass
- TODO_LIST purge (2026-12-27): T142 — the four design notes of the release plan are written: the documentation website and the scores and balance of OpenSkill on 2026-12-27 at 05:00 and 04:40, the TrueSkill 2 and the Elo-MMR research at 19:15 and 19:51; their rulings are the rows T151 to T154
- TODO_LIST purge (2026-12-27): T67 — closed without a filing: four of the five notes are obsolete or false at the heads of the repositories of 2026-12-27, and the fifth has no lint template to point at
- TODO_LIST purge (2026-12-27): T89 — the version probe is the open issue `LarsArtmann/BuildFlow#141`, the cache key of `nix-flake-check` the open issue `#131` with a new comment, and the never-purged `file_hash_memo` table the new issue `#152`; the state database is purged after 90 days

- TODO_LIST purge (2026-12-28): T156 — done 2026-12-28: twenty checks in fourteen test files call mathx.Finite; lint, vet and the tests pass

- TODO_LIST purge (2026-12-28): T155 — done 2026-12-28: the reports of 2026-12-09 02:54, 2026-12-25 15:53 and 2026-12-25 10:10 are annotated, strict-complete and archived; 12 reports are live and the cadence gate is healthy

### Fixed

- Nothing yet.

## [0.1.0] - 2026-12-27

First release: nine rating systems behind one contract, each one verified against published numbers or an executed reference implementation. The online systems are Elo, Glicko, Glicko-2, TrueSkill and the five Weng-Lin models of OpenSkill; the batch models are Bradley-Terry, Plackett-Luce, Davidson and Whole-History Rating. The code of 2026-12-26 is the contract of this release. Before 1.0 the API may change between minor versions.

### Added

- `rating`: the contract every rating system implements. A `Skill` and its `Score`, an `Uncertain` skill's `Uncertainty`, an `Outcome` with `Points` and `Opposite`, a `Match` with `Tie` and `CheckMatch`, the `Conservative` score and the `Confidence` helper, sentinel errors, and the `System`, `Duel`, `TeamSystem`, `Predictor` and `WinPredictor` interfaces.
- `rating`: the `Pairwise` adapter, which turns a two-sided `Duel` into a `System` for matches with any number of sides.
- `rating`: type erasure for systems chosen at runtime, `Any` and `Erase`, which rejects a wrongly typed skill with `ErrSkillType` before the wrapped system runs.
- `rating`: `ErrNilSystem`, one rule for an adapter whose system is nil or a nil pointer: `Rate` of `Pairwise` and of `Erase`, `RateSingles` and `Record` and `RecordTeams` of a `Table` return an error wrapping it instead of a panic, and a method without an error answers the zero value, so `Newcomer` of `Pairwise` is the zero skill, `Newcomer` of `Erase` is nil and `Skill` of a `Table` without a system is the zero skill for an unknown competitor. The zero value of `Table` is ready: it stores skills without a constructor; only the nil pointer panics.
- `rating`: the keyed `Table`. It records matches with `Record` and `RecordTeams`, returns the prior `Snapshot` of every competitor, undoes a recording with `Restore`, and ranks the competitors with `Standings`.
- `rating`: `ErrInvalidKey`, the rejection of a competitor key that does not compare equal to itself, such as a NaN float: `Set`, `Record` and `RecordTeams` return an error wrapping it before anything changes in the table, because no table could find such a key again. `Set` returns an error for it.
- `internal/matchranks`: `InputRanks` and `RankOrder`, the ranks of a match whose finishing order is its input order and the side indices in rank order. They live in `internal/matchranks` and are not part of the public API; the pairwise adapter, TrueSkill, OpenSkill and the `Recovery` simulation of `ratingtest` share them.
- `ratingtest`: the conformance suite `Assert`, with the `Sides`, `SideAdvantage` and `Collect` options, and the order-recovery simulation `Recovery`.
- `elo`: the classic Elo system with the `K`, `Initial` and `HomeAdvantage` options, verified against closed-form values.
- `glicko`: Glickman's original Glicko system with rating periods and inactivity and the `C` and `Initial` options, verified against the worked example of the 1999 paper.
- `glicko2`: the Glicko-2 system with rating periods, inactivity and volatility and the `Tau` and `Initial` options, verified against the worked example of the 2012 paper.
- `trueskill`: Microsoft's TrueSkill as a factor graph with teams, ties and partial participation. It rates matches and teams, returns the match `Quality` and the conservative `Expose` value, and predicts the win probability, the draw probability and the expected score of two competitors. Verified against the reference test suite, including the example of the Microsoft paper.
- `openskill`: the five Weng-Lin models with team rating, the `PredictWin` and `PredictDraw` forecasts, the conservative `Ordinal` key, and the `Mu`, `Sigma`, `Beta`, `Tau` and `Kappa` options. The rating and prediction values match the reference implementation's data.
- `bradleyterry`, `plackettluce` and `davidson`: the batch models. Each fits every ability at once over a `Dataset` with `Tolerance` and `MaxIterations` options, reports the `LogLikelihood`, predicts a `WinProbability` and converts an ability to the Elo scale. Plackett-Luce records rankings with `AddRanking`; Davidson records ties with `AddTie` and returns one tie parameter.
- `whr`: Whole-History Rating, fitted over a whole history with the `Drift`, `Iterations` and `PriorWins` options. `Ratings` returns one rating per competitor and played day, interpolates between two played days and reports the log-likelihood. Verified against the author's reference implementation.
- Fuzz targets for `glicko`, `glicko2`, `trueskill` and `openskill`.
- Runnable examples for `rating` and for eight algorithm packages.
- The project files: the CI workflow, Dependabot, the lint configuration, `CONTRIBUTING.md`, `SECURITY.md`, `STACK.md`, `AGENTS.md`, the domain language, the first two decision records, `README.md`, `FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md` and this changelog.

- The third decision record, `docs/adr/0003-verified-algorithms-only.md`: an algorithm ships only with expected values from a published source or an executed reference implementation.
- `ratingtest`: the controls of the `WinPredictor` case of `Assert`. A system whose win probability is capped, whose favourite is reversed or whose draw probability depends on the side makes the case report a violation.
- `glicko` and `glicko2`: `Game`, one game of a rating period as the opponent's skill and the player's outcome.
- `rating`: `RateSingles`, the adapter that rates a match of single competitors through a `TeamSystem`, each side as a one-member team; `trueskill.Rate` and `openskill.Rate` are it.
- `ratingtest`: `TestSystems_ZeroValue` in `ratingtest/systems_test.go` lists the zero value of every shipped system next to the system and checks its rejection.
- The fifth decision record, `docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md`: a dataset rejects a self-comparison when it is recorded, the zero value of a system is rejected, one shared first-seen roster, `rating.RateSingles`.
- The fourth decision record, `docs/adr/0004-coded-errors-and-first-party-dependencies.md`: every error is a coded error of go-error-family, and a first-party dependency is allowed when it carries a concrete need.
- `errorfamily` sentinels in the ten packages: each package declares its errors as coded sentinels with an error code of the package and a condition, for example `elo.invalid_option` and `whr.self_game`, rejections, and `rating.skill_type`, `rating.nil_system`, `rating.not_team_system` and `rating.result_count`, orchestrations.
- The message tables: every package with sentinels has an `errors_test.go` whose `TestMessages` pins the exact message of every error path: ten files with 141 rows in all, the 27 rows of `rating` split between `errors_test.go` and `errors_table_test.go` to stay under the line budget.
- `internal/errorcontext`: `Of` states what is wrong in place of the generic message of a sentinel, `In` names the place where an error arose, `Count` forms the plural of a noun that takes an s, `Plural` the plural of one given in both forms as a `Noun`, whose fields `One` and `Many` are named at every call site so the two forms cannot be swapped by position, as `Plural(2, Noun{One: "entry", Many: "entries"})`, and `NilOption` builds the error for a nil option; `Of`, `In` and `NilOption` keep the family and the code of the error they build on, and `fit.Configure` rejects a nil option with `NilOption`.
- Benchmarks: one `bench_test.go` per system, `rating`, `elo`, `glicko`, `glicko2`, `trueskill`, `openskill` and `whr`, twenty benchmarks beside the two of `internal/errorcontext`, each with `ReportAllocs` and `b.Loop` and without package-level state.
- The contract tests in `internal/errcontract`: `Assert` checks a package's sentinels and `AssertPaths` its message table, `TestEverySentinelDeclarationKeepsTheContract` parses the sentinel declarations of the module and `TestEveryErrorCallKeepsItsShape` scans every production error call, with the controls `TestViolations`, `TestPathViolations`, `TestAssertPassesAFakeSentinel`, `TestAssertPathsPassAFakePath` and `TestSourceScanControls`.
- `whr`: `ErrInvalidKey`, the rejection of a competitor key that does not compare equal to itself, such as a NaN float in a `Dataset[float64]`: `AddGame` returns an error wrapping it before anything is recorded, because no dataset could count such a key again. The day is checked first, then the self game, then the winner, then the loser.
- `bradleyterry`, `davidson` and `plackettluce`: `ErrInvalidKey`, the rejection of a competitor key that does not compare equal to itself, such as a NaN float in a `Dataset[float64]`: `Add`, `AddTie` and `AddRanking` return an error that wraps it before anything is recorded, because no dataset can find such a key again. The self-comparison, or a too short or repeated ranking, is checked first, then the winner, the loser, the first and the second competitor of a tie, then each competitor of a ranking in order, counted from one.
- `elo`: `ErrOverflow`, the rejection of an update that overflowed for the given skills: `Duel` returns it, with two zero skills, when a posterior rating is not finite, as `openskill` returns its `ErrOverflow`.
- `internal/fit`: `SelfEqual`, the shared check behind it: a key that does not compare equal to itself, such as a NaN float or a struct holding one, never finds its entry in a map.
- The sixth decision record, `docs/adr/0006-one-module-and-policed-packages.md`: the module stays one `go.mod`, because no second module passes the five gates of the go-modularize skill, and two tests hold the boundaries of its packages.
- `internal/architecture`: the boundary tests. `TestImportsRunDownward` allows a production import only when the layer table names it, and every allowance of the table runs downward, `TestEveryPackageDeclaresItsLayer` fails for a directory with production code that no layer names, and `TestPublicSurfaceMatchesOracle` compares every exported declaration of the eleven public packages, 291 lines in three oracle files, with the tree, and names every line to paste for a public package that no oracle names; `TestPackageHoldsNoProductionCode` keeps the package itself free of production code; each rule has a planted control, and the package takes the place of the one import rule of `internal/errcontract/imports_test.go`.
- The module-boundary review of the go-modularize skill: `docs/modularization/2026-12-24_PROPOSAL.html` and `docs/modularization/2026-12-24_EXECUTION_PLAN.html`.

### Changed

- The NaN-or-infinity checks of fourteen test files call `mathx.Finite`, the check the production code shares; `internal/mathx/limits_test.go` keeps its own because it tests `mathx`.
- Every package lints to zero findings: golangci-lint 2.16.0 reports no issue in the module (`golangci-lint run ./... --timeout 30m` printed `0 issues.` on 2026-12-19; the `buildflow` lint step could not run it because the installed `buildflow` binary calls a flag that 2.16.0 rejects).
- The CI workflow pins golangci-lint `v2.16.0`, the version the local binary reports.
- **Breaking:** `glicko.RatePeriod` and `glicko2.RatePeriod` take the games of a rating period as `...Game`. They used to take two slices, opponents and outcomes, that had to agree.
- **Breaking:** `rating.ErrInvalidSkill` replaces `rating.ErrNonFiniteSkill`. A skill whose uncertainty is not positive wraps it too, where `glicko`, `glicko2`, `trueskill` and `openskill` used to wrap their own `ErrInvalidOption`.
- `elo`, `glicko`, `glicko2`, `trueskill` and `openskill`: the zero value of a system is rejected by `Duel`, `Rate` and `ExpectedScore` and, for the period systems, by `RatePeriod` and `Idle`, by the `RateTeams` and `ExpectedScore` of `trueskill`, and by the `Rate`, `RateTeams`, `PredictWin`, `PredictDraw` and `ExpectedScore` of `openskill`, with an error that wraps the package's `ErrInvalidOption` and a message that ends with "the system is the zero value, build it with New or Default". It used to rate with settings that are all zero.
- `elo`: a skill whose rating is not finite is reported as in Glicko and Glicko-2, naming its side (`side 0: rating is NaN, it must be finite`).
- **Breaking:** `bradleyterry.Dataset.Add` and `davidson.Dataset.Add` and `AddTie` return an error. A comparison of a competitor with themselves returns an error wrapping `ErrSelfComparison` that names the competitor and records nothing; the hidden broken flag and the rejection inside `Fit` are gone.
- **Breaking:** `whr.Skill` and `davidson.Result` have lower-case `json` tags. They used to serialize under their Go field names (`Rating`, `Deviation`, `Skills`, `Tie`) and now serialize as `rating`, `deviation`, `skills`, `tie`, like every other result type.
- `elo`, `glicko` and `glicko2`: each package checks its system and its sides once in one unexported `check`, and the three `Rate` methods are one line through `internal/duel.RatePairwise`; no behaviour change.
- `bradleyterry`, `davidson`, `plackettluce` and `whr`: the batch models share one first-seen list of competitors, `internal/fit.Roster`; they keep their own `Dataset` types but no list of their own, and `Competitors()` and `Players()` still return copies; no behaviour change.
- `openskill`: one unexported `side` type replaces `squad` and `team`; no number changed.
- `mathx.Finite` replaces every hand-written NaN-or-infinity test in validation and in the helpers of `ratingtest`; no behaviour change.
- `rating`: the doc comments of `System`, `Table.Restore` and `Table.Standings` say what the code does: a system comes from `New` or `Default`, the zero value is rejected by every method that can return an error, `Newcomer` returns the zero skill on the zero value, and a forgotten competitor keeps its place in the first-seen order.
- `rating.Recorded` and `rating.Standing` have lower-case `json` tags (`key`, `skill`, `known`), like every other result type; `rating/json_test.go` pins them.
- **Breaking:** `rating.Table.Set` returns an error, which wraps `ErrInvalidKey` for a key that does not compare equal to itself; nothing is stored then.
- `rating`: a count of entries in a message reads "1 entry" and "2 entries"; it read "2 entrys".
- `rating`: the doc comments of `Erase`, `RateSingles`, `Set`, `Record`, `RecordTeams` and `Restore` say what the code does: a nil pointer of a pointer skill type is no skill, a key must compare equal to itself, and `Restore` undoes a recording only when its snapshot is the latest; an older one restores what it saw and leaves every later posterior as it is.
- `rating/json_test.go` pins the `json` keys of `Match`, `ranks` and `weights`, with and without weights; it pinned only `Standing` and `Recorded`.
- The Nix flake passed its full check on a committed tree for the first time: `nix flake check --no-write-lock-file` on 2026-12-15 at 18:20 (format, line budget, build, test, race, vet and lint). The four fuzz targets ran 45 seconds each the same day without a failure.
- **Breaking:** the message of every error changed: the code prints once, in front, and the statement of the call site stands in place of the generic sentinel text; a `rating.ErrRankCount` for 1 entry against 2 sides used to read `rating: ranks need one entry per side: got 3 for 2 sides` and now reads `[rejection:rating.rank_count] Ranks has 1 entry for 2 sides, but every side needs one`; `errors.Is` still finds the sentinel.
- The doc comments of `plackettluce.NewDataset`, `davidson.NewDataset`, `bradleyterry.NewDataset` and `whr.NewDataset` say that the zero value of the dataset is ready as well and that the nil pointer panics on the first record.
- `go.mod` requires `github.com/larsartmann/go-error-family` v0.12.0, the module that gives every error its code and family; the errors are no longer built with the standard library.
- `bradleyterry`, `plackettluce` and `davidson`: the message of a fit that did not converge says the change must end at or below the tolerance, which is the rule the iteration applies. It said below.
- `whr`: the `won` flag of a game of the history, which nothing read, is gone, and `Ratings.At` answers a day after the last played one with the return that follows its loop instead of a second check before the loop and an unreachable return after it; no number changed.

- TODO_LIST purge (2026-12-24): T37
- TODO_LIST purge (2026-12-24): T41
- TODO_LIST purge (2026-12-24): T44
- TODO_LIST purge (2026-12-24): T66
- TODO_LIST purge (2026-12-24): T116
- TODO_LIST purge (2026-12-24): T117
- TODO_LIST purge (2026-12-24): T49
- TODO_LIST purge (2026-12-24): T53
- TODO_LIST purge (2026-12-24): T71
- TODO_LIST purge (2026-12-24): T113
- TODO_LIST purge (2026-12-24): T114
- TODO_LIST purge (2026-12-24): T118
- TODO_LIST purge (2026-12-24): T119
- TODO_LIST purge (2026-12-24): T120
- TODO_LIST purge (2026-12-24): T121
- TODO_LIST purge (2026-12-24): T123

- TODO_LIST purge (2026-12-25): T115 — done: the first CI run after `2ee0df5` was the push of `701921b` at 2026-12-23 19:52 UTC, success, and the runs of `013a817` and `5ba7c59` passed too; read from `gh run list --limit 12` on 2026-12-25

- TODO_LIST purge (2026-12-25): T127 — closed: the weekly check was on all along; `.github/dependabot.yml` has carried the weekly schedules for `gomod` and `github-actions` since `7cfefd6`, and `gh run list --workflow "Dependabot Updates"` shows the runs `51467747163` and `51467747038` of 2026-12-23 and `49936024193` and `49936024189` of 2026-12-16, all successful; read on 2026-12-25

- TODO_LIST purge (2026-12-25): T08 — closed: the project is known to `meta` since `.config/metadata.yaml` landed at `8b33516` on 2026-12-10; `meta get --project go-rating` answers with the record on 2026-12-25, its tags none and its importance unranked
- TODO_LIST purge (2026-12-25): T130 — closed: both pushes of 2026-12-25 were read; run `51761592710` at 09:17 UTC failed in the fuzz job of `glicko2` alone, which row T132 now holds, while its test, lint and secret-scan jobs were green; run `51795810990` at 13:56 UTC passed whole; read from `gh run list --limit 4` and `gh run view` on 2026-12-25

- TODO_LIST purge (2026-12-26): T131 — closed: the report `docs/status/2026-12-08_11-09_deduplication-run-status.md` carries a verdict on all 45 of its next things since `cc57e15` and is archived at `98b6a62` on 2026-12-26 with its banner, its manifest row and its index row; `docs-gates cadence .` then prints 15 live reports and ARCHIVE-HEALTHY, where it printed 16 and ARCHIVE-OVERDUE the day before; the next oldest live report, `2026-12-08_13-58_go-rating-planning-status.md`, reaches the limit of 21 days on 2026-12-29

- TODO_LIST purge (2026-12-26): T133 — closed: the sentence stands in the duplication bullet of AGENTS.md since `1318cdb`
- TODO_LIST purge (2026-12-26): T134 — closed: the cost stands in the duplication bullet of AGENTS.md since `1318cdb`

- TODO_LIST purge (2026-12-27): T32 — closed: ruled 2026-12-26: `art-dupl -t 5 .` is the quick measure, the `art-dupl` step of BuildFlow is the gate, and the clone groups judged harmless are accepted in `.buildflow-baseline.json` since `a64ea85`, with the command, the threshold and the reasons in `AGENTS.md`
- TODO_LIST purge (2026-12-27): T34 — closed: ruled 2026-12-26: a claim per package and one session per document, written into `AGENTS.md` since `ff81a1b`
- TODO_LIST purge (2026-12-27): T72 — closed: answered by the rulings of 2026-12-26 under Open questions in `ROADMAP.md`, which the owner delegated to the session
- TODO_LIST purge (2026-12-27): T132 — closed: fixed: `RatePeriod` of `glicko2` checks its result and returns an error wrapping `ErrNoConvergence` when the rating is not finite (`bac0b6c`), the seed is under `glicko2/testdata/fuzz/`, and CI run 51976126286 on `55648b1` is green with its nine fuzz jobs
- TODO_LIST purge (2026-12-27): T128 — closed: ruled 2026-12-26: a push waits for a green tree, written into `AGENTS.md` since `ff81a1b`
- TODO_LIST purge (2026-12-27): T105 — closed: ruled 2026-12-26: the catalogue program stays under the cache directory, untracked, until the owner trashes it
- TODO_LIST purge (2026-12-27): T112 — closed: done: the `nixpkgs` input of the flake has carried Go 1.27.5 since 2026-12-24, and on 2026-12-26 `nix develop --command govulncheck ./...` found nothing, `nix flake check --all-systems --no-build` passed and the full `buildflow` under `nix develop` passed
- TODO_LIST purge (2026-12-27): T122 — closed: closed on the record 2026-12-26: `nix flake check --all-systems --no-build` evaluates every check for the two other systems and passed, and nothing is built on them until a second system is in use (ruling in `ROADMAP.md`, Open questions)
- TODO_LIST purge (2026-12-27): T124 — closed: ruled 2026-12-26: one module, the layer guard stays, the oracle stays also after the first release, and there is no size policy (`ROADMAP.md`, Open questions)

### Removed

- `glicko.ErrMismatchedResult` and `glicko2.ErrMismatchedResult`. A rating period is a list of games, so it can no longer hold an outcome without an opponent.
- `rating.ErrNonFiniteSkill`, replaced by `rating.ErrInvalidSkill`.
- `internal/fit`: `Roster.Len` is removed; nothing called it.
- `internal/errcontract/imports_test.go`, the one import rule of the error-contract package; the layer table of `internal/architecture` keeps its rule and covers every production import of the module.
- `rating`: in a pairwise replay the side with the lower input index is the home side of each duel. It used to be the better-ranked side, so `elo.Rate` with `HomeAdvantage` gave the bonus to the winner of every replayed duel and `Rate` of a two-sided match differed from `Duel` with the first side at home. Results of a duel system without a home advantage are unchanged.
- `ratingtest`: `SideAdvantage` also skips the mirror case, because the mirror of a match moves the home side. A system with a side advantage that does not declare it now fails the mirror when its home side gains more on a win.
- `trueskill`: a nil pointer to a system is treated as the zero value: `Rate`, `RateTeams` and `ExpectedScore` return the error that wraps `ErrInvalidOption` and ends with "the system is the zero value, build it with New or Default", and `Newcomer`, `Quality`, `Expose`, `WinProbability` and `DrawProbability` answer what the zero value answers. Every method but `Rate` used to panic with a nil pointer dereference.
- `trueskill`: the doc comment of `ErrFloatingPoint` lists the inputs every check accepts and the update cannot rate: two sides about 500 points or more apart in a decided match, a tie about 510 points or more apart, a `Sigma` of 1.3e154 or more, both weights 0 in a decided match of single competitors, and every tie under `DrawProbability(0)`. The error names a draw margin or a standardized difference that is not finite instead of printing NaN, and a tie of such a match returns that error instead of skills that are NaN.
- `openskill`: a nil pointer to `OpenSkill` is treated exactly like the zero value by every exported method: each method that can return an error answers an error wrapping `ErrInvalidOption` with the message of the zero value instead of a nil pointer dereference, and `Newcomer` answers the zero skill.
- `openskill`: the documentation of `Rate` and `RateTeams` says what the weights of a match do: the weights of a team are relative to each other and are rescaled onto the range 1 to 2, so a team of one member always counts 2 and a team whose weights are all equal counts 1 for every member, whatever their values; nil counts every member as 1, so a weight of 0 does not mean the member did not play. The behaviour is the reference implementation's and is unchanged; a property test over the five models pins it.
- `elo`, `glicko` and `glicko2`: a nil pointer to a system is treated exactly like the zero value by every exported method: `Duel`, `Rate`, `ExpectedScore` and, for `glicko` and `glicko2`, `RatePeriod` and `Idle` return the error that wraps `ErrInvalidOption` and ends with "the system is the zero value, build it with New or Default", and `Newcomer` answers the zero skill; every exported method of the three packages used to panic with a nil pointer dereference. The check is the shared `duel.CheckSystem`, which rejects a nil pointer before any field is read.
- `internal/mathx`: the doc comment of `NormalCDFInverse` states its limits: the value is finite only for a probability strictly between 0 and 1, 0 answers minus infinity and 1 plus infinity, and a probability at or below 1e-17 also answers minus infinity; a table test pins them.
- Fuzz targets for `elo`, `bradleyterry`, `plackettluce`, `davidson` and `whr`: NaN, infinities and extreme keys and days return an error or a finite result, never a panic. They join the four existing targets, and the CI fuzz job runs all nine.
- The flake check `function-budget`: a `go/parser` program fails the check on any production function over 30 lines, so the file and function budgets are both enforced by `nix flake check`.

### Fixed

- `rating`: `Record` and `RecordTeams` return an error that wraps `ErrResultCount` and leave the table unchanged when a system returns a wrong number of skills or teams. They used to panic.
- `rating`: `RateSingles` returns an error that wraps `ErrNilSystem` and no result when the team system is nil or a nil pointer, before the skills are looked at. It used to panic.
- `rating`: `Rate` of an erased system rejects a nil pointer of the wrapped system's pointer skill type with an error that wraps `ErrSkillType`, as it rejects a nil skill. It used to hand it to the wrapped system, which panicked on a field access.
- `rating`: a competitor key that does not compare equal to itself, such as `math.NaN()` in a `Table[float64, S]`, is rejected by `Set`, `Record` and `RecordTeams` with an error that wraps `ErrInvalidKey`, before anything changes in the table. It used to be stored once per call, so `Len` and `Standings` listed rows that `Known` and `Skill` denied.
- `internal/matchranks`: `InputRanks` answers nil for a number of sides that is not positive, as `Tie` answers a match without ranks. It used to panic on a negative count.
- `rating`: `RateSingles` returns an error that wraps `ErrResultCount` and no result when the team system returns another number of teams than the match has sides, or a team of another size than one. An empty team used to panic with an index out of range.
- `rating`: `Standings` lists every known competitor once. A newcomer that was recorded, forgotten by a restore and recorded again used to appear twice; it now keeps its first-seen position.
- `ratingtest`: a case of `Assert` that does not apply to the system records nothing while `Collect` is used, and the next case runs. The case used to call `Skip` on the test that runs the suite, which ended it at the first inapplicable case and dropped every violation collected before it.
- `whr`: a competitor key that does not compare equal to itself, such as `math.NaN()` in a `Dataset[float64]`, is rejected by `AddGame` with an error that wraps `ErrInvalidKey`, and nothing is recorded. It used to be appended to the players on every call and to get no node, so `Players()` listed it again and again and `Fit` panicked with an index out of range.
- `bradleyterry` and `davidson`: `Add(NaN, 1)` with a float dataset used to panic with "assignment to entry in nil map", and `Add(1, NaN)` used to record a phantom competitor that `Fit` then blamed for never winning. Both are rejected with an error that wraps `ErrInvalidKey` and record nothing.
- `plackettluce`: `AddRanking([]float64{NaN, NaN})` used to be accepted although a repeated competitor is rejected. It now returns an error that wraps `ErrInvalidKey` and records nothing.
- `trueskill`: `ExpectedScore` returns an error that wraps `rating.ErrInvalidSkill` for a competitor whose deviation is not positive, as `RateTeams` does for a member; it used to answer a score. `Expose` answers 0 on the zero value, as `Quality` does; it used to answer NaN.
- `openskill`: `ErrOverflow` from a large mean in the Plackett-Luce model. A quotient `mu / c` outside the range from -600 to 600 makes every sum reduce its terms by its own largest quotient, which cancels in every ratio the model forms; within the range nothing changes and every pinned vector stays bit for bit as it was. A mean of 1e4 at a sigma of 8.33 against a newcomer, and a mean of minus 1e4 that finishes last, returned `ErrOverflow` and now return finite skills in all five models.
- `glicko2`: `Idle` grows the deviation in one step, `sqrt(phi^2 + periods*sigma^2)`, instead of once per idle period, so a large `periods` returns at once (`math.MaxInt` used to run for minutes), and caps it at the larger of the player's own deviation and the newcomer's instead of at the newcomer's alone, so an idle player never loses uncertainty: with `Initial(1500, 50, 0.06)`, `Idle(Skill{1500, 300, 0.06}, 1)` returned deviation 50. The one-step deviation equals the loop to the last bit for one period and within 3 ulps for two, five and ten.
- `glicko2`: the volatility iteration computes `a = ln(sigma^2)` as `2 ln(sigma)`, so an accepted extreme volatility no longer ends the period at 0 or infinity with no error: 1e-170 gave 0, which the next period rejected, and 1e155 gave plus infinity. Both now give a finite posterior volatility, and a result that is not positive and finite is an error wrapping `ErrNoConvergence`.
- `glicko2`: `RatePeriod` never returns a skill no later period could use. A period whose steps 6 to 8 have no finite float64 value, which only a skill near the edges of the float64 range reaches, returns the zero skill and an error wrapping `ErrNoConvergence` that names the three values. CI's fuzz job found one input in about a million whose rating came back as plus infinity with no error (seed `39b7fb5e3e622758`: a volatility of 1e155 against an opponent rated 135000, won); the same path was open with a normal volatility and a deviation of 1e156 or more. The seed is pinned under `glicko2/testdata/fuzz`, `period_test.go` holds it as a rejection and the message table of the package pins the message. Five minutes of fuzzing after the fix, 40.7 million executions, found nothing.
- `trueskill`: the message of the rejected update of a tie under `DrawProbability(0)` prints a plain `0` for the draw margin. The inverse of the median could come back as negative zero, and the message printed it.
