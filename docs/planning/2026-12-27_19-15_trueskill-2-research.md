# TrueSkill 2: what it needs, what it changes, and where its numbers would come from (research note)

Status: design note, a request for the owner's decision (not started).

A research note on TrueSkill 2, the published successor of TrueSkill: what the model adds, which
data each addition needs, what each one would change in this library, and whether a verification
path exists under the rule that nothing ships without expected values from a published source or
an executed reference implementation. It is the request for its own plan.

Written 2026-12-27 against the paper read from the web and the files the Sources section lists.
Nothing was executed for this note and nothing was cloned into the tree: the repositories named
below were read through the GitHub API, and their licences are the ones GitHub reports.

## Context

### The request and the rule

The roadmap lists TrueSkill 2 research in theme 1, the families whose reference material has to
be collected and executed first (ROADMAP.md:10-13, ROADMAP.md:16); the release plan makes it
task T12, a research note that is the request for its own plan
(docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md:211,
docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md:444-446).

A package ships in this module only when its tests reproduce published numbers or numbers that a
reference implementation produced when it was executed, with the source named in the test file
(docs/adr/0003-verified-algorithms-only.md:23-29); an algorithm without a runnable reference waits
(docs/adr/0003-verified-algorithms-only.md:70-71). A reference implementation is an existing
implementation of a published algorithm that is executed to produce expected values and is read
for its formulas and its numbers only (docs/DOMAIN_LANGUAGE.md:128).

### What the tree has today

`trueskill` is Microsoft's original TrueSkill of 2006 as a factor graph, an independent
implementation whose package comment carries a trademark note (trueskill/gaussian.go:1-6), pinned
by the published cases of the sublee/trueskill suite at a tolerance of 1e-3
(trueskill/golden_test.go:12-17). A skill is a mean and a deviation (trueskill/trueskill.go:42-47).
A match carries one rank per side and one weight per member, nothing else (rating/rating.go:96-103),
and `Rate` keeps no state between calls (rating/system.go:11-21). The dynamics factor widens every
skill once per match inside the graph (trueskill/messages.go:110-117), the graph chains the
differences of adjacent teams (trueskill/match.go:57-74), and every node has three ports
(trueskill/messages.go:10-15).

## Findings

### The paper in one paragraph

Tom Minka, Ryan Cleven and Yordan Zaykov, "TrueSkill 2: An improved Bayesian skill rating system",
Microsoft Research, 22 March 2018, 24 pages. It keeps the classic model of its Section 2
(equations 1 to 5: a Gaussian skill prior, a skill that drifts after a match and with the time
elapsed between matches, a performance that is Gaussian around the skill, a draw margin, and a
team performance weighted by time played) and adds five changes (page 3): skill is inferred from
individual statistics such as kill and death counts; a quit counts as a surrender; skills in
different game modes are correlated; the random walk of the skill is biased upward, most in a
player's first matches; and a player in a squad performs better than alone. Inference is
expectation propagation, online in start-time order or as one batch over the whole history
(Section 3); the parameters are estimated from millions of matches (Section 4). On a private Halo
5 dataset the predictive accuracy rose from 52% to 68% (abstract and Section 5), and a TrueSkill 2
rating has the meaning of a TrueSkill rating (page 3).

### Differences from TrueSkill 1

