# Design note: the Glicko-2 rating-period batching helper

Status: design note, the request for its own plan (not started)

Written 2026-12-26 against theme 1 of `ROADMAP.md` (line 18) and task T1 of the plan of
record, `docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md` (line 200).

## Context

The paper defines a `Rating period` as simultaneous: "we treat a collection of games within a
'rating period' to have occurred simultaneously", rated against the ratings, deviations and
volatilities "at the beginning of the rating period" (Glickman 2012, see Sources). The package
honours that in `RatePeriod(player, games...)` (`glicko2/period.go` line 30). Its doc comment
states the contract in one sentence: "player is the skill at the END of the previous period and
every opponent is the skill it had at the end of that same previous period, never updated
inside the period" (`glicko2/period.go` lines 27 to 29). `glicko` carries the same contract at
`glicko/period.go` lines 25 to 27, and the `Period game` type is `duel.Game[Skill]`
(`glicko2/period.go` line 15, `internal/duel/duel.go` lines 21 to 24).

`RatePeriod` has three kinds of callers today. `Duel` wires it as its rate function
(`glicko2/glicko2.go` line 162) and `duel.Duel` calls it once per side
(`internal/duel/duel.go` lines 29 to 43), so `Duel` and `Rate` rate one match, never a period.
The direct callers rate one player: the worked example `ExampleDefault`
(`glicko2/example_test.go` lines 12 to 26), the README snippet (`README.md` lines 130 to 137)
and the golden test (`glicko2/golden_test.go` line 107).

To rate a whole period of many players a caller does four things by hand: it keeps every
player's prior `Skill`, builds each player's `Game` list out of the priors (one entry per game,
the opponent's prior and the outcome from that player's side), calls `RatePeriod` once per
player, and routes the players without games to `Idle(player, 1)` (`glicko2/period.go` line 84).
What goes wrong is exactly what the doc comment forbids: a caller that feeds a posterior
computed inside the period turns the simultaneous update into a chain of one-game periods and
makes every result depend on the order it picked, so the numbers stop being the period update
the paper defines.

## The need

An application that stores games per rating period needs one call per period: it hands over its
roster of prior skills and the games the period produced, and gets one posterior `Skill` per
player back, players without games included. Today that application writes the four manual
steps above in its own code, and every one of them is a place where a posterior can slip in
where a prior belongs, a player can be forgotten on a quiet day, or two players' results can
end up rated against different snapshots of the same roster.

## The proposal

A package-level function in `glicko2`, beside `RatePeriod`, with one keyed game type. It takes
the priors of the whole roster and the games of one period, groups the games per player, rates
every player's period at once and returns the whole roster's posteriors.

```go
// PeriodGame is one keyed game of a rating period: Outcome is Player's
// result against Opponent.
type PeriodGame[K comparable] struct {
	Player   K              `json:"player"`
	Opponent K              `json:"opponent"`
	Outcome  rating.Outcome `json:"outcome"`
}

// RatePeriods rates one rating period for every player at once: games holds
// each game once, from one player's side, and the return holds one posterior
// Skill per key of priors and per key of games. A player of priors without a
// game idles one period through Idle.
func RatePeriods[K comparable](system *Glicko2, priors map[K]Skill, games []PeriodGame[K]) (map[K]Skill, error)
```

Error behaviour, all before or during rating, none of it stateful: a nil pointer or the zero
value of the system wraps `ErrInvalidOption` (`internal/duel/duel.go` lines 49 to 57); an
unusable `Skill` among the priors wraps `rating.ErrInvalidSkill`, named with its key; an unusable
opponent `Skill` or an outcome other than win, draw or loss wraps
`rating.ErrInvalidSkill` or `rating.ErrUnsupported` and names the game index
(`internal/duel/duel.go` lines 79 to 105); a key that does not compare equal to itself, such as
a NaN float, wraps `rating.ErrInvalidKey` on the rule of `rating/errors.go` lines 47 to 53; a
game whose two keys are equal is a self-game and wraps the new sentinel
`ErrSelfGame` (`glicko2.self_game`, a `Rejection`); a step without a finite float64 result wraps
`ErrNoConvergence` as `RatePeriod` already does (`glicko2/period.go` lines 23 to 26). Every
error returns a nil map, so a caller that writes the result back writes nothing and every
stored `Skill` stays as it was. No options: the system carries tau and the newcomer, and there
is nothing else to configure.

```go
system := glicko2.Default()
priors := map[string]glicko2.Skill{"anna": system.Newcomer(), "bela": system.Newcomer()}
games := []glicko2.PeriodGame[string]{
	{Player: "anna", Opponent: "bela", Outcome: rating.Win},
}

after, err := glicko2.RatePeriods(system, priors, games)
// after["anna"].Score() is above 1500 and after["bela"].Score() below;
// a key of priors without a game comes back through Idle.
```

The code above is the shape of the design, not a compiling snippet: this is a note, the
runnable `Example` comes with the plan that implements it. The helper is not a `Match` API: a
`Match` describes how the sides of one match finished with ranks and weights
(`docs/DOMAIN_LANGUAGE.md` line 25), while a period is the paper's set of two-player games.

