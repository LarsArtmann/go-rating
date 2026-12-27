# OpenSkill: the draw margin and the pairing window as options

Status: design note, the request for its own plan (not started)

Plan of record: `docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md`, task T2, which carries theme 2 ("the draw margin and the pairing window as options") of the roadmap.

## Context

Two constants of `openskill` are the reference implementation's fixed numbers, and no `Option` reaches them.

**The draw margin.** `tmEpsilon = 0.1` (`openskill/pair.go:17`) is the margin epsilon of the two Thurstone-Mosteller models: in `tmPairSum` it becomes `epsilonOverC` (`openskill/pair.go:73`), the `t` of the truncated V, W, vt and wt functions, so two sides whose performance difference lies within the margin count as level. It shapes only the posterior `Skill` (`Mu` and `Sigma`) that `ThurstoneMostellerFull` (`openskill/thurstonemostellerfull.go:16`) and `ThurstoneMostellerPartial` (`openskill/thurstonemostellerpart.go:18`) return. No forecast reads it: `PredictDraw` derives its own margin from the number of players and beta (`openskill/predict.go:63`), and `PredictWin` never sees a margin.

**The pairing window.** `pairingWindow = 4` (`openskill/pair.go:20`) is the window size of the two partial pair approximations: in `windowOmegaDelta` each side is compared only with the sides ranked within four places of it, and the pair contributions are averaged over those comparisons (`openskill/pair.go:110`). It shapes only the posterior `Skill` of `BradleyTerryPartial` (`openskill/bradleyterrypart.go:16`) and `ThurstoneMostellerPartial`. The full-pairing models and every forecast ignore it.

The reference implementation defaults both the same way: `epsilon` 0.1 on both Thurstone-Mosteller models and `window_size` 4 on both partial models, while its Plackett-Luce and full Bradley-Terry models take neither (`openskill.py` at commit `65a675d`, the commit `openskill/golden_test.go:31` pins; `predict_draw` of the reference derives its margin from the player count, as `openskill/predict.go:63` does).

## The need

A league whose draw rate differs from what the default margin assumes cannot tune the Thurstone-Mosteller tie band today, and a competition ladder that wants each side measured against a wider or narrower slice of the rank order cannot move the partial-pairing window off four. Both callers must fork the package or accept the reference's numbers. Making the two constants options closes that gap while every existing program keeps its bit-identical results, because the new options default to today's constants.

## The proposal

Two `Option` functions in the style of `Mu`, `Sigma`, `Beta`, `Tau` and `Kappa` (`openskill/openskill.go:54-97`), named for what the reference calls the values:

```go
// Epsilon sets the draw margin of the two Thurstone-Mosteller models: two
// sides whose performance difference lies within it count as level.
func Epsilon(epsilon float64) Option

// PairingWindow sets the window size of the two partial pair approximations:
// each side is compared only with the sides ranked this many places away or
// closer.
func PairingWindow(window int) Option
```

A design note: the code above is illustrative and need not compile.

- `Epsilon` takes a `float64` that must be finite and not negative; 0 is legal and means only an exact stand-off ties, which the truncated functions handle through their linear fallbacks.
- `PairingWindow` takes an `int` that must be at least 1: `windowOmegaDelta` divides by the number of comparisons, and a window of 0 leaves every side with none (`openskill/pair.go:114-129`). A window at or above the number of sides lets every side see every other side, but the update still averages, so it stays the partial model.

Both values live as fields on `modelConfig` (`openskill/common.go:25-29`), which `rateSides` already hands to every model (`openskill/openskill.go:227`), so the `rater` interface and the five `rate` signatures stay as they are. `New` seeds them with the today constants, so `Default()` behaves exactly as before (`openskill/openskill.go:141-147`). `validate` (`openskill/validate.go:17-32`) gains two problems, `epsilon` through the existing `nonNegativeProblem` and `window` through a small int helper, so one error wrapping `ErrInvalidOption` names every broken setting at once.

