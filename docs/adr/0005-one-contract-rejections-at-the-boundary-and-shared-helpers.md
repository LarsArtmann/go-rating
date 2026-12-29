# ADR-0005: One contract, rejections at the boundary and shared helpers

**Date:** 2026-12-15
**Status:** Accepted. The record says how: the sessions took these decisions under the owner's standing order of 2026-12-15 to finish the work, the owner answered none of the three questions of [the report of 2026-12-11](../status/archived/2026-12-11_04-31_data-model-third-run-status.md) explicitly, and the owner can reopen any of them.
**Plan:** [the data-model review](../status/archived/2026-12-09_02-54_data-model-review-and-standings-fix-status.md), [the run report of 2026-12-15](../status/archived/2026-12-15_08-28_data-model-manager-run-status.md), [the Float64 verdict](../status/archived/2026-12-15_03-54_float64-refactor-verdict-status.md)

## Context

The data-model review of 2026-12-09 read every production file that declares a type and wrote a catalogue of sixteen findings, `M1` to `M16`. These are the ones this record decides:

- **A rejection came late or under two names (M2, M4).** `bradleyterry.Dataset.Add` and `davidson.Dataset.Add`/`AddTie` counted a comparison of a competitor with itself, set a `broken` flag and returned nothing; `Fit` failed later without naming the competitor. An unusable skill wrapped `rating.ErrNonFiniteSkill` when a number was not finite, and the package's `ErrInvalidOption` when an uncertainty was not positive.
- **The zero value of a system was not detected (M15).** `trueskill.TrueSkill{}` rated a match and returned numbers with every setting at zero, and `openskill.OpenSkill{}` held no model. The guard written on 2026-12-11 was one call copied into 13 methods of `elo`, `glicko` and `glicko2`.
- **One concept had several copies (M5, M6, M13).** Each of the four datasets kept its own `competitors` slice in first-seen order. The wrap of each skill in a one-member team sat in `trueskill.Rate` and in `openskill`. `openskill` modelled one side of a match as the types `squad`, `team` and `teamRating`. Hand-written NaN-or-infinite tests stood next to `mathx.Finite`.
- **Serialization had gaps (M9).** `whr.Skill` and `davidson.Result` had no `json` tags, so their keys were `Rating`, `Deviation`, `Skills` and `Tie`.
- **A shared dataset that nobody used.** The auto-commit daemon committed `internal/dataset/dataset.go` on 2026-12-10 (`f12deec`). The file had no importer and no test, and it imported the public package `plackettluce` from under `internal/`.

## Decision

One rule ties the twelve decisions: a wrong value is rejected by the call that receives it, with one sentinel per kind of value and a message that names the value. A helper that packages share is written once.

