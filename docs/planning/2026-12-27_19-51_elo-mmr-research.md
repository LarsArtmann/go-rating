# Elo-MMR: what it needs, what it changes, and where its numbers come from

Status: design note, the request for the owner (not started).

A research note on Elo-MMR, plan item T13 (`docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md:212`, theme 1 of `ROADMAP.md:17`): the paper as published, what the system needs as input, what it changes against the `elo` and `glicko` packages, which parts of the public contract it can implement, what the conformance suite would demand from it, and whether the verified-only rule (`docs/adr/0003-verified-algorithms-only.md:23-37`) can be met. It is the request for the plan that would build the package. Nothing was executed for this note and nothing was cloned into the tree: the paper's text was extracted from the arXiv PDF, and the implementations were read through the GitHub API.

## Context

### The paper as published

The task brief describes the source with four details the source does not carry. They are corrected here, because a plan written from them would look for the wrong things.

| The task brief says | The source says |
| --- | --- |
| Farina et al. | Aram Ebtekar and Paul Liu are the only authors of arXiv:2101.00400v1, submitted 2 Jan 2021, 12 pages, one version. The arXiv record names no venue; the authors' repository README says the paper was published at the Web Conference 2021. |
| "Elo-MMR: A Rating System for Massive Multiplayer Competitions" | The paper's title is "An Elo-like System for Massive Multiplayer Competitions". The brief's title is the title of the repository README. |
| the MM (minorization-maximization) update | MMR stands for "Massive", "Monotonic" and "Robust". The update is two root findings, a performance and then a rating, with no MM iteration; minorization-maximization is Hunter's algorithm of the batch fits (`docs/DOMAIN_LANGUAGE.md:201`). |
| a Bayesian prior on the skill change, the player perhaps a different person | The skill change between two rounds is a zero-mean Gaussian of variance gamma squared (Section 4). The paper says nothing about the player being a different person. |

### The model and the update

A round is a ranked competition with any number of players. Each player has a skill and performs at that skill plus a deviation; the deviations are independent of the skills and of each other, and only the order of the performances is observed (a tie means equal performances). One approximation carries the system: with many participants the performance is treated as observed, so the inference is exact only in the limit of infinite participants. The logistic model adds a second one: an opponent's performance is taken to be logistic although it is the sum of a skill and a logistic deviation.

| Piece | The paper | In words |
| --- | --- | --- |
| Rating | equation 3 | the maximum a posteriori estimate of the skill |
| Performance | `Q_i(p) = sum[j<=i] -F_j(p)/d_j + sum[j>=i] (1 - F_j(p))/d_j = 0` (Theorem 3.2) | the level at which the expected rank equals the actual rank; `j<=i` are the opponents the player beat or tied, the player included, `F_j` is the logistic distribution function of the opponent's performance |
| Scale | `d_j = (sqrt(3)/pi) * sqrt(sigma_j^2 + beta^2)` | the logistic scale, from the opponent's deviation and the performance deviation beta |
| Rating update | `L'(s) = (s-p_0)/beta_0^2 + sum_k (pi/(sqrt(3)*beta_k)) * tanh((s-p_k)*pi/(sqrt(3)*beta_k)) = 0` (equation 6) | a robust average of the prior (index 0) and of one factor per round played (index k) |
| Deviation | `1/sigma_t^2 = sum_k 1/beta_k^2` (equation 8) | never depends on a result |
| Drift | `S_t - S_{t-1}` is Gaussian with mean 0 and variance `gamma_t^2` (Section 4) | added once per round the player enters |

A tie counts as a win plus a loss; footnote 2 allows half a win plus half a loss and says Section 5 is unchanged. Three variants share the two phases. Elo-MM-chi, the Gaussian performance model, is memoryless and lacks robustness. Elo-MMR(infinity) replaces the posterior after each round by a Gaussian of the same mode and the same weight, so a player is again two numbers, the rating and the deviation. Elo-MMR(rho), with rho between zero and infinity, keeps every factor and ages them with the pseudodiffusion of Algorithm 2: its decay factor is `kappa = (1 + gamma^2/sigma^2)^-1`, and weight moves from the old factors to the Gaussian at rho times the decay rate. Theorem 4.1: only rho strictly between zero and infinity meets all six properties the paper lists (aligned incentives, rating preservation, correct magnitude, composability, zero diffusion, zero uncertainty). Algorithm 1 is the whole system: the hyperparameters rho, beta and gamma, and a newcomer's rating and deviation.

