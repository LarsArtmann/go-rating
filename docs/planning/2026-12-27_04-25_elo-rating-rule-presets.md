# Elo rating-rule presets: schedules of the K-factor and rating floors

A design note on rating-rule presets for the Elo package: making the K-factor depend on the competitor's state, bounding a posterior rating from below with a floor, and the smallest way to ship both after v0.1.0 without changing one existing exported signature. The vocabulary is the one of `docs/DOMAIN_LANGUAGE.md`: a `Skill`, its `Score`, a `Duel`, a `Newcomer`, an `Option`.

## Context

### What the Elo system is today

`elo.Elo` is a struct of three floats, the K factor, the initial rating and the home advantage (`elo/elo.go:64-68`), built by `New` from `Option` functions applied in order on top of `Default` (`elo/elo.go:107-125`). `Default` returns the classic settings, K factor 32 and initial rating 1500 (`elo/elo.go:129-131`, constants at `elo/elo.go:30` and `:32`). The three `Option` functions shipped today are `K` (`elo/elo.go:75-81`), `Initial` (`elo/elo.go:84-90`) and `HomeAdvantage` (`elo/elo.go:94-100`). `New` validates the result: K must be finite and greater than zero, the initial rating and the home advantage must be finite (`elo/elo.go:134-148`), and a rejected value produces a message that `elo/errors_test.go` pins (`elo/errors_test.go:48-77`).

A new `Option` slots into a validated pipeline: `New` rejects a nil option by its position (`elo/elo.go:110-113`, the pinned message at `elo/errors_test.go:38-47`), applies the rest in order, then validates the assembled settings. Anything a new option accepts or rejects therefore lands in the same pinned error paths, and the package's two sentinels, `ErrInvalidOption` and `ErrOverflow` (`elo/errors_test.go:28-33`), stay the whole error surface.

### K is a constant per system, and cannot depend on anything

The K factor is one field read exactly twice, once per side, inside the update: `a.Rating + e.k*(points-expected)` and the mirrored expression (`elo/elo.go:179-180`). The update receives two `Skill` values and an `Outcome` and nothing else (`elo/elo.go:168`), and `elo.Skill` is a single `Rating` field (`elo/elo.go:50-53`). No games-played count exists anywhere the system can see, and nothing re-derives K per duel. So K today can depend on nothing: it is a constant for the lifetime of the system value.

The system is also stateless and comparable. `duel.CheckSystem` rejects the zero value by comparing the whole struct against its zero value (`internal/duel/duel.go:49-57`, the comparison at `:52`), which constrains `Elo` to be comparable: a struct holding a `func` field cannot be compared with `==` and would not compile. Any schedule representation on the system must therefore be data (numbers, or a small struct of numbers), not a function field.

### What a schedule would need

A schedule is K as a function of state. Two axes exist in published rules: the competitor's rating and the number of games played.

A rating-keyed schedule needs no new state. `Duel` already holds both ratings, so each side's K can be derived from its own prior rating at the top of the update. Two consequences follow from the code. First, with per-side K the update stops being zero-sum whenever the two sides sit in different bands; the zero-sum property is pinned per test case today (`elo/elo_test.go:128-158`, the sum check at `:149`), so new cases must state their own sums. Second, equal newcomers still sit in the same band, so a tie still moves them equally and the conformance suite needs no `SideAdvantage` waiver; the home advantage needed one because a tie moves the home side up (`ratingtest/systems_test.go:78-85`).

A games-played-keyed schedule needs the count to reach the update, and the only vehicle that reaches `Rate` is the skill slice (`rating/system.go:14-20`). So the count must travel inside `elo.Skill`, a new field on an exported struct. `rating.Table` cannot carry it instead: an `entry` holds key, skill and a known flag (`rating/table.go:51-55`), and even if the table counted matches per competitor, the count could not reach `Rate`, which takes skills and a match only (`rating/system.go:20`).