Three alternatives, and why this signature wins. A stateful ledger, a `PeriodTable[K]` with
`Record` and `Restore` mirroring `rating.Table` (`rating/table.go` lines 31 to 45 and 139 to
182), loses because it duplicates the ledger machinery for one algorithm and doubles the
surface the oracle pins, while a stateless function composes with whatever store the
application already has. Keying the existing `Game` itself, `Game[K]{Opponent K, Outcome}`, loses
because it changes the exported alias and the `RatePeriod` signature before the v0.1.0 data
model ruling (O3 of the plan of record) and couples the one-player `Period game` to a key it
does not use. A multi-period input, a period number on each game with carry-forward inside the
helper, loses for now because explicit priors are what make the simultaneity contract a fact
of the signature and the application already calls once per period; a loop of calls carries the
returned map back, and a bulk form can follow in its own note when an application asks.

## What it must guarantee

- Every game is rated against the end-of-period priors: the helper builds each player's
  `Game` list from the priors map, or from `system.Newcomer()` (`glicko2/glicko2.go` lines 142
  to 150) for a key the map does not hold, and never from a posterior computed inside the call.
- A player with no game idles one period: every key of priors without a game comes back through
  `Idle(player, 1)`, so the package's idle band applies and never lowers a deviation
  (`glicko2/period.go` lines 92 to 106).
- A self-game, an unequal key, an unusable `Skill` or a bad `Outcome` is rejected before the
  first step of any player runs; on any error the result is nil and no input is mutated.
- Deterministic order: the first rejected game is reported in input order, and the result
  values never depend on map iteration, so the same inputs always produce the same map.

## Tests it needs

- Table cases in a new `glicko2/batch_test.go`: one game between two keys returns both sides
  and matches `Duel`'s two one-game periods; a key missing from priors is rated from the
  newcomer; priors keys without games idle; every rejection case of `TestRatePeriod_Rejects`
  (`glicko2/period_test.go` lines 23 to 40) restated on the keyed shape, plus self-game, NaN
  key and the first-error-in-input-order check.
- A property case: for a generated period, `RatePeriods` equals, per player, a hand-built
  `RatePeriod` call on the priors, and `Idle` for the keys without games, with inputs compared
  before and after.
- The golden values of the package unchanged: one batched case over the paper's example priors
  must reproduce the printed `1563.56, 175.40, 0.06` of `ExampleDefault`
  (`glicko2/example_test.go` line 25).
- A fuzz target `FuzzRatePeriods` beside `FuzzRatePeriod` (`glicko2/glicko2_test.go` line 208):
  NaN and extreme skills, self-games and duplicate pairs must end in an error or in finite
  results, never a panic.
- The lower-case json tags of `PeriodGame` pinned by a test, per `AGENTS.md` line 66.

## What it changes and what it costs

New production file `glicko2/batch.go` (the type, the function, the grouping and the checks;
functions under 30 lines and the file under 300, per `AGENTS.md` line 9) with
`glicko2/batch_test.go`, a runnable `Example` that the README's "A rating period" section
(`README.md` lines 126 to 137) copies, the `ErrSelfGame` sentinel with its rows in
`glicko2/errors_test.go` (`TestSentinels`, `glicko2/errors_test.go` line 13), two or three new
lines in the glicko2 block of the public-surface oracle
(`internal/architecture/surface_oracle_online_test.go` lines 46 to 68) and a glossary row for
the keyed `Period game` in `docs/DOMAIN_LANGUAGE.md`. No layer row changes: `glicko2` already
sits in the algorithms layer (`internal/architecture/layers_test.go` lines 52 to 65). The
FEATURES row of `glicko2` (`FEATURES.md` line 49) and the CHANGELOG follow when it lands.

## Open questions for the owner

- Name: `RatePeriods` or `RatePeriodAll`; the plural means the period of every player, not several periods.
- A nil priors map: every player a newcomer, as chosen, or a rejection?
- Empty games: idle the whole roster, as chosen, or reject the quiet period?
- Multi-period carry-forward: wait for an application that asks, as chosen, or build now?
- The grouping core: keep it in `glicko2`, as chosen, or extract it to `internal/duel` for a future `glicko` twin?

## Sources

- `AGENTS.md`, `docs/DOMAIN_LANGUAGE.md`, `ROADMAP.md` (line 18), read 2026-12-26.
- `docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md`, task T1 at line 200, read 2026-12-26.
- `glicko2/period.go`, `glicko2/glicko2.go`, `glicko2/rate_test.go`, `glicko2/example_test.go`, `glicko2/period_test.go`, `glicko2/golden_test.go`, `glicko2/glicko2_test.go`, `glicko2/errors_test.go`, read 2026-12-26.
- `glicko/period.go`, `rating/table.go`, `rating/errors.go`, `internal/duel/duel.go`, read 2026-12-26.
- `internal/architecture/layers_test.go`, `internal/architecture/surface_oracle_online_test.go`, read 2026-12-26.
- `README.md` lines 126 to 137, `FEATURES.md` line 49, read 2026-12-26.
- Mark Glickman, "Example of the Glicko-2 system" (2012), http://www.glicko.net/glicko/glicko2.pdf, fetched 2026-12-26; the local copy sits under `~/.cache/go-rating/glicko2-batching-note/` and is never committed.
