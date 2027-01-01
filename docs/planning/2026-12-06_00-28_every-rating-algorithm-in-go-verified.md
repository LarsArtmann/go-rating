# go-rating: every rating algorithm in Go, each one verified

> **Status:** plan of record, written 2026-12-06 00:28 CET before any library code existed.
> **Superseded — the finishing plan of `2026-12-06_08-27_from-first-green-to-a-clean-public-v0.1.0.md`, written 08:27 the same day, carries every item that was still open; the contract and conventions below still apply, and section 12 logs the execution.**
> **Owner rule:** this repository must not reference the name of the application it was
> seeded from, anywhere (code, docs, commits, metadata). The grep gate is run by the
> manager before every commit and before the push.
> **Working mode:** the manager plans, dispatches, verifies and commits. Every file is
> written by one subagent per prompt and checked with one command.

## 1. Context

`go-rating` is a new Go library for skill ratings. It was seeded from the pairwise rating
seam of an event-sourced comparison platform (Elo, Glicko-2, a simplified TrueSkill) and is
now its own project with a wider goal: **the most comprehensive rating library in Go where
every algorithm is verified against published reference values**.

### 1.1 What exists on GitHub (survey of 2026-12-05)

Numbers come from a GitHub API scan; they were not re-verified afterwards.

| Family               | Repository               | Stars | Teams | Last push      | License      |
| -------------------- | ------------------------ | ----- | ----- | -------------- | ------------ |
| TrueSkill            | `fasmat/trueskill`       | 19    | yes   | 2026-12-04     | MIT          |
| TrueSkill            | `mafredri/go-trueskill`  | 26    | no    | 2019           | none         |
| OpenSkill (Weng-Lin) | `intinig/go-openskill`   | 16    | yes   | 2026-11-02     | MIT          |
| Glicko-2             | `zelenin/go-glicko2`     | 16    | no    | 2023, archived | MIT          |
| Glicko-2             | `treepeck/glicko`        | 0     | no    | 2026-03-02     | MPL-2.0      |
| Elo                  | `kortemy/elo-go`         | 44    | yes   | 2019           | MIT          |
| Bradley-Terry        | `seanhagen/bradleyterry` | 12    | no    | 2019           | BSD-3-Clause |

Gaps in Go that this library closes:

- No Go library implements more than one family (no Glicko + TrueSkill together).
- No Go library uses generics in its public API; states are untyped or interface-boxed.
- No Go implementation of Whole-History Rating, TrueSkill 2 or Elo-MMR exists.
- No Go library documents verification against the original papers' worked examples.

### 1.2 Findings about the seeding implementation (errata)

The platform's in-house `rating` package is correct for Elo and Glicko-2 but is **not** the
reference TrueSkill: it uses a closed-form one-versus-one update that moves a default winner
to about 33.41 where Microsoft's algorithm yields 29.396. It is also instant-only (no rating
periods), has no teams, ties or partial play, and rounds Elo to two decimals. The new library
implements the published algorithms; the platform's migration is a follow-up there.

### 1.3 Constraints

- Module `github.com/larsartmann/go-rating`, Go 1.27 (`go 1.27`, major.minor only), MIT.
- **Zero dependencies**: standard library only, in tests too (property tests use
  `testing/quick` and seeded `math/rand/v2`; `gopter` is deliberately excluded).
- No panics, no `init` functions, no package-level mutable state, no goroutines.
- Files under 300 lines, functions under 30 lines, no `any`, no magic numbers.
- Inputs are never mutated, results are never rounded, every update is deterministic.
- Fleet conventions: BuildFlow (`.buildflow.yml`), `flake.nix`, `AGENTS.md`, `STACK.md`,
  `docs/DOMAIN_LANGUAGE.md`, ADRs, `FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md`,
  `CHANGELOG.md`, `SECURITY.md`, `CONTRIBUTING.md`.

## 2. Target

### 2.1 Version 0.1.0 (this execution)

| Package        | Algorithm                                        | Verified by                                 |
| -------------- | ------------------------------------------------ | ------------------------------------------- |
| `rating`       | Core types, `Pairwise` adapter, `Erase`, `Table` | unit tests, conformance suite               |
| `ratingtest`   | Conformance suite + order-recovery simulation    | negative controls                           |
| `elo`          | Elo with K, initial rating, home advantage       | closed-form values                          |
| `glicko2`      | Glicko-2 rating periods, inactivity              | Glickman 2012 worked example                |
| `glicko`       | Original Glicko                                  | Glickman 1999 worked example                |
| `trueskill`    | TrueSkill factor graph, teams, ties, weights     | sublee test vectors incl. Microsoft example |
| `openskill`    | 5 Weng-Lin models                                | openskill.py test data (4 scenarios each)   |
| `bradleyterry` | Bradley-Terry MM fit                             | closed form + likelihood stationarity       |
| `plackettluce` | Plackett-Luce MM fit                             | closed form + likelihood stationarity       |
| `davidson`     | Davidson model with ties                         | closed form + likelihood stationarity       |
| `whr`          | Whole-History Rating                             | only if reference vectors are obtainable    |

### 2.2 After 0.1.0 (roadmap, not this execution)

TrueSkill 2, Elo-MMR, OpenSkill scores and balance, Glicko-2 rating-period batching helper,
rating-rule presets (FIDE, USCF, five-thirty-eight), N-sided TrueSkill prediction,
documentation website, first tagged release (needs an explicit owner go), migration of the
seeding platform.

## 3. Architecture

```
go-rating/
├── rating/          core contract: Skill, Match, System, Duel, TeamSystem, Pairwise, Erase, Table
├── ratingtest/      conformance suite and order-recovery simulation for any System
├── internal/mathx/  standard normal density, distribution and inverse
├── elo/  glicko/  glicko2/  trueskill/  openskill/
├── bradleyterry/  plackettluce/  davidson/  whr/
└── docs/            ADRs, domain language, plans
```

One module, one package per algorithm (start single-module; split only when a second
consumer proves a seam). Each algorithm owns its own `Skill` value type. A wrong skill type
is a compile error in the typed layer; the erased layer reports it as an error value.

### 3.1 Core contract (the spec every package is written against)