Within one many-sided match the two axes behave differently. A rating-keyed schedule is re-read for every duel of the pairwise replay, so a side whose rating crosses a band boundary mid-replay takes its next duel with the new K; nothing in `playAll` prevents that, since it passes the carried-forward skills to every duel (`rating/pairwise.go:108-124`). A games-played count would stay fixed for the whole replay, because a match is one game no matter how many duels its replay contains.

### What a floor would need, and where the clamp belongs

A floor is a lower bound on the posterior `Score`. The clamp belongs in `Duel`, after the update (`elo/elo.go:179-180`) and before `checkPosterior` rejects a non-finite posterior (`elo/elo.go:182`, `:259-268`). `Skill` is a value type, so the clamp touches only the returned copies, and `Rate` keeps its contract that the inputs are never modified (`rating/system.go:17-19`, checked by the suite at `ratingtest/cases.go:105-107`). This placement is what makes the floor work through both consumers unchanged:

- `rating.Pairwise` clones the input skills (`rating/pairwise.go:64`) and replays the match as one duel per ordered pair, writing each posterior back before the next duel (`rating/pairwise.go:108-124`, the write-back at `:119`). A clamped posterior therefore carries forward into the next duel and into the returned results, which is exactly the carry-forward the adapter documents (`rating/pairwise.go:21-23`). `Elo.Rate` delegates to this replay through `duel.RatePairwise` (`elo/elo.go:197-199`, `internal/duel/duel.go:171-182`).
- `rating.Table` stores whatever `Rate` returns: `Record` calls `t.system.Rate` and stores the posteriors through `apply` (`rating/table.go:139-163`, the calls at `:151` and `:160`). A floored posterior is stored floored, and `Table.Skill` hands it back as the next match's prior (`rating/table.go:73-91`). No table change is needed.

A floor could not live in the `Table` instead: `rating.Skill` is a read-only interface with `Score` alone (`rating/rating.go:22-25`), so a generic table can read a skill's score but cannot build a corrected skill of the concrete type. It could reject a match, not clamp one. One documented property does change when a floor bites: the update stops being zero-sum, and a competitor already at the floor stops being punished, which would violate the suite's win-rewards case if the floor sat at or above the `Newcomer` rating (`ratingtest/cases.go:37-52`). A floor preset must therefore pin a floor below the initial rating, and tests must state clamped sums explicitly instead of relying on the zero-sum helper.

The floor and the schedule meet inside one duel: a scheduled K can be far larger than the classic 32 in a newcomer band, and the floor is what bounds the loser's fall in that band. With the clamp applied before the finiteness check, a posterior the floor rescues comes back as an ordinary skill, and the overflow path stays reachable only where the floor cannot reach, above it: a winner's posterior rising past +Inf still returns two zero skills and `ErrOverflow` (`elo/elo_test.go:186-203`).

### What the predictor and the table do with any of this

Neither feature touches prediction. `ExpectedScore` computes from the ratings and the home advantage alone, with no K and no update (`elo/elo.go:209-221`), so a scheduled K and a floor leave every expected score as it is. A floor does change what a leaderboard shows over time, since `Table.Standings` ranks by descending `Score` (`rating/table.go:188-199`, the sort at `:279-283`), and a competitor held at the floor can no longer fall in the standings; that is the rule doing its job, not a table change.

### What the tests pin, and what must keep passing

The golden numbers are the classic 1516 and 1484 for a duel of two newcomers (`elo/elo_test.go:48-49`), the duels of 1600 against 1400 (`elo/elo_test.go:102-104`), the home-advantage ratings to the last digit (`elo/home_test.go:49` and `:55`), and the three-sided pairwise replay 1531.26, 1484.03 and 1484.70 (`elo/elo_test.go:205-222`); the README copies the first and the last from `Example` functions (`README.md:96-100`, `README.md:113-124`, `elo/example_test.go:12-24`), and the readme test fails when a `go` block drifts from its example (`rating/readme_test.go:29`). The overflow path returns two zero skills and `ErrOverflow` (`elo/elo_test.go:186-203`), the zero value of the system is rejected by every error-returning method (`elo/zero_test.go:69-88`), and every shipped system passes `ratingtest.Assert` and `ratingtest.Recovery` at the wanted rank correlation of 0.8 (`ratingtest/systems_test.go:20`, `ratingtest/conformance.go:112-151`).