| Change in the paper                                                    | What the model adds                                                                                                                                                                                                                                                                                                                     | Data it needs                                                                                           | What it changes in this library                                                                                                                                                                        |
| ---------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Individual statistics (Section 8, equations 9 to 11)                   | A count of a player, kills or deaths, is a truncated Gaussian with mean `w_p` times the player's performance plus `w_o` times the opposing performance, times the time played, and variance `v_c` times the time played; the performances still decide the winner first, so more of a team win goes to the players with the best scores | Per member: every count and the time played; the length of the match; the time played of every opponent | `rating.Match` has no field for it (rating/rating.go:96-103) and the node has no port for one more factor (trueskill/messages.go:10-15): a new package with a match type of its own                    |
| A quit as a lost individual encounter (Section 9, equations 12 and 13) | The summary on page 3 says a quitter is updated as if they lost; the model on page 18 observes a quit as a lost mini-game against a rescaled enemy team, a factor added only when somebody quits, so a match without a quit costs and changes what classic TrueSkill does                                                               | A quit flag per member                                                                                  | No field; a factor between one member's performance and the performances of the opponents, which the chain of adjacent team differences cannot hold (trueskill/match.go:57-74)                         |
| Squad offset (Section 6, equation 7)                                   | The performance of a player in a squad of size s is centred on the skill plus squadOffset(s), with squadOffset(1) = 0 and one value per squad size and mode                                                                                                                                                                             | The squad size per member; the offsets as parameters                                                    | No field and no option; the likelihood factor of `trueskill` centres the performance on the skill alone (trueskill/messages.go:123-127)                                                                |
| Experience offset (Section 7, equation 8)                              | After each match the mean moves by the offset of the player's number of earlier matches in the mode, capped at 200, and the variance by gamma squared: a gain whatever the result                                                                                                                                                       | The number of earlier matches in the mode; the 200 offsets as parameters                                | The skill holds a mean and a deviation only (trueskill/trueskill.go:42-47): the count lives in a richer skill type                                                                                     |
| Skills correlated across modes (Section 11, equations 14 to 20)        | The skill in a mode is `w_d` times a base skill plus an offset of the mode; base and offset are Gaussians that drift themselves                                                                                                                                                                                                         | The mode of the match; a base and an offset per player                                                  | `rating.Skill` is one estimate with one deviation (rating/rating.go:21-32): a skill type of its own                                                                                                    |
| Drift over time (Section 2, equations 2 and 3)                         | Before a match the variance grows by tau squared times the time since the player's last match, after it by gamma squared; the paper counts both as part of the classic model (page 5)                                                                                                                                                   | The start time and the length of the match; the end time of the player's last match                     | `trueskill` widens by tau squared once per match inside the graph and knows no time (trueskill/messages.go:110-117, trueskill/trueskill.go:106-112): a predict step outside the graph                  |
| Partial participation (Section 2, equation 5)                          | Nothing new: a team performance weights the players by time played over match length; the same time scales the counts (equation 9) and the opposing performance (equations 10 and 11)                                                                                                                                                   | The time played per member; the length of the match                                                     | Already read as participation with a floor (trueskill/match.go:99-108); the counts need the raw time, not only the weight                                                                              |
| Inference: predict, then update (Section 3)                            | Expectation propagation over the joint Gaussian of base skills, offsets and performances; online, match by match in start-time order; batch, the whole history at once                                                                                                                                                                  | Online: one match and the state of every player; batch: the full history                                | The functions for V and W are reusable (trueskill/truncate.go:36-43); the schedule of `trueskill` passes messages along a chain (trueskill/schedule.go:36-49), and a core over a joint Gaussian is new |
| Parameters estimated from data (Section 4)                             | Point estimates of every parameter by Rprop on gradients read off the expectation propagation messages, about 100 sweeps over the data; it breaks down below 1000 matches in a mode                                                                                                                                                     | Millions of match results                                                                               | Not a rating update: the caller passes the parameters, and six have published values; out of scope                                                                                                     |

### What the paper prints, and what it does not

It prints three kinds of numbers, none an expected value of an update:

- Two accuracies: TrueSkill predicted the winning team of 52% and TrueSkill 2 of 68% of the test
  set, the next 3 million Halo 5 games after 23 million of training (abstract; Section 5). The
  data is private (page 10), so nobody outside can reproduce them.
- Six typical parameter values of one game (Section 4, page 9): m0 = 3, v0 = 1.6, gamma = 10^-3,
  tau = 10^-8 per minute, beta = 1, epsilon = 10^-3, on the scale where beta is 1 (page 6), not
  on the scale of `trueskill` (trueskill/trueskill.go:14-28). They are defaults.
- A correlation of 0.6 between the ratings of two modes (page 20) and ten tables of whole-number
  percentages, win rate observed against win rate expected, by squad size, experience, kill
  rate, quit status and lapse (Sections 6 to 10). The rest is plots without printed values.