```go
package rating // import "github.com/larsartmann/go-rating/rating"

// Skill is a system's estimate of one competitor's strength.
type Skill interface {
	Score() float64 // point estimate on the system's native scale
}

// Uncertain is a Skill that also knows its standard deviation on Score's scale.
type Uncertain interface {
	Skill
	Uncertainty() float64
}

type Outcome uint8

const (
	Loss Outcome = iota
	Draw
	Win
)

func (o Outcome) Points() float64    // 0, 0.5, 1
func (o Outcome) Opposite() Outcome  // the same match seen from the other side
func (o Outcome) String() string     // "loss", "draw", "win"

// Match describes how the sides of a match finished.
type Match struct {
	Ranks   []int       // finishing position per side; lower is better; equal ranks tie; nil = input order
	Weights [][]float64 // per side, per member; finite and non-negative; nil = everyone fully
}

func Tie(sides int) Match // all sides level

var (
	ErrTooFewSides    = errors.New("rating: a match needs at least two sides")
	ErrRankCount      = errors.New("rating: ranks need one entry per side")
	ErrNegativeRank   = errors.New("rating: ranks cannot be negative")
	ErrWeightCount    = errors.New("rating: weights need one entry per side member")
	ErrInvalidWeight  = errors.New("rating: weights must be finite and non-negative")
	ErrNonFiniteSkill = errors.New("rating: skill is not a finite number")
	ErrUnsupported    = errors.New("rating: this system does not support that match")
)

// CheckMatch validates m for a match whose sides have the given member counts.
func CheckMatch(members []int, m Match) error

// Conservative returns Score minus z standard deviations; the pessimistic ranking key.
func Conservative[S Uncertain](s S, z float64) float64

// Confidence is 0 for a newcomer's uncertainty and approaches 1 as uncertainty shrinks.
func Confidence[S Uncertain](s, newcomer S) float64

type System[S Skill] interface {
	Newcomer() S
	Rate(skills []S, m Match) ([]S, error)
}

type Duel[S Skill] interface {
	System[S]
	Duel(a, b S, outcome Outcome) (S, S, error)
}

type TeamSystem[S Skill] interface {
	System[S]
	RateTeams(teams [][]S, m Match) ([][]S, error)
}

type Predictor[S Skill] interface {
	// ExpectedScore returns each side's expected share of all points; the values sum to 1.
	ExpectedScore(skills []S) ([]float64, error)
}

type WinPredictor[S Skill] interface {
	WinProbability(a, b S) float64
	DrawProbability(a, b S) float64
}
```

`rating/rating.go` holds everything up to `Confidence`; `rating/system.go` holds the five
interfaces.

### 3.2 Adapters and ledger

```go
// rating/pairwise.go
func Pairwise[S Skill](duel Duel[S]) System[S]
// Sides are visited in rank order; each side plays every later side (win when its rank is
// better, draw when equal) and its skill carries forward. Weights other than 1 are ErrUnsupported.

// rating/erase.go
type Any interface {
	Newcomer() Skill
	Rate(skills []Skill, m Match) ([]Skill, error)
}
var ErrSkillType = errors.New("rating: skill type does not match the system")
func Erase[S Skill](system System[S]) Any

// rating/table.go
type Recorded[K comparable, S Skill] struct {
	Key   K
	Skill S
	Known bool // false when the competitor was unknown before the match
}
type Snapshot[K comparable, S Skill] []Recorded[K, S]
type Standing[K comparable, S Skill] struct {
	Key   K
	Skill S
}
type Table[K comparable, S Skill] struct{ /* unexported */ }
func NewTable[K comparable, S Skill](system System[S]) *Table[K, S]
func (t *Table[K, S]) Skill(key K) S      // Newcomer when unknown
func (t *Table[K, S]) Known(key K) bool
func (t *Table[K, S]) Len() int
func (t *Table[K, S]) Set(key K, skill S)
func (t *Table[K, S]) Record(keys []K, m Match) (Snapshot[K, S], error)
func (t *Table[K, S]) RecordTeams(teams [][]K, m Match) (Snapshot[K, S], error)
func (t *Table[K, S]) Restore(snapshot Snapshot[K, S])
func (t *Table[K, S]) Standings() []Standing[K, S] // Score descending; ties keep first-seen order
var ErrDuplicateKey   = errors.New("rating: a competitor cannot appear on two sides")
var ErrNotTeamSystem  = errors.New("rating: the system does not rate teams")
```

`Record` writes the posterior skills and returns the prior ones; `Restore` writes the prior
skills back and forgets competitors that were unknown. A failed `Record` changes nothing.

### 3.3 Conformance suite

```go
package ratingtest

// Assert verifies the System contract: inputs unchanged, result shape, finite scores,
// deterministic newcomer, reward for a win, symmetry of a tie, mirror symmetry, and
// errors for one side, wrong rank count, negative ranks, wrong weight count, bad weights.
func Assert[S rating.Skill](t testing.TB, system rating.System[S])

// Recovery simulates matches between competitors of known strength and requires
// Spearman's rank correlation between final Score and true strength of at least want.
func Recovery[S rating.Skill](t testing.TB, system rating.System[S], want float64)
```

`Recovery` uses 16 competitors with logit abilities spaced 0.5 apart, 3000 two-sided
matches drawn from a Bradley-Terry outcome model, and a fixed seed, so it is reproducible.

### 3.4 Algorithms

