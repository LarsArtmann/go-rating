# Domain Language

This file is the ubiquitous language of this library in the sense of Domain-Driven Design: one shared vocabulary that users, contributors, documentation, code comments and conversations all use with exactly one meaning. When a word is defined here, it is always meant as defined here and never as a looser synonym. A rating is a `Score`, a competitor's strength estimate is a `Skill`, and a description of how a match finished is a `Match`; other words are not used for those things.

The file describes the intended model, and the code is the source of truth for what exists. Every definition below was taken from the Go declarations and their doc comments; nothing here is aspirational. Where the two drift apart, the code wins and this file is corrected in the same change.

## Product Vision

A library of rating algorithms for Go applications that rank competitors from match results. Every algorithm implements the same contract and is verified against the same conformance suite and recovery simulation. The library has no dependencies beyond the standard library.

## Glossary

### Core Entities

| Term               | Definition                                                                                                                                                                                                 | Context                             |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| Skill              | `Skill` (`rating/rating.go`): a system's estimate of one competitor's strength, read through `Score`. Each algorithm package defines its own concrete type.                                                | `rating`                            |
| Score              | `Score()`: the point estimate of a `Skill` on its system's native scale.                                                                                                                                   | `rating`                            |
| Uncertain          | `Uncertain` (`rating/rating.go`): a `Skill` that also reports its standard deviation through `Uncertainty`.                                                                                                | `rating`                            |
| Uncertainty        | `Uncertainty()`: the standard deviation of the true strength around `Score`.                                                                                                                               | `rating`                            |
| Competitor         | The entity a `Skill` belongs to: a player, or a team member in a `TeamSystem`. A competitor is also called a side when it is the only member of that side.                                                 | everywhere                          |
| Side               | One participant of a `Match`; in `Rate` it has exactly one member, in `RateTeams` it is a team.                                                                                                            | `rating`                            |
| Team               | A side made of several competitors; `RateTeams` and `Table.RecordTeams` rate teams.                                                                                                                        | `rating`, `trueskill`, `openskill`  |
| Member             | One competitor of a side; `Match.Weights` has one weight per member.                                                                                                                                       | `rating`                            |
| Match              | `Match` (`rating/rating.go`): how the sides of a match finished, as `Ranks` and `Weights`.                                                                                                                 | `rating`                            |
| Rank               | `Match.Ranks`: the finishing position per side; lower is better, equal ranks tie, nil means the input order is the finishing order.                                                                        | `rating`                            |
| Weight             | `Match.Weights`: per side and member, how much of the match a member played; finite and non-negative, nil means everyone fully.                                                                            | `rating`                            |
| Full participation | A weight of exactly 1; the only weight a pairwise duel accepts, any other returns `ErrUnsupported`.                                                                                                        | `rating/pairwise.go`                |
| Outcome            | `Outcome` (`rating/rating.go`): the result of a match from one side's point of view: `Loss`, `Draw` or `Win`.                                                                                              | `rating`                            |
| Win                | A won match; `Points` returns 1, `Opposite` returns `Loss`.                                                                                                                                                | `rating`                            |
| Draw               | A tied match; `Points` returns 0.5, `Opposite` returns `Draw`.                                                                                                                                             | `rating`                            |
| Loss               | A lost match; `Points` returns 0, `Opposite` returns `Win`.                                                                                                                                                | `rating`                            |
| Tie                | `Tie(sides)`: a `Match` whose sides all share rank 0. The word names the match shape; `Draw` names the `Outcome`.                                                                                          | `rating`                            |
| Points             | `Outcome.Points()`: 1, 0.5 or 0 on the usual scale; also the unit of `ExpectedScore`.                                                                                                                      | `rating`                            |
| Prior, posterior   | The skills before and after a match is rated; `Rate` takes priors and returns posteriors and never modifies its inputs.                                                                                    | `rating`                            |
| Newcomer           | A competitor with no history; `System.Newcomer()` returns the skill such a competitor starts from.                                                                                                         | `rating`                            |
| System             | `System[S]` (`rating/system.go`): the contract every rating algorithm implements: `Newcomer` and `Rate`.                                                                                                   | `rating`                            |
| Duel               | As a verb, `Duel[S]`: a `System` that also rates one competitor against another through `Duel`. As a noun, one match between two sides.                                                                    | `rating`                            |
| TeamSystem         | `TeamSystem[S]` (`rating/system.go`): a `System` that also rates teams through `RateTeams`.                                                                                                                | `rating`                            |
| Predictor          | `Predictor[S]` (`rating/system.go`): a system that estimates `ExpectedScore` before a match.                                                                                                               | `rating`                            |
| Expected Score     | `ExpectedScore(skills)`: for each side, its expected points from playing every other side once, averaged with more than two sides. A shape the system cannot predict returns `ErrUnsupported`.             | `rating`                            |
| WinPredictor       | `WinPredictor[S]` (`rating/system.go`): a system that forecasts one competitor against another as `WinProbability` and `DrawProbability`.                                                                  | `rating`                            |
| Win Probability    | `WinProbability(a, b)`: the probability that a beats b when draws are impossible.                                                                                                                          | `rating`, `openskill`, batch models |
| Draw Probability   | `DrawProbability(a, b)`: the probability that a match between a and b is a draw. Also an OpenSkill option, see below.                                                                                      | `rating`                            |
| Conservative score | `Conservative(s, z)` (`rating/rating.go`): `Score` minus z standard deviations; the pessimistic ranking key. `openskill.Ordinal` is the fixed form with three sigmas.                                      | `rating`, `openskill`               |
| Confidence         | `Confidence(s, newcomer)`: 0 at a newcomer's uncertainty, approaching 1 as uncertainty shrinks; clamped to 0..1.                                                                                           | `rating`                            |
| Sentinel error     | One of the package-level `Err` values (`ErrTooFewSides`, `ErrRankCount`, `ErrNegativeRank`, `ErrWeightCount`, `ErrInvalidWeight`, `ErrNonFiniteSkill`, `ErrUnsupported`, ...) that a rejected input wraps. | all packages                        |
| Option             | A function that sets one setting while a system or a fit is built: `elo.Option`, `glicko.Option`, and so on.                                                                                               | all packages                        |
| Default            | `Default()`: the system with its author's or reference implementation's settings.                                                                                                                          | all system packages                 |
| Initial            | An `Option` that sets the skill a `Newcomer` starts from.                                                                                                                                                  | `elo`, `glicko`, `glicko2`          |