1. **A rating period is a list of games.** `glicko.Game` and `glicko2.Game` are aliases of `duel.Game[S]`, the opponent's skill and the player's outcome in one value (`glicko/period.go`, `glicko2/period.go`, `internal/duel/duel.go`), and `RatePeriod(player Skill, games ...Game)` takes them. This was built on 2026-12-11. The record lists it so that the data model is decided in one place.
2. **One sentinel for an unusable skill.** `rating.ErrInvalidSkill` (`rating/errors.go`) is the one identity of a skill a system cannot rate with: a number that is not finite, or an uncertainty that is not positive. The skill checks of `elo`, `glicko`, `glicko2`, `trueskill` and `openskill` wrap it (`checkSkill` in `elo/elo.go`, `glicko/glicko.go`, `glicko2/glicko2.go` and `openskill/validate.go`, `checkSkills` in `trueskill/validate.go`), and `rating.ErrNonFiniteSkill` no longer exists. This was built on 2026-12-11 too.
3. **A dataset rejects a self-comparison when it is recorded.** `bradleyterry.Dataset.Add`, `davidson.Dataset.Add` and `davidson.Dataset.AddTie` return an error that wraps the package's `ErrSelfComparison`, name the competitor and record nothing (`bradleyterry/bradleyterry.go`, `davidson/davidson.go`). `plackettluce.Dataset.AddRanking` rejects a repeated competitor with an error that wraps `ErrInvalidRanking`, the sentinel it has for a bad ranking (`plackettluce/plackettluce.go`), and `whr.Dataset.AddGame` rejects a game against oneself with an error that wraps `ErrSelfGame` (`whr/dataset.go`). The `broken` flag is gone: no dataset holds a state that only `Fit` reports.
4. **The zero value of a system is no system.** Every method that can return an error rejects the zero value first, with an error that wraps the package's `ErrInvalidOption` and ends with "the system is the zero value, build it with New or Default". `rating.System` states the contract (`rating/system.go`). `Newcomer` cannot return an error, so on the zero value it returns the zero skill. The sentence is written twice: in `duel.CheckSystem` (`internal/duel/duel.go`), which `elo`, `glicko`, `glicko2` and `trueskill` call, and in the `check` of `openskill` (`openskill/validate.go`), which tests the nil model. Each duel package has one unexported `check(skills)` (`elo/elo.go`, `glicko/glicko.go`, `glicko2/glicko2.go`), which calls `duel.CheckSystem` and `duel.CheckSides`; `duel.RatePairwise` runs it and then the replay through `rating.Pairwise`, so `Rate` is one line in each. `duel.CheckSystem` stays in `internal/duel` although `trueskill` and `openskill` are no duel systems: a new package for it would be a rename without a need.
5. **One adapter from teams to single competitors.** `rating.RateSingles` (`rating/rate_singles.go`) wraps every skill in a one-member team, calls `RateTeams` and returns one skill per side. It is public. `trueskill.Rate` (`trueskill/trueskill.go`) and `openskill.Rate` (`openskill/openskill.go`) are that one call. `openskill` keeps a private `singles` for its predictions, which take teams.
6. **One first-seen roster.** `fit.Roster[K]` (`internal/fit/roster.go`) is the one list of competitors in first-seen order: `Number` gives a competitor its position and appends it when it is new, `Competitors` returns the list, and the zero value is ready to use. The four datasets keep their own `Dataset` types, as ADR 0001 decides for the skill types and `AGENTS.md` repeats for `Skill`, `Dataset` and `Option`, but none keeps a list of its own: `bradleyterry`, `davidson`, `plackettluce` and `whr` hold a `Roster` (`bradleyterry/bradleyterry.go`, `davidson/davidson.go`, `plackettluce/plackettluce.go`, `whr/dataset.go`). `Competitors()` of the first three and `Players()` of `whr` return copies. `whr` builds a second roster in `Fit`, in first-appearance order of its games sorted by day (`orderedCompetitors` in `whr/dataset.go`).
7. **One side type in `openskill`.** `side` (`openskill/common.go`) is one side of a match as every model sees it: the members' skills, the collective rating `teamRating` it embeds, the rank and the weights. It replaces `squad` and `team`. `openskill/side.go` holds the pairing that updates sides.
8. **One spelling of a usable float.** `mathx.Finite` (`internal/mathx/number.go`) is the one spelling of "this float is usable", in validation and in tests. Production code keeps `math.IsNaN` and `math.IsInf` only inside `mathx.Finite` and in four checks that test infinity alone (`trueskill/messages.go`, `davidson/fit.go`), which the run report calls deliberate. Six test files still test a value by hand with `math.IsNaN` or `math.IsInf` (`glicko/glicko_test.go`, `glicko2/glicko2_test.go`, `trueskill/trueskill_test.go`, `openskill/openskill_test.go`, `openskill/fuzz_test.go`, `plackettluce/maximum_test.go`); that was the open part of this decision. Update 2026-12-28: closed, the six files call `mathx.Finite` since the purge of T156.
9. **`json` tags on every exported skill and result type.** Every exported field of a skill type, of a game, of `rating.Match` and of a result type of a fit (`davidson.Result`; `whr.Ratings` has no exported field) carries a lower-case `json` tag. `whr.Skill` and `davidson.Result` were the last two result types without one (`whr/whr.go`, `davidson/davidson.go`), and the ledger types `rating.Recorded` and `rating.Standing` (`rating/table.go`) the last two record types; `whr/json_test.go`, `davidson/json_test.go` and `rating/json_test.go` pin their keys.
10. **The orphan dataset package is deleted.** `internal/dataset/dataset.go` is gone. It had no importer and no test, it imported the public package `plackettluce` from under `internal/`, it sat in two clone groups (the report of 2026-12-11), and it contradicted decision 6 with its own `competitors` slice and its `broken` flag. The auto-commit daemon added it on 2026-12-10 (`f12deec`) and removed it on 2026-12-15 (`4ce119a`). It is recoverable from `f12deec`.
11. **No `Float64` skill type and no parquet-backed dataset.** Both were considered and rejected on 2026-12-15, as [the Float64 verdict](../status/archived/2026-12-15_03-54_float64-refactor-verdict-status.md) records: a skill type backed by a parquet library, with the batch models moved onto it. Nothing of it ever existed in the module, no document names a need for it, and a parquet library would be a third-party dependency, which needs its own record that names the need, the candidate and its licence (ADR 0004). The contract stays `Score() float64` and `Uncertainty() float64` (`rating/rating.go`).
12. **Duplication is judged, not zeroed.** `art-dupl -t 5 .` reported 5 clone groups on 2026-12-15 at 13:50, after the roster and decision 10 (7 on 2026-12-11, 6 before the roster). Accepted on purpose: the declarations each package owns (`Skill`, `Dataset`, `Option`, `New`), because ADR 0001 wants each package to own its types, and the block of sentinels at the top of a package, because ADR 0004 wants a code to name its package. The five `zero_test.go` files of the online systems are the same kind: each lists its package's own methods against its own sentinel, the check itself is the shared `duel.CheckSystem` (decision 4), and a shared table would trade public test API for the assert loop it saves, so they stay separate (decided 2026-12-23, T117). Logic that packages share moves to `internal/mathx`, `internal/duel`, `internal/fit` or to the shared helpers of `openskill`.

