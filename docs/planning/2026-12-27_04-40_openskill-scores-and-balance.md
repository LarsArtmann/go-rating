# OpenSkill: the scores and the balance of the update

Status: design note, the request for the owner (not started).

A design note on what a score of one team against another is in each of the five Weng-Lin `Model` constants, how the pair contributions are normalized into a `Team`'s update, and which of the paper and the pinned reference implementation each piece of that arithmetic follows. It settles whether anything in the arithmetic should change now that v0.1.0 is cut, and what the smallest verifiable pins are.

## Context

### The shared skeleton of every update

`RateTeams` sorts the sides into ascending `Rank` order, ties keeping the input order, and hands them to the model's update rule (`openskill/openskill.go:219-227`). `buildSides` has prepared them: the match's `Ranks` become dense ranks (`openskill/openskill.go:251-254`), the weights are rescaled onto the range 1 to 2 in the relative reading the weights note records (`openskill/openskill.go:256-258`; `docs/planning/2026-12-26_17-17_openskill-weights-absolute-or-relative.md:11-15`), every `Sigma` is lifted by the dynamics factor `Tau` (`openskill/openskill.go:262-265`), and the members are summed into the collective rating (`openskill/openskill.go:267`). That rating is the sum of the member `Mu` values and the sum of the member variances (`openskill/common.go:44-49`), accumulated in member order by `ratingOf` (`openskill/common.go:70-80`).

The five updates are one strategy each behind the unexported `rater` interface (`openskill/common.go:51-56`): Plackett-Luce at `openskill/plackettluce.go:26-30`, Bradley-Terry full at `openskill/bradleyterryfull.go:13-15` and partial at `openskill/bradleyterrypart.go:15-17`, Thurstone-Mosteller full at `openskill/thurstonemostellerfull.go:14-17` and partial at `openskill/thurstonemostellerpart.go:16-19`. The full models walk every ordered pair of sides; the partial models restrict the walk to the window band and divide by the comparison count (`openskill/side.go:7-20`).

The model returns per-team omega and delta, and `posterior` splits them per member in proportion to the member's share of the team variance, multiplying delta by the weight when omega is not negative and dividing by it otherwise (`openskill/side.go:51-64`). `Kappa` floors the factor that the shrinkage applies to `Sigma`, so a variance can never reach zero in one step (`openskill/side.go:55`, `:61`); the default is 0.0001 (`openskill/openskill.go:29-31`) and `New` rejects anything not below 1 (`openskill/validate.go:23`, `:110-122`). The paper introduces this kappa itself, as "the positive lower bound ... to avoid negative" variances, set to 0.0001 in its Section 6.1. Posteriors are finally checked to be finite with a positive deviation, and a broken one becomes an error wrapping `ErrOverflow` (`openskill/openskill.go:228-234`; `openskill/validate.go:137-147`).

### What a score is in each model

| Model                       | The score of one team against another                                                                                           | Where in the tree                        |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------- |
| `PlackettLuce`              | no pairwise score; the team's exponential quotient competes against a sum over the teams that did not finish above the opponent | `openskill/plackettluce.go:65-66`        |
| `BradleyTerryFull`          | 1, 0.5 on a `Tie` and 0, chosen by `Rank` comparison                                                                            | `openskill/pair.go:39-51`                |
| `BradleyTerryPartial`       | the same helper, averaged over the window instead of summed                                                                     | `openskill/bradleyterrypart.go:15-17`    |
| `ThurstoneMostellerFull`    | no score at all; the `Rank` relation selects V, its mirrored form, or the truncated V-tilde of a draw                           | `openskill/pair.go:68-86`                |
| `ThurstoneMostellerPartial` | the same, on twice the pair scale and averaged over the window                                                                  | `openskill/thurstonemostellerpart.go:18` |

`btOutcomeScore` answers 1 when the opponent ranks worse, `pairTieScore` 0.5 when they share a rank and 0 when it ranks better (`openskill/pair.go:39-51`; the constant at `openskill/pair.go:12-14`). That is the paper's score s for the Bradley-Terry models, printed as "s = 1/2 if r(q) = r(i)" in its Algorithm 1. The Thurstone-Mosteller models have no score: `tmPairSum` mirrors the paper's Algorithm 3 branches, V of the scaled mean difference and the scaled margin when the opponent ranks worse, the negated V of the mirrored argument when it ranks better, and V-tilde on a tie (`openskill/pair.go:68-86`, margin at `:74`).