### Adapters and Records

| Term             | Definition                                                                                                                                                                            | Context              |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------- |
| Pairwise         | `Pairwise(duel)` (`rating/pairwise.go`): turns a two-sided `Duel` into a `System` for any number of sides by replaying the match as one duel per ordered pair of sides in rank order. | `rating`             |
| Carry forward    | In a pairwise replay, each side's posterior of one duel is the prior of its next duel.                                                                                                | `rating/pairwise.go` |
| Any              | `Any` (`rating/erase.go`): the type alias for `System[Skill]`, for applications that choose the system at runtime.                                                                    | `rating`             |
| Erase            | `Erase(system)`: wraps a typed `System` so it can be used through `Any`, hiding the concrete skill type.                                                                              | `rating`             |
| Erased system    | The value `Erase` returns: it is only a `System`, so a `Duel`, `TeamSystem` or predictor ability of the wrapped system is not available through it.                                   | `rating`             |
| ErrSkillType     | The error `Erase`d `Rate` wraps when a skill is nil or not of the wrapped system's concrete skill type.                                                                               | `rating/erase.go`    |
| ErrDuplicateKey  | The error a `Table` returns when the same competitor key appears on two sides of one match.                                                                                           | `rating/table.go`    |
| ErrNotTeamSystem | The error `RecordTeams` returns when the table's system is not a `TeamSystem`.                                                                                                        | `rating/table.go`    |
| Table            | `Table[K, S]` (`rating/table.go`): holds the current skill of every competitor and applies matches to it with its system; not safe for concurrent use.                                | `rating`             |
| Key              | The comparable value that identifies a competitor in a `Table`.                                                                                                                       | `rating/table.go`    |
| Known            | A competitor is known when the `Table` stores a skill for it; an unknown competitor is rated from the `Newcomer` skill.                                                               | `rating/table.go`    |
| Recorded         | `Recorded[K, S]`: one competitor's state before a match was recorded: `Key`, `Skill` and `Known`.                                                                                     | `rating/table.go`    |
| Snapshot         | `Snapshot[K, S]`: the prior state of every competitor of one match, in side order; what `Record` and `RecordTeams` return.                                                            | `rating/table.go`    |
| Record           | `Table.Record`: applies a match with one competitor per side and returns its `Snapshot`. `RecordTeams` is the same for teams.                                                         | `rating/table.go`    |
| Restore          | `Table.Restore(snapshot)`: writes a snapshot back and forgets competitors that were unknown, undoing the recording that produced it.                                                  | `rating/table.go`    |
| Standing         | `Standing[K, S]`: one known competitor and the skill it is ranked on.                                                                                                                 | `rating/table.go`    |
| Standings        | `Table.Standings()`: the known competitors sorted by descending `Score`; equal scores keep first-seen order.                                                                          | `rating/table.go`    |

