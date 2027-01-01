# TrueSkill 2: the reference runs, the anchor and a second reading (execution note)

Status: execution note. Steps 1 to 3 of the TrueSkill 2 research note were executed on
2027-01-01 and are recorded here; the package itself still waits for a consumer, as the
ruling demands (docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md:26).

Written 2027-01-01 against the runs of this day. Everything ran outside the tree: the clones,
the vector driver, the second reading and the vector files live under
`~/.cache/go-rating/refs/` and `~/.cache/go-rating/refs/trueskill2-vectors/`. The one file
this work added to the repository is this note. No repository file was edited, and the two
clones are pinned by the commits this note names. Vectors were written to one file per match,
each file carrying the match, the settings and the command in its header; every number in
this note is the output of a command that this note or a vector file quotes.

## The reference run

### Repository, licence and toolchain

The reference is the repository the research note named for this step
(docs/planning/2026-12-27_19-15_trueskill-2-research.md:192-197). It was cloned to
`~/.cache/go-rating/refs/trueskill` and pinned:

- `git rev-parse HEAD` prints `62e88a3ba79d870da4ac31c679bdad97fcf2cdac`, the commit
  `62e88a3` of 2026-10-16, authored by mmooyyii, the commit the research note already
  expected (docs/planning/2026-12-27_19-15_trueskill-2-research.md:105).
- The file `LICENSE` of the clone is the MIT License and opens with "Copyright (c) 2020
  Mo Yi"; the README's own licence line says "MIT". The reference carries a licence, so the
  ruling's condition is met (docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md:26).
- Toolchain, from nix as the task allows and the README's Build section names: Erlang/OTP
  29.2.1 and rebar3 3.28.1, the versions the nix fetch printed in its store paths, run as
  `nix shell nixpkgs#erlang nixpkgs#rebar3 -c rebar3 do eunit, cover`. Nothing was installed
  globally.

### The green suite

```
cd /home/lars/.cache/go-rating/refs/trueskill && nix shell nixpkgs#erlang nixpkgs#rebar3 -c rebar3 do eunit, cover
```

The summary line of the EUnit run:

```
51 tests, 0 failures
```

The cover run that follows it prints `total | 100%` over the five modules of the clone
(`trueskill`, `trueskill2`, `ts_ep`, `ts_gauss`, `ts_linalg`). The clone is green at the
pinned commit.

### The vectors

The driver `~/.cache/go-rating/refs/ts2_vectors.erl` rates eight fixed matches with
`trueskill2:rate/2` and prints `trueskill2:skill/3` (and `skill/4` where time elapsed) for
every player to 17 significant digits, compiled and run with:

```
cd /home/lars/.cache/go-rating/refs && nix shell nixpkgs#erlang -c erlc -I trueskill/include -o ebin ts2_vectors.erl
cd /home/lars/.cache/go-rating/refs && nix shell nixpkgs#erlang -c erl -pa /home/lars/.cache/go-rating/refs/trueskill/_build/test/lib/trueskill/ebin -pa /home/lars/.cache/go-rating/refs/ebin -noshell -eval 'ts2_vectors:all(), halt().'
```

Unless a match's header says otherwise, the settings are the defaults of the reference
(`default_params/0` at src/trueskill2.erl:50-74 of the clone): the six values of page 9 of
the paper with every addition off. Matches are played at time 0 over a length of 10 and ranks
`[1, 2]`, so side 1 wins; all competitors are newcomers of
`trueskill2:new_player()`. The nine vector files are
`~/.cache/go-rating/refs/trueskill2-vectors/m1.csv` through `m8.csv` and `anchor.csv`, one
per match; `m2` prints the skill at minute 1440, one day after the end of the match at
minute 10.

#### m1: two newcomers, decided match

| Side | Seat | Mode   |                   Mu |                Sigma |
| ---- | ---- | ------ | -------------------: | -------------------: |
| 1    | 1    | slayer | `3.5600287397409933` | `1.1342579632514904` |
| 2    | 1    | slayer | `2.4399712602590067` | `1.1342579632514904` |

#### m2: the match of m1, the skill one day after its end

