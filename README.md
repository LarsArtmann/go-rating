# go-rating

> Rating algorithms for Go, behind one contract and each one verified: Elo, Glicko, Glicko-2, TrueSkill, OpenSkill, Whole-History Rating, Bradley-Terry, Plackett-Luce and Davidson.

## Why

Rating code is easy to write and hard to trust: an update that looks plausible can be wrong in the second decimal, and a rating from one algorithm can be handed to another without anyone noticing. `go-rating` takes both risks out of your hands.

- **One contract.** Every online system implements the same small interface, `rating.System`, so a leaderboard, an undo-able match record or a simulation is written once and works with every algorithm.
- **Typed skills.** Each algorithm owns its skill type. A Glicko-2 skill handed to TrueSkill is a compile-time error, not a wrong number.
- **Verified algorithms.** Every expected value in the tests comes from a paper's worked example or from a reference implementation that was executed, never from the code under test.
- **Nothing else.** The module requires the standard library and one first-party dependency for coded errors; its tests use the standard library only. It never mutates an input, never rounds a result and never panics on bad input.

## Status

Released as `v0.1.0`. Before 1.0 the API may still change between minor versions, so pin the version your application is tested with. [FEATURES.md](FEATURES.md) holds the honest inventory of what works, what is partial and what is planned.

The documentation website is at <https://go-rating.lars.software>: every page of it is generated from the published source of a release, so it shows no number that a test of this repository does not assert.

## Installation

```bash
go get github.com/larsartmann/go-rating
```

To work against the `master` branch instead of a release, point a `replace` directive at a checkout of this repository:

```go
module example.com/yourapp

go 1.27

require github.com/larsartmann/go-rating v0.0.0

replace github.com/larsartmann/go-rating => ../go-rating
```

## Quick start

Rate a match between two players and keep their ratings in a table:

```go
package main

import (
	"fmt"

	"github.com/larsartmann/go-rating/elo"
	"github.com/larsartmann/go-rating/rating"
)

func main() {
	table := rating.NewTable[string, elo.Skill](elo.Default())

	_, err := table.Record([]string{"ada", "bob"}, rating.Match{})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, s := range table.Standings() {
		fmt.Printf("%s %.2f\n", s.Key, s.Skill.Rating)
	}
}
```

```text
ada 1516.00
bob 1484.00
```

`rating.Match{}` with no ranks means the sides finished in input order: `ada` won. `Record` returns the prior state of every competitor, and `table.Restore(snapshot)` undoes the recording exactly.

## Choosing an algorithm

| Package        | Model                           | Use it for                                                  | Expected values from                      |
| -------------- | ------------------------------- | ----------------------------------------------------------- | ----------------------------------------- |
| `elo`          | Elo                             | The classic rating, one number per competitor               | Closed-form values                        |
| `glicko`       | Glicko                          | A rating with a rating deviation, updated per rating period | Glickman's 1999 worked example            |
| `glicko2`      | Glicko-2                        | Glicko plus a volatility for each competitor                | Glickman's 2012 worked example            |
| `trueskill`    | TrueSkill                       | Teams, ties and partial participation                       | The reference implementation's test suite |
| `openskill`    | OpenSkill, five Weng-Lin models | Fast Bayesian updates with the model as a choice            | The reference implementation's data       |
| `bradleyterry` | Bradley-Terry                   | Fitting pairwise wins over a whole dataset                  | Closed form and an independent optimizer  |
| `plackettluce` | Plackett-Luce                   | Fitting full or partial rankings over a whole dataset       | Closed form and an independent optimizer  |
| `davidson`     | Davidson                        | Bradley-Terry with ties                                     | Closed form and an independent optimizer  |
| `whr`          | Whole-History Rating            | A rating per day for a strength that changes over time      | The author's implementation, executed     |

The first five are online systems: they update skills match by match and implement `rating.System`. The last four are batch models: they fit every skill at once over a `Dataset` of recorded results.

