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

`go-rating` (module `github.com/larsartmann/go-rating`, Go 1.27) builds on the
standard library and on one first-party dependency, `github.com/larsartmann/go-error-family`,
for coded errors. Tests use the standard library only: table-driven tests on `testing`,
`testing.F` fuzz targets and one seeded `math/rand/v2` simulation in `ratingtest`;
external test helpers are deliberately excluded. The checks run through the Nix flake,
and locally BuildFlow (`buildflow`) drives the linter and the formatters.

```bash
nix develop                        # Dev shell with the pinned toolchain
nix flake check                    # Full gate: build, tests, lint — MUST pass
go test ./...                      # Run all tests
go test -race ./...                # Run with the race detector
go vet ./...                       # Static analysis
gofmt -l .                         # Go formatting; dprint formats the other files
go test -cover ./...               # Coverage per package; FEATURES.md holds the measured table
go mod tidy -diff                  # Must print nothing: only go-error-family is required
erraudit lint ./... --max            # Must exit 0: every error is a coded error
GOWORK=off go build ./...          # Build must not rely on a Go workspace
```

> `golangci-lint` with the fleet configuration in `.golangci.yml` is the **gating**
> quality check — a single issue blocks merging. Locally it runs through
> `buildflow`; in CI, `golangci-lint-action` runs the same configuration file. A new
> import is judged by [ADR-0004](docs/adr/0004-coded-errors-and-first-party-dependencies.md):
> a module under `github.com/LarsArtmann/*` needs a concrete need and a row in
> `STACK.md`, and any other dependency needs its own decision record.

## Hard Rules

- Files under 300 lines, functions under 30 lines in production code; a test's
  table may run longer.
- No panics, no `init` functions, no package-level mutable state.
- Every exported identifier has a doc comment that starts with its name.
- Inputs are never mutated; results are never rounded.
- Every update is deterministic: same input, same output, always.
- Invalid input returns an error (prefer the sentinel errors of the `rating`
  package) — never a panic, never an invented value.
- Errors are coded errors of go-error-family. A package declares a sentinel as
  `var ErrX error = errorfamily.NewRejection("<package>.<condition>", "<what is wrong>")`.
  A call site states what it found with `errorcontext.Of`, whose message replaces the
  generic message of the sentinel, and when the place matters `errorcontext.In` puts
  the place in front of the message. Nothing is wrapped: `%w`, `fmt.Errorf` and
  `errors.Join` stay out of production code, and so does `errors.New`. A new sentinel
  is declared as a coded rejection and listed in the `errors_test.go` of its package
  as a sentinel row, and every error path of the package has a path row there; the
  test of `internal/errcontract` fails until both exist.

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
   `rating.TeamSystem[S]`, `rating.Predictor[S]` and `rating.WinPredictor[S]`.
   Validate all input and return errors: the `rating` package's sentinel set
   covers the shared cases; state what you found with `errorcontext.Of`, whose
   message replaces the generic message of the sentinel, and declare the
   package's own conditions as coded sentinels.
2. **Pass the conformance suite.** Add the system to `shipped()` in
   `ratingtest/systems_test.go`, the registry that runs the suite on every
   shipped system; the algorithm packages do not import `ratingtest`
   themselves. `ratingtest.Assert` checks that inputs stay unchanged, results
   are finite and deterministic, wins reward, ties are symmetric, and malformed
   matches produce errors. Declare a two-sided system with `ratingtest.Sides(2)`
   and a home advantage with `ratingtest.SideAdvantage()`.
3. **Add golden values.** A `golden_test.go` built from the algorithm's
   published reference numbers, not from your implementation's own output.
4. **Meet the recovery bar.** The same registry runs
   `ratingtest.Recovery(t, system, want)`: it simulates matches between
   competitors of known strength (fixed seed, so it is reproducible) and fails
   when the rank correlation between the final scores and the true strength is
   below `want`, 0.8 in the registry.
5. **Declare the package and pin its surface.** Add `myalgo` to the algorithms
   of the layer table in `internal/architecture/layers_test.go`:
   `TestEveryPackageDeclaresItsLayer` fails until the table names the package.
   Then give it an oracle: one line per exported declaration of the package, in
   declaration order, in a `surface_oracle_*_test.go` file of
   `internal/architecture`. `TestPublicSurfaceMatchesOracle` fails until the
   oracle matches, and it quotes each line to paste. An algorithm imports the
   contract and the helpers under `internal/`, never another algorithm and
   never `ratingtest`.

A system that cannot pass `ratingtest.Assert` is not merged, no matter how
good its math is on the happy path.

## Reporting Issues

Please use [GitHub Issues](https://github.com/larsartmann/go-rating/issues) to
report bugs or request features. Numeric discrepancies are especially welcome:
state the reference value, its source, and your inputs.
