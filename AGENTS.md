# AGENTS.md — go-rating

## Project Overview

`go-rating` is a Go library of rating algorithms that rank competitors from match results: the online systems Elo, Glicko, Glicko-2, TrueSkill and the five Weng-Lin models of OpenSkill, and the batch models Bradley-Terry, Plackett-Luce, Davidson and Whole-History Rating. There is one package per algorithm, and each one is verified against published numbers or an executed reference implementation.

- **Go version:** 1.27
- Standard library first. The one dependency is the first-party `github.com/larsartmann/go-error-family`, for coded errors. A module under `github.com/LarsArtmann/*` is allowed when it carries a concrete need of this library; anything else needs a decision record (`docs/adr/0004`). Tests use the standard `testing` package only.
- Files stay under 300 lines, and functions in production code stay under 30 lines; a test's table may run longer, and the flake's `function-budget` check reads production files only.
- Inputs are never mutated, results are never rounded and every update is deterministic.
- Doc comments start with the identifier they describe.

## Essential Commands

There is no Makefile and no justfile. BuildFlow is the entry point; it owns linting and formatting. `flake.nix` pins the same Go toolchain for the Nix checks and apps.

```sh
buildflow                            # quality gate: detects, repairs and verifies
buildflow --fix                      # apply the repairs BuildFlow proposes
buildflow -s golangci-lint           # run one tool only
buildflow doctor                     # diagnose the environment
buildflow baseline add <tool:rule>   # accept reviewed noise, with a reason
buildflow baseline list              # show the accepted baseline

go test ./... -race -count=1 -cover  # tests with the race detector and coverage
go vet ./...                         # go vet
go test ./... -run '^$' -bench . -benchtime 1x   # every benchmark once, without the tests
go mod tidy -diff                    # must print nothing
GOWORK=off go build ./...            # build without a workspace file
golangci-lint run ./...              # lint directly
erraudit lint ./... --max            # must exit 0: no error is built with the standard library
dprint check                         # Markdown, JSON and YAML formatting, except CHANGELOG.md
gitleaks git . --redact               # the secret scan of CI: must print `no leaks found`
gh run list --limit 3                 # the CI state of the last pushes: red stays red until somebody looks

nix develop                          # development shell with the pinned toolchain
nix flake check                      # format, line budget, build, test, race, vet and lint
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
- Package `ratingtest` works for any `System`: `Assert` is the conformance suite and `Recovery` is the order-recovery simulation. The algorithm packages do not call it themselves; `ratingtest/systems_test.go` lists every shipped system next to the zero value of the system, which `TestSystems_ZeroValue` checks, so a new system is added there.
- Packages under `internal/` hold what the algorithm packages share: `internal/mathx` the numeric helpers, `internal/duel` the game of a rating period, a duel seen as two one-game rating periods, the round-robin average of a predictor, the checks of a system, a period and the sides of a match, and `RatePairwise`, the replay of a match through `rating.Pairwise`, `internal/fit` the settings, the iteration of the maximum-likelihood fits and `Roster`, the first-seen list of the competitors of a dataset, `internal/errorcontext` the wrap that says where an error arose, and `internal/errcontract` the error contract with the check the tests import.
- The online systems (`elo`, `glicko`, `glicko2`, `trueskill`, `openskill`) implement `rating.System`, update skills match by match and reject their zero value with the package's `ErrInvalidOption`. The batch models (`bradleyterry`, `plackettluce`, `davidson`, `whr`) fit every skill at once over a `Dataset`, are not a `System`, and each dataset rejects a self-comparison when it is recorded.
- Each algorithm package owns its own skill value type, so a wrong skill type is a compile-time error.
- The module is one `go.mod` on purpose (`docs/adr/0006-one-module-and-policed-packages.md`): no second module passes the five gates of the go-modularize skill. The layer table in `internal/architecture/layers_test.go` is the only statement of what each package may import of the module, so read it there: six layers, helpers, contract, mechanisms, algorithms, suite and test support, and every allowance runs to a lower layer. No layer imports itself, so no algorithm imports another and the suite `ratingtest` depends on no mechanism and no algorithm, and no production file imports the suite or the test support; only test files import those two.

## Rules

- Every online system must pass `ratingtest.Assert` and `ratingtest.Recovery`.
- Expected values in tests come from published vectors or an executed reference implementation, never from the code under test. Reference material is never committed.
- Tests are table-driven and use the standard `testing` package only: no testify, no gopter.
- Errors are coded errors of go-error-family. A package declares each sentinel as `var ErrX error = errorfamily.NewRejection("<package>.<condition>", "<what is wrong>")`; only an error that reports the calling program or a `System` breaking the contract is an `Orchestration`. A call site states what it found with `errorcontext.Of`, whose message replaces the generic message of the sentinel, and it names the place with `errorcontext.In` when the place matters; it states the requirement when the sentinel is `invalid option`. `errors.New`, `fmt.Errorf` and `errors.Join` stay out of production code.
- A new sentinel is listed in the `errors_test.go` of its package. `TestEverySentinelDeclarationKeepsTheContract` in `internal/errcontract` fails until it is, and it also requires the code to be the package name, a dot and a lower snake case condition.
- A new package declares its layer in `layers` of `internal/architecture/layers_test.go` in the same change, and a new allowance between two layers is a line of the same table: `TestEveryPackageDeclaresItsLayer` fails for a directory with production code that no layer names, and `TestImportsRunDownward` fails for an import the table does not allow.
- A change to an exported declaration of a public package changes its oracle line in the same change. `TestPublicSurfaceMatchesOracle` in `internal/architecture` compares every exported declaration, with its signature, with the oracle in `surface_oracle_contract_test.go`, `surface_oracle_online_test.go` and `surface_oracle_batch_test.go`, and its failure quotes the line to paste.
- A sentence of a guide that names the test which fails for a change is written from a run of that change in a scratch copy, never from reading the code.
- Every exported skill, game, match and result type carries lower-case `json` tags named after its fields, and a test pins them (`whr/json_test.go`, `davidson/json_test.go`, `rating/json_test.go`).
- No panics, no `init`, no package-level mutable state, no goroutines.
- `//nolint` only with a written reason.
- BuildFlow owns linting and formatting, so do not add wrapper scripts or CI jobs for them.
- Never name the application this library was seeded from, in code, docs, commit messages or metadata. Call it the seeding platform. No hook checks this: grep the tree for that name before every commit and before the push.
- The Go snippets in `README.md` are taken from the runnable examples in the tests. Change both together. `rating/readme_test.go` fails when a `go` block of the README is not one contiguous run of the lines of an `Example` function, its printed output included.
- Duplication is judged, not zeroed: the quick measure is `art-dupl -t 5 .` (7 clone groups on 2026-12-25, each a declaration, a prologue or a benchmark file that a package owns by design), while the full command `art-dupl --sort total-tokens -t 1 --suggest-generics --type-aware` detected 365 clone groups at threshold 1 on 2026-12-25 and printed 17 of them: the declarations each package owns, the prologue that names the package's own sentinel, idioms smaller than their extraction, and the two checks the layer table copies between `rating` and `internal/fit` (the NaN-key check and the lazy position map). BuildFlow's `art-dupl` step reports the same tree as 14 findings, because it runs semantic mode at threshold 5 statements with `*_test.go` included, where the CLI excludes them unless `--include-tests`; at `-t 5` both count 7 groups, and a finding is one location of a group, so 7 groups of 2 are its 14 (compared 2026-12-23, T49 and T53). Each algorithm package owns its `Skill`, `Dataset` and `Option` types and its `New`, so those declarations look alike by design. Logic that packages share moves to `internal/` (`mathx`, `duel`, `fit`) or to the shared `side` and pair helpers of `openskill`; extract new duplication there instead of accepting it.