## Usage

Every snippet below is the computation of a runnable example in the package's tests, without its error handling and printing; the comment is the output that the test run asserts.

### A duel

```go
system := elo.Default()

winner, loser, err := system.Duel(system.Newcomer(), system.Newcomer(), rating.Win)
// Output: 1516.00 1484.00
```

Two more options key on the rating: `Floor` sets a rating nobody falls below, and `Schedule` sets a K-factor that follows the prior rating in bands. Two presets return the options of their federation: `elo.FIDEBands` rates with K 20 under 2400 and K 10 from 2400 on, so the system above built with `elo.New(elo.FIDEBands()...)` splits two newcomers by ten points, and `elo.USChessFloor` lets no rating fall below 100.

```go
winner, loser, err := system.Duel(system.Newcomer(), system.Newcomer(), rating.Win)
// Output: 1510.00 1490.00
```

### Teams, ties and three-sided matches

TrueSkill rates teams of any size, with ties and with members who played only part of the match. A `Match` carries one rank per side; equal ranks tie.

```go
system := trueskill.Default()

rated, err := system.Rate([]trueskill.Skill{system.Newcomer(), system.Newcomer()}, rating.Match{})
// Output: 29.40 20.60
```

Before the match, `system.Quality(teams)` says how even the pairing is, and `system.PredictWin(teams)` returns each team's probability of finishing first, for any number of teams; with two teams it equals `WinProbability`.

A system that only knows duels rates a match with any number of sides through the `Pairwise` adapter, which replays it as one duel per pair of sides:

```go
system := rating.Pairwise(elo.Default())
newcomers := []elo.Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

post, err := system.Rate(newcomers, rating.Match{Ranks: []int{0, 1, 1}})
// Output:
// 1531.26
// 1484.03
// 1484.70
```

### A rating period

Glicko and Glicko-2 rate every game of a rating period at once, and `Idle` grows only the deviation of a competitor who did not play:

```go
system := glicko2.Default()
player := glicko2.Skill{Rating: 1500, Deviation: 200, Volatility: 0.06}
opponent := glicko2.Skill{Rating: 1400, Deviation: 30, Volatility: 0.06}

after, err := system.RatePeriod(player, glicko2.Game{Opponent: opponent, Outcome: rating.Win})
// Output: rating 1563.56, deviation 175.40, volatility 0.06
```

For a whole roster, `glicko2.RatePeriods` rates one period at once: it takes a map of priors, where a player the map does not list starts from the newcomer skill, and a list of `PeriodGame` values, each game entered once. A player of the map without a game idles.

```go
system := glicko2.Default()
priors := map[string]glicko2.Skill{"anna": system.Newcomer(), "bela": system.Newcomer()}
games := []glicko2.PeriodGame[string]{
	{Player: "anna", Opponent: "bela", Outcome: rating.Win},
}

after, err := glicko2.RatePeriods(system, priors, games)
// Output: anna 1662.31, bela 1337.69
```

### Five models behind one API

OpenSkill rates and forecasts with any of its five models; `openskill.Default` is the Plackett-Luce model.

```go
system := openskill.Default()
teams := []openskill.Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

rated, err := system.Rate(teams, rating.Match{Ranks: []int{0, 1, 2}})
// Output:
// 27.87
// 25.72
// 21.41
```

`PredictWin` and `PredictDraw` forecast a match before it is played, and `ExpectedScore` returns each side's expected points; with more than two sides the quantity is the one the system's doc comment names, here the probability of winning the match.

Two settings of the reference are options: `Epsilon` sets the draw margin of the two Thurstone-Mosteller models, and `PairingWindow` the window of the two partial pair approximations. Built with `openskill.New(openskill.ThurstoneMostellerPartial, openskill.Epsilon(0.5))`, the same three newcomers rate as follows.

