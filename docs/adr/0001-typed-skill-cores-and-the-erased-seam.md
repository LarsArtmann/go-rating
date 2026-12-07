# ADR-0001: Typed skill cores and the erased seam

**Date:** 2026-12-06
**Status:** Accepted
**Plan:** [the library plan](../planning/2026-12-06_00-28_every-rating-algorithm-in-go-verified.md) section 3.1

## Context

Every rating algorithm estimates a competitor with a different shape:

| Algorithm | Skill values                                  |
| --------- | --------------------------------------------- |
| Elo       | a rating                                      |
| Glicko    | a rating and a rating deviation               |
| Glicko-2  | a rating, a rating deviation and a volatility |
| TrueSkill | a mean and a standard deviation               |

Two pieces of the library want to be written once for all of these shapes: the ledger (`Table` in `rating/table.go`), which records a skill per competitor and applies matches with a system, and the conformance suite, which tests any system the same way.

An interface-only design cannot deliver that. If every system took and returned the `Skill` interface, a skill value produced by one algorithm could be handed to another algorithm, and nothing would fail until a wrong number came out. Passing skills between algorithms is a classic mistake in rating code, and the two values are often numerically plausible: a rating of 1500 looks the same whichever system produced it, while its deviation is on another scale or missing altogether.

## Decision

- The core is generic. `Skill` is a small interface with one method, `Score() float64`, and `Uncertain` adds `Uncertainty() float64`, the standard deviation on the scale of `Score`.
- `System`, `Duel`, `TeamSystem`, `Predictor` and `WinPredictor` are generic over the concrete skill type `S`, constrained to `Skill`.
- Each algorithm package owns its skill value type as a struct (for example `glicko2.Skill` with `Rating`, `Deviation` and `Volatility`, and `trueskill.Skill` with a mean and a standard deviation). A system of one package cannot accept the skill of another, so mixing them is a compile-time error.
- The ledger (`Table`, `Recorded`, `Snapshot`, `Standing`) and the conformance suite are generic over `S` as well and therefore exist once.
- Type erasure exists at exactly one seam, for applications that choose the rating system at runtime from configuration and cannot name the skill type at compile time:
  - `type Any = System[Skill]` is a type alias, not a separate declaration.
  - `Erase` wraps a typed `System[S]` and returns `Any`. Its `Rate` checks every element of `skills` with a type assertion to `S` before the wrapped system runs, and returns an error that wraps `ErrSkillType`, naming the position and the dynamic type. `Newcomer` passes the wrapped system's newcomer skill through unchanged.
- An earlier draft declared `Any` as a hand-written interface with the two methods of `System`. That was replaced by the alias because it was a duplicate declaration of the same two methods: the two could drift apart when the contract changed, and the alias cannot.

## Consequences

Caught at compile time:

- A skill of the wrong algorithm passed to a system, a `Duel`, a `TeamSystem` or a predictor.
- A ledger (`Table`) or a conformance run built for one skill type and used with a system of another.
- A system that stops satisfying `System[S]` while it is still used as one.
- `Any` going out of step with `System`, which the alias makes impossible.

Checked at runtime, only at the erased seam:

- `Erase` rejects a nil skill or a skill of a foreign type with an error that wraps `ErrSkillType`, before the wrapped system is called, so a wrong type never yields a partial result. `rating/erase_test.go` covers a foreign type at a later position, a nil element and all elements foreign.

What an erased system can still do:

- Only the methods of `System`: `Newcomer` and `Rate`. A `Duel`, a `TeamSystem`, `Predictor` and `WinPredictor` are not reachable through `Any`, because the erased value implements nothing beyond `System[Skill]`. An application that needs them must keep the concrete system or assert on the wrapped type itself, which `Erase` does not expose.

Costs:

- Generics need a modern Go version (the module declares `go 1.27`).
- Each erased call performs one type assertion per skill and copies the slice twice (into `[]S` and back into `[]Skill`).
- A runtime-chosen system gives up the compile-time guarantee and relies on the `ErrSkillType` check instead.

When to revisit:

- A second erased seam is needed (an erased `Duel`, `TeamSystem` or predictor), at which point the erasure should be generalised rather than copied.
- The core needs a method that does not fit every algorithm; such a method belongs in a separate optional interface, as `Duel` and `TeamSystem` do now, not in `System`.