The safety nets beyond the golden numbers are the fuzz target and the benchmarks. `FuzzRate` requires every generated match to rate, reject or stay finite, and never panic (`elo/fuzz_test.go:14-17`), with NaN, infinities and extreme ratings among its seeds (`elo/fuzz_test.go:20-30`); a new option changes the update, so the floor and the schedule need their own cases in that corpus, and `BenchmarkDuel` pins that a win raises the winner above 1500 (`elo/bench_test.go:12`, `:32-33`).

### The breaking-change frame

v0.1.0 is cut, so only additive exported changes are allowed. Every new exported declaration costs an oracle line in the same change (`AGENTS.md:65`); the elo block of the oracle holds today's sixteen declarations (`internal/architecture/surface_oracle_online_test.go:7-24`). A new `Option` function or a preset function is purely additive. A new field on `elo.Skill` only adds a declaration too, but it changes the JSON shape of every stored skill and the meaning of the existing literal `Skill{Rating: x}`, so this note treats it as a visible change to every caller, not a free one; the skill travels inside a `Table` snapshot's `Recorded` entries, whose JSON tags are pinned (`rating/table.go:10-18`), so the new field would reach every serialized snapshot as well.

### The published rules

FIDE's rating regulations set the K-factor per player by bands tied to rating and to the newcomer phase: 40 while a player is new to the rating list or rated in the lowest band, 20 for a rating below 2400 once the newcomer phase is complete, and 10 from a rating of 2400. These figures come from FIDE's Rating Regulations as this note understands them; the exact eligibility conditions combine games completed with rating bands, and a preset that pins the numbers must be written from the current text of that publication, not from this paragraph. Federations also publish lower rating floors. This note quotes no floor number: it is not certain enough of any federation's current floor figures to state them, and a floor preset must likewise take its number from the federation's own publication.

## Options

| Option                                                     | What it adds                                                                                  | Cost                                                                                           | Benefit                                                                        |
| ---------------------------------------------------------- | --------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| A: keep Elo as it is                                       | Nothing                                                                                       | None                                                                                           | Zero risk; every rule is a caller-side `elo.New(elo.K(...), elo.Initial(...))` |
| B: preset bundles                                          | Exported functions returning `[]Option` of existing settings                                  | One oracle line per function; no behaviour change                                              | Named settings today, additive, no golden number moves                         |
| C: rating-keyed schedule and floor as new options of `elo` | Two or three exported declarations; per-side K derived from the prior rating; clamp in `Duel` | Oracle lines, new error paths in `errors_test.go`, zero-sum abandoned when bands differ        | Real schedules and floors that flow through `Pairwise` and `Table` unchanged   |
| D: games-played axis                                       | A new field on `elo.Skill` that counts games; schedule and floor keyed on it                  | Oracle line, JSON shape visible to every caller, every skill literal and constructor revisited | The federation newcomer phase becomes expressible                              |

The table reads as a ladder of ambition: A is the null, B delivers the preset half of the topic alone, C delivers both halves within the additive rule, and D delivers the one published axis C cannot, at a cost paid by every caller. Doc comments of the new declarations start with the identifier they describe (`AGENTS.md:11`), so a preset named after a publication carries the source in its comment.

### Option A: keep Elo as it is

The package stays exactly as it is; an application that wants a rule writes its own constructor call and clamps its own posteriors after `Record`. Benefit: nothing to verify, nothing to break. Cost: every application re-implements the rule, and a clamp applied after `Table.Record` leaves the replay itself unaware of the floor, so within one many-sided match the duels see unfloored priors.

### Option B: preset bundles only