It does not print one worked update, one posterior, one message equation (Infer.NET generated the
code, which the authors say gives the same results as the 2006 paper, page 7), or one value for
any squad, experience, count, quit or mode parameter. No published expected value exists for any
TrueSkill 2 update; the one result a test can take from the paper is the reduction to classic
TrueSkill when every addition is off.

The paper leaves room as well, so two correct implementations can differ in numbers: the schedule
and damping of the new factors; a count of zero, since equation 9 is a Gaussian cut at zero and
the paper does not say how the cut is inferred (the Erlang reference observes a count above zero
exactly and a count of zero as a truncation); the quit factor of the online mode, which the paper
calls unnormalized and does not write out (page 18); and offsets beyond the end of their tables.
A package that matches a reference adopts its reading.

### Open-source implementations

| Repository             | Language, licence                                                                | What it computes                                                                                                                                                                                                                                                          | Value as a reference                                                                                                      |
| ---------------------- | -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| mmooyyii/trueskill     | Erlang, MIT, created 2020, TrueSkill 2 added on 2026-10-16                       | The online model of the paper: equations 3, 5, 7, 8, 9 to 12, 14 to 20 and the bots; expectation propagation over a joint Gaussian; defaults are the parameter values of page 9; no batch mode, no parameter estimation                                                   | The one to execute: its CI is green at commit 62e88a3, and its classic values equal the published ones (29.396 and 7.171) |
| MesterMan03/TrueSkill2 | Kotlin on the JVM, Apache-2.0, pushed 2026-08-20, on Maven Central by its README | Squad offsets, experience offsets, statistics and quit evidence, a base plus a mode offset, forward and backward smoothing over a history, quality, win and draw probabilities                                                                                            | A second reading: its tests pin the classic numbers and order relations only for the TrueSkill 2 features                 |
| vidosits/trueskill2    | C#, no licence file                                                              | TrueSkill 2 and TrueSkill Through Time on Infer.NET, the framework the paper used (Section 3), with batch inference and an API server                                                                                                                                     | Closest to the paper's method, but its README says you probably cannot run it without data in its own format              |
| JGtm/LevelUp           | Go, AGPL-3.0, pushed 2026-12-23                                                  | A Halo dashboard whose internal package has a factor graph and expectation propagation for Sections 6, 8, 9 and 11; the first plan found no Go implementation (docs/planning/2026-12-06_00-28_every-rating-algorithm-in-go-verified.md:36), and this one is not a library | Not a library and copyleft: readable for formulas, no source of vectors                                                   |

Five more hits are no reference: SkylakeXx/TrueSkill2 (MIT) holds the paper and a classic model of
780 bytes; luketerry0/trueskill2 is an empty scaffold in R; mkhi238/trueskill2 fits the model by
Markov chain Monte Carlo in JAX, a different inference, with no licence; JaksyMarci/trueskill-plus
says of itself that it is not a TrueSkill 2 implementation; Tahahaha7/skillgraph (MIT) has
TrueSkill 1 with golden values and TrueSkill 2 in progress.

### The verification path, honestly

A path exists, and it is weaker than the one `trueskill` has. Numbers that a reference
implementation produced when it was executed satisfy the record
(docs/adr/0003-verified-algorithms-only.md:26-29), and `whr` shipped on those of its author's
implementation (docs/adr/0003-verified-algorithms-only.md:70-71). It has three parts:

1. The anchor: with every addition off and gamma and tau at zero, the new package must return the
   values `trueskill` already pins (trueskill/golden_test.go:12-17). That part is a published
   source.
2. The vectors: the Erlang reference at commit 62e88a3, run outside the tree (AGENTS.md:117),
   prints one case per addition to 17 significant digits. Its own expectations for TrueSkill 2
   are relations its author derived from the paper's formulas, so the vectors are one reading of
   the paper, checked by nobody outside that repository.
