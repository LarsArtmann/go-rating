# TrueSkill prediction for more than two sides (teams)

A design note on predicting a TrueSkill match with more than two sides: what the package answers today, what a full N-sided answer costs, and the smallest way to add it after v0.1.0 without breaking the surface.

It settles what to build, what to verify it against and what stays out of the change.

## Context

### The contracts

`Predictor.ExpectedScore` returns, for each side, its expected points from playing every other side once. Its doc clause says that with more than two sides the value is averaged over those games (`rating/system.go:44`), and that a shape the system cannot predict may be declined with `ErrUnsupported` (`rating/system.go:47-48`); the method sits at `rating/system.go:49`. `WinPredictor` forecasts one competitor against another as `WinProbability` and `DrawProbability` (`rating/system.go:54-60`). `Expose` (`trueskill/quality.go:155`) is a leaderboard value and no prediction, and the `DrawProbability` option (`trueskill/trueskill.go:88-95`) is not the method of the same name (`trueskill/quality.go:223`).

The conformance suite accepts the decline: it checks `ExpectedScore` for two and more newcomers, and on `ErrUnsupported` it returns silently (`ratingtest/cases.go:191-193`, `:203-204`).

### What TrueSkill implements

`*TrueSkill` satisfies `rating.TeamSystem` (`trueskill/trueskill.go:32`) and both prediction contracts (`trueskill/quality.go:36-39`). Its predictions live in `trueskill/quality.go`: `Quality` (`trueskill/quality.go:46`), `ExpectedScore` (`:170`), `WinProbability` (`:214`) and `DrawProbability` (`:223`).

`ExpectedScore` is two sides or an error. For exactly two competitors it returns the win probability shifted by the draw margin plus half the draw probability, and the two values sum to 1 (`trueskill/quality.go:184-189`). The win and draw pieces follow the report's Section 2 conditions, a win above the margin and a draw within it: `drawWithin` measures the interval probability (`trueskill/quality.go:206-208`) and `drawMargin` derives the margin from the assumed draw probability (`trueskill/schedule.go:66-80`); the one-to-a-half-points weighting is the contract's, not the paper's. Any other count returns an error wrapping `rating.ErrUnsupported` (`trueskill/quality.go:175-178`; the count check uses `leastTeams = 2`, `trueskill/schedule.go:17-18`), and the rejection of three sides is pinned by a test (`trueskill/quality_test.go:190`). So the answer for three teams today is an error, not a pairwise average: no N-sided number is computed at all. The two-sided formula also rejects a non-finite skill and a non-positive deviation with `rating.ErrInvalidSkill` (`trueskill/quality.go:180`, `trueskill/quality_test.go:192-193`). `WinProbability` and `DrawProbability` are two-sided by signature and measure one competitor against another (`trueskill/quality.go:214-218`, `:223-227`).

Nothing in the package predicts by rating virtual matches: `Rate` and `RateTeams` consume a result and return posteriors (`trueskill/trueskill.go:163-176`), so a prediction must marginalise over every result instead of picking one.

`Quality` already takes N teams and is verified against the reference module's published values for free-for-alls of three, four, five and eight teams and for uneven teams (`trueskill/quality_test.go:85-99`). But it is the probability of a draw in the model (`trueskill/quality.go:41-45`), and its comparison matrix holds one row per adjacent pair of teams in input order (`trueskill/quality.go:123-138`), so it measures how tight a pairing is, not who wins it.

### What the tests pin today

The two-sided forecasts have expectations computed independently of the code under test: the win probability of a favourite against a newcomer and the draw probability of two newcomers are constants printed by an independent python3 script to 17 significant digits (`trueskill/quality_test.go:19-34`), and the symmetry of the win forecast, its two values summing to 1, has its own case (`trueskill/quality_test.go:289-298`). The quality values come from the reference module's published vectors (`trueskill/quality_test.go:81-94`). The zero system answers 0 for `Quality` and an error for `ExpectedScore` (`trueskill/zero_test.go:44-45`, `:64`). These are the patterns a new prediction has to follow. The package keeps two tolerances for exactly this split of provenance: `publishedTolerance = 5e-4` for values the reference rounds to three decimals, and `tightTolerance = 1e-12` for values computed independently here (`trueskill/quality_test.go:15-22`).

