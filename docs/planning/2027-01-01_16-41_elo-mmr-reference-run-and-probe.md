# Elo-MMR: the reference run and the probe of T185

Status: execution record of the reference run and the probe that ADR-0008 ruled for Elo-MMR (T154, entered through the first steps of the research note's recommendation). The seven open questions of the research note are answered here as proposals only: the ruling gives them to the session that builds the package, inside the bounds of the note, and they belong to that package's plan.

## Scope

Written 2027-01-01. Executed for this note, all outside the tree: the authors' reference (EbTech/Elo-MMR) was cloned under the cache directory, checked out at f6f83bb, built with cargo, and run on twelve hand-written contests through its own CLI (no driver was written; the CLI rates custom contests from JSON files, and full-precision posteriors came from the CLI's checkpoint files); the memoryless update was ported into a Go probe module under the cache directory that imports this repository through a replace directive; five vector files record the reference's posteriors; the probe's tests compare them and run `ratingtest.Assert` and `ratingtest.Recovery` on the probe. Nothing in the tree changed except this note.

## The reference run

### Repository, commit, licence

Cloned with `git clone https://github.com/EbTech/Elo-MMR.git` into `/home/lars/.cache/go-rating/refs/Elo-MMR` and checked out with `git checkout f6f83bb`, which printed `HEAD is now at f6f83bb Link other implementations`; `git rev-parse --short=7 HEAD` printed `f6f83bb`. `git show -s --format='%ad / %cd' --date=short f6f83bb` printed `2025-02-28 / 2025-02-28`. The LICENSE file begins `MIT License` and `Copyright (c) 2021 Elo-MMR Project`. `multi-skill/Cargo.toml` names the crate `multi-skill` version `0.2.0-alpha`, edition 2024, licence MIT.

### How it was executed

The README's own path for custom contests was used: contest files named `0.json`, `1.json`, ... under the clone's `cache/<dataset>/`, standings listed first to last as `[name, low rank, high rank]` with 0-indexed tie ranges. The binary was built and run inside a nix shell because the host has no OpenSSL and the crate's `reqwest` dependency (used only to download contest data, which these runs never do) needs it:

```bash
cd /home/lars/.cache/go-rating/refs/Elo-MMR/multi-skill
nix-shell -p openssl pkg-config --run 'cargo build --release'
nix-shell -p openssl pkg-config --run '/home/lars/.cache/go-rating/refs/Elo-MMR/target/release/rate file: ../experiments/t185/mmrsimple-inf-t185-a.json'
```

The build ended with `Finished 'release' profile [optimized] target(s) in 1m 04s`. Each run wrote a checkpoint of every player's state through the config's `save_checkpoint`; the checkpoint's `approx_posterior` carries the posterior rating and deviation at full float64 precision. One of the twelve configs (json5, so `Infinity` parses):

```json
{
  "mu_noob": 1500.0,
  "sig_noob": 350.0,
  "contest_source": "t185-a",
  "system": {
    "method": "mmr-simple",
    "weight_limit": 0.2,
    "noob_delay": [],
    "sig_limit": 80.0,
    "drift_per_day": 0.0,
    "split_ties": false,
    "history_len": 9007199254740992,
    "transfer_speed": Infinity
  },
  "save_checkpoint": "/home/lars/.cache/go-rating/refs/elommr-vectors/raw/t185-a.json"
}
```

The rounds: two newcomers with a win (dataset `t185-a`); three newcomers with a tie for last (`t185-b`); five sides with distinct ranks (`t185-c`); and a chain of three rounds on the same two players (`t185-r1` is its first round, `t185-r12` adds the second, `t185-r123` adds the third, in which the lower-rated player wins - the surprise). Each system ran each dataset once, twelve runs in all.

### The parameterization

