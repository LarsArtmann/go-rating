# ADR-0003: An algorithm ships only with its proof

**Date:** 2026-12-07
**Status:** Accepted
**Plan:** [the library plan](../planning/2026-12-06_00-28_every-rating-algorithm-in-go-verified.md) section 9

## Context

A rating library fails silently. An update that is off by a factor still runs, still
returns plausible numbers and misranks every competitor, and nothing at the moment of
the change signals it: the types check, the floats are finite, the API behaves. The
error surfaces only months later, when someone trusts a ranking that was wrong from
its first match.

"Follows the paper" is not a proof either. Two implementations of one paper differ in
details the paper does not fix: a tolerance, an iteration order, a convention. A port
that matches its author's reading of the equations can still produce different numbers
than every other implementation of the same paper, so the only comparison that means
anything is against numbers produced outside this module.

## Decision

A package ships in this module only when the first of these holds, and an online
system, which implements `rating.System`, only when all three hold.

- Its tests reproduce published numbers, or numbers that a reference implementation
  produced when it was executed, with the source named in the test file. Expected
  values are never taken from the code under test and never adjusted to make a test
  pass.
- It passes the conformance suite, `ratingtest.Assert`: inputs are not mutated,
  results are finite and deterministic, a win rewards the winner, ties are symmetric,
  malformed matches return the package's errors, predictions are consistent.
- It passes the order-recovery simulation, `ratingtest.Recovery`: after thousands of
  simulated matches the scores recover the true ranking.

A candidate without an executed reference goes to the roadmap instead of into the
module.

## What verifies each package today

| Package        | Proof                                                                                                                        | Test file                                                                                     |
| -------------- | ---------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `rating`       | unit tests of the core contract, `Pairwise`, `Erase`, `Table`                                                                | `rating/rating_test.go`                                                                       |
| `ratingtest`   | negative controls: a mutating, a misshapen and a non-learning system fail it                                                 | `ratingtest/conformance_test.go`                                                              |
| `elo`          | closed-form values                                                                                                           | `elo/elo_test.go`                                                                             |
| `glicko`       | Glickman's 1999 worked example                                                                                               | `glicko/golden_test.go`                                                                       |
| `glicko2`      | Glickman's 2012 worked example                                                                                               | `glicko2/golden_test.go`                                                                      |
| `trueskill`    | the reference implementation's test vectors, including the example of the Microsoft paper                                    | `trueskill/golden_test.go`, `trueskill/golden_rate_test.go`, `trueskill/golden_teams_test.go` |
| `openskill`    | the reference implementation's test data, four scenarios for each of its five models                                         | `openskill/golden_test.go`, `openskill/golden_pairwise_test.go`                               |
| `bradleyterry` | closed form for two competitors, a likelihood that never falls during the iteration, agreement with an independent optimizer | `bradleyterry/bradleyterry_test.go`, `bradleyterry/maximum_test.go`                           |
| `plackettluce` | the same three checks                                                                                                        | `plackettluce/plackettluce_test.go`, `plackettluce/maximum_test.go`                           |
| `davidson`     | the same three checks                                                                                                        | `davidson/davidson_test.go`, `davidson/maximum_test.go`                                       |
| `whr`          | vectors the author's implementation produced when it was executed                                                            | `whr/golden_test.go`                                                                          |

Every online system, `elo`, `glicko`, `glicko2`, `trueskill` and the five `openskill`
models, also runs `Assert` and `Recovery` in `ratingtest/systems_test.go`.

## Consequences

A user can rely on numbers that reproduce a source outside this module, on the
`rating.System` contract holding (no mutation, finite and deterministic output, a win
that rewards, a tie that treats both sides alike), and on ranking quality a simulation
demonstrates rather than a comment promises.

Costs, accepted:

- A golden vector is hard-coded data: when a reference changes its values or its
  precision, the vector must be regenerated and rechecked by hand against the pinned
  reference commit.
- An algorithm without a runnable reference waits: Whole-History Rating shipped only
  once its author's implementation could be executed to produce vectors.

Not covered:

- Performance: the module had no benchmarks when this record was written. Update
  2026-12-23: every system package has a `bench_test.go`; a benchmark measures and
  does not verify, so it is still outside this record's proof.
- The parameters a user chooses: the suite verifies a system's contract, not that a
  parameter set is sensible for a user's game.

Revisit trigger: a published algorithm with no executable reference that users ask for
would ship clearly marked as unverified behind its own package, or not at all; such a
departure from this record gets its own ADR first.