## Gotchas

- The `go` directive in `go.mod`, the `go:` line in `.golangci.yml`, the Go version bullet in this file and the Go package in `flake.nix` must move together: a CI drift guard compares the first three, and the flake pins the toolchain the checks run with.
- The workflow policy of the `cue-vet` tool forbids `GOTOOLCHAIN` at the workflow level of a GitHub Actions workflow, so it is set per step.
- A `skip_steps` entry in `.buildflow.yml` that names an update tool must be scoped to a build mode. An unscoped one makes BuildFlow's preflight warn.
- Never run `go clean -cache`. The Go build cache is shared by every session on the machine; when it is full, point `GOCACHE` at a private directory such as `$HOME/.cache/go-rating/go-build`.
- `go mod tidy -diff` must print nothing: the module requires `go-error-family` and nothing else, so a diff means a stray import or a stale require.
- The flake's `vendorHash` changes with every dependency change. Repair it with `buildflow -s nix-hash-fix --fix`, never by pasting a hash. The root package of go-error-family imports `net/http`, so every Nix check that compiles Go needs the C compiler that `goCheckInputs` lists.
- `erraudit --max` ignores `//nolint:erraudit`. Its `generic_return` rule flags a function that creates an error with `errors.New`, `fmt.Errorf`, `errors.Join` or a call named exactly `Wrap` or `Wrapf`; a call to `errorcontext.Of` does not count, which is why the helper carries that name.
- `errorcontext.Of` is a printf wrapper: `go vet` checks the format string of every call to it.
- `gci` and `goimports` disagree about the import groups as soon as a third-party import sits next to a local one, unless `formatters.settings.gci.sections` names the local prefix as `.golangci.yml` does.
- The Nix flake builds only git-tracked files, so a new file that is neither staged nor committed is invisible to `nix flake check`.
- BuildFlow runs the docs-gates battery. An open item of a status report must be harvested into `TODO_LIST.md` or `ROADMAP.md`, or annotated as done in the report itself, or the gate is red.
- `docs-gates annotate` merges a struck table row whose verdict stands in the number cell (`` `| ~~14~~ done at `x` |` ``) into the row above and then checks the paths of that neighbour; strike rows with the docs-health writer's form (`` `| ~~N~~ | ~~text~~ done at `hash` |` ``), which does not trigger it (TODO row T93 tracks the tool bug).
- Keep the tree building between edits: the auto-commit daemon commits whatever is in the tree, one file per commit, and its cadence varies (90 minutes, then 8, on 2026-12-11). Change a shared package and every caller in one batch. A new test lands together with everything it needs to pass: the oracle files of `internal/architecture` were committed empty on 2026-12-24 at 06:37 and the tests of the tree were red until 13:13, while the session was interrupted; three pushes carried the red tree to GitHub, the CI job `Test + Vet + Build + Lint` failed on each, the last at 08:19 UTC, and it passed again on the push at 17:14 UTC.
- BuildFlow keeps the result of a step in its cache database while the files the step matches are unchanged, and `nix-flake-check` matches `flake.nix` alone, so a red run from such a window keeps showing after the tree is green: `buildflow --no-result-cache-for nix-flake-check` proves the step green for that one run and heals nothing, while `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` writes the fresh result through and healed it on 2026-12-25.
- A push in the middle of a subagent wave meets an intermediate tree, and a fix that lands in two steps leaves the tree red in between: the daemon commits a subagent's edits file by file while it runs. On 2026-12-23 the CI run of 04:47 stopped on the test `TestSystems_Conform/Elo_home_advantage_50` of `ratingtest`, because the home-side rule of the pairwise replay landed at 04:16 and its mirror case learned to skip at 06:25; the run of 12:32 failed in the lint job on `golines` and `wsl_v5` findings in four files of `openskill` that the subagent repaired minutes later; the run of 17:18 passed. Land a rule and the tests it changes in one batch. When a red job names a failure that the current tree does not have (`go test ./... -count=1` and `golangci-lint run ./...` are clean), the run saw an intermediate commit: read it against the tree before you act, and push between waves.
- `exhaustruct_v5` checks test files too: write the zero value of a system as `new(elo.Elo)`, never as `&elo.Elo{}`. It checks production code as well: a composite literal must name every field of the struct, so a field added to a struct must be added to every constructor that builds it, with its zero value (four `NewDataset` literals on 2026-12-15).
- A file header comment in a Go file needs a blank line before the `package` clause, or `godoclint` counts it as a second package doc comment (`internal/duel/rate_pairwise_test.go`).
- `wsl_v5` wants a blank line above a `range` loop that follows a statement (`whr/dataset.go`).
- When golangci-lint changes its flags, the `buildflow` lint step can fail before linting (`version --format` was rejected by golangci-lint 2.16.0 on 2026-12-15); `golangci-lint run ./...` directly is the ground truth then.
- `gofmt` alone is not the format gate: the flake's `format` check runs treefmt with gofumpt, goimports and golines. Format with the flake before a commit wave, then re-run lint and the line budget, because golines adds lines.
- `go test -cover` counts a package only through its own test files. Before calling a coverage gap for a package under `internal/`, measure with `go test -coverpkg=./... ./...`.
- Several sessions may work in this repository at once, and another session may stage and commit whatever it finds in the tree under its own message (`d20e625` on 2026-12-15 carried a whole wave): `git log` decides what is committed, not who wrote it. Before a batch of work, run `git status --short` and `git log -n 5`: changes you did not make belong to another session, so never revert or reformat them, and name the one file an item may touch in every prompt.
- CI scans the full history with gitleaks. Its default `sourcegraph-access-token` rule flags any string of 40 hex digits of enough entropy, which is the shape of a commit hash, so a report that quotes `git show --stat` with a full hash turns the scan red (2026-12-22, `71fa6225`). `.gitleaks.toml` extends the default rules with one allowlist: a hash that a git command names on the same line. Write short hashes in documents, and run `gitleaks git . --redact` before asking for a push.
- `golangci-lint` rejects the wrapcheck setting `ignore-package-patterns`. An entry of `ignore-sigs` is a pattern over the call signature: a path prefix matches, a group with alternation matched nothing on 2026-12-22. The list names `larsartmann/go-rating/internal/` and `larsartmann/go-rating/rating.`, so an error from another algorithm package stays checked; with only `internal/` on the list, the nine passes of a `rating` error or of the `Rate` of a wrapped system were the whole difference.
- `gofumpt` in the flake's `format` check splits a composite literal that is the receiver of a method call (`Settings{...}.Iterate(...)`) over many lines; bind the literal to a variable first (`internal/fit/fit_test.go`, 2026-12-22).
- `.buildflow-baseline.json` accepts eight rules on purpose, each triaged on 2026-12-22. Add one with `buildflow baseline add <tool:rule>`, then `dprint fmt .buildflow-baseline.json`, because the command writes a trailing newline that `dprint check` refuses: the file has no reason field, so the reason stands here. `go-humanize-linter:H004`: `errorcontext.Count` and `errorcontext.Plural` pluralize by hand because the module takes no dependency for a plural `s` (`docs/adr/0004`). `branching-flow:DUPLICATE_TYPE`, `branching-flow:COMPOSITION_mixin`: every algorithm package owns its skill and system types on purpose, so a wrong skill type is a compile-time error. `branching-flow:DIVISION_BY_ZERO`: the two integer divisions of `trueskill/matrix.go` take a column count that `comparisonMatrix` keeps non-zero, as their doc comments say. `branching-flow:INDEX_OUT_OF_RANGE`: every index site was read and none was open, see the next but one bullet. `go-structure-linter:examples-directory`: the runnable examples are `Example` functions beside the code, run by `go test`. `flake-meta-checker:meta-main-program`: the flake package is a library, so no executable exists to name. `nix-checker:hardcoded-hash`: the `vendorHash` of the one dependency is inlined by design and repaired by `buildflow -s nix-hash-fix --fix`. A baseline entry that matches no finding makes the BuildFlow gate warn; eight older entries did on 2026-12-22 and were removed.
- `.buildflow.yml` leaves two migrators out of `go-auto-upgrade` on purpose, through `tool_options.go-auto-upgrade.selector` (they are not steps, so `skip_steps` does not reach them): `lotidy`, which runs `stdlib2lo` in a module that does not use `samber/lo` and asks for that module with every finding, a module the dependency rule of `docs/adr/0004` forbids, and `jsonv1tov2`, whose findings ask for the move to `encoding/json/v2`, a decision and never an automatic rewrite. Excluding `stdlib2lo` by name matches nothing, because the recommended set reaches it only through `lotidy`. The JSON contract is `encoding/json` as the tag tests pin it.
- `branching-flow` reports every slice and array index of the module, because it does not see the bound above the index, and its count moves by a few sites between two runs on one tree (212, 229 and 231 on 2026-12-22). All were read that day with the function around them: bounded by a check the call chain makes (for example `rating.CheckMatch` before any `Ranks` or `Weights` index), a `range` key or a constant index into a fixed-size array; none was open, so the rule is accepted in the baseline. When you add or change an index, run `buildflow -s branching-flow --format finding` with the accept removed and read what is new. The same review found one index the tool did not flag, `rating.RateSingles` on an empty team, closed with `ErrResultCount`.
- `govulncheck` reports one reachable standard-library vulnerability, GO-2026-7052, while nixpkgs packages Go 1.27.4. It is fixed in Go 1.27.5, which neither `nixos-unstable` nor `master` carried on 2026-12-22; it reaches the test binary only through `net/http`, linked by the root package of go-error-family, and CI already runs Go 1.27.5 through `setup-go`. Update the `nixpkgs` input once it carries 1.27.5; the rule is not baselined, so the finding stays visible until then.
- `.config/metadata.yaml` is the file contract of the `meta` tool (project-meta): its lint, which BuildFlow runs as `meta-lint`, scaffolds the file in every repository of the owner and reads `tags`, `importance` and `purpose` from it; go-taskqueue reads the same file. Keep it tracked and change it with `meta set`, `meta tags` or `meta importance`, never by hand.
- An empty file `.tq/daemon-pause` in the repository root coincided with thirteen hours without an auto-commit (18:02 on 2026-12-21 to about 07:00 on 2026-12-22); commits resumed after it was gone. The mechanism is not read: what is edited meanwhile stays uncommitted.
- Strike the report item in place before removing the `TODO_LIST.md` row it was harvested through, then run `docs-gates freshness . --audit-all` and expect CLEAN in the same step: the freshness gate matches words, so a removed row brings the item back as unharvested (eleven items resurfaced on 2026-12-21 and 2026-12-22, and the gate went red twice more on 2026-12-23 after rows were removed without their report rows).
- A report is ready for `docs/status/archived/` only when `go run /home/lars/.config/crush/skills/docs-health/assets/annotate.go check-rows --strict <file>` says complete; the default mode passes wholly unstruck tables by design, which read as complete on 2026-12-21 for seven reports of which two were archivable. Facts tables carry `<!-- check-rows:ledger -->` above the header.
- Read `gh run list` after a push wave: CI was red on its secret scan for most of 2026-12-22 (two full commit hashes in a report) before anybody looked.
- A probe never lives in the tree: probes run from `~/.cache/go-rating/`, where a module imports this one through a `replace` directive, and a file named `*probe*` in `git status` is trashed before the next dispatch (`internal/mathx/probe_test.go` was committed by the daemon as `b200658` on 2026-12-23 and removed as `31c1038`). A production file in a directory that no layer names also fails `TestEveryPackageDeclaresItsLayer` of `internal/architecture`.
- The oracle of `internal/architecture` lists exported declarations only: a function as `func Name(params) results` with its parameter names, a method as `method Type.Name func(...)`, a struct field with its tag, a constant with its type when the declaration states one (`const Draw` of `rating` states none), and an embedded type only when its name is exported. A private helper costs no oracle line; a renamed parameter or a changed tag costs one. The package has no production statement, so `go test -cover` prints `[no statements]` for it; `TestPackageHoldsNoProductionCode` keeps `doc.go` its only file that is not a test.

## Documentation

Each document has one job. Put a fact in exactly one of them.

| Document                         | Owns                                                                                                                                           |
| -------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `README.md`                      | What this is, why it exists, how to start                                                                                                      |
| `AGENTS.md`                      | The context a session needs and cannot discover from the code                                                                                  |
| `FEATURES.md`                    | What exists and its honest status                                                                                                              |
| `TODO_LIST.md`                   | Open, bounded work. A finished item is removed and logged in `CHANGELOG.md`                                                                    |
| `ROADMAP.md`                     | Long-term direction and raw ideas                                                                                                              |
| `CHANGELOG.md`                   | What changed in each version                                                                                                                   |
| `docs/DOMAIN_LANGUAGE.md`        | The definition of every term the code uses                                                                                                     |
| `docs/adr/`                      | The architectural decisions, with their context and consequences                                                                               |
| `docs/status/`, `docs/planning/` | Dated snapshots. Never rewritten: a resolved item is struck in place with `done at <hash>`                                                     |
| `docs/modularization/`           | The proposal and the execution plan of the go-modularize skill, dated snapshots of one run                                                     |
| `docs/reviews/`                  | The dated reports of the review skills, such as the data model review and the brutal self-review: snapshots, amended only through a dated note |