The run used `mmr-simple`, the crate's `SimpleEloMMR`, whose own comment says it "more closely match[es] the pseudocode" of the paper, at `transfer_speed: Infinity`, which is the memoryless variant Elo-MMR(infinity) of the paper's Section 4: the reference's `add_noise_best` with transfer speed infinity is documented in its source as equivalent to the full collapse `add_noise_and_collapse`. The settings are the system's defaults except the transfer speed: weight limit 0.2, sigma limit 80, drift per day 0, ties counted as a win plus a loss (`split_ties: false`, footnote 2's main reading), history unbounded, newcomers at rating 1500 and deviation 350, contest weight 1 and performance ceiling at the float64 maximum (both the crate's defaults). From these two limits the crate derives the paper's scales in `compute_sig_perf` and `compute_sig_drift`: beta equals `sqrt((1 + 1/weight_limit)) * sig_limit` and gamma equals `sqrt(weight_limit) * sig_limit`; python printed `beta = 195.95917942265424` and `gamma = 35.77708763999664`. Every round entered adds gamma to the variance of the skill (the paper's Section 4 diffusion, with no time dependence because `drift_per_day` is 0).

Two executed checks stand behind the vectors: the same twelve contests were also rated by the crate's full `mmr` system at `transfer_speed: Infinity`, and the checkpoints of the two systems are bit-identical on every round (the generator printed `max|mmr-simple - mmr| = 0.000e+00` for all five recorded rounds); and the chain's first round reproduces the standalone two-newcomer contest bit for bit (`t185-r1 equals t185-a bit for bit: True`), which is what lets the chain's second and third rounds quote the earlier files as their priors.

### The vectors