### How the pair contributions reach the update

The Bradley-Terry pair scale is the square root of the two variances plus twice the squared beta (`openskill/pair.go:23-29`), the win probability is logistic in the mean difference over that scale (`openskill/pair.go:31-37`), and each pair contributes the variance over the scale times the score surprise to omega and a gamma-scaled term to delta (`openskill/pair.go:53-66`, gamma at `:61`). The full pairing sums the pairs over every opponent (`openskill/pair.go:88-104`); the partial pairing averages them over the `Pairing window` of four (`openskill/pair.go:106-131`, window at `:18-20`, the option question is the draw-margin note's subject, `docs/planning/2026-12-26_15-57_openskill-draw-margin-and-pairing-window-options.md:9-13`).

Plackett-Luce uses one match-wide scale, the square root of the summed variances and betas (`openskill/plackettluce.go:128-139`); each team's quotient is its exponential divided by the sum over the teams that did not finish above the opponent (`openskill/plackettluce.go:65-66`, sums at `:141-154`), the tie counts divide by the number of teams sharing a rank (`openskill/plackettluce.go:156-168`, uses at `:178-191`), and omega and delta are finally scaled by the variance over the scale and the variance over the scale squared (`openskill/plackettluce.go:193-194`) before delta takes the gamma (`openskill/plackettluce.go:37-40`). The paper's Algorithm 4 prints exactly these pieces: the match-wide c, the tie counts A_q, the sum over the set of teams ranked at or below the opponent, and the division by c and the tie count. The gamma folded into the delta is hardcoded at `openskill/plackettluce.go:37-40` for Plackett-Luce and sits inside the scale at `openskill/pair.go:61` and `:77` for the other four; the Thurstone-Mosteller full model scales pairs by c itself (`openskill/thurstonemostellerfull.go:16`) and the partial model by twice c (`openskill/thurstonemostellerpart.go:18`, `openskill/pair.go:133-143`).

The predictions are model-independent in the code: `PredictWin` adds the two-sided probability against every side including itself, subtracts the self win of 0.5, divides by the side count minus one and normalizes the shares to sum to 1 (`openskill/predict.go:24-38`, self note at `:30`); `PredictDraw` averages the pairwise margin probabilities with a margin derived from the player count (`openskill/predict.go:52-73`, margin at `:63`); `ExpectedScore` delegates to `PredictWin` (`openskill/predict.go:76`) and `Ordinal` is the conservative score (`openskill/predict.go:99`).

### What the paper fixes and what it leaves open

The balance between the `Mu` shift and the `Sigma` shrinkage is the paper's gamma. The mean update Omega carries no damping anywhere; the variance shrinkage carries a factor gamma that the paper introduces so that "sigma squared is not reduced too fast", bounds by gamma at most 1, and leaves to the user (its Section 3.5, around equation (60), and Algorithm 1 step 3.1.1). The paper's own experiments set gamma to sigma over the pair scale for the Bradley-Terry models and "the same" for TM-full, and sigma over the match scale for Plackett-Luce (Section 6.1); it also tried gamma of one over the team count and reports that the slower reduction markedly improves TM-full on free-for-alls (its Table 3 discussion). The pinned reference implements exactly that choice as the default gamma of all five models, a function returning the square root of the team variance over the scale, and takes it as an injectable callable; the commit `openskill/golden_test.go:31` pins this reference. The Go code hardcodes the choice at the three sites above and no `Option` reaches it.

Three further paper facts anchor the arithmetic. The paper's numerical safeguard for V switches to the linear limit when the distribution function falls below about 2.2e-162 (Section 6.1); the reference switches at machine epsilon, about 2.2e-16, and the code takes the reference's threshold (`openskill/common.go:58-68`, `:123-132`). Algorithm 2, the paper's partial pairing, compares a team only with its two rank neighbours and sums the contributions; the reference compares within a window of four places and averages, the code follows the reference (`openskill/pair.go:106-131`), and the window vectors prove the two partial models differ from their full siblings there (`openskill/window_test.go:11-16`). The factor 2 on the partial Thurstone-Mosteller scale appears nowhere in the paper; the code follows the reference and says so (`openskill/pair.go:133-136`). The printed eta of the paper's TM Algorithm 3 carries no gamma at all, while its Section 6.1 sentence says the same gamma as BT-full is applied to TM-full; the code sides with the Section 6.1 reading, and the golden vectors pin that side. The paper defines no prediction for more than two teams and gives the Bradley-Terry win probability as a logistic; the code predicts every model with the normal distribution, as the reference does (`openskill/predict.go:42-44`).

### The balance, stated plainly

The word balance has two senses here, and the code answers both. The first is the balance between the mean shift and the shrinkage: the mean update is never damped, the shrinkage always is, and the damping factor is the paper's free gamma, fixed by the reference to sigma over the scale and hardcoded in the Go code. For two newcomer teams that factor is about 0.63, so a winner's mean moves by the full surprise while its variance shrinks at about 63 percent of the undamped paper form; the paper's Table 3 shows that raising the damping improves the Thurstone-Mosteller models materially, which is exactly the lever an option would expose. The second sense is the reference's own `balance` flag, which weighs team members by their ordinal distance from the strongest member when the team rating is summed; it defaults to false, and the Go code implements only the plain sum, in member order where the reference sums in descending ordinal order. Both readings land on the same arithmetic for every default-built system.

### What the tests pin

`TestRateTeams_Reference` pins four scenarios per model against the executed reference at 1e-9 (`openskill/golden_test.go:13-16`, `:93-119`; the four pairwise models at `openskill/golden_pairwise_test.go:8`). `TestPredict_Reference` pins the win and draw predictions of two and four newcomer teams at 1e-12 (`openskill/golden_test.go:140-172`). `TestPartialPairing_Window` pins a six-team match whose ranks leave the four-place window, recorded at 17 significant digits (`openskill/window_test.go:11-16`, `:73-96`). `TestPlackettLuce_ReducedSumsAgree` pins the one piece of arithmetic the reference does not have, the reduction of the exponential sums outside the plus or minus 600 quotient range, which keeps the model finite where the reference overflowed (`openskill/plackettluce_test.go:39-67`; the bound at `openskill/plackettluce.go:13-23`, the unshifted path at `:95-107`). The overflow bound sits where a squared sigma leaves the float64 range (`openskill/overflow_test.go:68-70`, `:90-117`). Kappa has rejection coverage only (`openskill/openskill_test.go:68-82`, `openskill/errors_test.go:98-107`); no test exercises its numeric effect.

| Pinned material                 | Test                                                   | Tolerance            | Provenance                             |
| ------------------------------- | ------------------------------------------------------ | -------------------- | -------------------------------------- |
| 20 rate scenarios, five models  | `TestRateTeams_Reference`                              | 1e-9                 | executed reference at commit 65a675d   |
| win and draw predictions        | `TestPredict_Reference`                                | 1e-12                | executed reference, two and four teams |
| six-team window band            | `TestPartialPairing_Window`                            | 1e-9                 | executed reference, 17 recorded digits |
| Plackett-Luce sum reduction     | `TestPlackettLuce_ReducedSumsAgree`                    | bitwise or 12 digits | internal invariant, unreduced comparison |
| overflow bound                  | `TestRate_OverflowStartsWhereTheSigmaSquareOverflows`  | exact threshold      | float64 limit, not the reference       |

### Rounded, capped, clamped

Nothing is rounded; the project rule says results are never rounded (AGENTS.md:10). The clamps are: the kappa floor on the shrinkage factor (`openskill/side.go:55`, `:61`); the underflow fallbacks of V, W, V-tilde and W-tilde at machine epsilon and at the tie mass floor of 1e-5 (`openskill/common.go:123-191`); the quotient reduction outside plus or minus 600 (`openskill/plackettluce.go:70-83`); the zero-range fallback of the weight normalization (`openskill/common.go:104-108`); the saturation of the normal distribution function outside about plus or minus 38 (`internal/mathx/mathx.go:23-28`). Every one of these except the quotient reduction and the posterior check exists in the pinned reference with the same value.

### Where the code departs from the pinned reference

Three departures exist and none changes a number any test observes. First, the reference's Thurstone-Mosteller partial model branches its member update on strictly positive omega, while its other four models and the Go `posterior` branch on omega not negative (`openskill/side.go:53`); at omega exactly zero the two readings shrink sigma by delta times the weight versus delta over the weight. Omega is exactly zero for two equally skilled teams on a `Tie`, because V-tilde's density difference cancels bit for bit (`openskill/common.go:158-177`), and no golden scenario combines a tie with weights above one, so the gap is untested. Second, the code sums a team's members in input order where the reference sorts them by descending ordinal before summing; one rounding step at most, absorbed by the 1e-9 tolerance. Third, the reference's default-off features (its balance flag on team ratings, its margin of victory, its sigma cap, its score input, its injectable gamma) have no Go counterpart, and the reference's tie-averaging block for the mean is dead code there because the mutated players alias the originals; the differing posteriors of tied teams in the golden ties scenario (`openskill/golden_pairwise_test.go:29-37`) show the block changed nothing in the pinned run either.

## Options

Three options were considered. A ratifies the arithmetic and pins the two corners no test looks at; B exposes the balance the paper leaves open; C trades the reference oracle for the paper's printed algorithms.

| Option | What changes                                                     | Cost                                                                       | Benefit                                          |
| ------ | ---------------------------------------------------------------- | -------------------------------------------------------------------------- | ------------------------------------------------ |
| A      | two test-only pins, no arithmetic change                         | one reference execution and two test cases                                 | every branch a refactor can touch gets an oracle |
| B      | a gamma `Option` beside `Kappa` (`openskill/openskill.go:90-97`) | oracle lines, validation, model-mismatch policy, a reference run per value | the paper's Table 3 knob becomes reachable       |
| C      | partial pairing as Algorithm 2 prints it                         | every partial golden vector and the window test break                      | fidelity to the printed boxes                    |

### Option A: ratify the arithmetic and pin the corners

Keep every formula, constant and branch as it is, and add two test-only pins: the omega exactly zero invariant, and one kappa row whose expectation comes from an executed reference run. Cost: one reference execution at the pinned commit, two test cases, no surface change, no oracle line, and no tolerance moves. Benefit: the update arithmetic keeps an external oracle at every branch a refactor of `posterior` (`openskill/side.go:51-64`) could touch, the answer to "what keeps the variance positive" stops resting on rejection tests alone (`openskill/openskill_test.go:68-82`), and the one divergence the code carries against the reference gets a recorded number instead of an argument.

### Option B: expose the gamma as an option

Add a gamma option in the style of `Kappa`, validated finite and at most 1 as the paper bounds it. Cost: new oracle lines next to `internal/architecture/surface_oracle_online_test.go:113`, validation rules in `openskill/validate.go`, the model-mismatch question the draw-margin note already carries for its two options, and a reference run per value because no published vector exists for any non-default gamma. Benefit: the one knob the paper itself varies becomes reachable, and parity with the reference's injectable callable is complete. Nothing in the tree asks for it today, and the default would stay the hardcoded constant, so every existing program keeps its results bit for bit.

### Option C: align the partial pairing with the paper's Algorithm 2

Compare only rank neighbours, sum instead of average, drop the factor 2 on the partial Thurstone-Mosteller scale. Cost: every partial golden vector and the window test break (`openskill/window_test.go:73-96`), the executed reference at the pinned commit has no neighbour-pairing mode, so the verification rule (AGENTS.md:60) leaves the new arithmetic with no external oracle at all, and every caller who calibrated against openskill.py posteriors changes results silently. Benefit: fidelity to the printed algorithm boxes, which the paper's own Section 6.1 does not follow either, since it applies the full-pair gamma to the partial models and reports the partial models as the weaker pair.

## Recommendation

Implement Option A. Every formula, constant and branch already is the pinned reference's, the constants are the paper's own experimental settings, and the two known departures from the reference change no number any test can observe; B grows the public surface for a knob nobody has asked for, and C discards the only external oracle the partial models have. The two pins of Option A are the smallest work that guards the arithmetic, and none of them changes an exported signature, so nothing here is breaking after v0.1.0.

## Out of scope

- The draw margin and the pairing window as options: the earlier note owns that request (`docs/planning/2026-12-26_15-57_openskill-draw-margin-and-pairing-window-options.md:21-43`).
- The absolute-versus-relative reading of `Weight`: the other note owns it (`docs/planning/2026-12-26_17-17_openskill-weights-absolute-or-relative.md:60-68`).
- The design of the quotient reduction: it is pinned by its own test (`openskill/plackettluce_test.go:39-67`) and not redesigned here.
- The reference's margin of victory, sigma cap and score input: no demand in the tree, and each would need its own verification story.
- TrueSkill and the batch models, and any change to an exported declaration, which would also move the surface oracle in the same change (AGENTS.md:65).

## Steps

The steps land in one batch with everything they need to pass, as AGENTS.md:92 requires.

- [ ] Step 1: add the omega exactly zero invariant case to `openskill`, named `TestRateTeams_TieAtZeroOmega`: two one-member teams of equal skills rated on a `Tie` with explicit weights, for all five models, asserting that both means stay at the newcomer's `Mu` and both sigmas shrink by the same factor. The assertions are contract invariants, not values derived from the code under test. Verify with `go test ./openskill -run TestRateTeams_TieAtZeroOmega -count=1`; the active partial arithmetic is pinned meanwhile by `openskill/window_test.go:41-50` and `:61-70`.
- [ ] Step 2: execute the pinned reference at commit 65a675d on the same tie-plus-weights scenario for `ThurstoneMostellerPartial` and pin its posteriors as a new case row at 17 significant digits in the pattern of `openskill/golden_pairwise_test.go:65-72`. If the reference's sigma disagrees with the Go sigma, the gap of the third Context subsection is real and Open question 1 goes to the owner with both numbers. Verify with `go test ./openskill -run TestRateTeams_Reference -count=1`.
- [ ] Step 3: execute the reference with kappa 0.5 on a five-side match and pin that row the same way; today kappa's numeric effect is covered only by rejections (`openskill/openskill_test.go:68-82`, `openskill/errors_test.go:98-107`). Verify with `go test ./openskill -run TestRateTeams_Reference -count=1`.
- [ ] Step 4: regression guard, the golden trio untouched and green: `go test ./openskill -run 'TestRateTeams_Reference|TestPredict_Reference|TestPartialPairing_Window' -count=1`. These three name the reference numbers that pin the current arithmetic: the rate vectors at 1e-9, the prediction vectors at 1e-12 and the window vectors past the band (`openskill/golden_test.go:13-16`).
- [ ] Step 5: the full gate, `go test ./... -race -count=1 -cover` and `dprint check`.

## Open questions for the owner

1. If Step 2's reference run disagrees with the Go sigma at omega exactly zero, which branch wins: the reference's strictly positive test or the uniform not-negative test of `openskill/side.go:53`?
2. Is the hardcoded gamma, the paper's experimental choice, permanent, or does a caller ever need the paper's one-over-team-count alternative that its Table 3 shows matters for the Thurstone-Mosteller models?
3. Should the member summation order match the reference's descending-ordinal order for bit-level parity, or stay in member order under the pinned 1e-9 tolerance?
4. Should the reference-run rows of Steps 2 and 3 live in the existing golden files beside the twenty scenarios, or in a new file of their own so the default-constants pins stay apart from the changed-setting pins?

## Sources

- AGENTS.md of this repository, the never-rounded rule and the verification rule, read 2026-12-27.
- docs/DOMAIN_LANGUAGE.md, the `Weng-Lin model` through `Kappa` and `ErrOverflow` rows, read 2026-12-27.
- The two earlier openskill notes, `docs/planning/2026-12-26_15-57_openskill-draw-margin-and-pairing-window-options.md` and `docs/planning/2026-12-26_17-17_openskill-weights-absolute-or-relative.md`, read 2026-12-27 so that this note repeats neither.
- The Go files of `openskill` and `internal/mathx`, read 2026-12-27 with the line numbers cited above.
- openskill.py at the commit `openskill/golden_test.go:31` pins, fetched 2026-12-26 and 2026-12-27: the `_compute` and default gamma of its plackett_luce, bradley_terry_full, bradley_terry_part, thurstone_mosteller_full and thurstone_mosteller_part model files, and the V, W, V-tilde and W-tilde helpers of its weng_lin common module.
- Weng, R. C. and Lin, C.-J., "A Bayesian Approximation Method for Online Ranking", JMLR 12(9):267-300, 2011; the PDF fetched and the text extracted on 2026-12-27: Algorithms 1 to 4, Section 4.2 and Section 6.1.
