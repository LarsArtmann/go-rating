# OpenSkill: the draw margin and the pairing window as options

> **Status:** design note, the request for its own plan (not started). Written 2026-12-26
> as task T2 of the plan of 2026-12-25 (`docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md`),
> theme 2. The roadmap file itself is not in the tree today; the theme lives in that plan's
> section 5.2. It asks for its own plan after an owner ruling on the open questions below.

## Context

Two fixed constants of the reference implementation sit in `openskill/pair.go`:

- `tmEpsilon = 0.1` (`openskill/pair.go:17`), the draw margin of the Thurstone-Mosteller
  models: half the width of the performance difference within which two sides count as
  level. `tmPairSum` reads it at `openskill/pair.go:73` (`epsilonOverC := tmEpsilon / ciq`),
  and `tmPairing` feeds that sum to both models: `ThurstoneMostellerFull` rates through
  `tmPairing(1)` (`openskill/thurstonemostellerfull.go:16`) and `ThurstoneMostellerPartial`
  through `tmPairing(2)` (`openskill/thurstonemostellerpart.go:18`). So the constant shapes
  only the posteriors that `Rate` and `RateTeams` return for those two models. The win
  forecast (`PredictWin`, `ExpectedScore`) never reads it, and the draw forecast derives its
  own margin from the player count and `beta` (`openskill/predict.go:62-63`,
  `margin = sqrt(players) * beta * NormalCDFInverse((1 + 1/players) / 2)`), exactly as the
  reference computes it, so `PredictDraw` reads neither constant.
- `pairingWindow = 4` (`openskill/pair.go:20`), the window of a partial pair approximation:
  each side compares only with the sides at most four places away in rank order, and the
  pair sums are averaged over those comparisons (`windowOmegaDelta`, `openskill/pair.go:110`,
  reached from `partialPairing`, `openskill/side.go:16`). It serves `BradleyTerryPartial`
  (`openskill/bradleyterrypart.go:16`) and `ThurstoneMostellerPartial`; the full pairings
  sum over every other side (`fullOmegaDelta`, `openskill/pair.go:89`). Again posteriors
  only; no prediction reads it.

The pinned reference run (commit `65a675d` of openskill.py, named in
`openskill/golden_test.go:31`) defaults the same way: `epsilon = 0.1` in both
Thurstone-Mosteller models, `window_size = 4` in both partial models, while
`bradley_terry_full.py` and `plackett_luce.py` carry neither parameter. The task brief's
URL `github.com/OpenSkill/openskill.py` answered 404 on 2026-12-26; the live repository,
already cited by `README.md:241`, is `github.com/vivekjoshy/openskill.py`.

## The need

A league that draws more or less often than the reference's one-in-ten margin assumes
cannot say so: its ties keep pulling the Thurstone-Mosteller means by a margin tuned for
another sport. A field of twelve or more sides cannot widen the partial pairing either:
with the window fixed at four, the tail of a large field is rated from neighbours four
places away at most, and no caller can trade that locality for closeness to the full
pairing or shrink it for speed. Both numbers are judgement calls of the reference, not
mathematics of the Weng-Lin paper, so they belong behind options like `Mu`, `Sigma`,
`Beta`, `Tau` and `Kappa` already are, with today's constants as the defaults.

## The proposal

Two options in the package's one-word style, seeded from today's constants so that
`Default()` and every `New` without them behave exactly as before:

```go
// Epsilon sets the draw margin of the Thurstone-Mosteller models: half the
// width of the performance difference within which two sides count as level.
func Epsilon(epsilon float64) Option

// Window sets how many places apart in rank order the partial pair
// approximations compare two sides; a larger window tends to full pairing.
func Window(window int) Option
```