### Verification Terms

| Term              | Definition                                                                                                                                                                           | Context                  |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------ |
| Conformance suite | The tests `ratingtest.Assert` runs a `System` through; a system conforms when they report no violation. The entry points are `Assert` and `Recovery` in `ratingtest`.                | `ratingtest`             |
| Assert            | `Assert(t, system, options...)` (`ratingtest/conformance.go`): runs the checks that define the `rating.System` contract against one system.                                          | `ratingtest`             |
| Violation         | One failed case of the conformance suite: reported to the test, or to the slice of `Collect`.                                                                                        | `ratingtest`             |
| Sides             | `Sides(n)`: the `Option` that declares the largest number of sides the system rates; with 2 the suite skips its three-side checks.                                                   | `ratingtest`             |
| Side advantage    | The fact that the first side of a two-sided match has an advantage, so a tie between equal skills may change the two sides differently.                                              | `ratingtest`             |
| SideAdvantage     | `SideAdvantage()`: the declaration of a side advantage; the suite then skips its tie symmetry checks.                                                                                | `ratingtest`             |
| Collect           | `Collect(failures)`: the `Option` that records violations in a slice instead of failing the test.                                                                                    | `ratingtest`             |
| Recovery          | `Recovery(t, system, want)` (`ratingtest/recovery.go`): a simulation of 3200 matches between 16 competitors of known strength, after which the scores must recover the true ranking. | `ratingtest`             |
| True strength     | The known strength a simulated competitor has on a logit scale, which the simulation samples match winners from.                                                                     | `ratingtest/recovery.go` |
| Rank correlation  | Spearman's rank correlation between final `Score` and true strength; `Recovery` requires at least the wanted value.                                                                  | `ratingtest/recovery.go` |

### Online Systems

Online systems update skills match by match.