### The properties and the complexity

Section 5 proves that performances keep the order of the standings (Theorem 5.2), that a player's performance is monotone in the prior rating and in the rank (Lemma 5.3), that the rating is monotone in every past performance (Lemma 5.4) and in every past rank, so a rating-maximizing player never wants to underperform (Theorem 5.5). For the two memoryless variants, two players of equal rating and deviation come out of a round with the same deviation, and the higher-ranked one with the higher rating (Theorem 5.6). The rating change of one round is bounded, between a lower bound of order sigma squared over beta and an upper bound of order beta_0 squared over beta, so the cap is smaller for a consistent player (Theorem 5.7).

Section 5.3 gives the cost of one round as the sum over the players of `O((|P| + |H_i|) log log(1/eps))`: one term per opponent in the first zero, one per round the player ever entered in the second, each found in `O(log log(1/eps))` Newton or Illinois iterations. The claim of a linear runtime rests on two optimizations, subsampling the nearest `1/eps^2` opponents and compressing the history to `log(1/eps)` terms, which bring a round down to `O(|P| log(1/eps) log(1/eps^2))`. The work is embarrassingly parallel. The paper's runs bound both numbers to 500; the current default of the fast variant of the reference subsamples 100 opponents.

### The printed numbers

The paper prints three tables and one generator, and no vector. Table 1 lists the datasets: Codeforces (1087 contests, 2999 participants per contest on average), TopCoder (2023, 403), Reddit (1000, 20) and Synthetic (50, 2500). Table 2 gives the pair inversion and rank deviation in percent: on the Codeforces dataset 78.6 and 14.7 for Elo-MMR(rho), against 78.3 and 14.9 for the Codeforces system, 78.5 and 15.1 for TopCoder's, 61.7 and 25.4 for TrueSkill and 78.5 and 14.8 for Elo-MM-chi. Table 3 gives the seconds over a whole dataset: on Codeforces 35.4 for Elo-MMR(rho) against 212.9 for the Codeforces system. The synthetic data has 10K players, an initial skill of mean 1500 and variance 300, a performance variance of 200 and a drift variance of 35. The paper also says that every rho between 0 and 1 gave similar results. It prints no worked example and no default hyperparameters: those came from a grid search on the first 10 percent of each dataset, and the values found are not in the paper.

### What it needs as input

| Input | In the paper and the reference | In this library |
| --- | --- | --- |
| Prior skill of every participant | the rating and the deviation before the round; with rho finite, the list of factors too | the `skills` slice of `Rate`, one per side (`rating/system.go:14-20`); a factor list would be a new kind of field on a skill |
| The ranking of the round | who finished above, below or level with each player; the reference reads standings from first to last place, each with a 0-indexed range of tied players; raw scores are not used | `Match.Ranks`, the finishing position per side: lower is better, equal ranks tie, nil means the input order is the finishing order (`rating/rating.go:98-100`); only the relative order matters, so the ranks need not be dense |
| Round constants | beta may change per round; rho and gamma are fixed | `Option` values on the system; `Rate` has no per-round parameter |
| Round metadata | the reference adds a time in seconds, an optional contest weight and an optional performance ceiling | no slot in `Rate` |
| Not used | weights per side, teams | `Weights` has no meaning in the model; teams are the paper's open extension |

### What it changes

| Element | `elo` | `glicko` | Elo-MMR |
| --- | --- | --- | --- |
| State of a player | a rating | a rating and a deviation | a rating and a deviation; with rho finite, one factor per round played |
| Unit of an update | one duel; a many-sided match is replayed as duels (`elo/elo.go:189-199`) | one rating period (`glicko/period.go:28`) | one ranked round of any number of sides, natively |
| Size of a change | K, a constant (`elo/elo.go:73-81`) | shrinks with the deviation | capped, and the cap shrinks with the deviation and with consistency (Theorem 5.7); there is no K |
| Growth of the uncertainty | none | between periods, by the period constant (`glicko/period.go:58`) | by gamma at each round the player enters; no rating period and no volatility |
| Performance model | a logistic expected score (`elo/elo.go:223-229`) | Bradley-Terry | logistic with the variance beta squared; its thicker tails give the robustness |
| A tie | half a point | half a point | a win plus a loss by default; half and half allowed (footnote 2) |
| Home advantage | an option | none | none |
| Zero sum | yes (`elo/elo.go:162`) | no | no |
| Prediction | an expected score (`elo/elo.go:209-221`) | an expected score (`glicko/glicko.go:171`) | none defined |