**elo** (file `elo/elo.go`): `Skill{Rating float64}`; options `K`, `Initial`,
`HomeAdvantage`; `Default()` = K 32, 1500, 0; `Newcomer`, `Duel`, `Rate`, `ExpectedScore`
(each side's expected share of a round-robin between the sides); `ErrInvalidOption`.
Expected score: `1 / (1 + 10^((rb - ra) / 400))`.

**glicko2** (`glicko2/glicko2.go`, `glicko2/volatility.go`): `Skill{Rating, Deviation,
Volatility}`; options `Tau`, `Initial`; `Default()` = 1500, 350, 0.06, tau 0.5 (tau must
lie in 0.3..1.2); `Newcomer`, `RatePeriod(player, opponents, outcomes)`, `Idle(player,
periods)`, `Duel`, `Rate`, `ExpectedScore`; errors `ErrInvalidOption`, `ErrNoConvergence`.
Glickman's steps 1-8; Illinois solver with tolerance 1e-6 and at most 100 iterations;
inactivity grows deviation by `sqrt(RD^2 + sigma^2)` per period, capped at the newcomer's.

**glicko** (`glicko/glicko.go`): `Skill{Rating, Deviation}`; options `C`, `Initial`;
`Default()` = 1500, 350, `c = sqrt((350^2 - 50^2) / 30)`; same method set as glicko2.

**trueskill** (`gaussian.go`, `truncate.go`, `messages.go`, `schedule.go`,
`trueskill.go`, `quality.go`): `Skill{Mu, Sigma}`; options `Mu`, `Sigma`, `Beta`, `Tau`,
`DrawProbability`; `Default()` = 25, 25/3, 25/6, 25/300, 0.1; `Newcomer`, `Rate`,
`RateTeams`, `Quality(teams)`, `Expose(skill)` (= mu - k*sigma, k = mu0/sigma0),
`ExpectedScore` (two sides only), `WinProbability`, `DrawProbability`. The schedule and
the V/W functions follow the reference implementation listed in section 6; dynamics are
additive (`sigma^2 + tau^2`); weights are clamped at 1e-4 like the reference.

**openskill** (`common.go`, `openskill.go`, one file per model): `Skill{Mu, Sigma}`;
`Model` = `PlackettLuce`, `BradleyTerryFull`, `BradleyTerryPartial`,
`ThurstoneMostellerFull`, `ThurstoneMostellerPartial`; options `Mu`, `Sigma`, `Beta`,
`Tau`, `Kappa`; `Default()` = PlackettLuce, 25, 25/3, 25/6, 25/300, 0.0001; `Newcomer`,
`Rate`, `RateTeams`, `PredictWin(teams)`, `PredictDraw(teams)`, `ExpectedScore`,
`WinProbability`, `DrawProbability`, `Ordinal` (= mu - 3 sigma). Supported: ranks, ties
(average of tied teams' mean shifts), weights. Scores, balance and sigma limits are roadmap.

**Batch models** (`bradleyterry`, `plackettluce`, `davidson`): `Dataset[K]` with `Add`,
`AddTie` (davidson) or `AddRanking` (plackettluce), `Competitors`, `Games`; `Skill{Ability}`
on the log scale with mean 0, plus `WinProbability` and `Elo` converters; `Fit(data,
options...)` with `Tolerance` (1e-10) and `MaxIterations` (1000); errors `ErrInvalidOption`,
`ErrNoGames`, `ErrDisconnected`, `ErrNoConvergence`. Davidson's `Fit` returns
`Result{Skills map[K]Skill; Tie float64}`.

**whr**: decided after the reference notes exist (see F75).

## 4. Pareto breakdown

| Share of work | Delivers | What it is                                                                                                                                               |
| ------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **1%**        | **51%**  | The core data model: `Skill`, `Match`, `System` (T03) and this plan's contract (F02). Every algorithm becomes "fill in and verify" once these are right. |
| **4%**        | **64%**  | Plus the three workhorse families with published vectors: Elo, Glicko-2, TrueSkill (T06, T07, T09-T11) and the adapters (T04).                           |
| **20%**       | **80%**  | Plus Glicko, OpenSkill, the conformance suite, repo skeleton, quality gates, README and ADRs (T02, T05, T08, T12-T14, T19-T21).                          |
| **other 20%** | **100%** | Batch models, WHR, inventory docs, independent review, shipping, follow-up, retrospective (T15-T18, T22-T27).                                            |

## 5. Comprehensive plan (tasks of 30 to 100 minutes, most important first)

Importance reflects customer value: correctness of math first, then breadth, then polish.

| ID                                                                                                                                                                                                              | Task                                                                    | Impact       | Effort      | Customer value                  | Depends on |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- | ------------ | ----------- | ------------------------------- | ---------- |
| ~~T03~~ done at `6ad0211`                                                                                                                                                                                       | ~~Core types `internal/mathx`, `rating/rating.go`, `rating/system.go`~~ | ~~critical~~ | ~~45 min~~  | ~~every consumer~~              | ~~T01~~    |
| ~~T04~~ done at `6ad0211`, `7cfefd6`                                                                                                                                                                            | ~~Adapters and ledger: `Pairwise`, `Erase`, `Table`~~                   | ~~critical~~ | ~~60 min~~  | ~~undo for event-sourced apps~~ | ~~T03~~    |
| ~~T06~~ done at `c4318d3`                                                                                                                                                                                       | ~~Elo~~                                                                 | ~~high~~     | ~~30 min~~  | ~~most-used algorithm~~         | ~~T03~~    |
| ~~T07~~ done at `c4318d3`                                                                                                                                                                                       | ~~Glicko-2 rating periods~~                                             | ~~high~~     | ~~60 min~~  | ~~default of most platforms~~   | ~~T03~~    |
| ~~T09~~ done at `c4318d3`                                                                                                                                                                                       | ~~TrueSkill factor graph~~                                              | ~~high~~     | ~~100 min~~ | ~~teams, ties, partial play~~   | ~~T03~~    |
| ~~T11~~ done at `c4318d3`, `b882a6c`                                                                                                                                                                            | ~~TrueSkill verification against reference vectors~~                    | ~~high~~     | ~~45 min~~  | ~~trust~~                       | ~~T09~~    |
| ~~T05~~ done at `7cfefd6`                                                                                                                                                                                       | ~~Conformance suite and recovery simulation~~                           | ~~high~~     | ~~60 min~~  | ~~protects every system~~       | ~~T04~~    |
| ~~T10~~ done at `c4318d3`, `b882a6c`                                                                                                                                                                            | ~~TrueSkill quality and prediction~~                                    | ~~medium~~   | ~~30 min~~  | ~~matchmaking~~                 | ~~T09~~    |
| ~~T12~~ done at `c4318d3`                                                                                                                                                                                       | ~~OpenSkill core and pipeline~~                                         | ~~high~~     | ~~60 min~~  | ~~modern fast models~~          | ~~T03~~    |
| ~~T13~~ done at `c4318d3`                                                                                                                                                                                       | ~~OpenSkill five models~~                                               | ~~high~~     | ~~100 min~~ | ~~breadth~~                     | ~~T12~~    |
| ~~T14~~ done at `c4318d3`, `b882a6c`                                                                                                                                                                            | ~~OpenSkill verification~~                                              | ~~high~~     | ~~60 min~~  | ~~trust~~                       | ~~T13~~    |
| ~~T08~~ done at `c4318d3`                                                                                                                                                                                       | ~~Glicko~~                                                              | ~~medium~~   | ~~45 min~~  | ~~breadth~~                     | ~~T03~~    |
| T19 **→ routed to TODO_LIST High impact T01 row (the flake gate; vet, race, lint and coverage were green on 2026-12-07)**                                                                                       | Quality gates: vet, race, lint, coverage, nix                           | critical     | 60 min      | production readiness            | T02, code  |
| ~~T20~~ done — all four documents exist and were verified by the docs-health audit on 2026-12-07                                                                                                                | ~~README, AGENTS, STACK, domain language~~                              | ~~high~~     | ~~60 min~~  | ~~adoption~~                    | ~~code~~   |
| T02 **→ routed to TODO_LIST High impact T01 row (the flake); TODO_LIST Medium impact T08 row (the fleet inventory)**                                                                                            | Repo skeleton and fleet config                                          | medium       | 60 min      | CI and nix                      | T01        |
| ~~T01~~ done at `1e12761`                                                                                                                                                                                       | ~~Plan, research, decisions~~                                           | ~~critical~~ | ~~60 min~~  | ~~direction~~                   | ~~-~~      |
| T23 **→ routed to TODO_LIST High impact T04 row and TODO_LIST High impact T05 row**                                                                                                                             | Independent review and fixes                                            | high         | 60 min      | catches what tests miss         | code       |
| ~~T15~~ done at `7cfefd6`                                                                                                                                                                                       | ~~Bradley-Terry~~                                                       | ~~medium~~   | ~~45 min~~  | ~~batch fitting~~               | ~~T03~~    |
| ~~T16~~ done at `7cfefd6`                                                                                                                                                                                       | ~~Plackett-Luce~~                                                       | ~~medium~~   | ~~45 min~~  | ~~batch fitting~~               | ~~T03~~    |
| ~~T17~~ done at `7cfefd6`                                                                                                                                                                                       | ~~Davidson~~                                                            | ~~medium~~   | ~~45 min~~  | ~~batch fitting with ties~~     | ~~T03~~    |
| ~~T18~~ done at `0f6f4a3`, `2865122`                                                                                                                                                                            | ~~Whole-History Rating~~                                                | ~~medium~~   | ~~100 min~~ | ~~time-varying skill~~          | ~~F75~~    |
| ~~T22~~ done (docs-health pass 2026-12-07)                                                                                                                                                                      | ~~FEATURES, TODO_LIST, ROADMAP, CHANGELOG~~                             | ~~medium~~   | ~~45 min~~  | ~~honest inventory~~            | ~~code~~   |
| T24 **→ routed to TODO_LIST High impact T06 row**                                                                                                                                                               | Commit, create GitHub repo, push                                        | critical     | 30 min      | delivery                        | all        |
| ~~T21~~ done — three records exist: `docs/adr/0001-typed-skill-cores-and-the-erased-seam.md`, `docs/adr/0002-zero-dependencies.md` and `docs/adr/0003-verified-algorithms-only.md` (the third since 2026-12-07) | ~~ADRs~~                                                                | ~~medium~~   | ~~30 min~~  | ~~durable decisions~~           | ~~T01~~    |
| ~~T26~~ done — section 12 below                                                                                                                                                                                 | ~~Execution log in this plan~~                                          | ~~low~~      | ~~15 min~~  | ~~traceability~~                | ~~T24~~    |
| ~~T27~~ done at `9759d1a`                                                                                                                                                                                       | ~~Retrospective into AGENTS.md~~                                        | ~~low~~      | ~~15 min~~  | ~~next session~~                | ~~T24~~    |
| T25 **→ routed to TODO_LIST Low impact T19 row**                                                                                                                                                                | Follow-up recorded in the seeding platform's backlog                    | low          | 15 min      | no lost work                    | T24        |

## 6. Reference material (on the manager's machine, never committed)

All files live in `/tmp/go-rating-refs/` and were downloaded from public repositories:

| Local file                                                                                                              | Source                                    | Used for                               |
| ----------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- | -------------------------------------- |
| `ts_test.py`, `trueskill__init__.py`, `trueskill_factorgraph.py`, `trueskill_backends.py`, `ts_math.py`                 | github.com/sublee/trueskill (BSD)         | TrueSkill schedule, V/W, vectors       |
| `os_pl.py`, `os_btf.py`, `os_btp.py`, `os_tmf.py`, `os_tmp.py`, `os_common.py`, `os_models_common.py`, `os_generate.py` | github.com/OpenDebates/openskill.py (MIT) | OpenSkill models                       |
| `os_data_*.json`                                                                                                        | same                                      | OpenSkill expected outputs (16 digits) |
| `glicko.txt`, `glicko2.txt`                                                                                             | glicko.net papers (Glickman 1999, 2012)   | worked examples and rules              |

The code in this library is an original Go implementation of the published algorithms; the
reference sources are read for formulas and numbers only.

## 7. Fine breakdown (one file or one command per item, at most 12 minutes)

Legend: M = manager command, S = subagent file. Sorted by importance, then impact.

| ID                                                                                                                                                                    | Item                                                       | Type  | Min    | Task    |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- | ----- | ------ | ------- |
| ~~F01~~ done — used during the execution; the vectors are hard-coded in the tests and the material now sits under `~/.cache/go-rating/refs/`, outside the repository  | ~~Reference material into `/tmp/go-rating-refs`~~          | ~~M~~ | ~~12~~ | ~~T01~~ |
| ~~F02~~ done at `1e12761`                                                                                                                                             | ~~This plan with mermaid graph~~                           | ~~M~~ | ~~12~~ | ~~T01~~ |
| ~~F03~~ done at `1e12761`, `ab319f8`                                                                                                                                  | ~~Commit plan, license, go.mod~~                           | ~~M~~ | ~~3~~  | ~~T01~~ |
| ~~F19~~ done at `6ad0211`                                                                                                                                             | ~~`internal/mathx/mathx.go`~~                              | ~~S~~ | ~~10~~ | ~~T03~~ |
| ~~F20~~ done at `6ad0211`                                                                                                                                             | ~~`internal/mathx/mathx_test.go`~~                         | ~~S~~ | ~~10~~ | ~~T03~~ |
| ~~F21~~ done at `6ad0211`                                                                                                                                             | ~~`rating/rating.go`~~                                     | ~~S~~ | ~~12~~ | ~~T03~~ |
| ~~F22~~ done at `6ad0211`                                                                                                                                             | ~~`rating/rating_test.go`~~                                | ~~S~~ | ~~10~~ | ~~T03~~ |
| ~~F23~~ done at `6ad0211`                                                                                                                                             | ~~`rating/system.go`~~                                     | ~~S~~ | ~~8~~  | ~~T03~~ |
| ~~F24~~ done at `6ad0211`                                                                                                                                             | ~~`rating/testduel_test.go`~~                              | ~~S~~ | ~~8~~  | ~~T04~~ |
| ~~F25~~ done at `6ad0211`                                                                                                                                             | ~~`rating/pairwise.go`~~                                   | ~~S~~ | ~~10~~ | ~~T04~~ |
| ~~F26~~ done at `6ad0211`                                                                                                                                             | ~~`rating/pairwise_test.go`~~                              | ~~S~~ | ~~10~~ | ~~T04~~ |
| ~~F27~~ done at `6ad0211`                                                                                                                                             | ~~`rating/erase.go`~~                                      | ~~S~~ | ~~8~~  | ~~T04~~ |
| ~~F28~~ done at `6ad0211`                                                                                                                                             | ~~`rating/erase_test.go`~~                                 | ~~S~~ | ~~8~~  | ~~T04~~ |
| ~~F29~~ done at `6ad0211`                                                                                                                                             | ~~`rating/table.go`~~                                      | ~~S~~ | ~~12~~ | ~~T04~~ |
| ~~F30~~ done at `6ad0211`                                                                                                                                             | ~~`rating/table_test.go`~~                                 | ~~S~~ | ~~12~~ | ~~T04~~ |
| ~~F31~~ done at `7cfefd6`                                                                                                                                             | ~~`rating/example_test.go`~~                               | ~~S~~ | ~~8~~  | ~~T04~~ |
| ~~F36~~ done at `6ad0211`                                                                                                                                             | ~~`elo/elo.go`~~                                           | ~~S~~ | ~~10~~ | ~~T06~~ |
| ~~F37~~ done at `c4318d3`                                                                                                                                             | ~~`elo/elo_test.go`~~                                      | ~~S~~ | ~~10~~ | ~~T06~~ |
| ~~F38~~ done at `c4318d3`                                                                                                                                             | ~~`glicko2/glicko2.go`~~                                   | ~~S~~ | ~~12~~ | ~~T07~~ |
| ~~F39~~ done at `6ad0211`                                                                                                                                             | ~~`glicko2/volatility.go`~~                                | ~~S~~ | ~~10~~ | ~~T07~~ |
| ~~F40~~ done at `c4318d3`                                                                                                                                             | ~~`glicko2/golden_test.go`~~                               | ~~S~~ | ~~10~~ | ~~T07~~ |
| ~~F41~~ done at `c4318d3`                                                                                                                                             | ~~`glicko2/glicko2_test.go`~~                              | ~~S~~ | ~~12~~ | ~~T07~~ |
| ~~F45~~ done at `6ad0211`                                                                                                                                             | ~~`trueskill/gaussian.go`~~                                | ~~S~~ | ~~10~~ | ~~T09~~ |
| ~~F46~~ done — no separate file; the Gaussian helpers are covered through the public `Rate` and `Quality` tests                                                       | ~~`trueskill/gaussian_test.go`~~                           | ~~S~~ | ~~6~~  | ~~T09~~ |
| ~~F47~~ done at `c4318d3`                                                                                                                                             | ~~`trueskill/truncate.go`~~                                | ~~S~~ | ~~10~~ | ~~T09~~ |
| ~~F48~~ done at `c4318d3`                                                                                                                                             | ~~`trueskill/truncate_test.go`~~                           | ~~S~~ | ~~8~~  | ~~T09~~ |
| ~~F49~~ done at `c4318d3`                                                                                                                                             | ~~`trueskill/messages.go`~~                                | ~~S~~ | ~~12~~ | ~~T09~~ |
| ~~F50~~ done at `c4318d3`                                                                                                                                             | ~~`trueskill/schedule.go`~~                                | ~~S~~ | ~~10~~ | ~~T09~~ |
| ~~F51~~ done at `c4318d3`                                                                                                                                             | ~~`trueskill/trueskill.go`~~                               | ~~S~~ | ~~12~~ | ~~T09~~ |
| ~~F53~~ done at `c4318d3`                                                                                                                                             | ~~`trueskill/golden_test.go`~~                             | ~~S~~ | ~~12~~ | ~~T11~~ |
| ~~F54~~ done at `b882a6c`                                                                                                                                             | ~~`trueskill/quality.go`~~                                 | ~~S~~ | ~~10~~ | ~~T10~~ |
| ~~F55~~ done at `b882a6c`                                                                                                                                             | ~~`trueskill/quality_test.go` and general tests~~          | ~~S~~ | ~~12~~ | ~~T11~~ |
| ~~F32~~ done at `7cfefd6`                                                                                                                                             | ~~`ratingtest/conformance.go`~~                            | ~~S~~ | ~~12~~ | ~~T05~~ |
| ~~F33~~ done at `7cfefd6`                                                                                                                                             | ~~`ratingtest/conformance_test.go`~~                       | ~~S~~ | ~~12~~ | ~~T05~~ |
| ~~F34~~ done at `7cfefd6`                                                                                                                                             | ~~`ratingtest/recovery.go`~~                               | ~~S~~ | ~~12~~ | ~~T05~~ |
| ~~F35~~ done at `7cfefd6`                                                                                                                                             | ~~`ratingtest/recovery_test.go`~~                          | ~~S~~ | ~~10~~ | ~~T05~~ |
| ~~F56~~ done at `c4318d3`                                                                                                                                             | ~~`openskill/common.go`~~                                  | ~~S~~ | ~~12~~ | ~~T12~~ |
| ~~F57~~ done at `b882a6c`                                                                                                                                             | ~~`openskill/openskill.go`~~                               | ~~S~~ | ~~12~~ | ~~T12~~ |
| ~~F58~~ done at `c4318d3`                                                                                                                                             | ~~`openskill/plackettluce.go`~~                            | ~~S~~ | ~~12~~ | ~~T13~~ |
| ~~F59~~ done at `c4318d3`                                                                                                                                             | ~~`openskill/bradleyterryfull.go`~~                        | ~~S~~ | ~~12~~ | ~~T13~~ |
| ~~F60~~ done at `c4318d3`                                                                                                                                             | ~~`openskill/bradleyterrypart.go`~~                        | ~~S~~ | ~~12~~ | ~~T13~~ |
| ~~F61~~ done at `c4318d3`                                                                                                                                             | ~~`openskill/thurstonemostellerfull.go`~~                  | ~~S~~ | ~~12~~ | ~~T13~~ |
| ~~F62~~ done at `c4318d3`                                                                                                                                             | ~~`openskill/thurstonemostellerpart.go`~~                  | ~~S~~ | ~~12~~ | ~~T13~~ |
| ~~F63~~ done — the five models' reference data sits in `openskill/golden_test.go` and `openskill/golden_pairwise_test.go`, not in five files                          | ~~`openskill/golden_plackettluce_test.go`~~                | ~~S~~ | ~~10~~ | ~~T14~~ |
| ~~F64~~ done — with F63, in `openskill/golden_test.go`                                                                                                                | ~~`openskill/golden_bradleyterryfull_test.go`~~            | ~~S~~ | ~~10~~ | ~~T14~~ |
| ~~F65~~ done — with F63, in `openskill/golden_pairwise_test.go`                                                                                                       | ~~`openskill/golden_bradleyterrypart_test.go`~~            | ~~S~~ | ~~10~~ | ~~T14~~ |
| ~~F66~~ done — with F63, in `openskill/golden_test.go`                                                                                                                | ~~`openskill/golden_thurstonemostellerfull_test.go`~~      | ~~S~~ | ~~10~~ | ~~T14~~ |
| ~~F67~~ done — with F63, in `openskill/golden_pairwise_test.go`                                                                                                       | ~~`openskill/golden_thurstonemostellerpart_test.go`~~      | ~~S~~ | ~~10~~ | ~~T14~~ |
| ~~F68~~ done at `b882a6c`                                                                                                                                             | ~~`openskill/openskill_test.go`~~                          | ~~S~~ | ~~12~~ | ~~T14~~ |
| ~~F42~~ done at `c4318d3`                                                                                                                                             | ~~`glicko/glicko.go`~~                                     | ~~S~~ | ~~12~~ | ~~T08~~ |
| ~~F43~~ done at `c4318d3`                                                                                                                                             | ~~`glicko/golden_test.go`~~                                | ~~S~~ | ~~10~~ | ~~T08~~ |
| ~~F44~~ done at `c4318d3`                                                                                                                                             | ~~`glicko/glicko_test.go`~~                                | ~~S~~ | ~~10~~ | ~~T08~~ |
| ~~F04~~ done at `6ad0211`                                                                                                                                             | ~~`.gitignore`~~                                           | ~~S~~ | ~~10~~ | ~~T02~~ |
| ~~F05~~ done at `6ad0211`                                                                                                                                             | ~~`.gitattributes`~~                                       | ~~S~~ | ~~3~~  | ~~T02~~ |
| ~~F06~~ done at `6ad0211`                                                                                                                                             | ~~`.editorconfig`~~                                        | ~~S~~ | ~~4~~  | ~~T02~~ |
| ~~F07~~ done at `6ad0211`                                                                                                                                             | ~~`dprint.json`~~                                          | ~~S~~ | ~~5~~  | ~~T02~~ |
| ~~F08~~ done at `6ad0211`                                                                                                                                             | ~~`git-town.toml`~~                                        | ~~S~~ | ~~3~~  | ~~T02~~ |
| ~~F09~~ done at `7cfefd6`                                                                                                                                             | ~~`AUTHORS`~~                                              | ~~S~~ | ~~2~~  | ~~T02~~ |
| ~~F10~~ done at `7cfefd6`                                                                                                                                             | ~~`SECURITY.md`~~                                          | ~~S~~ | ~~8~~  | ~~T02~~ |
| ~~F11~~ done at `7cfefd6`                                                                                                                                             | ~~`CONTRIBUTING.md`~~                                      | ~~S~~ | ~~12~~ | ~~T02~~ |
| ~~F12~~ done at `7cfefd6`                                                                                                                                             | ~~`.buildflow.yml`~~                                       | ~~S~~ | ~~6~~  | ~~T02~~ |
| ~~F13~~ done at `9759d1a`, `174b931`                                                                                                                                  | ~~`.golangci.yml` via `buildflow` auto-configure~~         | ~~M~~ | ~~5~~  | ~~T02~~ |
| ~~F14~~ done at `7cfefd6`                                                                                                                                             | ~~`.github/workflows/ci.yml`~~                             | ~~S~~ | ~~12~~ | ~~T02~~ |
| ~~F15~~ done at `7cfefd6`                                                                                                                                             | ~~`.github/dependabot.yml`~~                               | ~~S~~ | ~~5~~  | ~~T02~~ |
| F16 **→ routed to TODO_LIST High impact T01 row (the flake exists; four of its seven checks were red on 2026-12-07 17:10)**                                           | `flake.nix`                                                | S     | 12     | T02     |
| F17 **→ routed to TODO_LIST High impact T01 row (with F16)**                                                                                                          | `flake.lock` via `nix flake lock`                          | M     | 5      | T02     |
| F18 **→ routed to TODO_LIST Medium impact T08 row**                                                                                                                   | `meta set --project go-rating`                             | M     | 3      | T02     |
| ~~F69~~ done at `7cfefd6`                                                                                                                                             | ~~`bradleyterry/bradleyterry.go`~~                         | ~~S~~ | ~~12~~ | ~~T15~~ |
| ~~F70~~ done at `7cfefd6`                                                                                                                                             | ~~`bradleyterry/bradleyterry_test.go`~~                    | ~~S~~ | ~~12~~ | ~~T15~~ |
| ~~F71~~ done at `7cfefd6`                                                                                                                                             | ~~`plackettluce/plackettluce.go`~~                         | ~~S~~ | ~~12~~ | ~~T16~~ |
| ~~F72~~ done at `7cfefd6`                                                                                                                                             | ~~`plackettluce/plackettluce_test.go`~~                    | ~~S~~ | ~~12~~ | ~~T16~~ |
| ~~F73~~ done at `7cfefd6`                                                                                                                                             | ~~`davidson/davidson.go`~~                                 | ~~S~~ | ~~12~~ | ~~T17~~ |
| ~~F74~~ done at `7cfefd6`                                                                                                                                             | ~~`davidson/davidson_test.go`~~                            | ~~S~~ | ~~12~~ | ~~T17~~ |
| ~~F75~~ done — the study ended in go; the notes and the executed vectors are under `~/.cache/go-rating/refs/whr/`, outside the repository                             | ~~WHR reference notes `/tmp/go-rating-refs/whr/NOTES.md`~~ | ~~S~~ | ~~12~~ | ~~T18~~ |
| ~~F76~~ done at `0f6f4a3`                                                                                                                                             | ~~`whr/whr.go` (conditional on F75)~~                      | ~~S~~ | ~~12~~ | ~~T18~~ |
| ~~F77~~ done at `0f6f4a3`, `2865122`                                                                                                                                  | ~~`whr/whr_test.go` (conditional on F75)~~                 | ~~S~~ | ~~12~~ | ~~T18~~ |
| ~~F79~~ done — `gofmt`, `go vet` and `go test -race` green on 2026-12-07 18:47                                                                                        | ~~`gofmt`, `go vet`, `go test -race` over the module~~     | ~~M~~ | ~~5~~  | ~~T19~~ |
| ~~F80~~ done — whole-repository lint run printed `0 issues` on 2026-12-07 19:41                                                                                       | ~~`golangci-lint run` per package and fix items~~          | ~~M~~ | ~~12~~ | ~~T19~~ |
| F81 **→ routed to TODO_LIST Medium impact T25 row (tests for `internal/duel` and `internal/fit`; every package with tests was at 86.7% or more on 2026-12-07 18:47)** | Coverage report, target at least 80%                       | M     | 5      | T19     |
| ~~F82~~ done — `go mod tidy -diff` empty and `GOWORK=off go build ./...` clean on 2026-12-07                                                                          | ~~`go mod tidy -diff`, `GOWORK=off go build ./...`~~       | ~~M~~ | ~~5~~  | ~~T19~~ |
| F83 **→ routed to TODO_LIST High impact T01 row (with F16)**                                                                                                          | `nix flake check`                                          | M     | 12     | T19     |
| ~~F84~~ done (docs-health pass 2026-12-07)                                                                                                                            | ~~`README.md`~~                                            | ~~S~~ | ~~12~~ | ~~T20~~ |
| ~~F85~~ done (docs-health pass 2026-12-07)                                                                                                                            | ~~`AGENTS.md`~~                                            | ~~S~~ | ~~12~~ | ~~T20~~ |
| ~~F86~~ done (docs-health pass 2026-12-07)                                                                                                                            | ~~`STACK.md`~~                                             | ~~S~~ | ~~10~~ | ~~T20~~ |
| ~~F87~~ done (docs-health pass 2026-12-07)                                                                                                                            | ~~`docs/DOMAIN_LANGUAGE.md`~~                              | ~~S~~ | ~~10~~ | ~~T20~~ |
| ~~F88~~ done at `b99df6d`                                                                                                                                             | ~~ADR-0001 typed cores and erased seam~~                   | ~~S~~ | ~~8~~  | ~~T21~~ |
| ~~F89~~ done at `b99df6d`                                                                                                                                             | ~~ADR-0002 zero dependencies~~                             | ~~S~~ | ~~6~~  | ~~T21~~ |
| ~~F90~~ done — `docs/adr/0003-verified-algorithms-only.md` exists since 2026-12-07                                                                                    | ~~ADR-0003 verified algorithms only~~                      | ~~S~~ | ~~6~~  | ~~T21~~ |
| ~~F91~~ done (docs-health pass 2026-12-07)                                                                                                                            | ~~`FEATURES.md`~~                                          | ~~S~~ | ~~10~~ | ~~T22~~ |
| ~~F92~~ done (docs-health pass 2026-12-07)                                                                                                                            | ~~`TODO_LIST.md`~~                                         | ~~S~~ | ~~8~~  | ~~T22~~ |
| ~~F93~~ done (docs-health pass 2026-12-07)                                                                                                                            | ~~`ROADMAP.md`~~                                           | ~~S~~ | ~~8~~  | ~~T22~~ |
| ~~F94~~ done (docs-health pass 2026-12-07)                                                                                                                            | ~~`CHANGELOG.md`~~                                         | ~~S~~ | ~~6~~  | ~~T22~~ |
| F95 **→ routed to TODO_LIST High impact T04 row**                                                                                                                     | Review: core, adapters, ledger (read-only)                 | S     | 12     | T23     |
| F96 **→ routed to TODO_LIST High impact T05 row**                                                                                                                     | Review: algorithm packages (read-only)                     | S     | 12     | T23     |
| F97 **→ routed to TODO_LIST High impact T04 row and TODO_LIST High impact T05 row**                                                                                   | Fix review findings                                        | S     | 12     | T23     |
| F98 **→ routed to TODO_LIST High impact T06 row (the name gate runs with the push)**                                                                                  | Origin-name grep gate                                      | M     | 2      | T24     |
| F99 **→ routed to TODO_LIST High impact T31 row (grouped commits with real messages)**                                                                                | Commits with detailed messages                             | M     | 5      | T24     |
| F100 **→ routed to TODO_LIST High impact T06 row**                                                                                                                    | Create GitHub repository and push                          | M     | 5      | T24     |
| F101 **→ routed to TODO_LIST Low impact T19 row**                                                                                                                     | Follow-up in the seeding platform's backlog                | M     | 5      | T25     |
| ~~F102~~ done — section 12 below                                                                                                                                      | ~~Execution log appended to this plan~~                    | ~~M~~ | ~~5~~  | ~~T26~~ |
| ~~F103~~ done at `9759d1a`                                                                                                                                            | ~~Lessons recorded in AGENTS.md~~                          | ~~S~~ | ~~10~~ | ~~T27~~ |

103 items. Items F76 and F77 run only if F75 shows that reference vectors exist.

## 8. Execution graph

```mermaid
flowchart TD
    F01[F01 references] --> F02[F02 plan] --> F03[F03 commit plan]
    F03 --> W1

    subgraph W1[Wave 1: foundation, 4 at a time]
        F19[F19 mathx] --> F20[F20 mathx test]
        F21[F21 rating.go] --> F22[F22 rating test] --> F23[F23 system.go]
        F04[F04-F09 fleet files]
    end

    W1 --> W2

    subgraph W2[Wave 2: adapters and ledger]
        F24[F24 test duel] --> F25[F25 pairwise] --> F26[F26 pairwise test]
        F24 --> F27[F27 erase] --> F28[F28 erase test]
        F24 --> F29[F29 table] --> F30[F30 table test] --> F31[F31 examples]
    end

    W2 --> W3

    subgraph W3[Wave 3: workhorse algorithms]
        F36[F36 elo] --> F37[F37 elo test]
        F38[F38 glicko2] --> F39[F39 volatility] --> F40[F40 golden] --> F41[F41 tests]
        F45[F45 gaussian] --> F47[F47 truncate] --> F49[F49 messages] --> F50[F50 schedule]
        F50 --> F51[F51 trueskill API] --> F53[F53 golden] --> F54[F54 quality] --> F55[F55 tests]
        F32[F32 conformance] --> F33[F33 conformance test]
        F34[F34 recovery] --> F35[F35 recovery test]
    end

    W3 --> W4

    subgraph W4[Wave 4: breadth]
        F56[F56 openskill common] --> F57[F57 openskill API]
        F57 --> F58[F58 PL] & F59[F59 BT full] & F60[F60 BT part] & F61[F61 TM full] & F62[F62 TM part]
        F58 & F59 & F60 & F61 & F62 --> F63[F63-F67 golden] --> F68[F68 openskill tests]
        F42[F42 glicko] --> F43[F43 golden] --> F44[F44 tests]
        F69[F69 BT fit] --> F70[F70 test]
        F71[F71 PL fit] --> F72[F72 test]
        F73[F73 davidson] --> F74[F74 test]
        F75[F75 WHR notes] -.-> F76[F76 whr] -.-> F77[F77 whr test]
    end

    W4 --> W5

    subgraph W5[Wave 5: gates and docs]
        F13[F13 lint config] --> F79[F79 vet and race] --> F80[F80 lint] --> F81[F81 coverage] --> F82[F82 tidy] --> F83[F83 nix]
        F10[F10-F16 CI, flake, community files] --> F83
        F84[F84 README] & F85[F85 AGENTS] & F86[F86 STACK] & F87[F87 domain language]
        F88[F88-F90 ADRs] & F91[F91-F94 inventory docs]
        F95[F95 review core] & F96[F96 review algorithms] --> F97[F97 fixes]
    end

    W5 --> W6

    subgraph W6[Wave 6: ship]
        F98[F98 grep gate] --> F99[F99 commits] --> F100[F100 push] --> F101[F101 follow-up] --> F102[F102 log] --> F103[F103 lessons]
    end
```

## 9. Verification strategy

1. **Golden vectors**: every algorithm carries a test built from published numbers:
   Glickman's two worked examples, the sublee TrueSkill suite (1v1, 2v2, 4v4, 1vN,
   free-for-all up to 16, multi-team, upsets, partial play, the Microsoft Research example,
   and the `mpmath` extreme cases), the openskill.py data files (normal, ranks, ties,
   weights for all five models). Tolerances: 1e-3 where the reference prints 3 decimals,
   1e-9 where it prints 16.
2. **Conformance suite**: `ratingtest.Assert` runs on every system; `Recovery` runs on every
   online system. The suite has negative controls (a mutating, a misshapen and a
   non-learning system must fail it).
3. **Batch models**: monotone log-likelihood, stationarity of the gradient at convergence,
   closed-form two-competitor results, agreement with a brute-force optimizer.
4. **Fuzz**: one `FuzzRate` per online package feeding NaN, Inf and extreme values; the
   contract is an error or finite output, never a panic.
5. **Gates**: `gofmt`, `go vet`, `go test -race`, golangci-lint (fleet config), coverage at
   least 80%, `go mod tidy -diff` empty, `GOWORK=off go build ./...`, `nix flake check`.
6. **Review**: two independent read-only reviews before shipping.

## 10. Risks and mitigations

| Risk                                                                      | Mitigation                                                                                                                                   |
| ------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| A ported algorithm silently differs from the reference                    | Golden vectors are written by a different subagent than the implementer; vectors from the original test data, not from the port's own output |
| Float underflow in truncated-Gaussian ratios for extreme skills           | Same fallbacks as the references (`-x` when the distribution function underflows); extreme-case vectors from the `mpmath` tests              |
| Strict fleet linter rejects numeric code (magic numbers, function length) | Named constants; split files by concern; manager lints per package after each wave                                                           |
| Subagent quota exhaustion on the flash model                              | Fall back to the stronger model; never more than four concurrent runs                                                                        |
| Origin name leaks into the repository                                     | Manager grep gate before every commit and before the push; the plan refers to the platform only descriptively                                |
| WHR cannot be verified                                                    | It ships only with reference vectors; otherwise it stays on the roadmap                                                                      |

## 11. Decisions taken while planning

- **No global registry.** A package-level `Register` would be mutable global state. The
  runtime-choice seam is `Erase` plus any map the consumer writes.
- **`ExpectedScore` returns an error.** Systems that cannot predict a shape return
  `ErrUnsupported` instead of an invented number.
- **Weights are validated, not assumed.** The core rejects negative or non-finite weights;
  each system applies its own semantics (fraction of play for TrueSkill, contribution for
  OpenSkill).
- **`gopter` excluded.** The policy names it for property tests, but a zero-dependency
  module is worth more here; `testing/quick` and seeded `math/rand/v2` cover the same need.

## 12. Execution log

Appended by the manager after execution (section 12.1 onward). The tables above are a
point-in-time snapshot and are not rewritten.

### 12.1 Execution, 2026-12-06

Executed by the manager session from 00:28 to 08:27 on 2026-12-06. Commits, in order:
`1e12761` (this plan, the licence, `go.mod`), `ab319f8` (the `go.mod` fix), `6ad0211`
(the core, `internal/mathx`, Elo, the Glicko-2 volatility, the Gaussian helpers, the
dotfiles), `c4318d3` (Elo, Glicko, Glicko-2, TrueSkill and the Weng-Lin models with
their reference tests), `b882a6c` (TrueSkill quality and predictions, the OpenSkill
pipeline, the overflow guard and full test suites), `7cfefd6` (the batch models, the
conformance suite, the examples and the project files). At 08:27 the finishing plan
(`ab1cff8`) superseded the items that were still open; they were finished under it, and
section 7 marks each item's outcome. The work up to `ead555b` is the subject of the
first status report, `docs/status/archived/2026-12-06_05-09_go-rating-first-execution-status.md`.

### 12.2 Annotation, 2026-12-07

The docs-health audit resolved every row of sections 5 and 7 in place. It cites only
commits up to `ead555b`: the auto-commit daemon's commits after it are planned to be
regrouped before the first push, which changes their hashes, so later work carries a
date as its evidence instead.

### 12.3 Execution, 2026-12-08 to 2026-12-23

Appended on 2026-12-23. The plan itself is unchanged; this subsection was added
after the fact. The finishing plan of 08:27 and the backlog plan of 2026-12-08
(`fff226b`) carried the open items forward and hold their own logs. One dated
bullet per stretch, with the evidence:

- 2026-12-08 to 2026-12-11: the third run of the error rework (2026-12-09
  16:37 to 21:46) built the message tables of the ten public packages,
  `errcontract.AssertPaths` and the source scan, and changed ten message sites
  (`6cff843`, last commit of the run `e13464e`). Evidence:
  `docs/status/archived/2026-12-11_01-15_coded-errors-message-tables-and-guards-status.md`.
- 2026-12-15: the manager resume closed items of that report's section f (the
  source-scan controls, `internal/errcontract` at 96.0%, the review of all
  pinned messages, the overlay benchmark); the parallel session's wave shipped
  the self-comparison naming (T79) and the zero-value checks (T80, T61) and
  landed green at `bed0a46`; ADR 0004 followed (`30cb994`). Evidence:
  `docs/status/archived/2026-12-15_07-45_manager-resume-and-parallel-wave-status.md`.