### What guards it

- `TestZeroValue` in `elo`, `glicko`, `glicko2`, `trueskill` and `openskill` (the `zero_test.go` of each): 21 rows, one per method that can return an error, each wanting `ErrInvalidOption` and the sentence.
- `TestSystems_ZeroValue` in `ratingtest/systems_test.go`: every shipped system is listed next to its zero value, and `Rate` on it must answer with a code that ends in `.invalid_option`.
- `TestAdd_RejectsSelfComparison` in `bradleyterry/dataset_test.go` and `davidson/add_test.go`, and the pinned messages in the `errors_test.go` of the four batch packages.
- `TestRoster` in `internal/fit/roster_test.go`, `TestRateSingles` in `rating/rate_singles_test.go`, `TestSkillJSON` in `whr/json_test.go` and `TestResultJSON` in `davidson/json_test.go`.

### Decided against

- One `Dataset` type for the batch models: it was one struct with a field per model, only some of which each model used, and ADR 0001 wants each package to own its types. The roster gives them the one part they share.
- A zero value that behaves like `Default`, the other answer to question 2 of the report of 2026-12-11: it would rate with settings that nobody chose.
- A deferred `broken` flag, a state a dataset holds between `Add` and `Fit`: decision 3 rejects at `Add`.
- A new package for `duel.CheckSystem`: a rename without a need.

## Consequences

What a caller must change (nothing is tagged, so the changes break no released version):

- `bradleyterry.Dataset.Add`, `davidson.Dataset.Add` and `davidson.Dataset.AddTie` return an error. Check it.
- A system that was not built with `New` or `Default` no longer rates, predicts or idles; `Newcomer()` on it returns the zero skill.
- Since 2026-12-11: `RatePeriod` takes `games ...Game` in `glicko` and `glicko2`, `rating.ErrNonFiniteSkill` is `rating.ErrInvalidSkill`, and `glicko.ErrMismatchedResult` and `glicko2.ErrMismatchedResult` are gone.
- The JSON keys of `whr.Skill` and `davidson.Result` are lower-case: `rating`, `deviation`, `skills` and `tie`.

Gained:

- One rejection point per wrong input, and the message names the value: the competitor, the side, the game.
- One behaviour on every zero value of every system, pinned by one conformance test and five package tests.
- One copy per helper: the roster, the adapter, the side and the finite check.

Costs:

- Breaking changes before the first tag, listed above.
- A longer conformance list: `shipped()` in `ratingtest/systems_test.go` needs the zero value next to every system, so a new system costs one more argument.
- The sentence of decision 4 exists twice (`internal/duel/duel.go`, `openskill/validate.go`), and the batch packages do not share one sentinel for a self-comparison: `plackettluce` wraps `ErrInvalidRanking` and `whr` `ErrSelfGame`. ADR 0004 decides per-package codes, so this is accepted.

Stays open:

- The `art-dupl` standard: which groups are accepted and whether they are pinned in a baseline. The owner had not set it when this record was written. Update 2026-12-26: set ([ADR-0007](0007-the-questions-of-the-roadmap-decided-under-the-delegation.md)): `art-dupl -t 5 .` is the quick measure, the `art-dupl` step of BuildFlow is the gate, and the clone groups judged harmless are accepted in `.buildflow-baseline.json`.
- The six test files of decision 8 that spell the check by hand. Update 2026-12-28: closed, they call `mathx.Finite`.