### What it can implement of the public contract

| Contract | Fits? | Why |
| --- | --- | --- |
| `rating.System` | yes | one call to `Rate` is one round (`rating/system.go:11-21`) |
| `rating.Uncertain` | yes | the deviation is the second number (`rating/rating.go:27-32`), so `rating.Conservative` applies (`rating/rating.go:196-199`); the reference displays a rating as mu minus 3 times (sigma minus 80) |
| `rating.Duel` | a decision | two sides are a round, but the model's approximation is for massive rounds (`rating/system.go:24-29`) |
| `rating.TeamSystem` | no | teams are the paper's open extension (`rating/system.go:33-38`) |
| `rating.Predictor`, `rating.WinPredictor` | no | the paper defines no probability; its pair inversion metric predicts the higher-rated player (`rating/system.go:41-50`, `:54-61`) |

A new package beside `elo` (called `elommr` in this note) owns its `Skill`, `Option` and `New`, rejects its zero value with its `ErrInvalidOption`, declares its layer and its oracle lines (`AGENTS.md:53`, `AGENTS.md:63-65`, `internal/architecture/layers_test.go:52-64`) and tags its skill for JSON (`AGENTS.md:67`).

### What the conformance suite would demand

| Check | Demand |
| --- | --- |
| newcomer, win rewards, tie is symmetric, three sides, mirror (`ratingtest/conformance.go:116-121`) | by the formulas, not executed: equal newcomers who tie perform at their prior rating and stay there; a winner performs above it and lands between the two; the update reads the opponents as a set, so the mirror should hold |
| inputs unchanged (`ratingtest/conformance.go:119`) | a skill that carries factors must be copied, never appended to in place |
| invalid matches (`ratingtest/cases.go:157-181`) | the eight cases must return the `rating` errors, so `rating.CheckMatch` runs first; a valid `Weights` then needs a rule |
| predictor, win predictor | skipped for a system that implements neither (`ratingtest/cases.go:183-189`, `:226-232`) |
| `Recovery` | 3200 two-sided matches between 16 competitors and a rank correlation of at least 0.8 (`ratingtest/recovery.go:14-26`, `ratingtest/systems_test.go:19-20`): the regime the paper does not model, and unverified for this system |
| zero value and the shipped list | a row in `shipped()` and the `.invalid_option` code (`ratingtest/systems_test.go:75-110`, `:139-154`) |

### The verification path

The paper gives no vector, so the decision record leaves one road: numbers a reference implementation produced when it was executed (`docs/adr/0003-verified-algorithms-only.md:26-29`), the road Whole-History Rating took with its author's implementation (`whr/golden_test.go:1`, `docs/adr/0003-verified-algorithms-only.md:70-71`). That road exists here.