```go
teams := []openskill.Skill{system.Newcomer(), system.Newcomer(), system.Newcomer()}

rated, err := system.Rate(teams, rating.Match{Ranks: []int{0, 1, 2}})
// Output:
// 27.13
// 25.00
// 22.87
```

### A batch fit

The batch models fit strengths over a whole dataset. This is Bradley-Terry over three wins and one loss:

```go
data := bradleyterry.NewDataset[string]()
for range 3 {
	data.Add("sweden", "denmark")
}

data.Add("denmark", "sweden")
skills, _ := bradleyterry.Fit(data)
// Output:
// sweden 0.5493
// denmark -0.5493
```

An ability is the natural logarithm of a strength, centred so that the abilities sum to zero; `bradleyterry.Elo` converts it to the Elo scale.

### Whole-History Rating

`whr` rates a whole history at once and returns one rating per competitor and day, so it can show how a strength changed over time. Add each game with its day, fit, then read a rating with `At` for any day or `On` for a day the competitor played. The package documentation has the details.

### A system chosen at runtime

When configuration names the algorithm, `rating.Erase` hides the concrete skill type behind `rating.Skill`:

```go
system := rating.Erase(elo.Default())

post, err := system.Rate([]rating.Skill{system.Newcomer(), system.Newcomer()}, rating.Match{})
// Output:
// 1516.00
// 1484.00
```

An erased system is only a `System`: a `Duel`, a `TeamSystem` or a predictor is reached through the concrete system.

### Errors

Every error the library returns is a coded error of go-error-family with a code of `<package>.<condition>`, such as `rating.rank_count`, and a family, so a caller can classify it without parsing the message. Its message states what was found and what is required, with no cause wrapped below it. `errors.Is` matches a sentinel by code and family, and `errorfamily.Code` and `errorfamily.Classify` read them back:

```go
import (
	"errors"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-rating/rating"
)

err := rating.CheckMatch([]int{1, 1}, rating.Match{Ranks: []int{0}})

sentinel := errors.Is(err, rating.ErrRankCount)
code, family := errorfamily.Code(err), errorfamily.Classify(err)
// Output:
// [rejection:rating.rank_count] Ranks has 1 entry for 2 sides, but every side needs one
// true
// rating.rank_count rejection
```

## Verifying a system of your own

A new algorithm passes `ratingtest.Assert(t, system)`, the conformance suite for the `rating.System` contract, and `ratingtest.Recovery(t, system, want)`, which simulates matches between competitors of known strength and requires their final scores to recover the true ranking. [CONTRIBUTING.md](CONTRIBUTING.md) walks through adding a system, and [docs/DOMAIN_LANGUAGE.md](docs/DOMAIN_LANGUAGE.md) defines every term the code uses.

## Contributing

```bash
go test ./... -race -count=1 -cover # tests with the race detector and coverage
buildflow                         # the quality gate
```

Read [CONTRIBUTING.md](CONTRIBUTING.md) before the first change.

## License

[MIT](LICENSE)

## Acknowledgements

The algorithms are the work of their authors: Elo by Arpad Elo, Glicko and Glicko-2 by Mark E. Glickman, TrueSkill by Microsoft Research, the Weng-Lin models by Weng and Lin, Bradley-Terry, Plackett-Luce, Davidson, and Whole-History Rating by Rémi Coulom.

Three reference implementations were executed for the expected values that verify this library. The Go code is an original implementation of the published algorithms; no reference code was copied. Licence lines read on 2026-12-07:

- [sublee/trueskill](https://github.com/sublee/trueskill): BSD licence, Copyright (c) 2012-2016 by Heungsub Lee.
- [openskill.py](https://github.com/vivekjoshy/openskill.py): MIT licence, Copyright (c) 2024 Vivek Joshy.
- CWHR, Rémi Coulom's Whole-History Rating implementation: MIT licence, Copyright (c) 2005 Rémi Coulom.