| Side | Seat | Mode   |                   Mu |                Sigma |
| ---- | ---- | ------ | -------------------: | -------------------: |
| 1    | 1    | slayer | `3.5600287397409933` | `1.1342579632515535` |
| 2    | 1    | slayer | `2.4399712602590067` | `1.1342579632515535` |

The drift of m2 sits in the 13th significant digit of the sigma: the default tau is
`1.0e-8` per minute and 1430 minutes of non-play add `1.4300000000000002e-13` to the variance,
which moves the sigma by `6.3060667798708891e-14`; both are outputs of the delta command this
note quotes below. This is what the paper's equation 3 does at the
default tau; a caller who wants a visible drift passes a larger tau, as the reference's own
time test does with `tau => 0.01` (test/trueskill2_tests.erl:100-107 of the clone).

#### m3: a competitor with one match of experience

| Side | Seat | Mode   |                   Mu |                Sigma |
| ---- | ---- | ------ | -------------------: | -------------------: |
| 1    | 1    | slayer | `4.0600287397409929` | `1.1342579632514904` |
| 2    | 1    | slayer | `2.9399712602590067` | `1.1342579632514904` |

Settings `#{experience_offset => [0.5, 0.2]}`. The winner's mean is the mean of m1 plus the
offset of zero earlier matches: the delta command this note quotes below prints
`m1 winner mu + 0.5 = 4.0600287397409929`, which is the value in the table. The paper's
equation 8.

#### m4: a competitor with two matches of experience

| Side | Seat | Mode   |                   Mu |                Sigma |
| ---- | ---- | ------ | -------------------: | -------------------: |
| 1    | 1    | slayer | `4.5626508811290023` | `1.0538423541674136` |
| 2    | 1    | slayer | `3.1236455905029437` | `1.1523257143624976` |

Side 1 seat 1 is the winner of the m3 match entering with one match of experience; side 2
seat 1 is a newcomer. Same settings as m3. The winner's mean took the offset of one earlier
match, `0.2`, after this second win.

#### m5: a squad of two against one, the squad wins

| Side | Seat | Mode   |                   Mu |                Sigma |
| ---- | ---- | ------ | -------------------: | -------------------: |
| 1    | 1    | slayer | `3.1105463146814181` | `1.2272607656348253` |
| 1    | 2    | slayer | `3.1105463146814181` | `1.2272607656348253` |
| 2    | 1    | slayer | `2.8894536853185819` | `1.2272607656348253` |

Settings `#{squad_offset => #{2 => 0.3}}`. Both squad members carry `squad_size => 2`, so
their performances centre on the skill plus `0.3`, the paper's equation 7. The expected
squad gains less than m1's winner did, and the solo loser loses less than m1's loser did.

#### m6: kills with one count at zero

| Side | Seat | Mode   |                   Mu |                 Sigma |
| ---- | ---- | ------ | -------------------: | --------------------: |
| 1    | 1    | slayer | `3.3204067670150579` | `0.94267107170496012` |
| 1    | 2    | slayer | `2.7415742419402993` | `0.94405291829657212` |
| 2    | 1    | slayer | `2.9690094955223216` | `0.93831984563389792` |
| 2    | 2    | slayer | `2.9690094955223221` | `0.93831984563389792` |

Settings `#{counts => #{kill => {1.0, -1.0, 1.0}}}`, the weights `{Wp, Wo, V}` of the
paper's equation 9. Side 1 killed 5 and 0, side 2 killed 2 and 2. The five-kill member of
the winning team gains most; the zero-kill member takes the truncation branch
(count_factor/4 at src/trueskill2.erl:220-226 of the clone observes a count above zero as
an exact Gaussian and a count of zero as a truncation) and keeps a slightly wider sigma;
the two equal teammates of the losing side agree except in the last digit, the engine's own
iteration asymmetry.

#### m7: a quit

| Side | Seat | Mode   |                   Mu |                Sigma |
| ---- | ---- | ------ | -------------------: | -------------------: |
| 1    | 1    | slayer | `3.3403692520058201` | `1.1941008923713892` |
| 1    | 2    | slayer | `3.3403692520058201` | `1.1941008923713892` |
| 2    | 1    | slayer | `2.6917736697163974` | `1.1881079358688846` |
| 2    | 2    | slayer | `2.8317093774754549` | `1.2088064724174989` |