Machine-readable copies, one file per round with the contest, the ranks and the settings in the header, live at `/home/lars/.cache/go-rating/refs/elommr-vectors/` (`01-two-newcomers-win.vec` through `05-surprise-round.vec`, plus `raw/` for the checkpoints and `probe-comparison.txt` for the probe's comparison output). The tables below quote those files; the numbers are the reference's float64 posteriors at 17 significant digits.

Round 1, two newcomers with a win (dataset `t185-a`, contest `0.json`, ranks A 0, B 1):

| Side | Reference mu       | Reference sigma    |
| ---- | ------------------ | ------------------ |
| A    | 1629.3914269815912 | 171.19544425359382 |
| B    | 1370.6085730184088 | 171.19544425359382 |

Round 2, three newcomers with a tie for last (dataset `t185-b`, contest `0.json`, ranks A 0, B 1, C 1):

| Side | Reference mu       | Reference sigma    |
| ---- | ------------------ | ------------------ |
| A    | 1704.8667194452419 | 171.19544425359382 |
| B    | 1424.2769548242911 | 171.19544425359382 |
| C    | 1424.2769548242911 | 171.19544425359382 |

Round 3, five sides with distinct ranks (dataset `t185-c`, contest `0.json`, ranks A 0, B 1, C 2, D 3, E 4):

| Side | Reference mu       | Reference sigma    |
| ---- | ------------------ | ------------------ |
| A    | 1799.5125318628839 | 171.19544425359382 |
| B    | 1629.3914269815912 | 171.19544425359382 |
| C    | 1500               | 171.19544425359382 |
| D    | 1370.6085730184088 | 171.19544425359382 |
| E    | 1200.4874681371161 | 171.19544425359382 |

Round 4, the second round after the first (dataset `t185-r12`, contests `0.json` then `1.json`, round-2 ranks A 0, B 1; priors are the posteriors of round 1, the row above's round-1 values):

| Side | Reference mu       | Reference sigma    |
| ---- | ------------------ | ------------------ |
| A    | 1648.6711847902857 | 130.48299059975568 |
| B    | 1351.3288152097143 | 130.48299059975568 |

Round 5, the surprise: the lower-rated B beats the higher-rated A (dataset `t185-r123`, third contest, standings B first with ranks B 0, A 1; priors are the posteriors of rounds 1 and 2, the values of round 4):

| Side | Reference mu       | Reference sigma    |
| ---- | ------------------ | ------------------ |
| A    | 1561.8568748688344 | 111.33874326595652 |
| B    | 1438.1431251311658 | 111.33874326595652 |

## The probe

The probe lives at `/home/lars/.cache/go-rating/pareto-2026-12-29/t185-elommr-probe/`, a Go module `probe.local/t185-elommr-probe` whose `go.mod` requires `github.com/larsartmann/go-rating v0.0.0` with `replace github.com/larsartmann/go-rating => /home/lars/projects/go-rating` and the library's one dependency `github.com/larsartmann/go-error-family v0.12.0`. Its package `elommr` implements the memoryless update as a `rating.System` with a skill type of its own (`Skill`, a rating and a deviation, both JSON-tagged), a constructor `New` with options that rejects invalid values with a coded `elommr.invalid_option` rejection, and a `Default` that carries the reference's settings.

What one call to `Rate` implements, cited to the paper (arXiv:2101.00400v1):

- The diffusion: the skill's variance grows by gamma squared once for every round the player enters, the Gaussian diffusion of Section 4, constant in time because `drift_per_day` is 0.
- The performance phase: each side's performance is the zero of the Q function of Theorem 3.3 (Section 3.1), in the tanh parameterization the paper derives there: with delta squared equal to the opponent's drifted sigma squared plus beta squared and its logistic scale a half of pi over delta bar, a win contributes `tanh + 1`, a loss `tanh - 1` and a tie `2 * tanh` over the opponent's scale. The root is found by the reference's own solver, Newton's method on the bracket -6000 to 9000 with every step clamped into 75 percent of the side it extrapolates into.
- The rating phase: the rating is the zero of the L' of equation 6 (Section 3.2), a Gaussian prior factor at the drifted rating with scale beta zero squared equal to the drifted sigma squared, plus one logistic factor at the performance with scale beta; the single factor is the memoryless shape of Section 4's Elo-MMR(infinity), which "replaces the full posterior ... by a Gaussian approximation with mean mu and variance sigma" and keeps one logistic factor for the latest performance. Algorithm 2 at rho equal to infinity is the same collapse (the transferred weight centred at the old rating, all logistic weights gone), and the probe's numbers match the reference's implementation of it bit for bit on these rounds.
- The deviation: equation 8 (Section 3.2), the reciprocal of the sum of the prior's and the factor's reciprocal variances.

The comparison ran as five tests (`vectors_test.go`), one per round, each parsing the vector file of the round and printing one line per value. The reference and Go columns quote the executed output (`probe-comparison.txt`); the difference is the absolute difference of the two float64 values.

Round 1, two newcomers with a win - agree:

| Side | Reference mu       | Go mu              | mu diff   | Reference sigma    | Go sigma           | sigma diff |
| ---- | ------------------ | ------------------ | --------- | ------------------ | ------------------ | ---------- |
| A    | 1629.3914269815912 | 1629.3914269815912 | 0.000e+00 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |
| B    | 1370.6085730184088 | 1370.6085730184088 | 0.000e+00 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |

Round 2, three newcomers with a tie for last - agree:

| Side | Reference mu       | Go mu              | mu diff   | Reference sigma    | Go sigma           | sigma diff |
| ---- | ------------------ | ------------------ | --------- | ------------------ | ------------------ | ---------- |
| A    | 1704.8667194452419 | 1704.8667194452416 | 2.274e-13 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |
| B    | 1424.2769548242911 | 1424.2769548242911 | 0.000e+00 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |
| C    | 1424.2769548242911 | 1424.2769548242911 | 0.000e+00 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |

Round 3, five sides with distinct ranks - agree:

| Side | Reference mu       | Go mu              | mu diff   | Reference sigma    | Go sigma           | sigma diff |
| ---- | ------------------ | ------------------ | --------- | ------------------ | ------------------ | ---------- |
| A    | 1799.5125318628839 | 1799.5125318628839 | 0.000e+00 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |
| B    | 1629.3914269815912 | 1629.3914269815909 | 2.274e-13 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |
| C    | 1500               | 1500               | 0.000e+00 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |
| D    | 1370.6085730184088 | 1370.6085730184088 | 0.000e+00 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |
| E    | 1200.4874681371161 | 1200.4874681371161 | 0.000e+00 | 171.19544425359382 | 171.19544425359382 | 0.000e+00  |

Round 4, the second round after the first - agree:

| Side | Reference mu       | Go mu              | mu diff   | Reference sigma    | Go sigma           | sigma diff |
| ---- | ------------------ | ------------------ | --------- | ------------------ | ------------------ | ---------- |
| A    | 1648.6711847902857 | 1648.6711847902857 | 0.000e+00 | 130.48299059975568 | 130.48299059975571 | 2.842e-14  |
| B    | 1351.3288152097143 | 1351.3288152097143 | 0.000e+00 | 130.48299059975568 | 130.48299059975571 | 2.842e-14  |

Round 5, the surprise - agree:

| Side | Reference mu       | Go mu              | mu diff   | Reference sigma    | Go sigma           | sigma diff |
| ---- | ------------------ | ------------------ | --------- | ------------------ | ------------------ | ---------- |
| A    | 1561.8568748688344 | 1561.8568748688344 | 0.000e+00 | 111.33874326595652 | 111.33874326595657 | 4.263e-14  |
| B    | 1438.1431251311658 | 1438.1431251311656 | 2.274e-13 | 111.33874326595652 | 111.33874326595657 | 4.263e-14  |

The tolerance is 1e-9 absolute on both the rating and the deviation, the bar the research note's Step 2 named, held as the constant `tolerance` of `vectors_test.go`. Why it is right: the reference and the probe run the same equations in IEEE-754 float64 through the same Newton iteration, so they agree to the last bits, and the largest measured difference is 2.274e-13, about four orders of magnitude below the bar; an actual difference in parameterization or update would show up in the first digit, as the probe's own first attempt at the surprise round did (it rated a fourth round by mistake and landed 47.40532660820668 away, caught and repaired, not bent). Every round agrees; there is no disagreement to explain.

## The suite

`ratingtest.Assert(t, system)` and `ratingtest.Recovery(t, system, 0.8)` run on the probe as one test (`suite_test.go`). The probe needed no option at all: it rates matches of any number of sides, so the suite's default of three sides applies and no `ratingtest.Sides(n)` is declared, and the model has no home advantage, so no `ratingtest.SideAdvantage()` either; `Recovery` takes no option. `go test -run TestSuite -v -count=1` printed:

```text
=== RUN   TestSuite
=== RUN   TestSuite/Assert
=== RUN   TestSuite/Assert/newcomer
=== RUN   TestSuite/Assert/win_rewards
=== RUN   TestSuite/Assert/tie_is_symmetric
=== RUN   TestSuite/Assert/inputs_unchanged
=== RUN   TestSuite/Assert/three_sides
=== RUN   TestSuite/Assert/mirror
=== RUN   TestSuite/Assert/invalid_matches
=== RUN   TestSuite/Assert/predictor
    conformance.go:85: system is not a rating.Predictor
=== RUN   TestSuite/Assert/win_predictor
    conformance.go:85: system is not a rating.WinPredictor
=== RUN   TestSuite/Recovery
--- PASS: TestSuite (0.01s)
    --- PASS: TestSuite/Assert (0.00s)
        --- PASS: TestSuite/Assert/newcomer (0.00s)
        --- PASS: TestSuite/Assert/win_rewards (0.00s)
        --- PASS: TestSuite/Assert/tie_is_symmetric (0.00s)
        --- PASS: TestSuite/Assert/inputs_unchanged (0.00s)
        --- PASS: TestSuite/Assert/three_sides (0.00s)
        --- PASS: TestSuite/Assert/mirror (0.00s)
        --- PASS: TestSuite/Assert/invalid_matches (0.00s)
        --- SKIP: TestSuite/Assert/predictor (0.00s)
        --- SKIP: TestSuite/Assert/win_predictor (0.00s)
    --- PASS: TestSuite/Recovery (0.01s)
PASS
```

`Recovery` reports the correlation only when it fails, so the probe runs the same simulation a second time against a bar no system can meet through a recording `testing.TB` and prints what `Recovery` writes; `go test -run TestRecoveryCorrelation -v -count=1` printed:

```text
suite_test.go:50: Recovery: recovered the true ranking with Spearman's rank correlation 0.9882352941176471, want at least 2
```

The correlation 0.9882352941176471 clears the bar of 0.8 that `ratingtest/systems_test.go` holds the shipped systems to. `go test ./... -count=1 -race` printed `ok probe.local/t185-elommr-probe 1.073s`.

## The seven questions, as proposals for the package's plan

These are proposals under the ruling (ADR-0008, T154): the session that builds the package decides them, inside the bounds of the research note, and writes them into its plan.

1. Variant. Proposal: ship the memoryless Elo-MMR(infinity) as the package `elommr`, and let the package comment say it is the memoryless variant of the Elo-MMR family rather than bare Elo-MMR. Reason: the ruling chose the memoryless half; the paper treats Elo-MMR(infinity) as a published member (Theorem 5.6, the Memoryless Monotonicity Theorem, is stated for it), and the memoryless skill of two numbers fits the library's skill shape and its JSON rule. Cost: the name carries less than the full family; the package comment and the FEATURES row must say what is missing (the momentum of Section 5.2 and the zero-diffusion property, which Theorem 4.1 excludes at rho equal to infinity).
2. A skill with a history. Proposal: never. The factor history of the full Elo-MMR(rho) must not become a slice on the skill value; if the owner ever rules for rho finite, the history lives in a caller-side state type beside the skill. Reason: the library's contract treats skills as values that are never mutated, copied whole and JSON-tagged; a slice that grows by one factor per round played breaks the JSON rule of bounded documents and the copy discipline, and the ruling reserved the full model for exactly this question. Cost: a rho-finite package could not expose the paper's recommended system through `rating.System` alone; a second entry point carrying the history would be needed.
3. Parameters. Proposal: the options take the reference's weight limit and sigma limit, the parameterization the vectors are expressed in, and document the derived beta and gamma; no beta or gamma options in the first release. Reason: the verification source is the reference run, whose settings and vectors are in weight-limit and sigma-limit form; one naming keeps the golden test and the options in the same words. Cost: a caller holding the paper's beta and gamma must invert the mapping (the weight limit from beta and the sigma limit); the inverse is one line of arithmetic but not offered as an option.
4. Ties. Proposal: a tie counts as a win plus a loss, the paper's derived default (Section 3.1: the tie term is the loss term plus the victory term), the reference's `split_ties: false`, and the convention the vectors pin; no split-tie option in the first release. Reason: it is what the vectors encode, and footnote 2's half-and-half reading is the convention of `elo` and `glicko` rather than of this model. Cost: a tie moves ratings more than the half-point convention a caller may be used to; a `WithSplitTies` option, if ever added, needs its own reference vectors first.
5. Weights. Proposal: reject a non-nil `Weights` with an error wrapping `rating.ErrUnsupported` once `rating.CheckMatch` has validated it (what the probe does; the nearest in-tree precedent is `rating.Pairwise`, which rejects any weight that is not full participation). Reason: the model gives no meaning to partial play, and silently ignoring the field hides caller bugs; the research note's open question 5 named exactly this choice. Cost: stricter than ignoring; a caller with a legitimately all-1 weight slice must pass nil or drop the field.
6. Duel and the two-sided bar. Proposal: implement `Duel` as a round of two sides (one `Rate` call, the first argument the earlier side), and keep the suite's two-sided `Recovery` at the bar of 0.8 as the release gate even though the model's approximation is exact only as the round grows (Section 2's limit). Reason: the measured correlation 0.9882352941176471 shows the two-sided bar is met with margin at the defaults, so the gate costs the package nothing and witnesses the regime `Rate` is actually called in by the suite; refusing `Duel` would leave the suite's own simulation and every two-sided caller unserved. Cost: two-sided updates rest on the massive-round approximation, witnessed by the simulation's correlation, not by any vector; the package comment must say the model is built for ranked rounds of many sides.
7. Time. Proposal: a constant gamma per round entered, no time input, and `Rate` unchanged; the drift-per-day reading of the reference (and the paper's elapsed-time gamma) stays out. Reason: `Rate` has no time parameter, the reference's own default is `drift_per_day: 0`, and the paper names the constant-gamma practice as what Codeforces and TopCoder do (Section 4); the vectors were produced with it. Cost: a player who returns after a year is treated like one who played yesterday; a time-dependent gamma would need a new parameter on `Rate` (a contract change) or caller-side pre-drift, both outside the first release.

The two costliest proposals are 2 and 7: 2 forecloses the full Elo-MMR(rho) through the `System` contract until a history shape is ruled, and 7 is the one simplification a caller can feel, because the elapsed time between two rounds stops mattering. The research note of 2026-12-27 said nothing that contradicts any of the seven; what this note corrects in it is recorded in the next section.

## What is not verified

- The reference's full `mmr` system beyond what the cross-check touched: subsampling and history compression (Section 5.3) never engage at five sides, so their behaviour is unmeasured; `history_len` below the number of rounds played, the contest weight, the performance ceiling, `drift_per_day` above zero and `noob_delay` were never exercised.
- Split ties (`split_ties: true`, footnote 2's half-and-half reading): implemented as an option in the probe, never compared against a reference run.
- The Gaussian variant Elo-MM-chi (the crate's `mmx`): not run.
- Rounds of more than five sides, and chains beyond three rounds: not run; the vector files cover exactly the five recorded rounds.
- `Recovery` is a simulation, not a vector: the correlation 0.9882352941176471 witnesses that the order of 16 competitors is recovered over 3200 two-sided matches at the defaults, not the accuracy of any magnitude, and not any number of sides other than two.
- The crate's own test suite: the repository has no tests of its own (the research note's finding, confirmed by reading the tree at f6f83bb), so nothing in the reference was validated before this run beyond its build.
- The probe's JSON tags are declared but not pinned by a test; the tree's rule that pins them (`AGENTS.md`) applies to the package that ships, not to a probe.

## Where this note corrects the note of 2026-12-27

The research note (`docs/planning/2026-12-27_19-51_elo-mmr-research.md`) was written from the paper's extracted text; this note opened the arXiv HTML rendering of the same version and the reference's sources, and three citations move:

- The performance equation is Theorem 3.3, not Theorem 3.2: the paper states "Theorem 3.3." above the Q function, and Lemma 3.2 is the monotonicity of the loss, draw and victory functions.
- Equation 6's tanh argument is `(s-p_k) * pi / (beta_k * sqrt(12))`, not `(s-p_k) * pi / (sqrt(3) * beta_k)`: the paper prints `tanh((s-p_k) * pi / (beta_k * sqrt(12)))`, a factor of two that the reference's `w_arg = TANH_MULTIPLIER / (2 * beta_k)` matches.
- The commit f6f83bb is dated 2025-02-28 by both its author and commit date, not 2025-03-01 (`git show -s --format='%ad / %cd' --date=short f6f83bb` printed `2025-02-28 / 2025-02-28`).

One measured refinement: the note's Step 1 named two runs, `mmr-simple` and `mmr` at an infinite transfer speed, as if they were two sources. They are one: on these twelve contests their checkpoints are bit-identical (`max|mmr-simple - mmr| = 0.000e+00` on every recorded round), so one system at infinity covers both names.

## Sources

Opened 2027-01-01:

- The paper's abstract page, https://arxiv.org/abs/2101.00400 (Ebtekar and Liu, "An Elo-like System for Massive Multiplayer Competitions", submitted 2 Jan 2021, one version; licence CC BY 4.0 as the page states).
- The paper's full text, the arXiv HTML rendering https://arxiv.org/html/2101.00400v1, Sections 2 to 5 and Algorithms 1 to 3; a copy of the rendering is kept outside the tree at `/home/lars/.cache/go-rating/refs/paper-2101.00400v1.html`.
- The authors' repository https://github.com/EbTech/Elo-MMR, cloned to `/home/lars/.cache/go-rating/refs/Elo-MMR` and checked out at f6f83bb (2025-02-28); read in whole or in part: LICENSE, README.md, `multi-skill/Cargo.toml`, `multi-skill/src/systems/mod.rs`, `multi-skill/src/systems/simple_elo_mmr.rs`, `multi-skill/src/systems/elo_mmr.rs`, `multi-skill/src/systems/common/mod.rs`, `multi-skill/src/systems/common/player.rs`, `multi-skill/src/numerical.rs`, `multi-skill/src/experiment_config.rs`, `multi-skill/src/bin/rate.rs`, `multi-skill/src/data_processing/mod.rs`, `multi-skill/src/data_processing/dataset.rs`.
- The executed artifacts of this note, outside the tree: the twelve configs under `/home/lars/.cache/go-rating/refs/Elo-MMR/experiments/t185/`, the contest files under `/home/lars/.cache/go-rating/refs/Elo-MMR/cache/t185-*/`, the checkpoints and vectors under `/home/lars/.cache/go-rating/refs/elommr-vectors/` (five `.vec` files, `raw/`, `mmr-inf-raw/`, `probe-comparison.txt`), and the probe at `/home/lars/.cache/go-rating/pareto-2026-12-29/t185-elommr-probe/`.
- In the tree, read 2027-01-01: AGENTS.md, `docs/DOMAIN_LANGUAGE.md`, `docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md`, `docs/planning/2026-12-27_19-51_elo-mmr-research.md`, `rating/rating.go`, `rating/system.go`, `rating/pairwise.go`, `ratingtest/conformance.go`, `ratingtest/cases.go`, `ratingtest/recovery.go`.