`modelConfig` (`openskill/common.go:26`) gains `epsilon float64` and `window int`; `New`
seeds them from the constants (`tmEpsilon`, `pairingWindow`) beside the existing seeds
(`openskill/openskill.go:141-147`), and `validate` (`openskill/validate.go:17-32`) gains
two problem entries in its existing style: `epsilon` through `nonNegativeProblem`, so not
finite and negative are rejected, and `window` with "window is %d, it must be at least 1",
because a window below one compares a side with nobody and divides by zero comparisons in
`windowOmegaDelta`. Rejections wrap `ErrInvalidOption`, and since `configure` validates
after all options apply, one error lists every out-of-range setting at once.
`pair.go` threads the values: `tmPairSum` takes the config (its caller `tmPairing` already
holds it) and `windowOmegaDelta` reads `cfg.window`; the five model files stay untouched.
The code below is a design sketch, it need not compile:

```go
system, err := openskill.New(
    openskill.ThurstoneMostellerPartial,
    openskill.Epsilon(0.25), // a league that draws more often than the reference assumes
    openskill.Window(6),     // a wider partial pairing for a field of twelve
)
```

Three alternatives lose:

1. One option for both, `EpsilonWindow(epsilon float64, window int) Option`: it couples two
   unrelated settings, a caller who wants only one must restate the other's default, which
   pins the constant into call sites and goes stale when the default moves.