Default settings; the quit factor works with the default `quit_mean => 0.0` and
`quit_variance => 1.0`. Side 2 seat 1 quits after `time_played => 4` of the length 10, so
its rank factor weighs that member at 0.4 (paper equation 12: the quitter is updated as if
they lost an individual encounter against the rescaled opponents). The quitter's mean is
the lowest of the match and their sigma differs from their teammate's, who played the
whole match.

#### m8: two modes

| Side | Seat | Mode   |                   Mu |                Sigma |
| ---- | ---- | ------ | -------------------: | -------------------: |
| 1    | 1    | slayer | `3.7733503554751993` | `1.5116840679237205` |
| 2    | 1    | slayer | `2.2266496445248007` | `1.5116840679237205` |
| 1    | 1    | swat   | `3.2974424444135382` | `1.5847934577451765` |
| 2    | 1    | swat   | `2.7025575555864618` | `1.5847934577451765` |

Settings `#{mode_weight => 1.0}`: the skill of a mode is the base skill plus the offset of
the mode, the paper's equation 20. The swat rows are the skill in a mode the players have
not played: the slayer result moves the swat means off the prior through the shared base.

## The anchor

The anchor of the research note demands that with every addition off and gamma and tau at
zero the reference returns the pair the library pins for two newcomers
(docs/planning/2026-12-27_19-15_trueskill-2-research.md:198-200). One run at the bare
defaults does not: m1 returns means around 3.0, because the paper fixes beta at 1 and puts
a newcomer's prior at m0 = 3, v0 = 1.6 (page 9), a different scale from classic TrueSkill's
25. The reference itself builds the classic scale for exactly this check:
`classic_params/1` at test/trueskill2_tests.erl:27-30 of the clone sets the additions off,
`gamma => 0.0`, `tau => 0.0`, and moves to the classic scale:

```erlang
classic_params(Size) ->
    Beta = 25 / 6,
    #{beta => Beta, mean => 25.0, variance => (25 / 3) * (25 / 3) + (25 / 300) * (25 / 300), gamma => 0.0, tau => 0.0,
        draw_margin => ts_gauss:ppf(0.55) * math:sqrt(Size) * Beta}.
```

The variance folds the classic dynamics, tau = 25/300, into the prior, because the
TrueSkill 2 engine adds gamma only after a match. The anchor run
(`ts2_vectors:anchor/0`, vector file `~/.cache/go-rating/refs/trueskill2-vectors/anchor.csv`)
rates the two-newcomer match with those settings and also calls the clone's own classic
module `trueskill:adjust` on the same match:

| Side | Seat | Mu of the reduction  | Sigma of the reduction |
| ---- | ---- | -------------------- | ---------------------- |
| 1    | 1    | `29.395831692991514` | `7.1714758070092213`   |
| 2    | 1    | `20.604168307008486` | `7.1714758070092213`   |

| Row                  |                   Value |
| -------------------- | ----------------------: |
| classic_mu_1         |    `29.395831692991514` |
| classic_sigma_1      |    `7.1714758070092213` |
| classic_mu_2         |    `20.604168307008486` |
| classic_sigma_2      |    `7.1714758070092213` |
| max_delta_to_classic | `0.0000000000000000e+0` |

The TrueSkill 2 reduction and the clone's classic module print the same four numbers to
all 17 digits; the largest absolute difference is `0.0`. Against the published pair the
library pins, `[]Skill{{29.396, 7.171}, {20.604, 7.171}}` at
trueskill/golden_rate_test.go:11, with the tolerance the library pins beside it,
`goldenTolerance = 1e-3` at trueskill/golden_test.go:12-14, the differences computed by
`nix shell nixpkgs#python3 -c python3 /home/lars/.cache/go-rating/refs/delta.py`:

| Quantity     |        The reference | The published pair |      Absolute difference | Within 1e-3 |
| ------------ | -------------------: | -----------------: | -----------------------: | ----------- |
| winner mu    | `29.395831692991514` |           `29.396` | `0.00016830700848657898` | yes         |
| winner sigma | `7.1714758070092213` |            `7.171` |  `0.0004758070092210076` | yes         |

The anchor holds: the reference returns the pinned pair within the library's tolerance, and
the clone's README example prints the same pair rounded (`29.39583201999916` and
`7.171475587326195`), which differs from the head's own output in the eighth digit but
rounds to the same published values.