- 2026-12-19 to 2026-12-21: the closeout run from `c4cb315` made one rule for
  a nil system (`rating.ErrNilSystem`, `646759a`), pinned the bound of
  `openskill.ErrOverflow` (`9fc9507`), brought `glicko2` to 100.0% (`808907d`),
  held the 30-line budget (`3fece0b`) and added the gitleaks allowlist
  (`1cf3093`). Evidence: the body of
  `docs/status/archived/2026-12-22_15-26_data-model-and-code-quality-closeout-status.md`.
- 2026-12-22: every gate green on the final tree (`2c31749`, `f27badd`): build,
  vet, race, lint 0 issues, the flake, BuildFlow, the fuzz runs and the three
  docs gates; `TODO_LIST.md` down to 33 rows and two reports archived. Evidence:
  the same closeout report.
- 2026-12-23: the two independent reviews closed 25 findings (core `232466e`,
  `7e18b30`, `b1557c0`, `1624fe9`; algorithms `3fcbd66` to `d311909`,
  `4e52d56`, `947da7f`, `a6e3738`, `2997a82`, `eecfe62`, `164d9fe`), the
  BuildFlow triage went from 276 findings to 26, the owner pushed at `bea8823`
  and the tree moved to `5e9771d`. Evidence: the section "Update of
  2026-12-23" of the closeout report.

What the plan left open and where it lives now: the first release (T06, T07,
T08), the owner's decisions (T32, T34, T72, T106) and the smaller rows are
`TODO_LIST.md` rows; the open questions of the library sit in `ROADMAP.md`.