2. A settings struct handed to `New`: a second configuration shape beside the five
   functional options. The package owns its `Option` type by design (recorded in
   `AGENTS.md`'s duplication section), the surface oracle would carry both shapes, and the
   functional option validates through the same `configure` path as the others.
3. One margin option that also feeds `PredictDraw`: the reference derives the prediction
   margin from the player count and `beta` by design (`openskill/predict.go:63`), and the
   golden predict vectors pin that derivation (`openskill/golden_test.go:134-135`), so a
   shared margin would break them under any changed epsilon.

## What it must guarantee

- Under `Default()` and under `New(model)` with no options, every pinned reference vector
  stays as it is: the golden tests build their systems without the new options
  (`openskill/golden_test.go:100`, `openskill/golden_pairwise_test.go`,
  `openskill/window_test.go:83`), so epsilon falls back to 0.1 and window to 4 and all
  five models reproduce today's numbers within the same tolerances.
- A changed epsilon moves only the posteriors of the two Thurstone-Mosteller models; a
  changed window moves only the posteriors of the two partial models; `PredictWin`,
  `PredictDraw`, `ExpectedScore` and `Ordinal` read neither setting.
- No input is mutated: the option path only widens `New`, and `buildSides` already copies
  every skill before the update (`openskill/openskill.go:245`).
- Deterministic: pure float arithmetic over the given skills, no package-level state.

## Tests it needs

- Rejections: a table in the style of the existing option tests, covering
  `Epsilon(math.NaN())`, `Epsilon(math.Inf(1))`, `Epsilon(-0.1)`, `Window(0)` and
  `Window(-2)`, plus one case proving one joined error names both a bad epsilon and a bad
  window.
- One case per changed setting with reference values: run the pinned reference with
  `epsilon = 0.5` for both Thurstone-Mosteller models over the published scenarios, and
  with `window_size = 1` and `window_size = 8` over the six-team scenario of
  `window_test.go` (ranks 3, 1, 4, 0, 5, 2), and pin the printed 17-digit posteriors as
  new golden cases. The values come from an executed reference run, never from the code
  under test.
- A window at or above the side count still averages its window sums, so it is not the
  full pairing; a case pins that difference against `BradleyTerryFull` on the same match.
- The golden vectors under `Default()` unchanged: the three existing golden test files
  pass untouched, no case added, no tolerance moved.
- The conformance suite on an options-changed system: one entry beside "TrueSkill draw
  probability 0.5" (`ratingtest/systems_test.go:89-93`), for example OpenSkill
  ThurstoneMostellerFull at `Epsilon(0.5)`, so `Assert` and `Recovery` run against it.

## What it changes and what it costs

- `openskill/openskill.go`: the two options, the two seeds in `New`, the doc comment of
  `New` and `ErrInvalidOption` naming the new rejections.
- `openskill/common.go`: `modelConfig` gains the two fields; `openskill/pair.go`:
  `tmPairSum` and `windowOmegaDelta` read the config instead of the constants, the
  constants' comments say they seed the options; `openskill/validate.go`: the two problem
  entries.
- `openskill/openskill_test.go` (rejection table) and one new golden file for the
  changed-setting vectors; `ratingtest/systems_test.go` gains one entry.
- `internal/architecture/surface_oracle_online_test.go`: two oracle lines after the
  `Kappa` line (`internal/architecture/surface_oracle_online_test.go:113`), `func
  Epsilon(epsilon float64) Option` and `func Window(window int) Option`.
- `README.md` needs no change: its OpenSkill block shows `Default()`
  (`README.md:141-145`) and stays one contiguous run of `ExampleDefault`. If the owner
  wants README coverage of the options, an `Example` function and the README block change
  in the same commit.
- Glossary rows that say "Not an `Option`" today: the `Draw margin` row
  (`docs/DOMAIN_LANGUAGE.md:158`) and the `Pairing window` row
  (`docs/DOMAIN_LANGUAGE.md:170`) lose that clause and name the new options; the
  `FEATURES.md` row for OpenSkill (`FEATURES.md:51`) drops "not options".

## Open questions for the owner

- Names: `Epsilon` and `Window` follow the reference parameters and the one-word style;
  `DrawMargin` and `PairingWindow` match the glossary terms; pick one pair.
- A `Window` at or above the side count: keep the averaged window sums as the reference
  computes them, or switch to the full pairing's sums?
- Is `Epsilon(0)` (no draw band, ranks decide strictly) a supported setting, or must `New`
  reject it like a negative?
- Are the changed-setting golden vectors pinned in the design's own plan, or only when the
  options land?
- Does the reference's `gamma` callable get its own option in a later note, or does it
  stay fixed as `sqrt(sigma squared) / c` (`openskill/pair.go:60`)?

## Sources

- `AGENTS.md` of this repository, read 2026-12-26.
- `docs/DOMAIN_LANGUAGE.md`, rows `Draw margin` and `Pairing window`, read 2026-12-26.
- `docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md`, task T2 and
  section 5.2, read 2026-12-26.
- `openskill/openskill.go`, `openskill/common.go`, `openskill/pair.go`, `openskill/side.go`,
  `openskill/validate.go`, `openskill/predict.go`, `openskill/plackettluce.go`,
  `openskill/bradleyterryfull.go`, `openskill/bradleyterrypart.go`,
  `openskill/thurstonemostellerfull.go`, `openskill/thurstonemostellerpart.go`,
  `openskill/golden_test.go`, `openskill/golden_pairwise_test.go`,
  `openskill/window_test.go`, `openskill/example_test.go`, `openskill/predict_test.go`,
  `ratingtest/systems_test.go`, `internal/architecture/surface_oracle_online_test.go`,
  `README.md`, `FEATURES.md`, all read 2026-12-26. Note: the brief names an
  `openskill/team.go`, which does not exist; the collective rating lives in
  `openskill/common.go` (`teamRating`, line 46).
- openskill.py at commit `65a675d` of `github.com/vivekjoshy/openskill.py`, fetched through
  the GitHub API on 2026-12-26: `thurstone_mosteller_full.py` (epsilon default 0.1, and
  `predict_draw` deriving its margin from the total player count), `thurstone_mosteller_part.py`
  (epsilon 0.1, window_size 4), `bradley_terry_part.py` (window_size 4),
  `bradley_terry_full.py` and `plackett_luce.py` (neither parameter). The URL
  `github.com/OpenSkill/openskill.py` from the task brief returned 404.
- Weng and Lin (2011), https://www.jmlr.org/papers/v12/weng11a.html, abstract page
  fetched 2026-12-26; the V and W functions come from the code's doc comments
  (`openskill/common.go:120-191`), not from the paper's full text.
