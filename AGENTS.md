# AGENTS.md — go-rating

## Project Overview

`go-rating` is a Go library of rating algorithms that rank competitors from match results: Elo, Glicko, Glicko-2, TrueSkill, the five Weng-Lin models of OpenSkill, Bradley-Terry, Plackett-Luce and Davidson. There is one package per algorithm, and each one is verified against published numbers or an executed reference implementation.

- **Go version:** 1.27
- Standard library only, in tests too. The module has no dependencies.
- Files stay under 300 lines and functions under 30 lines.
- Inputs are never mutated, results are never rounded and every update is deterministic.
- Doc comments start with the identifier they describe.

## Essential Commands

There is no Makefile and no justfile. BuildFlow is the entry point; it owns linting and formatting.

```sh
buildflow                            # quality gate: detects, repairs and verifies
buildflow --fix                      # apply the repairs BuildFlow proposes
buildflow -s golangci-lint           # run one tool only
buildflow doctor                     # diagnose the environment
buildflow baseline add <tool:rule>   # accept reviewed noise, with a reason
buildflow baseline list              # show the accepted baseline

go test ./... -race -count=1 -cover  # tests with the race detector and coverage
go vet ./...                         # go vet
go mod tidy -diff                    # must print nothing
GOWORK=off go build ./...            # build without a workspace file
golangci-lint run ./...              # lint directly

nix develop                          # development shell from flake.nix
nix flake check                      # run every flake check
nix run .#test                       # tests
nix run .#test-race                  # tests with the race detector
nix run .#build                      # build
nix run .#vet                        # go vet
nix run .#lint                       # lint
nix run .#coverage                   # coverage
```

## Architecture

- Package `rating` holds the core contract: `Skill`, `Uncertain`, `Outcome`, `Match`, `System`, `Duel`, `TeamSystem`, `Predictor` and `WinPredictor`. A concrete system supplies only its skill type and its update rule.
- Adapters in `rating`: `Pairwise` turns a two-sided `Duel` into a `System` for any number of sides; `Erase` hides a system's concrete skill type behind the type alias `Any` for systems chosen at runtime; `Table` stores the skill of every competitor and applies matches to it.
- Package `ratingtest` works for any `System`: `Assert` is the conformance suite and `Recovery` is the order-recovery simulation.
- Package `internal/mathx` holds the shared numeric helpers.
- Each algorithm package (`elo`, `glicko`, `glicko2`, `trueskill`, `openskill`, `bradleyterry`, `plackettluce`, `davidson`) owns its own skill value type, so a wrong skill type is a compile-time error.

## Rules

- Every algorithm package must pass `ratingtest.Assert` and `ratingtest.Recovery`.
- Expected values in tests come from published vectors or an executed reference implementation, never from the code under test.
- Tests are table-driven and use the standard `testing` package only: no testify, no gopter.
- Errors are sentinel values wrapped with `%w`.
- No panics, no `init`, no package-level mutable state, no goroutines.
- `//nolint` only with a written reason.
- BuildFlow owns linting and formatting, so do not add wrapper scripts or CI jobs for them.

## Gotchas

- The `go` directive in `go.mod`, the `go:` line in `.golangci.yml` and the Go version bullet in this file must move together, because a CI drift guard compares all three.
- The workflow policy of the `cue-vet` tool forbids `GOTOOLCHAIN` at the workflow level of a GitHub Actions workflow, so it is set per step.
- `skip_steps` in `.buildflow.yml` must not name an update tool without a scoping, because BuildFlow warns about it.
- When the shared Go build cache is full, point `GOCACHE` at a private directory such as `$HOME/.cache/go-rating/go-build`.
- This module has no dependencies, so `go mod tidy -diff` must print nothing.