| Repository | Language, licence | What it computes | As a source of expected values |
| --- | --- | --- | --- |
| EbTech/Elo-MMR (the paper's link EbTech/EloR redirects there) | Rust crate `multi-skill` 0.2.0-alpha, MIT, commit f6f83bb of 2025-03-01 | `SimpleEloMMR` follows the paper's pseudocode: weight limit 0.2, sigma limit 80, a tie as a win plus a loss, transfer speed 1. `EloMMR` adds subsampling, split ties and the Gaussian variant. The newcomer 1500 and 350 and the tuned Codeforces settings (weight limit 0.23, sigma limit 54, transfer speed 0.04) live in config files. No tests of its own. | the natural oracle: the authors' code, run on hand-written rounds |
| DMOJ/online-judge, its ratings module under judge | Python, AGPL-3.0 | keeps every past performance, with fixed constants (beta 328.33, mean 1500), solved by bisection; imports Django | a second opinion; not runnable standalone |
| duhby/elommr | Python, MIT | the paper's algorithm in one module; no tests | a second opinion |
| aropan/Elo-MMR-Py | Python bindings over a Rust core, MIT | the authors' README links it as the Python bindings | the same numbers as the first row |
| chad3814/elo-mmr | TypeScript, MIT | a port with one small test file | a second opinion |
| y0105w49/elo-mmr-py, nfk93/elo-mmr, Wulfheart/php-elo-mmr | Python, Rust, PHP; only the last states a licence (MIT) | ports of 2021 and 2022 | not a source: no tests, two without a licence |
| AlphaNecron/go-elommr | Go, an empty repository | nothing | so the first plan's finding stands: no Go implementation exists (`docs/planning/2026-12-06_00-28_every-rating-algorithm-in-go-verified.md:36`) |

Four cautions for whoever runs the reference:

1. Parameters: the reference takes a weight limit w and a sigma limit s, and the paper's beta and gamma follow from them, `beta^2 = (1 + 1/w) * s^2` and `gamma^2 = w * s^2`; the defaults give a beta of about 195.96 and a gamma of about 35.78.
2. Solver: its root finder brackets every zero between -6000 and 9000 and clamps a Newton step to 75 percent of the bracket, so another solver agrees to its tolerance, not digit for digit.
3. Age of the code: the crate is an alpha that changed after the paper (named parameters and temporal drift in 2023, the 2024 edition in 2025), so a plan pins the commit.
4. The suite: nothing says whether the defaults pass `Recovery` on two-sided matches; that is measured before a package is proposed.

## Options

Three options were considered.

| Option | What ships | Cost | Benefit |
| --- | --- | --- | --- |
| A | `elommr` with rho finite: the whole Elo-MMR(rho) | a skill that carries one factor per round played: a slice on a value type, a copy in every update, JSON of unbounded size, vectors for both phases | the paper's recommended system, the more accurate one in its Table 2 |
| B | `elommr` as Elo-MMR(infinity) | the two root findings, a skill of two numbers, vectors from the same reference run | robust, incentive-aligned ratings for rounds of any size, inside the library's skill shape |
| C | no package: the reference run and a probe only | one Rust execution and a scratch port | the two facts every later decision needs |

### Option A: the whole system, rho finite

The paper's own recommendation (Theorem 4.1) and the reference's default. The price is a new kind of state: `Skill` would hold a slice of factors, every update would copy it, and the skill's JSON would grow with the player's history. Every rule on skills (never mutated, compared whole, tagged for JSON) would need a reading for a skill with a slice.

### Option B: the memoryless half first

Elo-MMR(infinity) is a published member of the family: Theorem 5.5 covers every variant and Theorem 5.6 names this one. The skill stays two numbers. What is given up is the momentum of Section 5.2 and the zero-diffusion property.

### Option C: no package yet

Run the reference, port the arithmetic into a probe outside the tree and measure the suite there. The tree does not change, and the owner decides on facts.

## Recommendation

Build part of it: Option B, entered through the work of Option C as its first steps. The plan first executes the authors' reference at the pinned commit on hand-written rounds and ports the two root findings into a probe outside the tree, where `ratingtest.Assert` and `ratingtest.Recovery` run on it; the package ships as Elo-MMR(infinity) only when the vectors agree and the probe passes both, and Option A waits for the owner's ruling on a skill that carries a history. The reasons: the verification path exists, an executable MIT implementation by the authors, so the record's bar is meetable; the memoryless variant fits the library's skill shape and its JSON rule without a new kind of state; and the regime the family is built for, thousands of ranked sides, is not the regime the suite measures, so nothing should ship before the probe says whether the two-sided bar is met at all. If the reference cannot be run or the probe fails, no package ships: the record makes both suite passes a condition (`docs/adr/0003-verified-algorithms-only.md:30-34`).

## Out of scope

- Subsampling and history compression (Section 5.3): they matter above thousands of sides.
- The Codeforces and TopCoder systems that live in the same repository, and the Gaussian variant Elo-MM-chi.
- Teams, predictions, and a time-dependent gamma.
- Any change to `rating`, `ratingtest` and the other algorithm packages beyond one row in `shipped()`.
- Filing this note as T13.3 (`docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md:447-449`), which is the session that owns the plan documents.

## Steps

- [ ] Step 1: the reference run, outside the tree. Clone EbTech/Elo-MMR under `~/.cache/go-rating/`, check out f6f83bb, and rate hand-written rounds with its `mmr-simple` system and with `mmr` at an infinite transfer speed: two newcomers with a win, three newcomers with a tie for last, five sides with distinct ranks, then a second round for the same players so the drift applies; newcomers at rating 1500 and deviation 350, default parameters. Record every posterior rating and deviation at 17 significant digits. Verify: the recorded file states the commit, the system name and the parameters, and `git status --short` shows no file of the clone in this tree.
- [ ] Step 2: the probe, outside the tree. Port the two root findings and the memoryless update into a module under `~/.cache/go-rating/` that imports this one through a `replace` directive (`AGENTS.md:117`); compare with Step 1 and run `ratingtest.Assert` and `ratingtest.Recovery` on the probe. Verify: the vectors agree within 1e-9, `Assert` collects no violation and `Recovery` prints its correlation against the bar of 0.8. A failure here ends the build and goes back to the owner.
- [ ] Step 3: the owner's answers to the open questions below stand in this file.
- [ ] Step 4: the plan, written from this note: package name, parameterization, the tie rule, `Weights`, `Duel`, the tolerance, and one file per item.
- [ ] Step 5: the build batch of the plan lands together: the package, its golden test from Step 1, its JSON tag test, its `errors_test.go` row, its layer row, its oracle lines and its `shipped()` row (`AGENTS.md:63-67`, `ratingtest/systems_test.go:75-110`). Verify: `go test ./... -race -count=1 -cover` and `dprint check` exit 0.

## Open questions for the owner

1. Variant: is Elo-MMR(infinity) enough to carry the name Elo-MMR in a first release, or must rho be finite (the range Theorem 4.1 recommends, and the reference's default of 1) before anything ships?
2. If rho is finite: may a `Skill` carry one factor per round played, a slice on a value type, or does that history live in a state type the caller keeps beside the skill?
3. Parameters: the paper's beta, gamma and rho, or the reference's weight limit and sigma limit, in which its vectors are expressed?
4. Ties: the paper's default, a win plus a loss, or the half-point convention of `elo` and `glicko` (footnote 2 allows both)?
5. `Weights`: reject a non-nil value with `rating.ErrUnsupported` once `rating.CheckMatch` has validated it, or ignore it?
6. `Duel`: implement it as a round of two sides, or leave it out because the model is exact only for massive rounds? And is the two-sided `Recovery` the right bar for a system of thousands of sides?
7. Time: the paper lets gamma grow with the time since the player's last round and `Rate` has no time; is a constant gamma per round acceptable for a first release?

## Sources

- The paper: Ebtekar, A. and Liu, P., "An Elo-like System for Massive Multiplayer Competitions", arXiv:2101.00400v1 [cs.IR], 2 Jan 2021. Abstract page https://arxiv.org/abs/2101.00400, PDF https://arxiv.org/pdf/2101.00400, text extracted and read in whole on 2026-12-27 (Sections 1 to 7 and the appendix). Not committed.
- The authors' repository https://github.com/EbTech/Elo-MMR at commit f6f83bb (the paper's link https://github.com/EbTech/EloR/ redirects there), read on 2026-12-27 through the GitHub API: the README, the LICENSE, the Rust sources of both Elo-MMR systems, the player state, the common terms, the numerical solvers, the experiment config, the metrics, and one tuned config file of the Codeforces experiments.
- The other implementations, metadata and file trees read on 2026-12-27 through the GitHub API: https://github.com/DMOJ/online-judge (its ratings module), https://github.com/duhby/elommr, https://github.com/aropan/Elo-MMR-Py, https://github.com/chad3814/elo-mmr, https://github.com/y0105w49/elo-mmr-py, https://github.com/nfk93/elo-mmr, https://github.com/Wulfheart/php-elo-mmr, https://github.com/AlphaNecron/go-elommr. None was cloned or executed.
- Read 2026-12-27 in the tree: AGENTS.md, ROADMAP.md, docs/DOMAIN_LANGUAGE.md, docs/adr/0003-verified-algorithms-only.md, docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md, docs/planning/2026-12-06_00-28_every-rating-algorithm-in-go-verified.md, rating/system.go, rating/rating.go, elo/elo.go, glicko/glicko.go, glicko/period.go, the files of ratingtest, internal/architecture/layers_test.go, whr/golden_test.go, openskill/golden_test.go, and the two sibling notes of 04-40 and 05-00 for the shape of this one.