| Term                      | Definition                                                                                                                                                                        | Context                             |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| Elo                       | `Elo`: the classic Elo rating system (`elo/elo.go`); a `Duel` that rates many-sided matches through `Pairwise`, and a `Predictor`.                                                | `elo`                               |
| K-factor                  | The biggest rating change one match can cause; set with `K`. Default 32.                                                                                                          | `elo`                               |
| Home advantage            | `HomeAdvantage`: the rating bonus the home side, the first side of a duel, gets in the update; a side advantage.                                                                  | `elo`                               |
| Glicko                    | `Glicko`: Mark Glickman's original Glicko system (`glicko/glicko.go`): a rating and a rating deviation updated per rating period.                                                 | `glicko`                            |
| Rating                    | The point estimate of a Glicko or Glicko-2 skill on its scale; the field `Rating` of their `Skill`. An Elo skill consists of only a rating.                                       | `elo`, `glicko`, `glicko2`          |
| Rating deviation          | The standard deviation `Deviation` of a Glicko or Glicko-2 skill; returned by `Uncertainty`.                                                                                      | `glicko`, `glicko2`                 |
| Rating period             | The block of games a Glicko or Glicko-2 update consumes at once: `RatePeriod(player, opponents, outcomes)` rates one period.                                                      | `glicko`, `glicko2`                 |
| Idle                      | `Idle(player, periods)`: the skill after one or more rating periods without a game; only the deviation grows.                                                                     | `glicko`, `glicko2`                 |
| C                         | `C(c)`: the Glicko rating-period constant that sets how fast `Idle` grows the deviation.                                                                                          | `glicko`                            |
| Glicko-2                  | `Glicko2`: the Glicko-2 system (`glicko2/glicko2.go`): rating, deviation and volatility on a transformed internal scale of mu and phi.                                            | `glicko2`                           |
| Volatility                | The expected fluctuation of a competitor's strength; the field `Volatility` of a Glicko-2 skill.                                                                                  | `glicko2`                           |
| Tau                       | In Glicko-2, `Tau`: the system constant that constrains volatility changes over time. In TrueSkill and OpenSkill, `Tau`: the dynamics factor the skill drifts by between matches. | `glicko2`, `trueskill`, `openskill` |
| TrueSkill                 | `TrueSkill`: Microsoft's TrueSkill system (`trueskill/trueskill.go`), a `TeamSystem` with a Gaussian skill.                                                                       | `trueskill`                         |
| Mu                        | The mean of a skill: field `Mu` of the TrueSkill and OpenSkill `Skill`, and the `Option` that sets a newcomer's mean.                                                             | `trueskill`, `openskill`            |
| Sigma                     | The standard deviation of a skill: field `Sigma`, returned by `Uncertainty`, and the `Option` that sets a newcomer's deviation.                                                   | `trueskill`, `openskill`            |
| Beta                      | `Beta`: the standard deviation of a competitor's performance around the skill, the performance noise.                                                                             | `trueskill`, `openskill`            |
| DrawProbability           | `DrawProbability(p)`: the TrueSkill `Option` that sets the assumed chance of a tie; not the method of the same name.                                                              | `trueskill`                         |
| OpenSkill                 | `OpenSkill`: a rating system using one of the five Weng-Lin models (`openskill/openskill.go`); a `TeamSystem`, `Predictor` and `WinPredictor`.                                    | `openskill`                         |
| Weng-Lin model            | One of the five models `Model` selects, each with a full or partial pair approximation.                                                                                           | `openskill`                         |
| PlackettLuce              | The `Model` `PlackettLuce`: Plackett-Luce with the full pair approximation; the model of `openskill.Default`.                                                                     | `openskill`                         |
| BradleyTerryFull          | The `Model` `BradleyTerryFull`: Bradley-Terry with the full pair approximation.                                                                                                   | `openskill`                         |
| BradleyTerryPartial       | The `Model` `BradleyTerryPartial`: Bradley-Terry with the partial pair approximation.                                                                                             | `openskill`                         |
| ThurstoneMostellerFull    | The `Model` `ThurstoneMostellerFull`: Thurstone-Mosteller with the full pair approximation.                                                                                       | `openskill`                         |
| ThurstoneMostellerPartial | The `Model` `ThurstoneMostellerPartial`: Thurstone-Mosteller with the partial pair approximation.                                                                                 | `openskill`                         |
| Kappa                     | `Kappa`: the OpenSkill `Option` that sets the floor keeping variances positive.                                                                                                   | `openskill`                         |
| Ordinal                   | `Ordinal(s)`: OpenSkill's conservative ranking key, mu minus three sigma.                                                                                                         | `openskill`                         |
| PredictWin                | `PredictWin(teams)`: the probability of each team winning the match; `ExpectedScore` is this per side.                                                                            | `openskill`                         |
| PredictDraw               | `PredictDraw(teams)`: the probability that a match ends in a draw.                                                                                                                | `openskill`                         |
| ErrOverflow               | The error OpenSkill returns when the update overflowed for the given skills.                                                                                                      | `openskill`                         |
| ErrInvalidOption          | The error each package returns when an option, setting or skill value is one the system cannot use.                                                                               | all packages                        |

