# STACK — go-rating

> The deliberate foundation of this project: every significant dependency was
> chosen, not accumulated. Generated 2026-12-06 by the stack-selection skill
> (profile: library).
> This is a LIVING document — update the row when the reason changes, delete
> the row when the dependency goes.
> Enforced by `stack-selection/scripts/stack-drift-check.sh`, run against this
> project directory:
> every direct github.com/larsartmann/* require must have a Chosen foundation
> row. Exit 0 = consistent; exit 1 = undeclared or contradicted dep; exit 2 =
> this file is missing.

## Profile

| Axis         | Answer                                                                                                               |
| ------------ | -------------------------------------------------------------------------------------------------------------------- |
| Shape        | library                                                                                                              |
| Domain       | rating algorithms that rank competitors from match results                                                           |
| Persistence  | none                                                                                                                 |
| Interfaces   | Go package API, no input or output                                                                                   |
| Scale target | imported by any Go service or command                                                                                |
| Constraints  | zero dependencies (standard library only, in tests too), Go 1.27, nix flake build and checks, BuildFlow quality gate |

## Chosen foundation

| Category                  | Choice (first-party = ★)                                                | Why this, not that                                                                                                                                                                                                                    | Owning skill / docs           | Revisit when                                                                  |
| ------------------------- | ----------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- | ----------------------------------------------------------------------------- |
| Numerics and helpers      | ★ Go standard library (`math`, `math/rand/v2`, `slices`, `cmp`, `sort`) | a numerics package such as gonum would drag a dependency graph into a zero-dependency module; the small helpers in `internal/mathx` and the dense-matrix helpers in `trueskill` suffice                                               | Go docs (pkg.go.dev)          | an algorithm needs linear algebra the helpers cannot cover                    |
| Tests and property tests  | ★ standard `testing`                                                    | testify hides the expected value behind assertion helpers and gopter duplicates what the standard library already gives: `testing.F` fuzz targets, a seeded `math/rand/v2` simulation and golden tests that pin the published numbers | Go docs (pkg.go.dev)          | a test need outgrows the standard library's fuzz targets and the golden tests |
| Quality gate              | BuildFlow (detect, repair, verify)                                      | hand-rolled Makefile targets or raw CI steps would each re-invent detect, repair and verify and drift from the fleet default; `.buildflow.yml` stays minimal because a module without dependencies needs no tool configured           | `buildflow` skill             | the gate's default steps change or one misfires here                          |
| Linting                   | golangci-lint with the fleet configuration in `.golangci.yml`           | go vet alone misses the correctness and style classes the fleet config enables, and per-linter invocations would not share one pinned configuration                                                                                   | `.golangci.yml` and AGENTS.md | the fleet config changes or a linter misfires here                            |
| Hermetic build and checks | Nix flake `flake.nix`                                                   | host-installed Go toolchains drift from the `go` directive; the flake pins the toolchain so the flake build and checks move in lockstep with `go.mod` and CI                                                                          | `flake.nix`                   | the pinned Go toolchain version moves                                         |
| CI                        | GitHub Actions workflow `.github/workflows/ci.yml`                      | local-only verification would not guard a public module; `GOTOOLCHAIN=local` in the workflow refuses a rogue toolchain bump                                                                                                           | `.github/workflows/ci.yml`    | the workflow needs a release or matrix job                                    |

Rules for this table:

- One row per concern actually needed by the profile — not per category in
  the capability map. Absent concern = absent row.
- "Why this, not that" must name the rejected alternative. A choice without
  a rejected alternative was not a decision.
- First-party libs are marked ★ and MUST have been verified to exist
  (README + go.mod + tagged version) before this table was written.

## Deliberately excluded

| Candidate                                    | Reason                                                                                                                         |
| -------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| testify                                      | assertion helpers hide the expected value; the standard library is enough for a zero-dependency library                        |
| gopter                                       | property checks run on the standard library: `testing.F` fuzz targets and the seeded `math/rand/v2` simulation in `ratingtest` |
| samber/lo                                    | a dependency for what `slices` and `cmp` do                                                                                    |
| a numerics package such as gonum             | the small helpers in `internal/mathx` and the dense-matrix helpers in `trueskill` replace it                                   |
| vendored or copied reference implementations | the published algorithms are read for their formulas and their numbers only; the Go code is an original implementation         |

Every high-importance candidate the profile plausibly touched belongs here
with a reason — silence about a known candidate is an unmade decision, not a
decision.

## Wiring order

1. **go.mod**: module `github.com/larsartmann/go-rating` with the `go 1.27` directive and no requires.
2. **Lint configuration**: `.golangci.yml` with the fleet settings.
3. **BuildFlow configuration**: `.buildflow.yml`, minimal because no tool needs a setting.
4. **Nix flake**: `flake.nix` with its lock pinning the Go toolchain.
5. **CI workflow**: `.github/workflows/ci.yml`.

## Decision log

- 2026-12-06: Initial selection (stack-selection skill, library profile).
