# Roadmap

> Long-term direction and raw ideas. Items here are NOT actionable tasks.
> When an idea is refined into bounded work, it moves to `TODO_LIST.md`.

## Themes

### 1. More rating systems

The library covers the established published algorithms. The next families are
the ones whose reference material has to be collected and executed first,
because nothing ships without expected values from a published source or an
executed reference implementation.

- Rating-rule presets (FIDE, USCF, five-thirty-eight) on top of `elo`: K-factor
  schedules and rating floors as ready-made settings.
- TrueSkill 2 research: the published successor of TrueSkill.
- Elo-MMR research: a rating system built for massive multiplayer competitions.
- A Glicko-2 rating-period batching helper that groups games by period and rates
  every player's period at once.
- N-sided TrueSkill prediction: an expected score for more than two sides.

### 2. OpenSkill completeness

- OpenSkill scores and balance: the reference implementation's extra outputs for
  ranking and matchmaking.
- Make OpenSkill's draw margin and pairing window options; today they are the
  reference's fixed constants.

### 3. Reach

- Documentation website: a pkg.go.dev companion with the verification story per
  algorithm.
- Migration of the seeding platform to this library. The work belongs to that
  platform's own backlog, and the platform is never named in this repository.

## Open questions

- The `trueskill` package name. The licence file of the reference implementation,
  read on 2026-12-07 at
  <https://github.com/sublee/trueskill/blob/master/LICENSE>, states: "Microsoft
  permits only Xbox Live games or non-commercial projects to use TrueSkill(TM)."
  The owner has to confirm whether a public library may carry the name, or
  whether the package needs a rename before the repository is pushed.

## Non-goals

- **Dependencies:** the module requires nothing, in tests too
  (`docs/adr/0002-zero-dependencies.md`).
- **A registry of systems:** a package-level `Register` would be mutable global
  state; the seam for a system chosen at runtime is `Erase` plus any map the
  consumer writes.
- **Unverified algorithms:** nothing ships without expected values from a
  published source or an executed reference implementation.
- **Copied reference code:** reference implementations are read for their
  formulas and their numbers only.
- **Rounded or mutated results:** inputs are never mutated and results are never
  rounded.
- **A service or a command:** this is a library only.