### The factor graph cannot help here

The graph of one match chains the differences of adjacent sides in rank order (`trueskill/match.go:57-74`); a team in the middle of the ranking feeds two difference nodes (`trueskill/messages.go:45-49`); the schedule sweeps the differences until the largest change is at most `delta = 0.0001`, at most ten sweeps, and only a two-team game takes the single-step path (`trueskill/schedule.go:13-16`, `:84-107`, `:90-95`). The three ports every node carries (`trueskill/messages.go:10-15`) budget exactly that chain of differences.

Moment matching of the truncated Gaussian messages is approximate message passing (Section 3 of the report named below). The graph computes posteriors of a played result; it exposes no marginal over the orderings of a future match, so an exact N-sided prediction cannot fall out of it. A prediction built on graph messages would inherit the moment-matching approximation, whose error the code does not control.

Feeding every possible ordering through the graph and reading its evidence per ordering is the enumeration route again, at factorial cost, so the graph offers no third way: it is built to condition on one result, not to score all of them.

### OpenSkill, the comparison inside the library

`PredictWin` takes any number of teams: it averages the two-sided win probability over all ordered pairs, subtracts the self win and normalises the values to sum to 1 (`openskill/predict.go:12`, loop `:24-32`, self note `:30`, normalisation `:34-36`). `PredictDraw` averages the pairwise draw probability over all pairs and divides by the pair count (`openskill/predict.go:51-73`), with a draw margin derived from the number of players (`:63`). `ExpectedScore` delegates to `PredictWin` (`openskill/predict.go:76`), so three equal sides get 1/3 each, summing to 1 (`openskill/predict_test.go:44-53`).

That is a first-place reading, while the contract's clause reads as an average over games (`rating/system.go:44`). The tension is live vocabulary and not this note's to settle: the recommendation leaves `ExpectedScore` alone and adds a team-level answer whose meaning is unambiguous.

### The published material

The TrueSkill technical report (Ralf Herbrich and Thore Graepel, "TrueSkill: A Bayesian Skill Rating System", Technical Report MSR-TR-2006-80, June 2006) states the model this note builds on. Section 2: a match of k teams has as its outcome a permutation of the teams; disregarding draws, the probability of an outcome is the probability that the team performances are ordered like the ranks; a win requires the performance difference to exceed the draw margin, a draw requires the difference to stay within it, and the margin is calculated from the assumed probability of draw. Section 2 also carries the caveat that the pairwise draw relation is not transitive, so a three-way tie is not three pairwise draws, one more reason the N-sided draw probability is a problem of its own. Section 4.1 states the relation between the assumed draw probability and the margin, which `drawMargin` inverts (`trueskill/schedule.go:66-80`; the assumed probability itself is capped below certainty, `trueskill/trueskill.go:26-27` and `trueskill/trueskill_test.go:88-92`), and describes the duelling heuristic the report itself fell back on for updates in games with more than two teams: compare the player with every other player and update with the average. The matchmaking criterion the experiments use is equation (4.1). The report states no closed form for the probability that one team takes first place among N: the "Win Probability" subsection of Section 4 reports winning ratios of a matchmaking experiment and carries no formula.

Because a first place is draw-free, the integral needs no draw margin, which is also why the two-team case of the new prediction must come out exactly equal to `WinProbability`, the margin-free forecast the package already has (`trueskill/quality.go:214-218`).

### What an N-sided first-place probability requires