## The second reading

The second reading is the repository the research note named for this step
(docs/planning/2026-12-27_19-15_trueskill-2-research.md:201-203), cloned to
`~/.cache/go-rating/refs/TrueSkill2` and pinned to the head of this day:

- `git rev-parse HEAD` prints `6faf553ae9ffc6f021091e8453749e0e783df986`, the commit
  `6faf553` of 2026-08-20, authored by MesterMan03, subject "chore: target JVM 17 for
  better compatibility".
- The file `LICENSE` of the clone is the Apache License 2.0, and the README says the
  library is "licensed under Apache-2.0". It carries a licence.

The reading is one two-team match with a squad offset, the m5 match of Step 1, computed by
the Kotlin library of the clone (`info.mester.trueskill`) with the same prior, beta and
offset. The driver `~/.cache/go-rating/refs/step3squad.kt` compiles together with the
library sources and runs on a JDK:

```
cd /home/lars/.cache/go-rating/refs && nix shell nixpkgs#kotlin nixpkgs#jdk17 -c kotlinc TrueSkill2/lib/src/main/kotlin step3squad.kt -include-runtime -d step3.jar
cd /home/lars/.cache/go-rating/refs && nix shell nixpkgs#jdk17 -c java -cp step3.jar Step3squadKt
```

Toolchain: Kotlin 2.5.0 and OpenJDK 17.0.21.1, both from nix (`nix shell nixpkgs#jdk17 -c java -version`
prints `openjdk version "17.0.21.1" ...`). The raw output is
`~/.cache/go-rating/refs/trueskill2-vectors/step3-kotlin.raw`.

The mapping from the reference's settings to the Kotlin ones, read off the sources:

| Quantity       | The reference                                                                                                                                                                                                                  | The second reading                                                                                                                                                                                        |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| newcomer prior | the offset prior `{mean, variance}` = `{3.0, 1.6}` of src/trueskill2.erl:53-54, read as a variance: the reference's own default test pins a newcomer at `{3.0, math:sqrt(1.6)}` (test/trueskill2_tests.erl:47-48 of the clone) | `Rating(mean = 3.0, standardDeviation = sqrt(1.6))` set on every player, because the stateless path rates the rating the player carries (OnlineInference.kt builds its prior factor over `player.rating`) |
| beta           | `beta => 1.0` (src/trueskill2.erl:57)                                                                                                                                                                                          | `beta = 1.0`                                                                                                                                                                                              |
| gamma          | `gamma => 1.0e-3`, added squared to the variance after the match (src/trueskill2.erl:55, finish/5)                                                                                                                             | `skillChangePerMatch = 1.0e-3`, added squared after the match (TrueSkillConfig.kt:58, OnlineInference.kt:238)                                                                                             |
| tau            | `tau => 1.0e-8` (src/trueskill2.erl:56)                                                                                                                                                                                        | `tau = 1.0e-8`                                                                                                                                                                                            |
| draw margin    | `draw_margin => 1.0e-3` (src/trueskill2.erl:58)                                                                                                                                                                                | `drawMargin = 1.0e-3` with `drawProbability = 0.0`                                                                                                                                                        |
| squad offset   | `#{squad_offset => #{2 => 0.3}}`; a squad of one is fixed at 0 (squad_offset/2 at src/trueskill2.erl:174-180)                                                                                                                  | `squadOffsets = mapOf(1 to 0.0, 2 to 0.3)`; the squad size is counted over the players that share a `squadId` (OnlineInference.kt:345-351)                                                                |
| participation  | `time_played` defaults to the match length, weight 1                                                                                                                                                                           | `partialPlayPercentage` defaults to 1.0                                                                                                                                                                   |

One stumble is recorded because it teaches the mapping: the first run left the priors off
the players, and the library rated them at its default rating, the classic 25-point scale
(`Rating.defaultRating()`), printing means around 25; the prior must ride on each player in
the stateless path, as the table above says.

The comparison, both means at 17 digits and the absolute differences from
`nix shell nixpkgs#python3 -c python3 /home/lars/.cache/go-rating/refs/delta.py`:

| Seat |    The reference, mu | The second reading, mu | Absolute difference of the means |
| ---- | -------------------: | ---------------------: | -------------------------------: |
| sq1  | `3.1105463146814181` |   `3.1105463230678474` |         `8.3864293287660985e-09` |
| sq2  | `3.1105463146814181` |   `3.1105463230678470` |         `8.3864288846768886e-09` |
| solo | `2.8894536853185819` |   `2.8894536769321530` |         `8.3864288846768886e-09` |

| Seat | The reference, sigma | The second reading, sigma | Absolute difference of the sigmas |
| ---- | -------------------: | ------------------------: | --------------------------------: |
| sq1  | `1.2272607656348253` |      `1.2272607623569920` |          `3.2778333380889535e-09` |
| sq2  | `1.2272607656348253` |      `1.2272607623569920` |          `3.2778333380889535e-09` |
| solo | `1.2272607656348253` |      `1.2272607623569920` |          `3.2778333380889535e-09` |

The stated tolerance is `1e-6`: the Erlang engine stops when its largest message change
falls below `min_delta => 1.0e-6` (src/trueskill2.erl:72), so nothing below that threshold
separates two readings of the same model, and the Kotlin graph stops at its own
convergence threshold of `1e-7` (internal/factorgraph/Factors.kt:195-196). The largest
observed difference of the means, `8.3864293287660985e-09`, and of the sigmas,
`3.2778333380889535e-09`, sit far below both thresholds.

Verdict: the means agree. Both implementations centre the performance of every squad
member on the skill plus the same offset and split the win the same way; the residual is
iteration noise of two expectation-propagation engines, visible also inside one engine,
where the two equal teammates of m6 differ in the last digit. The plan does not stop.

## The six defaults of page 9 as the reference implements them

Page 9 of the paper (Section 4, Parameter estimation) prints the six typical values. The
text layer of the PDF carries the epsilon glyph as an unmapped control byte, which the
extraction `nix shell nixpkgs#poppler-utils -c pdftotext -f 9 -l 9 TrueSkill2.pdf page9.txt`
renders as a placeholder; the six bullets otherwise read:

```
• m0 = 3 (teammates are very important)
• v0 = 1.6 (skills of new players only vary by 1 from the mean)
• γ = 10−3 (skills change slowly)
• τ = 10−8 per minute, so that γ/τ = 105 minutes of non-play are equivalent to one match
• β = 1 (by design)
• <epsilon> = 10−3 (draws are rare)
```

The scale is the paper's own choice, page 6: "There is a scale ambiguity in this model ...
We resolve this ambiguity by fixing β = 1." The reference implements the six as the fields
of `default_params/0` (src/trueskill2.erl:51-58 of the clone):

| Paper, page 9                   | The reference                                                                                       |
| ------------------------------- | --------------------------------------------------------------------------------------------------- |
| m0 = 3                          | `mean => 3.0`                                                                                       |
| v0 = 1.6                        | `variance => 1.6`, read as a variance: a newcomer's skill is `{3.0, sqrt(1.6)}` (test default_test) |
| gamma = 10^-3                   | `gamma => 1.0e-3`                                                                                   |
| tau = 10^-8 per minute          | `tau => 1.0e-8`                                                                                     |
| beta = 1 (by design)            | `beta => 1.0`                                                                                       |
| epsilon = 10^-3, draws are rare | `draw_margin => 1.0e-3`                                                                             |

Two readings to carry into the package: the reference reads v0 as a variance, so its
newcomer sigma is `1.2649110640673518`, the output of the delta command, and not the 1 the
paper's parenthetical suggests; and the
six defaults sit on the beta = 1 scale, so a caller of the future package passes them as
they stand and never rescales to the 25-point scale of the `trueskill` package. The
reference adds defaults the page 9 list does not name, and the package should mirror the
same shape: a base skill with its own variance and drift
(`base_variance => 1.0`, `base_gamma => 1.0e-3`, `base_tau => 1.0e-8`), a mode weight of
zero, whose source comment says it makes modes uncorrelated, the classic assumption
(`mode_weight => 0.0`, src/trueskill2.erl:62-63), and empty tables for the squad,
experience and count parameters with the quit model at mean 0 and variance 1
(src/trueskill2.erl:64-71).