3. A second reading: the Kotlin reference computes the squad offset from the same equation 7; on
   one match with the same prior, beta and offset its mean must agree within a stated tolerance.
   Agreement is evidence, disagreement stops the plan.

Neither Erlang nor a Java runtime is on the PATH of this machine (2026-12-27); nix is, so both
run from a nix shell outside the tree. The online model is the scope both references compute,
which is therefore the scope a package can verify.

### The name of a package

The ruling of 2026-12-26 keeps `trueskill` because the package carries the name of the algorithm
it implements, and its package comment says that TrueSkill is a trademark of Microsoft
Corporation and that this is an independent implementation of the published algorithm
(ROADMAP.md:84-97, trueskill/gaussian.go:1-6). "TrueSkill 2" is the name of the algorithm in the
title of the 2018 paper and contains the same mark, so the ruling carries over: a package may
carry the name, as `trueskill2`, a working name; its package comment carries the same three
sentences and names the 2018 paper. What the ruling does not settle is whether the name needs
Microsoft's permission in a commercial library: the licence text that raised the question speaks
of the mark TrueSkill only (ROADMAP.md:84-87), and two references publish the name under MIT and
Apache-2.0, which is their practice, not a permission.

## Recommendation

Build part of it, proof first: the online model of the paper as a package of its own, without the
batch mode and without the parameter estimation, and only after Steps 1 to 3 produced the anchor,
the vectors and the second reading outside the tree.

The reasons:

- The blocker of the record is lifted: an executable MIT implementation of exactly the online
  model has been public since 2026-10-16, so the family no longer waits for reference material
  (ROADMAP.md:10-13, docs/adr/0003-verified-algorithms-only.md:70-71).
- It is a package of its own, not an option of `trueskill`: every addition needs data that
  `rating.Match` cannot carry and `Rate` cannot take (rating/rating.go:96-103,
  rating/system.go:11-21), the inference is over a joint Gaussian, and `trueskill` stays pinned
  by published vectors (trueskill/golden_test.go:12-17).
- What stays out surrounds the model in the paper: batch inference over the whole history and
  parameter estimation from millions of matches. Neither is an update a caller applies match by
  match; the Erlang reference has neither, and the Kotlin one smooths a history but estimates no
  parameters.
- The limit is written where it belongs: the package is no `rating.System`, so it ships under the
  first condition of the record only, with vectors from a third-party implementation, and its
  test files say so (docs/adr/0003-verified-algorithms-only.md:23-29).

If the owner knows of no consumer that holds kills, deaths, squads, quits and timestamps, the plan
can wait at no cost: nothing in the tree depends on it, and the references stay public.

## Out of scope

- Batch inference (TrueSkill Through Time) and parameter estimation (Sections 3 and 4).
- Any change to `trueskill`, to `rating.Match` or to the contract; whether `rating.Match` grows
  optional fields is the owner's question (open question 2).
- The accuracies and the calibration tables as tests: the dataset is private.
- Predictions for more than two sides, a match quality and a conservative score for the new
  package: each needs its own derivation and its own vectors.
- Any edit by this note to FEATURES.md, README.md, TODO_LIST.md, ROADMAP.md, AGENTS.md,
  docs/DOMAIN_LANGUAGE.md or docs/adr/.

## Steps

Each item is verifiable by a named command or test; the plan that follows owns their order.

- [ ] Step 1: the vectors, outside the tree: clone mmooyyii/trueskill at commit 62e88a3 under
      `~/.cache/go-rating/` (AGENTS.md:117), run its suite with rebar3 to prove the clone is
      green, then print `trueskill2:skill/3` to 17 significant digits for fixed matches: two
      newcomers, time elapsed, one and two matches of experience, a squad of two, kills with one
      count of zero, a quit, two modes. Verify: a vectors file outside the tree and
      `git status --short` prints nothing.
- [ ] Step 2: the anchor printed by the reference: with the additions off and gamma and tau at
      zero it returns 29.396 and 7.171 for two newcomers, within the tolerance of
      trueskill/golden_test.go:12-17. Verify: the printed pair.