By the model of Section 2, the probability that side i takes first place is the sum over all (N-1)! orderings of the other sides of the probability of that full ordering, and each ordering probability is the chance that the N-1 ordered performance differences are all positive, an orthant probability of an (N-1)-dimensional Gaussian.

These differences are correlated, because each team performance appears in up to two of them, so no per-difference independence shortcut exists. All of this concerns the win only; the draw inside the margin is the separate region probability named out of scope below.

There is a cheaper exact route: because team performances are independent Gaussians (Section 2 models a team performance as the sum of its members' performances), conditioning on side i's team performance collapses the factorial sum into one integral, the density of side i's performance times the product of the distribution functions of all other sides. That integral is not in the report; it follows from Section 2's model by conditioning, and this note marks it as derived, not published. In this package a team performance at full participation has mean the sum of the member means and variance the sum of the member variances plus beta squared, the same spread `performanceSpread` builds for two sides (`trueskill/quality.go:200-201`).

In floating point operations, the three routes separate sharply.

The conditional integral with K quadrature nodes costs K·N distribution-function evaluations and O(K·N) multiplications for all N sides at once, through prefix and suffix products: about 10^4 operations for K = 128 nodes and N = 8 teams. The ordering enumeration costs hundreds of kernel evaluations per ordering across (N-1)! orderings: 5040 orderings at N = 8 and more than 10^10 kernel evaluations at N = 12. Sampling costs S·N normal draws with a sampling error of order 1/sqrt(S). A prediction can therefore be exact up to a quadrature error the node count controls, at a cost linear in sides. At the sizes that matter, with K = 128 nodes and S = 10^6 samples:

- pairwise, N(N-1) ordered pairs: 6 pairs at N = 3, 12 at N = 4, 56 at N = 8, 132 at N = 12;
- conditional integral, K·N evaluations: 384 at N = 3, 512 at N = 4, 1024 at N = 8, 1536 at N = 12, plus the products;
- enumeration, (N-1)! orderings: 2 at N = 3, 6 at N = 4, 5040 at N = 8, 39,916,800 at N = 12;
- sampling, S·N draws: 3·10^6 at N = 3 and 8·10^6 at N = 8, each an order of magnitude above the integral.

## Options

Four routes were considered. A ships the smallest code and answers a different question; B answers the question; C shows the factorial framing is not the way; D stays in the tests as the oracle for B.

| Option                           | What it answers                                                            | Cost                                                                                                                                                       | Complexity in N                      |
| -------------------------------- | -------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ |
| A: `ExpectedScore` over N sides  | Per side, the pairwise round-robin average of today's two-sided value      | About two distribution-function evaluations and some fifteen arithmetic operations per ordered pair, N(N-1) pairs: a few hundred float operations at N = 8 | Time O(N^2), space O(N)              |
| B: `PredictWin` for teams, exact | Per team, the first-place probability of the model, exact up to quadrature | K·N distribution-function evaluations and O(K·N) multiplications: K = 128 nodes and N = 8 teams is on the order of 10^4 float operations                   | Time O(K·N) with K fixed, space O(N) |
| C: exact ordering enumeration    | The same numbers as B                                                      | Hundreds of kernel evaluations per ordering across (N-1)! orderings: 5040 orderings at N = 8, more than 10^10 kernel evaluations at N = 12                 | Factorial in sides                   |
| D: Monte Carlo sampling          | Frequencies that converge to B                                             | S·N normal draws: S = 10^6 samples at N = 8 is about 10^7 operations, with a sampling error of order 1/sqrt(S)                                             | Time O(S·N)                          |

### Option A: `ExpectedScore` for N sides as the pairwise round robin

Compute, for every ordered pair of sides, the two-sided value of today (`trueskill/quality.go:184-189`) and average per side, as the contract's clause describes (`rating/system.go:44`). Benefit: no new exported declaration, so no oracle line, and the suite's three-side case stops being declined (`ratingtest/cases.go:203-204`). Limits: it answers the average of pairwise duels, not who takes first place in one race, and it predicts individuals, not teams. The report's own duelling heuristic (Section 4.1) shows a pairwise average was also the paper's fallback for updates, which is a hint the question deserved better than an average of two-sided answers.

### Option B: `PredictWin` for teams, the exact first-place probability

Add one exported method on `*TrueSkill`, shaped like OpenSkill's `PredictWin(teams [][]Skill) ([]float64, error)` (`openskill/predict.go:12`), that computes each team's first-place probability by the conditional integral of the previous section on a fixed K-point quadrature over the combined performance spread. It needs only `internal/mathx.NormalCDF` and the standard `math` package, which the package already imports (`trueskill/quality.go:7-13`), so the dependency rule of AGENTS.md:8 stays untouched. Benefit: the model's own answer to who wins, exact up to a quadrature error the node count controls, deterministic, no new dependency, and additive to the surface, hence not breaking after v0.1.0. Limits: one new oracle line in the same change (AGENTS.md:65), and its own verification, because no published or reference vector exists for it. The node count K is not a guess to ship: the tight-tolerance test of Step 3 pins it, and the benchmark of Step 7 pins its cost. The method is a pure function of the teams: skills are never mutated and results are never rounded (AGENTS.md:10), and the same inputs give the same outputs, which is what makes a golden test at 1e-12 possible at all.

### Option C: exact enumeration of the orderings

Sum the orthant probabilities of all (N-1)! orderings through the joint difference Gaussian. Benefit: none beyond Option B, which is already exact up to a controllable quadrature error at a fraction of the cost. This option is in the note only to show that the factorial sum of the task's framing is not the way to compute the answer.

### Option D: Monte Carlo prediction

Draw S samples of every team performance and count first places. Benefit: trivially correct, and the natural independent oracle for Option B's tests. Limits: as a shipped prediction it wastes work per call and needs a seeded generator to stay deterministic; as a test oracle it is ideal, and that is the only place this note uses it (Step 3).

## Recommendation

Implement Option B: one exported `PredictWin` on `*TrueSkill` that returns each team's first-place probability from the conditional one-dimensional integral on a fixed quadrature, with `ExpectedScore`, `Quality`, `WinProbability` and `DrawProbability` untouched.

Not Option A: a round-robin average of two-sided answers treats one three-way race as independent duels, which understates how a dominant side sweeps a race, and it leaves the package with no team-level answer, the very shape the topic asks about. Not Option C: the factorial cost buys nothing that the quadrature does not already deliver. Not Option D: sampling in production spends orders of magnitude more work for a worse answer.

The reason: it is the only option that answers the question an N-sided prediction is asked, who takes first place, with the ordering semantics the report's Section 2 states. It costs work linear in sides at a fixed node count, where Option C is factorial and Option A answers a different question. The result is deterministic and exact up to a quadrature error that a test pins. The returned values sum to 1 up to that error, so callers can read them as shares of the race. The surface change is additive, one method and one oracle line, so a v0.1.0 user keeps everything they have. And the method shape mirrors OpenSkill's, so the two team systems expose parallel predictions without either importing the other, which the layer table forbids anyway (AGENTS.md:55).

## Out of scope

- An N-sided draw probability, the chance of a tie for first within the draw margin: no one-dimensional reduction is known for that region probability, and only a pairwise-average recipe like `openskill/predict.go:51-73` is cheap today. Defer until the vocabulary settles.
- Changing the `ExpectedScore` clause or reconciling it with OpenSkill's sum-to-one reading (`rating/system.go:44`, `openskill/predict_test.go:50-51`): a library-wide vocabulary change that would touch `docs/DOMAIN_LANGUAGE.md` and the contract tests.
- Partial participation weights in prediction: `Quality` is documented at full participation (`trueskill/quality.go:41-45`) and prediction starts there too.
- Anything about the update schedule, the draw margin derivation or `ErrFloatingPoint`.
- A shipped Monte Carlo predictor: sampling stays in the tests, where a fixed seed keeps it deterministic.
- Any change to `Quality`'s adjacent-pair comparison matrix (`trueskill/quality.go:123-138`): its published reference values pin the current behaviour (`trueskill/quality_test.go:132-145`).
- Renaming or reshaping any existing exported declaration: after v0.1.0 that is a breaking change, and nothing here needs one.

## Steps

The steps land in one batch with everything they need to pass, as AGENTS.md:92 requires.

- [ ] Step 1: team statistics and the quadrature core as unexported functions in a new `trueskill/predict.go`, within the file and function budgets (AGENTS.md:9). Verify with `go test ./trueskill -run TestPredictWin_Basics`: a table pinning the closed forms, N equal sides give 1/N each, two teams give exactly `WinProbability` (both are the distribution function of the performance difference, `trueskill/quality.go:217`), values positive and summing to 1 within `tightTolerance` (`trueskill/quality_test.go:21`).
- [ ] Step 2: the exported method with rejections, fewer than two teams, an empty team, a non-finite mean or a non-positive deviation, wrapping the existing sentinels, so no sentinel is added and the errcontract suite is untouched. Verify with `go test ./trueskill -run TestPredictWin` and `go test ./internal/errcontract`.
- [ ] Step 3: golden values from an executed reference implementation, as AGENTS.md:60 requires: an independent python3 script of the same integral, printed to 17 significant digits, pinned as constants in `trueskill/predict_test.go` at tolerance 1e-12, in the pattern of `winProbabilityFavourite` (`trueskill/quality_test.go:24-28`); cases of three equal newcomers (1/3 each) and five unequal teams. No published vector exists for this: the report has no N-sided formula, and the reference module publishes quality values only (`trueskill/quality_test.go:85-99`; its current source exposes `quality` and `quality_1vs1` and no win-probability function, checked 2026-12-27).
- [ ] Step 4: a seeded Monte Carlo cross-check in `trueskill/predict_test.go`: fixed-seed sampling of the same team performances, each frequency asserted within three standard errors; it proves the integral answers the sampling question, not only itself. Verify with `go test ./trueskill -run TestPredictWin_MonteCarlo`.
- [ ] Step 5: the oracle line `method TrueSkill.PredictWin func(teams [][]Skill) ([]float64, error)` next to the TrueSkill block of `internal/architecture/surface_oracle_online_test.go` (`:70-72`), in the same change (AGENTS.md:65). Verify with `go test ./internal/architecture -run TestPublicSurfaceMatchesOracle`.
- [ ] Step 6: zero-value behaviour pinned in `trueskill/zero_test.go` in the pattern of its prediction entries (`:44-70`): the zero system rejects, as `ExpectedScore` does (`trueskill/quality.go:171-173`). Verify with `go test ./trueskill -run TestZeroValue`.
- [ ] Step 7: `BenchmarkPredictWin` beside `BenchmarkQuality` (`trueskill/bench_test.go:63`) to pin the O(K·N) claim. Verify with `go test ./trueskill -run '^$' -bench . -benchtime 1x`.
- [ ] Step 8: the full gate, `go test ./... -race -count=1 -cover` and `dprint check`; the published anchors must pass untouched, `TestQuality_Reference` (`trueskill/quality_test.go:132`) and `TestExpectedScore` (`trueskill/quality_test.go:199`).
- [ ] Step 9: the `PredictWin` row of `docs/DOMAIN_LANGUAGE.md` (`:175`) extended to name the TrueSkill method in the same change, because the file says the code wins and the file is corrected in the same change (`docs/DOMAIN_LANGUAGE.md:5`). Verify with `dprint check docs/DOMAIN_LANGUAGE.md`.
- [ ] Step 10: the `trueskill` row of `FEATURES.md` extended with the honest status of the new prediction, which that document owns (AGENTS.md:125). Verify with `dprint check FEATURES.md`.