`New` rejects a value out of range and, as the note recommends, an option whose model never reads it: `Epsilon` on anything but the two Thurstone-Mosteller models and `PairingWindow` on anything but the two partial models fails in `New`, because a silently ignored setting hides a misconfiguration. The alternative, accepted-but-ignored, keeps option lists reusable across models; the owner may overrule (question 2 below).

Usage example (a design note: illustrative, not compiled or tested):

```go
system, err := openskill.New(openskill.ThurstoneMostellerPartial,
	openskill.Epsilon(0.05), openskill.PairingWindow(1))
rated, err := system.RateTeams(teams, match)
```

Alternatives considered and rejected:

- One option that sets both values at once: the two constants have no shared domain meaning, one shapes the tie band of the Thurstone-Mosteller models, the other the reach of the partial models, so a caller wanting only one would still have to name the other.
- A settings struct (`openskill.Settings{...}` handed to `New`): it changes the `New` signature for every caller and every oracle line at once, and the package's style is one function per setting, applied in order and validated once (`openskill/validate.go:38-50`), the same style the other four systems keep.

## What it must guarantee

1. Every pinned reference vector stays as it is under `Default()`: `TestRateTeams_Reference`, `TestPredict_Reference` (`openskill/golden_test.go:91-172`) and `TestPartialPairing_Window` (`openskill/window_test.go:73-96`) run through `New(model)` with no options and must stay green at their pinned tolerances, 1e-9 for rates and 1e-12 for predictions.
2. A changed margin changes only the models that read it: with `Epsilon` set, the three non-Thurstone-Mosteller models, `PredictWin`, `PredictDraw` and `Ordinal` return bit-identical values for the same skills; with `PairingWindow` set, the three non-partial models and every forecast do. The tests pin both directions.
3. No input mutated: the options carry plain numbers, and `RateTeams` already builds its sides from copies (`openskill/openskill.go:244-271`); the existing untouched-input check of the golden test keeps guarding it.
4. Deterministic: the window bounds are pure functions of the side index and the window, and every update stays a straight float computation, no map order and no clock.

## Tests it needs

- Rejection table: `Epsilon(math.NaN())`, `Epsilon(math.Inf(1))`, `Epsilon(-0.1)`, `PairingWindow(0)`, `PairingWindow(-1)` each fail in `New` with an error wrapping `ErrInvalidOption`, and each model-mismatch combination (for example `Epsilon` on `PlackettLuce`) fails with its own message. The exact texts become rows of `paths()`, which orders the options first (`openskill/errors_test.go:36-37`).
- One case per changed setting with values from an executed reference run: `openskill.py` takes `epsilon` on both Thurstone-Mosteller models and `window_size` on both partial models, so a run at the pinned commit with `epsilon` 0.0 and 0.5, and `window_size` 1 and 8, produces the expected posteriors; pin them at 17 significant digits the way `windowCases` does (`openskill/window_test.go:11-16`). Expected values come from executing the reference, never from the code under test.
- The window change reaches deep matches: the published scenarios top out at four teams, so the window tests reuse the six-team, six-rank case of `openskill/window_test.go:73-96` under a window of 1 and of 8, where the partial models leave the window band.
- Golden vectors unchanged: the three golden test files stay untouched and green; no golden number moves, which is itself the regression guard for guarantee 1.
- Conformance and recovery for an options-changed system: `shipped()` in `ratingtest/systems_test.go:95-107` grows cases in the pattern of "TrueSkill draw probability 0.5" (`ratingtest/systems_test.go:89-93`), for example `ThurstoneMostellerPartial` at `Epsilon(0.5)` and at `PairingWindow(1)`, each erased and run through `ratingtest.Assert` and `ratingtest.Recovery` with the other configured systems.

## What it changes and what it costs

