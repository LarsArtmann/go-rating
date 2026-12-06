# Contributing

Thanks for your interest in contributing to `go-rating`!

## How to Contribute

1. Fork the repository
2. Create a feature branch from `master`
3. Make your changes
4. Ensure every gate passes (see below)
5. Submit a pull request

Do not reference the application this library was seeded from anywhere in code,
docs, commit messages, or PR descriptions.

## Development Setup

`go-rating` is a zero-dependency library (module `github.com/larsartmann/go-rating`,
Go 1.27): the standard library only, **including tests**. Property-style checks use
`testing/quick` and seeded `math/rand/v2`; external test helpers are deliberately
excluded. The build and checks run through the Nix flake; the linter is driven by
BuildFlow (`buildflow`).

```bash
nix develop                        # Dev shell with the pinned toolchain
nix flake check                    # Full gate: build, tests, lint — MUST pass
go test ./...                      # Run all tests
go test -race ./...                # Run with the race detector
go vet ./...                       # Static analysis
gofmt -l .                         # Formatting (dprint covers non-Go files)
go test -cover ./...               # Coverage target: at least 80% per package
go mod tidy -diff                  # Must print nothing: the module has no dependencies
GOWORK=off go build ./...          # Build must not rely on a Go workspace
```

> `golangci-lint` (fleet config, run via `buildflow` in CI) is the **gating**
> quality check — a single issue blocks merging. New third-party imports are
> rejected by policy: a change that needs a dependency needs a better argument.

## Hard Rules

- Files under 300 lines, functions under 30 lines.
- No panics, no `init` functions, no package-level mutable state.
- Every exported identifier has a doc comment that starts with its name.
- Inputs are never mutated; results are never rounded.
- Every update is deterministic: same input, same output, always.
- Invalid input returns an error (prefer the sentinel errors of the `rating`
  package) — never a panic, never an invented value.

## Testing Conventions

- Standard `testing` package only — no testify or other test utilities.
- Table-driven tests, with the precision of each expectation stated in a named
  tolerance constant (see `glicko2/golden_test.go` for the style).
- Every new gate ships with a **negative control**: a test that proves the gate
  can fail (for example, the conformance suite is itself tested against a
  mutating, a misshapen, and a non-learning system).

## Golden Values

Every algorithm is verified against **published reference values** — worked
examples from the papers and test data from the reference implementations.
Tolerances are chosen honestly: loose where the source prints few decimals,
tight where it prints many.

1. Any change to an algorithm must keep its golden tests green.
2. A change that alters behaviour must **add** a reference value covering the
   new behaviour. Never rewrite existing golden values to match your output —
   a diff in a golden value means either a bug or a justified, documented
   change, and reviewers treat it accordingly.

## Adding a Rating System

1. **Implement the core contract.** Create a package (say `myalgo/`) with a
   `Skill` value type and implement `rating.System[S]` (`Newcomer`, `Rate`).
   Implement the optional extensions you genuinely support: `rating.Duel[S]`,
   `rating.TeamSystem[S]`, `rating.Predictor[S]`. Validate all input and return
   errors — the `rating` package's sentinel set covers the shared cases.
2. **Pass the conformance suite.** In your package's tests, call
   `ratingtest.Assert(t, system)` — it checks that inputs stay unchanged,
   results are finite and deterministic, wins reward, ties are symmetric, and
   malformed matches produce errors. Pass `ratingtest.Sides(2)` if the system
   only rates two-sided matches.
3. **Add golden values.** A `golden_test.go` built from the algorithm's
   published reference numbers, not from your implementation's own output.
4. **Add a recovery check.** Call `ratingtest.Recovery(t, system, want)` with
   the rank-correlation threshold the algorithm can honestly meet; it
   simulates matches between competitors of known strength (fixed seed, so it
   is reproducible) and fails below `want`.

A system that cannot pass `ratingtest.Assert` is not merged, no matter how
good its math is on the happy path.

## Reporting Issues

Please use [GitHub Issues](https://github.com/larsartmann/go-rating/issues) to
report bugs or request features. Numeric discrepancies are especially welcome:
state the reference value, its source, and your inputs.