Exported functions return `[]Option` that bundle existing settings, for example a package function returning `[]Option{K(10), Initial(1500)}`. Benefit: purely additive, trivially verified, and it gives users named settings without any new numerics. Cost: it cannot express a schedule or a floor at all, because no existing `Option` makes K depend on anything; it answers the preset half of the topic with presets that are constant.

### Option C: rating-keyed schedule and floor as additive Options

Add an `Option` that sets a rating-keyed K schedule as data, for example a list of bands, each band a lower rating bound and a K, kept as a slice or a small struct so `Elo` stays comparable for `duel.CheckSystem` (`internal/duel/duel.go:49-57`). In `Duel`, each side's K comes from its own prior rating, falling back to the plain `k` field when no schedule is set, which keeps every golden number and every current test untouched. `Default` keeps returning the classic settings (`elo/elo.go:129-131`), so the zero value, the defaults and the conformance suite all see today's behaviour until an option asks otherwise. Add an `Option` that sets a floor, validated in `validate` (`elo/elo.go:134-148`) as finite and below the initial rating, applied as a clamp in `Duel` before `checkPosterior` (`elo/elo.go:182`). Reuse `ErrInvalidOption`; no sentinel is added, and the new error paths join `paths()` of `elo/errors_test.go:36-135`. Benefit: both features work through `Pairwise` and `Table` with no change to either, the replay carries floored posteriors forward by construction (`rating/pairwise.go:119`), and the conformance suite passes without waivers because equal newcomers share a band and a floor below the initial rating never bites the win-rewards case. Cost: per-side K abandons zero-sum across bands, a documented property that new tests must state rather than inherit, and the schedule's band boundaries become API that cannot change later. The validation work is bounded: a floor is one finite number checked against the initial rating, a schedule is bands each with a finite lower bound and a positive K, and both reject through `ErrInvalidOption` with messages pinned in `elo/errors_test.go:36-135`, so the error contract grows paths but no sentinels.

### Option D: the games-played axis

Add a games-played count to `elo.Skill`, incremented by the posterior, and key the schedule and the floor on it. Benefit: this is the only option that expresses the newcomer phase of the published rules, where a player's K depends on games completed as well as rating. Cost: it changes the shape of `elo.Skill` for every caller after v0.1.0, adds an oracle line to the skill field list (`internal/architecture/surface_oracle_online_test.go:11`), changes the JSON of every stored skill including what a `Table` snapshot serializes (`rating/table.go:14`), and forces a decision about what a plain `Skill{Rating: x}` counts as. Within one pairwise replay the count cannot change anyway, since a match is one game no matter how many duels its replay contains (`rating/pairwise.go:108-124`), so the schedule would use the count as of match start throughout.

## Recommendation

Implement Option C, with Option B as its delivery vehicle: a rating-keyed K schedule and a floor, each one additive `Option` implemented inside `elo`, plus preset functions that return `[]Option` bundling them. The reason: it is the only shape that adds what the topic asks, an actual schedule and an actual floor, while every existing exported signature stays as it is, which the cut v0.1.0 requires; the clamp sits where posteriors are produced, so `Rate` never mutates its input and both `Pairwise` and `Table` consume floored, scheduled values unchanged; the system stays comparable, so the zero-value check keeps compiling untouched; and every golden number keeps passing because the default path, no schedule and no floor, is bit for bit today's update. Option D pays a visible cost to every user of `elo.Skill` for an axis nothing in the tree needs yet, so it is deferred until a caller asks for the newcomer phase by name.

The shape of the change is worth stating so its size is no surprise later: two new `Option` functions, at most one exported band type for the schedule's data, a floor field and a schedule field on the unexported struct, new clauses in `validate`, and the clamp and per-side K lookup inside `Duel`. Nothing outside `elo` changes: `rating`, `internal/duel`, `ratingtest` and `Table` all see the new behaviour only as different numbers coming back from `Rate`, the interface they already consume.

## Out of scope

