# Roadmap

> Long-term direction and raw ideas. Items here are NOT actionable tasks.
> When an idea is refined into bounded work, it moves to `TODO_LIST.md`.

## Themes

### 1. More rating systems

The library covers the established published algorithms. The next families are
the ones whose reference material has to be collected and executed first,
because nothing ships without expected values from a published source or an
executed reference implementation.

- Rating-rule presets (FIDE, USCF, five-thirty-eight) on top of `elo`: K-factor schedules and rating floors as ready-made settings.
- TrueSkill 2 research: the published successor of TrueSkill.
- Elo-MMR research: a rating system built for massive multiplayer competitions.
- A Glicko-2 rating-period batching helper that groups games by period and rates every player's period at once.
- N-sided TrueSkill prediction: an expected score for more than two sides.

### 2. OpenSkill completeness

- OpenSkill scores and balance: the reference implementation's extra outputs for ranking and matchmaking.
- Make OpenSkill's draw margin and pairing window options; today they are the
  reference's fixed constants.

### 3. Reach

- Documentation website: a pkg.go.dev companion with the verification story per algorithm.
- Migration of the seeding platform to this library. The work belongs to that
  platform's own backlog, and the platform is never named in this repository.

## Open questions

- The `trueskill` package name. The licence file of the reference implementation,
  read on 2026-12-07 at
  <https://github.com/sublee/trueskill/blob/master/LICENSE>, states: "Microsoft
  permits only Xbox Live games or non-commercial projects to use TrueSkill(TM)."
  The owner has to confirm whether a public library may carry the name, or
  whether the package needs a rename before the repository is pushed.
- One dependency for error families. Since 2026-12-07 `go.mod` requires `github.com/larsartmann/go-error-family`, used by `internal/errorcontext`, while `docs/adr/0002-zero-dependencies.md` still rules that the module requires nothing. The owner decides whether a new decision record supersedes ADR-0002 or the dependency goes again.
- Does "no error or warning line" for the BuildFlow gate accept a reasoned baseline (`buildflow baseline add <tool:rule>`) for rule families the project declines on principle, such as `stdlib2lo` in a module that does not want `samber/lo`? Until the owner rules, a finding counts as open until it disappears through code and configuration.

## Non-goals

- **Dependencies:** `docs/adr/0002-zero-dependencies.md` rules that the module requires
  nothing, in tests too. Whether one first-party library for error families is allowed
  is the open question above.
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
