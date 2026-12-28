# ADR-0002: Zero dependencies, the standard library only

**Date:** 2026-12-06
**Status:** Accepted on 2026-12-06. Superseded in part by [ADR-0004](0004-coded-errors-and-first-party-dependencies.md) on 2026-12-08: the module may require a first-party library, and errors are coded errors of go-error-family. The decision below otherwise stands, and its revisit trigger for any other dependency still applies.
**Plan:** [the library plan](../planning/2026-12-06_00-28_every-rating-algorithm-in-go-verified.md) section 1.3

## Context

A rating library is imported by services that already depend on many modules. Every
dependency of a library becomes a dependency of each of its users: each `require`
line is propagated into every consumer's module graph, bringing the version
conflicts, the supply-chain surface and the release coupling that follow. Test
dependencies count too, because they are part of the module graph; an assertion or
property-testing framework pulled in for `*_test.go` files reaches the user's graph
all the same.

## Decision

The module requires nothing: `go.mod` has no `require` block at all.

- Production code imports the standard library only: `math`, `sort`, `slices` and
  `cmp` for numeric and ordering work, `errors` and `fmt` for sentinel errors.
- Tests import the standard library only. Unit tests are table-driven with explicit
  tolerance comparisons instead of an assertion library; `slices` and `cmp` replace a
  functional utility package in tests too.
- Randomised checks are Go's native fuzzing on the standard `testing` package:
  `func Fuzz...(f *testing.F)` functions with seeded inputs in `f.Add` corpora live in
  the tests of `glicko`, `glicko2`, `openskill` and `trueskill`, and the conformance
  suite's order-recovery simulation in `ratingtest` runs on `math/rand/v2` with one
  fixed PCG seed. Update 2026-12-23: nine packages carry a fuzz target, `elo`, `bradleyterry`,
  `plackettluce`, `davidson` and `whr` beside the four named here, and the CI fuzz job
  runs every target for 45 seconds on every push.
- The few numerical helpers the algorithms need, the standard normal density,
  distribution and inverse, built on `math.Erfc` and `math.Erfcinv`, live in
  `internal/mathx`, a small verified package, instead of an imported numerics stack.
- The dense-matrix algebra of TrueSkill, flat-slice Gaussian elimination with pivot
  selection, lives inside the `trueskill` package, private to the algorithm that
  needs it.

## Consequences

Gained:

- Consumers add nothing to their module graph: no version conflicts, no transitive
  advisories to triage, no waiting on third-party releases to upgrade Go.
- The build is trivial and hermetic: `go build ./...` needs only the Go toolchain,
  so proxy availability, vendoring and licence audits shrink to nothing.

Costs, accepted:

- Some helpers are written and verified here rather than imported: `internal/mathx`
  and the TrueSkill matrix code are this project's responsibility to test.
- Randomised checking is bounded by hand work: fuzz corpora start from written
  `f.Add` cases and the simulation from a single seed, with none of a framework's
  generator composition.

Revisit trigger: if a numerical routine the algorithms need cannot be expressed
safely on the standard library, for example a stable incomplete beta or gamma
inverse with published accuracy bounds, that concrete trigger, with the candidate
package and its licence, gets a new ADR before any `require` line appears.

## Alternatives considered

| Candidate                                    | Why rejected                                                                                                                                                   |
| -------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Assertion library such as testify            | Saves a few lines per case, but costs every user a module-graph entry for a need `testing` and explicit comparisons already meet.                              |
| Property-testing framework such as gopter    | Named by the original policy, but native `testing` fuzzing with seeded corpora and the seeded `math/rand/v2` simulation cover the need without the dependency. |
| Functional utility package such as samber/lo | Map and filter helpers are one-line loops; the standard `slices` and `cmp` packages cover the rest.                                                            |
| Numerics package such as gonum               | Only three normal functions are needed; gonum is a large, fast-moving dependency for capability this module never reaches.                                     |