- [ ] Step 3: the second reading: MesterMan03/TrueSkill2 at a pinned commit, on one two-team match
      with a squad offset and the same prior, beta and offset as in Step 1. Verify: the means
      agree within a tolerance the plan states; on disagreement the plan stops and reports.
- [ ] Step 4: the contract: a skill of a base and a mode offset with experience and last match
      time; a match type with time, length, teams of members with time played, squad size, counts
      and quit flag; a parameters type with the six defaults of page 9 and every addition off
      until it is set; coded errors with the package prefix. Verify: the design stands in the
      plan and `go vet` passes on the types.
- [ ] Step 5: the core: a joint Gaussian in canonical form with the rank-one update, the cavity
      and the site update of expectation propagation, and moment matching through the functions
      for V and W (trueskill/truncate.go:36-43), within the budgets (AGENTS.md:9). Verify:
      `go test ./trueskill2 -run TestRate_Anchor` passes on the values of Step 2.
- [ ] Step 6: one golden test per addition with the vectors of Step 1 and the source named in the
      file (AGENTS.md:60), the zero value rejected, the JSON tags pinned. Verify:
      `go test ./trueskill2 -count=1`.
- [ ] Step 7: the registration in one batch: the layer line (AGENTS.md:64), the oracle lines
      (AGENTS.md:65), the sentinel table, the rows of FEATURES.md and of the README table
      (README.md:80), the rows of docs/DOMAIN_LANGUAGE.md. Verify:
      `go test ./internal/architecture ./internal/errcontract -count=1`.
- [ ] Step 8: the gate: `go test ./... -race -count=1 -cover`, `go mod tidy -diff`,
      `dprint check`, `golangci-lint run ./...`, `erraudit lint ./... --max`. Verify: all exit 0.

## Open questions for the owner

- Name: `trueskill2` under the ruling of 2026-12-26, with the trademark sentences in its package
  comment (ROADMAP.md:84-97), or a name without the mark?
- Contract: a match type of the new package and no `rating.System`, or optional fields on
  `rating.Match` (time, length, statistics per member), which touch the contract of every package?
- Demand: which consumer holds kills, deaths, squads, quits and timestamps? If none, does the plan
  wait?
- Defaults: the six values of page 9, on the scale where beta is 1, as the defaults, with the
  squad, experience, count, quit and mode parameters off until the caller sets them?
- Proof: is one third-party reference enough under the record, as `whr` used one implementation,
  or must the second reading of Step 3 agree before any production code?
- Should the repository on Infer.NET be tried as the reference closest to the paper's method,
  although it has no licence and its README discourages running it?

## Sources

- The paper: Tom Minka, Ryan Cleven and Yordan Zaykov, "TrueSkill 2: An improved Bayesian skill
  rating system", Microsoft Research, 22 March 2018, 24 pages, read 2026-12-27 at
  <https://www.microsoft.com/en-us/research/wp-content/uploads/2018/03/trueskill2.pdf>. The same
  address with the file name written TrueSkill2.pdf answers 404, and arXiv has no copy: a title
  search of its API for TrueSkill returns nothing.
- Implementations, read 2026-12-27 through the GitHub API after a repository search for
  "trueskill2" and "trueskill 2": <https://github.com/mmooyyii/trueskill> (MIT),
  <https://github.com/MesterMan03/TrueSkill2> (Apache-2.0), <https://github.com/vidosits/trueskill2>
  (no licence file), <https://github.com/JGtm/LevelUp> (AGPL-3.0), <https://github.com/mkhi238/trueskill2>,
  <https://github.com/SkylakeXx/TrueSkill2>, <https://github.com/luketerry0/trueskill2>,
  <https://github.com/JaksyMarci/trueskill-plus>, <https://github.com/Tahahaha7/skillgraph>. Of each
  the README and the file tree were read, of the first two also the tests; nothing was run.
- Read 2026-12-27 in the tree: the files cited above, and for the shape of this note
  docs/planning/2026-12-27_04-10_trueskill-n-sided-prediction.md:1-6 and
  docs/planning/2026-12-27_05-00_documentation-website-decision.md:1-3.