- The games-played axis (Option D) until a caller needs it; reopening it later only adds to the schedule data, it does not change the new Options' signatures.
- Schedules or floors for `glicko`, `glicko2`, `trueskill` or `openskill`; the deviation-bearing systems already express caution through the rating deviation, and OpenSkill floors variances with `Kappa` (`docs/DOMAIN_LANGUAGE.md:173`).
- Changing `Duel` or `Rate` signatures, adding a per-duel context, or making the replay games-aware: all are breaking after v0.1.0.
- Pinning any federation's floor numbers in this note: they belong in the preset's tests, taken from the publication when the preset is written.
- Schedules keyed on anything but rating, such as time or decay since the last game: no code path could observe them, since `Duel` receives two skills and an outcome and nothing else (`elo/elo.go:168`), the same reason the games-played axis is deferred.
- Rounding or clamping above: the library never rounds results (`AGENTS.md:10`), and a ceiling is a different rule with different published precedents.

## Steps

-
  1. [ ] Write the floor as an `Option` with its value stored in a new field, validated in `validate` as finite and below the initial rating, its rejection messages added to `paths()` of `elo/errors_test.go`; no new sentinel, so `TestSentinels` is untouched. Verify with `go test ./elo -run 'TestMessages|TestSentinels'` and `go test ./internal/errcontract`.
-
  2. [ ] Apply the clamp in `Duel` between the update (`elo/elo.go:179-180`) and the `checkPosterior` call (`elo/elo.go:182`); with no floor set it is a no-op, so the golden tests pass unchanged. Verify with `go test ./elo -run 'TestDefault|TestDuel$'` and `go test ./elo -run TestDuel_Overflow`.
-
  3. [ ] Table cases in `elo/elo_test.go` for floored duels that pin the clamped posteriors and their stated rating sums, since the zero-sum helper no longer applies; include a floor case whose winner-side overflow still returns two zero skills and `ErrOverflow`. Verify with `go test ./elo -run TestDuel`.
-
  4. [ ] Write the schedule as data (a slice of bands) on a new `Option`, applied per side from the prior rating, with the plain `k` field as the fallback; extend `TestNew` with its invalid configurations. Verify with `go test ./elo -run 'TestNew|TestDuel$'`.
-
  5. [ ] Pin a scheduled duel whose two sides sit in different bands, with its rating sum stated, and a three-sided `Rate` through the schedule checked against duels played by hand in rank order, in the pattern of `elo/home_test.go:99-123`. Verify with `go test ./elo -run TestRate`.
-
  6. [ ] Add the preset functions returning `[]Option`, doc comments naming the publication for any rule whose numbers come from one; every new exported declaration gets its oracle line next to the elo block in the same change (`AGENTS.md:65`, `internal/architecture/surface_oracle_online_test.go:7-24`). Verify with `go test ./internal/architecture -run TestPublicSurfaceMatchesOracle`.
-
  7. [ ] List one preset system in `shipped()` of `ratingtest/systems_test.go` beside the Elo entries (`:77-85`) so it runs `Assert` and `Recovery` at `wantCorrelation` (`ratingtest/systems_test.go:20`); it must need no `SideAdvantage` waiver. Verify with `go test ./ratingtest -run 'TestSystems_Conform|TestSystems_Recovery'`.
-
  8. [ ] Add one README snippet taken from a new `Example` function in the same change (`AGENTS.md:72`). Verify with `go test ./rating -run TestReadmeSnippetsMatchExamples`.
-
  9. [ ] Full gate: `go test ./... -race -count=1 -cover`, `go vet ./...` and `dprint check`, with the golden anchors passing untouched (`elo/elo_test.go:35-51`, `elo/elo_test.go:205-222`, `elo/home_test.go:24-58`).
-
  10. [ ] Floor and schedule cases in the fuzz corpus beside the seeds of `FuzzRate` (`elo/fuzz_test.go:20-30`) and a scheduled benchmark beside `BenchmarkDuel` (`elo/bench_test.go:12`). Verify with `go test ./elo -run 'FuzzRate|TestDuel'` and `go test ./elo -run '^$' -bench . -benchtime 1x`.