### Batch Models

Batch models fit every skill at once from a dataset of recorded results.

| Term                      | Definition                                                                                                                                          | Context                                    |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------ |
| Batch model               | A statistical model fitted over a whole dataset: Bradley-Terry, Plackett-Luce or Davidson. Not a `System`.                                          | `bradleyterry`, `plackettluce`, `davidson` |
| Dataset                   | `Dataset[K]`: the recorded results behind a fit; what `Add` and similar methods fill and `Fit` reads.                                               | batch models                               |
| Bradley-Terry             | The model of `bradleyterry`: each pairwise comparison is won by one of two competitors with a probability from both abilities.                      | `bradleyterry`                             |
| Comparison                | One decided game that `Dataset.Add(winner, loser)` records.                                                                                         | `bradleyterry`, `davidson`                 |
| Plackett-Luce             | The model of `plackettluce`: a ranking is drawn step by step, each step picking the next competitor with a probability from the abilities.          | `plackettluce`                             |
| Ranking                   | One full or partial order from best to worst that `Dataset.AddRanking(order)` records.                                                              | `plackettluce`                             |
| Davidson                  | The model of `davidson`: Bradley-Terry extended so that two competitors can tie.                                                                    | `davidson`                                 |
| Tie parameter             | The Davidson parameter `tie` that scales the chance of a tie; one value for the whole fit, returned as `Result.Tie`.                                | `davidson`                                 |
| Ability                   | The natural logarithm of a competitor's strength on the model's scale; the field `Ability` of the batch models' `Skill`, returned by `Score`.       | batch models                               |
| Worth                     | The exponentiated ability, the strength itself; a quantity of the formulas, not exported.                                                           | batch models                               |
| Fit                       | `Fit(data, options...)`: the maximum-likelihood estimate of every ability (and the tie parameter for Davidson) on the dataset.                      | batch models                               |
| Log-likelihood            | `LogLikelihood`: the log-likelihood of given skills on the dataset; the quantity `Fit` maximizes.                                                   | batch models                               |
| Result                    | `Result[K]`: what the Davidson `Fit` returns: the `Skills` map and the `Tie` parameter.                                                             | `davidson`                                 |
| Minorization-maximization | Hunter's algorithm the fits use: an iterative update that never lowers the log-likelihood.                                                          | batch models                               |
| Convergence               | The state of a fit whose latest iteration changed the abilities by less than the tolerance; otherwise `ErrNoConvergence` after the iteration limit. | batch models                               |
| Tolerance                 | `Tolerance(tol)`: the `Option` that sets the convergence tolerance of a `Fit`.                                                                      | batch models                               |
| MaxIterations             | `MaxIterations(n)`: the `Option` that sets the update limit of a `Fit`.                                                                             | batch models                               |
| Connected                 | A dataset whose comparison graph links every competitor to every other; `Fit` rejects a disconnected one with `ErrDisconnected`.                    | `bradleyterry`, `davidson`                 |
| TieProbability            | `TieProbability(a, b, tie)`: the chance that a and b tie under a Davidson model.                                                                    | `davidson`                                 |
| Elo                       | `Elo(s)`: the batch-model function that converts an ability to the Elo scale.                                                                       | batch models                               |

## How to use this file

- Keep each definition to one or two sentences.
- Add a term when the code adds a concept.
- Use these terms in code, docs and conversations.
- Check this file first when a word is unclear.
- A term the code does not have yet is marked `[PLANNED]`, and this file contains no such marker today.