## What this proves and what it does not

Proves: the numbers a TrueSkill 2 package of this module would pin come from an executed
reference implementation, which satisfies the first condition of the record
(docs/adr/0003-verified-algorithms-only.md:26-29); the source would be named in the test
file, as `whr` names its author's implementation (docs/adr/0003-verified-algorithms-only.md:70-71).
The anchor ties the reference to the published classic pair the library already pins at
the pinned tolerance (trueskill/golden_rate_test.go:11, trueskill/golden_test.go:14), and a
second, independent, licensed reading agrees with the first on the one match the plan
asked for, within both engines' own convergence thresholds.

Does not prove: a third-party implementation is no published vector. The vectors above are
one author's reading of the paper, checked by nobody outside that repository, exactly the
weakness the research note stated before this run
(docs/planning/2026-12-27_19-15_trueskill-2-research.md:126-129); the second reading
softens it for the squad offset, because the two implementations share no code and still
agree to about 1e-8. The accuracy figures of the paper stay unreproducible: the data is
private. The count, quit, squad and experience parameters of the vector matches are
scenario choices of this note, not values anyone fitted.

Under the ruling (docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md:26)
the package may claim: expected values from one executed reference with a licence, at the
defaults of the six values of page 9, with the anchor against the published classic pair
and one confirming second reading. It may not claim published TrueSkill 2 numbers, the
paper's accuracies, or the standing of a `rating.System`: it ships under the first
condition of the record only, with its own match type, and it waits for a consumer that
holds kills, deaths, squads, quits and timestamps.

## What is not verified

- The Kotlin repository's own test suite: no Gradle build was run; the reading compiled the
  library sources directly. Its tests pin their own classic values, which differ from both
  this note's numbers in the fourth decimal.
- Draws, free-for-alls and matches of more than two sides: the reference computes them, but
  no vector for them was pinned here.
- A visible time drift: m2 pins the drift at the default tau, where it sits in the 13th
  significant digit; no vector pins a large tau.
- The count-of-zero truncation and the unnormalized quit factor are the reference author's
  readings of the paper's equations 9 to 12, documented in the code comments of the clone;
  the paper does not write out either inference.
- Batch inference, parameter estimation and bots: the online reference does not compute
  them, so no vector can exist for them here.
- Predictions (win, draw, expected score) for the future package: nothing in this run
  covers them.

## Sources

- The paper: Tom Minka, Ryan Cleven and Yordan Zaykov, "TrueSkill 2: An improved Bayesian
  skill rating system", Microsoft Research, 22 March 2018, downloaded 2027-01-01 from
  <https://www.microsoft.com/en-us/research/wp-content/uploads/2018/03/trueskill2.pdf>;
  pages 6 and 9 read from the PDF text layer with poppler-utils at
  `~/.cache/go-rating/refs/TrueSkill2.pdf`.
- The reference, opened 2027-01-01 at commit `62e88a3` in
  `~/.cache/go-rating/refs/trueskill`: `README.md`, `LICENSE`, `src/trueskill2.erl`,
  `include/trueskill2.hrl`, `include/trueskill.hrl`, `test/trueskill2_tests.erl`; the
  suite output quoted above.
- The second reading, opened 2027-01-01 at commit `6faf553` in
  `~/.cache/go-rating/refs/TrueSkill2`: `README.md`, `LICENSE`,
  `lib/src/main/kotlin/info/mester/trueskill/TrueSkillConfig.kt`, `Player.kt`,
  `Rating.kt`, `Team.kt`, `Match.kt`, `TrueSkill2.kt`,
  `lib/src/main/kotlin/info/mester/trueskill/internal/inference/OnlineInference.kt`,
  `lib/src/main/kotlin/info/mester/trueskill/internal/factorgraph/Factors.kt`.
- Read 2027-01-01 in the tree: AGENTS.md, docs/adr/0003-verified-algorithms-only.md,
  docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md,
  docs/planning/2026-12-27_19-15_trueskill-2-research.md, trueskill/golden_test.go,
  trueskill/golden_rate_test.go.
- The shape of this note follows docs/planning/2026-12-27_04-10_trueskill-n-sided-prediction.md
  and docs/planning/2026-12-27_19-15_trueskill-2-research.md, read this day.