- `openskill/common.go`: two fields on `modelConfig`; its doc comment stops saying "the two numbers every Weng-Lin model shares".
- `openskill/openskill.go`: the two option functions, the seeded defaults and the `New` doc comment.
- `openskill/validate.go`: the two problems and the int helper.
- `openskill/pair.go`: the two constants leave the file; `tmPairSum` reads the margin from `cfg` and `windowOmegaDelta` the window from `cfg`.
- The doc comments of `openskill/thurstonemostellerfull.go`, `openskill/thurstonemostellerpart.go` and `openskill/bradleyterrypart.go`, which name the constants.
- `internal/architecture/surface_oracle_online_test.go:113`: two new lines after `Kappa`, `func Epsilon(epsilon float64) Option` and `func PairingWindow(window int) Option`, in the same change; the failing test quotes them.
- `openskill/errors_test.go`: the new message rows.
- `docs/DOMAIN_LANGUAGE.md:158` and `:170`: the clause "Not an `Option`" leaves both rows, and the draw margin row says the margin comes from `Epsilon` while `PredictDraw` keeps its derived margin.
- `FEATURES.md:51`: the OpenSkill row's sentence "The draw margin and the pairing window are the reference's fixed constants, not options" flips to two new options.
- `README.md`: no option list exists there today and the runnable examples use none of the new options, so no README change; if a later wave documents options, it changes with the code.

Cost: one session for code and tests, no new sentinel (the rejections are invalid options), no dependency, no layer change, and the public surface grows by exactly the two option functions.

## Open questions for the owner

1. Option name: `PairingWindow`, the glossary term, or `Window`, to match the single-symbol style of `Mu` and `Beta`?
2. Model mismatch: must `New` reject `Epsilon` on a model that never reads it (this note recommends rejection), or accept and ignore it so option lists stay portable across models?
3. Is `Epsilon(0)` legal, ties only at an exact stand-off, or must the margin be positive like `beta`?
4. Should the two defaults become exported constants, or stay unexported beside `defaultBeta`?
5. Does `PredictDraw` keep its player-count margin even when a Thurstone-Mosteller system sets `Epsilon`, as this note proposes?

## Sources

- `AGENTS.md` of this repository, read 2026-12-26.
- `docs/DOMAIN_LANGUAGE.md`, the Draw margin and Pairing window rows, read 2026-12-26.
- `docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md`, task T2 and the theme table, read 2026-12-26.
- `openskill/pair.go`, `openskill/common.go`, `openskill/openskill.go`, `openskill/validate.go`, `openskill/predict.go`, `openskill/side.go`, `openskill/plackettluce.go`, `openskill/bradleyterryfull.go`, `openskill/bradleyterrypart.go`, `openskill/thurstonemostellerfull.go`, `openskill/thurstonemostellerpart.go`, `openskill/golden_test.go`, `openskill/window_test.go`, `openskill/errors_test.go`, `openskill/example_test.go`, read 2026-12-26.
- `internal/architecture/surface_oracle_online_test.go`, `ratingtest/systems_test.go`, `FEATURES.md`, read 2026-12-26.
- openskill.py, the reference implementation, at https://github.com/vivekjoshy/openskill.py, commit `65a675d`, fetched 2026-12-26: `openskill/models/weng_lin/thurstone_mosteller_full.py` (epsilon 0.1), `thurstone_mosteller_part.py` (epsilon 0.1, window_size 4), `bradley_terry_part.py` (window_size 4), `plackett_luce.py` and `bradley_terry_full.py` (neither), and `predict_draw` of `thurstone_mosteller_full.py`. The URL named in the task, `https://github.com/OpenSkill/openskill.py` (in code, because it is dead), returned 404; the same library lives under the owner above.
- Weng, R. C. and Lin, C.-J., "A Bayesian Approximation Method for Online Ranking", JMLR 12(9):267-300, 2011, https://www.jmlr.org/papers/v12/weng11a.html, fetched 2026-12-26 (abstract page only; the formulas come from the doc comments of `openskill/common.go`).
