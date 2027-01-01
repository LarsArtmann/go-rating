# Status: coded errors through go-error-family, 2026-12-07 22:40

> **Live remainder:** TODO_LIST.md T101, the striking of this report's done rows in place: done on 2026-12-24, all 72 rows struck with hashes or carrying a verdict, and `check-rows --strict` passes. Two items stayed open past the annotation: row f39, the weekly dependency check, now `TODO_LIST.md` T127, and row f29, whose redundant `.WithCause(` wrapcheck exclusion the session of 2026-12-24 removes after verifying zero findings without it. The annotation corrected the `wrapcheck` decision of row b4 to `298c262` with `ecd2d38`; this banner previously credited `68d39c9`, which only moved the `internal/` pattern. Archived 2026-12-23, when a sixteenth live report would have passed the cadence threshold.
> 2026-12-28: T101 and T127 left `TODO_LIST.md` with their purge entries in `CHANGELOG.md`, so none is open.

**Scope line.** This report describes the working tree of `go-rating` at HEAD `5952f94`
(`git rev-parse --short HEAD`, run at 22:57 on 2026-12-07) plus the uncommitted changes
other sessions had in flight at that moment. It covers one session's work: the migration
of the library's errors to `github.com/larsartmann/go-error-family`, started from the
question "What makes a superb error management system?" and the pasted
`erraudit lint ./... --max` output.

**Verified here** (commands run in this session, 22:40 to 22:57):

- `go build ./...`: exit 0.
- `go test ./... -count=1`: 15 packages `ok`; `ratingtest` **FAIL [build failed]** on
  `ratingtest/winpredictor_test.go:11:2: "github.com/larsartmann/go-rating/rating" imported and not used`.
  That file is untracked and was not written by this session.
- `golangci-lint run ./elo/... ./glicko/... ./glicko2/... ./rating/... ./internal/...`: `0 issues`
  (run before the other sessions' edits of `internal/duel/duel_test.go` and
  `internal/fit/fit_test.go` appeared).
- `erraudit lint ./... --max --format json`: exit 2, **98 findings** in 18 files:
  71 `stdlib_constructor` (error), 24 `generic_return` (warning), 3 `sentinel_concrete_type`
  (error). Every one of them sits in the six packages not yet migrated or in the two test
  files another session is writing.
- `erraudit lint ./rating/... ./internal/... ./elo/... ./glicko/... ./glicko2/... --max`:
  no output, for the production code of the migrated packages.
- `go mod tidy -diff`: prints nothing; `go.mod` requires `go-error-family v0.12.0`.

**NOT verified here:**

- `nix flake check`, `nix build`, `nix run .#test`: not run. They are expected to fail
  (see d1); the expectation comes from reading `flake.nix`, not from a build.
- The BuildFlow gate (`buildflow`): not run since the dependency landed. The claim in d3
  is read from BuildFlow's `errauditOptionsForModule`, not observed.
- `dprint check`, `go test -race ./...`, `go vet ./...` over the whole module, CI: not run.
- Whether `go vet` checks the format strings of `errorcontext.Of` call sites: not probed.
- The final text of every migrated error: no test pins the messages yet.

## What this session was asked, and what was decided

1. The owner asked what makes a superb error management system, then pasted an
   `erraudit lint ./... --max` run (captured 2026-12-06 02:45): 152 stdlib constructor
   findings in 26 files (46 `errors.New`, 106 `fmt.Errorf` with `%w`), plus about 66
   `generic_return` advisories, and asked for step-by-step execution until everything works.
2. Research findings that shaped the plan:
   - `erraudit` 9e68236: `--max` turns on every `--enforce-*` check; for a module that
     requires neither error library it applies the go-error-family policy as "the house
     default". The wording "the project enforces go-error-family" therefore described the
     flag, not a decision of this repository.
   - BuildFlow's embedded erraudit is premise-scoped (BuildFlow `errauditOptionsForModule`):
     it enforces the policy only for modules that require the library.
   - The repository had decided the opposite one day earlier: ADR-0002, "Zero dependencies,
     the standard library only", restated in `AGENTS.md`, `STACK.md`, `CONTRIBUTING.md` and
     `docs/DOMAIN_LANGUAGE.md`.
   - Fleet practice: 588 modules pin `go-error-family v0.12.0`; `httputil` and
     `go-cqrs-lite/search` declare `var ErrX error = errorfamily.NewRejection("pkg.code", ...)`;
     an uncoded error is classified `Transient` (retryable) by every go-error-family boundary,
     so a rejection leaving go-rating uncoded would be retried and mapped to 503 by consumers.
3. The session asked one question (adopt the dependency, or keep ADR-0002). The owner chose
   **adopt**, then ruled: "zero dependencies is just BS ALL LarsArtmann/* dependencies are
   allowed!" That ruling is not yet written into any document (see f8 to f12).
4. "resume all Subagents!": `agent_status` reported no subagents in this session and the
   repository's session database holds no child sessions. Nothing was resumed; the work
   continued directly.

## a) FULLY DONE

| #      | What was done                                                                                                                                                                                                                      | Evidence                                                                                                                      |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| ~~a1~~ | ~~`go.mod` requires `github.com/larsartmann/go-error-family v0.12.0`; `go.sum` holds both lines; tidy~~ done at `68d39c9`, `5c621bf`                                                                                               | ~~`go.mod`, `go.sum`; commit `5c621bf` (daemon); `go mod tidy -diff` empty~~                                                  |
| ~~a2~~ | ~~New package `internal/errorcontext` with one function, `Of(cause, format, args...)`: wraps a coded error with where it arose and keeps its family and code; an uncoded cause comes back unchanged~~ done at `9cc831a`, `bb5a545` | ~~`internal/errorcontext/errorcontext.go`, commit `153c566`; `go test ./internal/errorcontext/` ok~~                          |
| ~~a3~~ | ~~Five table-driven tests for `errorcontext.Of`: identity kept (Rejection and Orchestration), nesting, uncoded cause unchanged, nil cause~~ done at `9cc831a`, `153c566`                                                           | ~~`internal/errorcontext/errorcontext_test.go`; package tests pass with `-race`~~                                             |
| ~~a4~~ | ~~Package `rating` migrated: 11 coded sentinels in the new `rating/errors.go` (9 Rejection, 2 Orchestration: `ErrSkillType`, `ErrResultCount`), 11 context wraps, 4 pass-throughs~~ done at `ab78189`                              | ~~commits `ab78189`; `go test ./rating/ ./ratingtest/` ok at that point; erraudit `--max` prints nothing for `./rating/...`~~ |
| ~~a5~~ | ~~`internal/duel` (7 sites) and `internal/fit` (4 sites) migrated~~ done at `b9267d2`                                                                                                                                              | ~~commit `b9267d2`; `go build`, `go vet`, lint `0 issues`, erraudit clean for `./internal/...`~~                              |
| ~~a6~~ | ~~`elo` (1 sentinel, 7 wraps), `glicko` (2 sentinels, 7 wraps), `glicko2` (3 sentinels, 7 wraps, 3 pass-throughs) migrated~~ done at `1425aab`, `5952f94`                                                                          | ~~commits `1425aab`, `5952f94`; package tests ok; erraudit clean for `./elo/... ./glicko/... ./glicko2/...`~~                 |
| ~~a7~~ | ~~`.golangci.yml`: `wrapcheck` ignores the go-error-family constructors and `.WithCause(`; `gci` gets the same local section as `goimports`~~ done at `bb5a545`, `153c566`, `5952f94`                                              | ~~commit `5952f94`; `golangci-lint run` on the migrated packages reports `0 issues`~~                                         |

Code naming scheme in use: `<package>.<snake_case_condition>`, for example
`rating.rank_count`, `elo.invalid_option`, `glicko2.no_convergence`. Sentinel messages carry
no package prefix any more; the code names the package. A wrapped error prints as
`[rejection:rating.rank_count] got 3 for 2 sides: [rejection:rating.rank_count] ranks need one entry per side`.

## b) PARTIALLY DONE

| #      | What works now                                                                                                                                                                                                                                                                                                         | What remains open                                                                                                                                          | Blocker         | Effort |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------- | ------ |
| ~~b1~~ | ~~7 of 13 packages produce coded errors (`rating`, `internal/errorcontext`, `internal/duel`, `internal/fit`, `elo`, `glicko`, `glicko2`); about 69 construction sites migrated~~ done at `0c1b154`, `f3aeb77`, `14a5150`, `97340ac`, `d8d6174`, `9094363`, `4ceb145`, `39774cb`, `56e641f`                             | ~~71 constructor sites in 6 packages: `trueskill` 22, `plackettluce` 11, `whr` 11, `openskill` 10 (one is `errors.Join`), `davidson` 9, `bradleyterry` 8~~ | ~~none~~        | ~~M~~  |
| ~~b2~~ | ~~The 24 remaining `generic_return` advisories all sit in those six packages; in every migrated package they disappeared with the migration~~ `erraudit lint ./... --max` exits 0 since 2026-12-08 at 13:26; done at `0c1b154`, `f3aeb77`, `14a5150`, `97340ac`, `d8d6174`, `9094363`, `4ceb145`, `39774cb`, `56e641f` | ~~Confirm the count is 0 once the six packages use `errorcontext.Of`~~                                                                                     | ~~none~~        | ~~S~~  |
| ~~b3~~ | ~~`rating/errors.go` holds the package's error vocabulary~~ verdict: not needed anymore, a decision that stands in the tree of 2026-12-24: only `rating` has an `errors.go`, the other nine packages declare their sentinels where they are                                                                            | ~~Only `rating` has such a file; the other packages keep their sentinels where they were (decided, not forgotten)~~                                        | ~~none~~        | ~~ ~~  |
| ~~b4~~ | ~~Three seams return the wrapped system's error unchanged (`Table.Record`, `Table.RecordTeams`, `Erase.Rate`), each with a reasoned `//nolint:wrapcheck`~~ done at `298c262`, `ecd2d38`                                                                                                                                | ~~Decide whether a config-level `wrapcheck` ignore for the module's own packages should replace the three directives~~                                     | ~~owner taste~~ | ~~S~~  |

## c) NOT STARTED

| #      | What is planned                                                                                                                                                                                                                                                                                                    | Why not started                                                           | Priority     |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------- | ------------ |
| ~~c1~~ | ~~Migration of `trueskill` (`trueskill.go`, `truncate.go`, `validate.go`, `match.go`, `quality.go`, `schedule.go`)~~ done at `0c1b154`, `f3aeb77`, `14a5150`                                                                                                                                                       | ~~The session was stopped for this report after reading the six files~~   | ~~Critical~~ |
| ~~c2~~ | ~~Migration of `openskill` (`openskill.go`, `validate.go` with the `errors.Join` site)~~ done at `97340ac`                                                                                                                                                                                                         | ~~same~~                                                                  | ~~Critical~~ |
| ~~c3~~ | ~~Migration of the batch models `bradleyterry`, `plackettluce`, `davidson`, `whr`~~ done at `39774cb`, `4ceb145`, `56e641f`, `d8d6174`, `9094363`                                                                                                                                                                  | ~~same; other sessions were refactoring their fit code during the day~~   | ~~Critical~~ |
| ~~c4~~ | ~~`flake.nix`: `vendorHash` for the dependency and the module cache (`goModules`) as an input of every `mkCheck`~~ done at `208347d`, `55dbcff`                                                                                                                                                                    | ~~not reached~~                                                           | ~~Critical~~ |
| ~~c5~~ | ~~ADR-0004 "coded errors through go-error-family; first-party dependencies allowed" and the status line of ADR-0002~~ done at `057e1e9`, `1cd7b1c`                                                                                                                                                                 | ~~not reached~~                                                           | ~~Critical~~ |
| ~~c6~~ | ~~Living docs: `AGENTS.md`, `STACK.md`, `CONTRIBUTING.md`, `ROADMAP.md`, `docs/DOMAIN_LANGUAGE.md`, `CHANGELOG.md`, `.buildflow.yml` comment~~ the `.buildflow.yml` comment had already left in `b27d0e4`, before this report; done at `bb2ad03`, `f5156dd`, `df71e3b`, `856ef17`, `6cff843`, `caaf5ab`, `82d48d3` | ~~not reached; two of them are being edited by other sessions right now~~ | ~~Critical~~ |
| ~~c7~~ | ~~Contract tests per package: every sentinel has a unique code and the documented family; `errors.Is` holds through every wrap~~ done at `ccc45ad`, `0f356d4`, `a78c726`, `e327e95`, `7d40f38`, `15c72a0`, `f2bc0bd`, `22ee8b4`, `fdb995c`, `395b2cf`, `205128b`, `2208d1a`, `b8139f6`                             | ~~not reached~~                                                           | ~~High~~     |
| ~~c8~~ | ~~Final verification matrix (race tests, whole-module vet, BuildFlow gate, nix flake check, `dprint check`)~~ verdict: verified, the final matrix on the tree of 2026-12-22 is recorded in `docs/status/archived/2026-12-22_15-26_data-model-and-code-quality-closeout-status.md`                                  | ~~not reached~~                                                           | ~~High~~     |

## d) TOTALLY FUCKED UP

| #      | What is broken                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Severity                                                                                            | Root cause                                                                                 | Mitigation                                                                                                                     |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ |
| ~~d1~~ | ~~The Nix flake is expected to be broken since `go.mod` gained a dependency: `flake.nix:123` still says `vendorHash = null`, and every check copies the source into a sandbox and runs `go build` or `go test` without a module cache and without network. **Not run**, so not observed~~ done at `208347d`, `55dbcff`                                                                                                                                                                                                                                                   | ~~High: `nix flake check`, `nix build`, `nix run .#test` block the finishing plan (T01, T07)~~      | ~~The migration added the require at 19:54 and did not touch `flake.nix`~~                 | ~~Fix is known: `vendorHash` plus `package.goModules` in `nativeBuildInputs` of `mkCheck`; `buildflow -s nix-hash-fix --fix`~~ |
| ~~d2~~ | ~~The repository documents a state that no longer exists. Still claiming zero dependencies or stdlib sentinels: `AGENTS.md:8`, `:56` ("Errors are sentinel values wrapped with `%w`"), `:70`; `STACK.md:23`, `:29`, `:49`, `:63`; `CONTRIBUTING.md:18-19`, `:33`, `:38`; `ROADMAP.md:41`, `:46` (it still calls the dependency an open question the owner has answered); `docs/adr/0002-zero-dependencies.md` (status Accepted); `docs/DOMAIN_LANGUAGE.md:9`; the comment in `.buildflow.yml`~~ done at `1cd7b1c`, `bb2ad03`, `f5156dd`, `df71e3b`, `856ef17`, `6cff843` | ~~High: every session that reads `AGENTS.md` is told the wrong rules~~                              | ~~Code was migrated first, docs deferred to the end~~                                      | ~~c5 and c6; until then treat `AGENTS.md` on this point as stale~~                                                             |
| ~~d3~~ | ~~The BuildFlow erraudit step is expected to report more, not fewer, findings since the dependency landed: BuildFlow now switches its go-error-family policy on for this module, so the 71 remaining sites surface as warnings (downgraded from error by BuildFlow's bridge). **Not observed**, read from BuildFlow's source~~ `erraudit lint ./... --max` exits 0 since 2026-12-08 at 13:26; done at `0c1b154`, `f3aeb77`, `14a5150`, `97340ac`, `d8d6174`, `9094363`, `4ceb145`, `39774cb`, `56e641f`, `56a47db`, `7d47650`                                            | ~~Medium: T03 ("BuildFlow findings down to zero") moves away~~                                      | ~~Premise scoping keys on the `go.mod` require~~                                           | ~~Finish b1; then `buildflow -s erraudit --format finding`~~                                                                   |
| ~~d4~~ | ~~`ratingtest` does not compile in the current working tree: `ratingtest/winpredictor_test.go:11:2` imports `rating` without using it~~ the unused `rating` import was never committed, the file's first commit does not import `rating`; done at `5952f94`                                                                                                                                                                                                                                                                                                              | ~~Medium: `go test ./...` is red until the file is finished~~                                       | ~~Another session's in-flight, untracked file (T10)~~                                      | ~~Not this session's file; it was compiling at 21:5x, so it is mid-edit~~                                                      |
| ~~d5~~ | ~~Three erraudit errors (`sentinel_concrete_type`) in tests another session is writing: `internal/duel/duel_test.go:17`, `:20` and `internal/fit/fit_test.go:17` declare sentinels with the concrete type `*errorfamily.Error`~~ done at `56a47db`, `7d47650`                                                                                                                                                                                                                                                                                                            | ~~Low now, error severity under `erraudit --max`~~                                                  | ~~The tests follow the library's return type instead of declaring `var errX error = ...`~~ | ~~One-line fix per sentinel; coordinate with the author session~~                                                              |
| ~~d6~~ | ~~Two error formats coexist in the module: migrated packages print `[rejection:pkg.code] ...`, the other six print `pkg: ...`. Tests do not compare message text, so nothing fails, but a release in this state would ship two error styles~~ one message format in every package since 2026-12-08; done at `0c1b154`, `f3aeb77`, `14a5150`, `97340ac`, `d8d6174`, `9094363`, `4ceb145`, `39774cb`, `56e641f`                                                                                                                                                            | ~~Medium if released; harmless while unreleased~~                                                   | ~~Migration is half done~~                                                                 | ~~Finish b1 before any tag~~                                                                                                   |
| ~~d7~~ | ~~No machine-readable "before" capture exists. The first `erraudit --max --format json` run of this session returned 0 findings because a concurrent edit had left a syntax error in `openskill/thurstonemostellerfull.go` at that moment; the `/tmp` directory holding later captures was cleaned between sessions~~ verdict: not needed anymore, the lost capture is not recoverable and its baseline left with b1; the rule that probes and evidence live under `~/.cache/go-rating/` is in AGENTS.md since `96630ef`                                                 | ~~Low: the baseline rests on the pasted log (152) and an `rg` count (about 165 sites in 28 files)~~ | ~~Evidence stored under `/tmp`; concurrent edits by three sessions~~                       | ~~Keep evidence under `docs/status/data/` or `$HOME/.cache`; re-run when a file is mid-edit~~                                  |
| ~~d8~~ | ~~The decision question blocked this session for about 12 hours (asked 07:05, answered 19:03) because the question tool waits for the answer~~ verdict: not needed anymore, a lesson for session behaviour that no document records and no row owns                                                                                                                                                                                                                                                                                                                      | ~~Medium: half a day of wall clock with no progress on this task~~                                  | ~~A blocking question asked while the owner was away~~                                     | ~~For long work: state the assumption, proceed, ask in the final message~~                                                     |

## e) WHAT WE SHOULD IMPROVE

Including the three questions of the prompt: what was forgotten, what could have been done
better, what could still be improved.

**What this session forgot**

1. `flake.nix`. The dependency landed at 19:54; `flake.nix` was not touched until the
   report. A dependency in a `buildGoModule` flake always needs `vendorHash` and the module
   cache in the checks. It belongs in the same step as the `go.mod` change.
2. The rules in `AGENTS.md`. "Errors are sentinel values wrapped with `%w`" stopped being
   true at 20:40 and still says so. A rule that changes must be rewritten in the same step.
3. Tests next to the change. `internal/errorcontext` got tests; the 19 migrated sentinels
   got none. A contract test (code, family, `errors.Is`) should have been written with
   `rating/errors.go` and copied per package.
4. `go vet`'s printf check for `errorcontext.Of` call sites was assumed, not probed.
5. Evidence in `/tmp`. The AGENTS.md of the fleet says `/tmp` is cleaned between sessions;
   the "before" capture was lost that way.

**What could have been done better**

1. The question cost 12 hours. The research before it was right (it made the question
   sharp), but a blocking question is the wrong tool when the owner may be away. Better:
   write the recommendation and the one-line answer into the final message and keep
   working on the parts that are the same under both answers (here: none, so say that and
   stop, instead of blocking).
2. The remaining six packages are mechanical now that `rating` sets the pattern. The
   owner's standing directive is to fan mechanical work out to
   `zai/glm-5.3-flash` subagents. Two other sessions were refactoring the same files, so
   the session stayed sequential; that trade-off should have been stated when it was made.
3. "resume all Subagents!" was answered in a ten-word progress line while working. The
   owner had to wait hours for the final answer that no subagents existed.

**What could still be improved (design and process)**

1. **Policy facts with many homes.** "Zero dependencies" lived in at least eight places;
   one sentence from the owner overturned it and eight edits follow. The lesson already in
   the fleet notes applies: after changing a policy fact, grep the repository for its
   distinctive phrases before declaring done.
2. **Three sessions in one repository plus an auto-commit daemon.** Verification runs of
   every session randomly fail on other sessions' mid-edit files (a syntax error in
   `openskill` at about 04:50, the unused import in `ratingtest` now), and the daemon
   commits those states. Cross-cutting refactors in one repository should run in one
   session, or sessions should claim packages in `TODO_LIST.md`.
3. **`erraudit --max` versus BuildFlow.** BuildFlow scopes the constructor policy to
   modules that require the library (BuildFlow issue 126); the CLI `--max` enforces
   go-error-family for every module and prints "the project enforces go-error-family".
   The two disagree, and the CLI sentence is misleading for a module that never chose it.
4. **The `go-error-modernization` skill is stale.** It documents `--max <n>` as taking a
   number and says the `--enforce-*` checks produce zero findings under `lint`; on
   9e68236 `--max` is a boolean shorthand and `stdlib_constructor` findings are reported.
   An agent following the skill misreads the audit.
5. **Formatter conflict in the fleet lint template.** `gci` with its default sections and
   `goimports` with `local-prefixes` disagree as soon as a third-party import appears next
   to a local one: `gci` merges the groups, `goimports` splits them. Every repository that
   adds its first dependency will hit it; the fleet template should carry the `gci`
   `sections` from the start.
6. **Messages repeat their bracket.** A sentinel with context prints its `[family:code]`
   twice, a nested wrap three times. It is the library's native wrap format and it is
   complete, but it is noisy; a flat form would need the library to offer a wrap whose
   `Error()` omits the cause's prefix. That is a go-error-family feature request, not a
   go-rating change.
7. **Structured context is not used.** `errorcontext.Of` puts the detail only into the
   message. `errorfamily` can also carry it as `ErrorContext` entries (`side`, `member`),
   which is what its message templates read. Whether go-rating should do that is question
   g1.
8. **Split brains found.** (a) ADR-0002 "Accepted" against a `go.mod` that requires a
   module; (b) `ROADMAP.md` still calls the dependency an open question; (c) the
   `wrapcheck` ignore `.WithCause(` in `.golangci.yml` matches any method of that name on
   any type, so it is wider than the one call it was added for.
9. **Ghost systems.** None created. Nothing in `errorfamily` is wired that go-rating does
   not use, except that templates, HTTP status overrides and `LogError` are available and
   unused by design.
10. **Nothing useful was removed.** Four prefix-only wraps ("rating: the match was not
    rated", "rating period:", "new volatility:", "pairwise:") became pass-throughs. They
    carried no information; the code now carries the package.
11. **Tests.** 5 new tests for the helper, 0 for the migrated sentinels. The 49 existing
    `errors.Is` assertions are what proves the migration kept its promises so far.
12. **Legacy target.** 71 stdlib constructor sites remain; the target is 0.

## f) Things to get done next

Ranked by impact. "Owner" marks a decision only the owner can make.

| #       | Task                                                                                                                                                                                                                                                                                                                                                                                                                      | Impact       | Effort | Category          |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------ | ------ | ----------------- |
| ~~f1~~  | ~~Migrate `trueskill`: 22 sites in 6 files; `ErrInvalidOption` and `ErrFloatingPoint` as Rejection, contexts through `errorcontext.Of`~~ done at `0c1b154`, `f3aeb77`, `14a5150`                                                                                                                                                                                                                                          | ~~Critical~~ | ~~M~~  | ~~Feature~~       |
| ~~f2~~  | ~~Migrate `openskill`: 10 sites in 2 files, including the `errors.Join` in `validate.go:15` (decide: `errorfamily.Compose` or two coded errors)~~ `errors.Join` became one error wrapping `ErrInvalidOption`, as ADR 0004 decides; done at `97340ac`                                                                                                                                                                      | ~~Critical~~ | ~~S~~  | ~~Feature~~       |
| ~~f3~~  | ~~Migrate `whr`: 11 sites in 2 files~~ done at `d8d6174`, `9094363`                                                                                                                                                                                                                                                                                                                                                       | ~~Critical~~ | ~~S~~  | ~~Feature~~       |
| ~~f4~~  | ~~Migrate `plackettluce`: 11 sites in 2 files~~ done at `4ceb145`                                                                                                                                                                                                                                                                                                                                                         | ~~Critical~~ | ~~S~~  | ~~Feature~~       |
| ~~f5~~  | ~~Migrate `davidson`: 9 sites in 2 files~~ done at `56e641f`                                                                                                                                                                                                                                                                                                                                                              | ~~Critical~~ | ~~S~~  | ~~Feature~~       |
| ~~f6~~  | ~~Migrate `bradleyterry`: 8 sites in 2 files~~ done at `39774cb`                                                                                                                                                                                                                                                                                                                                                          | ~~Critical~~ | ~~S~~  | ~~Feature~~       |
| ~~f7~~  | ~~`flake.nix`: set `vendorHash`, add the package's `goModules` to every `mkCheck`, verify `nix build` and `nix flake check`~~ the seven checks built on `8199728` on 2026-12-08; done at `208347d`, `55dbcff`                                                                                                                                                                                                             | ~~Critical~~ | ~~M~~  | ~~Bug~~           |
| ~~f8~~  | ~~Write `docs/adr/0004-coded-errors-and-first-party-dependencies.md` and set the status of ADR-0002 to "superseded by ADR-0004"~~ done at `057e1e9`, `1cd7b1c`                                                                                                                                                                                                                                                            | ~~Critical~~ | ~~S~~  | ~~Documentation~~ |
| ~~f9~~  | ~~`AGENTS.md`: replace the three zero-dependency statements, rewrite the error rule ("coded sentinel plus `errorcontext.Of`"), add `internal/errorcontext`, `internal/duel`, `internal/fit` to the architecture list, add the erraudit and formatter gotchas~~ done at `bb2ad03`                                                                                                                                          | ~~Critical~~ | ~~S~~  | ~~Documentation~~ |
| ~~f10~~ | ~~`STACK.md`: constraints, a "Chosen foundation" row for go-error-family (the stack drift check requires one row per first-party require), wiring order, decision log~~ done at `f5156dd`                                                                                                                                                                                                                                 | ~~Critical~~ | ~~S~~  | ~~Documentation~~ |
| ~~f11~~ | ~~`CONTRIBUTING.md` lines 18 to 38: first-party `LarsArtmann/*` dependencies are allowed; error conventions~~ done at `df71e3b`                                                                                                                                                                                                                                                                                           | ~~Critical~~ | ~~S~~  | ~~Documentation~~ |
| ~~f12~~ | ~~`ROADMAP.md:41` and `:46`: close the open question with the owner's ruling; `docs/DOMAIN_LANGUAGE.md:9` and the "Sentinel error" row; add the terms error code, family, error context~~ done at `856ef17`, `6cff843`                                                                                                                                                                                                    | ~~Critical~~ | ~~S~~  | ~~Documentation~~ |
| ~~f13~~ | ~~`CHANGELOG.md`: Added (coded errors, `internal/errorcontext`), Changed (message format, four pass-throughs), and the dependency~~ done at `caaf5ab`, `82d48d3`                                                                                                                                                                                                                                                          | ~~High~~     | ~~S~~  | ~~Documentation~~ |
| ~~f14~~ | ~~`.buildflow.yml`: the comment "This module is standard-library only" is false; keep the skip, fix the reason~~ verdict: not needed anymore, the comment and its skip left `.buildflow.yml` in `b27d0e4` on 2026-12-07 at 04:19, before this report                                                                                                                                                                      | ~~High~~     | ~~S~~  | ~~Cleanup~~       |
| ~~f15~~ | ~~Contract test per package: every sentinel is coded `<package>.<condition>`, has the documented family, and `errors.Is` holds for one wrapped instance; one module-wide test that no code is used twice~~ done at `ccc45ad`, `0f356d4`, `a78c726`, `e327e95`, `7d40f38`, `15c72a0`, `f2bc0bd`, `22ee8b4`, `fdb995c`, `395b2cf`, `205128b`, `2208d1a`, `b8139f6`                                                          | ~~High~~     | ~~M~~  | ~~Quality~~       |
| ~~f16~~ | ~~Probe that `go vet` validates the format strings at `errorcontext.Of` call sites (a deliberate `%d` with a string argument in a scratch test must be reported)~~ verdict: verified on 2026-12-24 by a probe through a file overlay, `go vet` reports `Of format %d has arg "x" of wrong type string`; the fact is in AGENTS.md since `bb2ad03`                                                                          | ~~High~~     | ~~S~~  | ~~Quality~~       |
| ~~f17~~ | ~~Fix the three `sentinel_concrete_type` errors in `internal/duel/duel_test.go` and `internal/fit/fit_test.go` with their author session~~ done at `56a47db`, `7d47650`                                                                                                                                                                                                                                                   | ~~High~~     | ~~S~~  | ~~Bug~~           |
| ~~f18~~ | ~~`ratingtest/winpredictor_test.go`: unused import, belongs to the session writing T10~~ the unused `rating` import was never committed, the file's first commit does not import `rating`; done at `5952f94`                                                                                                                                                                                                              | ~~High~~     | ~~S~~  | ~~Bug~~           |
| ~~f19~~ | ~~Run `buildflow -s erraudit --format finding` and confirm the erraudit step reports 0~~ verdict: verified, `buildflow` exits 0 on `5e9771d` with no erraudit finding left (TODO_LIST.md T03, the run of 2026-12-23)                                                                                                                                                                                                      | ~~High~~     | ~~S~~  | ~~Quality~~       |
| ~~f20~~ | ~~Harvest this section into `TODO_LIST.md` (the docs gates turn red on an unharvested status report)~~ harvested on 2026-12-08 by the deduplication and the planning session; done at `42d085b`, `38dc8d0`                                                                                                                                                                                                                | ~~High~~     | ~~S~~  | ~~Documentation~~ |
| ~~f21~~ | ~~Final matrix on one clean tree: `go build`, `go vet ./...`, `go test ./... -race -count=1 -cover`, `go mod tidy -diff`, `golangci-lint run ./...`, `erraudit lint ./... --max` (exit 0), `nix flake check`, `dprint check`~~ verdict: verified, the final matrix on the tree of 2026-12-22 (`2c31749`, `f27badd`) is recorded in `docs/status/archived/2026-12-22_15-26_data-model-and-code-quality-closeout-status.md` | ~~High~~     | ~~M~~  | ~~Quality~~       |
| ~~f22~~ | ~~`erraudit lint ./... --max` must exit 0: today 98 findings~~ `erraudit lint ./... --max` exits 0 since 2026-12-08 at 13:26; done at `0c1b154`, `f3aeb77`, `14a5150`, `97340ac`, `d8d6174`, `9094363`, `4ceb145`, `39774cb`, `56e641f`, `56a47db`, `7d47650`                                                                                                                                                             | ~~High~~     | ~~M~~  | ~~Quality~~       |
| ~~f23~~ | ~~Owner: decide on What/Why/Fix templates for go-rating codes (question g1)~~ verdict: decided against for now by ADR 0004 and parked in `ROADMAP.md`, theme 4                                                                                                                                                                                                                                                            | ~~Medium~~   | ~~S~~  | ~~Decision~~      |
| ~~f24~~ | ~~Owner: confirm Orchestration for `ErrSkillType` and `ErrResultCount` (question g2)~~ verdict: decided by ADR 0004, Families item 2: both stay Orchestration, written at `057e1e9`; the owner answered question g2 nowhere explicitly                                                                                                                                                                                    | ~~Medium~~   | ~~S~~  | ~~Decision~~      |
| ~~f25~~ | ~~If structured context is wanted: let `errorcontext.Of` also record the detail as an `ErrorContext` entry, or add a keyed variant~~ verdict: decided against for now by ADR 0004 and parked in `ROADMAP.md`, theme 4                                                                                                                                                                                                     | ~~Medium~~   | ~~M~~  | ~~Feature~~       |
| ~~f26~~ | ~~Runnable example in `rating/example_test.go` that shows `errors.Is` and `errorfamily.Code(err)`; the README copies its code~~ done at `070510c`, `c29cf11`                                                                                                                                                                                                                                                              | ~~Medium~~   | ~~S~~  | ~~Documentation~~ |
| ~~f27~~ | ~~Package doc of `rating`: one sentence on the error contract (coded, Rejection unless a system broke the contract)~~ done at `070510c`                                                                                                                                                                                                                                                                                   | ~~Medium~~   | ~~S~~  | ~~Documentation~~ |
| ~~f28~~ | ~~Decide between the three inline `//nolint:wrapcheck` directives and one config-level ignore for the module's own packages; then remove the loser~~ done at `298c262`, `ecd2d38`                                                                                                                                                                                                                                         | ~~Low~~      | ~~S~~  | ~~Cleanup~~       |
| ~~f29~~ | ~~Review the `.WithCause(` entry in `wrapcheck.ignore-sigs`: it matches any method of that name, not only go-error-family's; narrow it if the linter allows~~ verdict: reviewed on 2026-12-24, the entry is redundant (wrapcheck alone reports 0 issues without it) but it still stands in `.golangci.yml` and no TODO row owns its removal                                                                               | ~~Low~~      | ~~S~~  | ~~Cleanup~~       |
| ~~f30~~ | ~~`ratingtest` negative controls still use `fmt.Errorf("%w")` in test files; optional switch to `errorcontext.Of` for one style~~ verdict: not needed anymore, optional: ADR 0004 bans the standard library constructors in production code only, and the four `%w` wraps of `ratingtest/conformance_test.go` are test code                                                                                               | ~~Low~~      | ~~S~~  | ~~Cleanup~~       |
| ~~f31~~ | ~~`T12` of the finishing plan (normalize error contexts) is absorbed by this migration for migrated packages; close it after f6 with a note~~ T12 left `TODO_LIST.md`; done at `8d41013`                                                                                                                                                                                                                                  | ~~Medium~~   | ~~S~~  | ~~Documentation~~ |
| ~~f32~~ | ~~Add a test that no sentinel message starts with its package name and that every code does~~ `errcontract.Assert` fails a message without its code prefix and a code without its package; done at `ccc45ad`                                                                                                                                                                                                              | ~~Low~~      | ~~S~~  | ~~Quality~~       |
| ~~f33~~ | ~~Update the `go-error-modernization` skill in the SKILLS repository: `--max` is a boolean shorthand on 9e68236 and the constructor findings are reported under `lint`~~ verdict: TODO_LIST.md T67, the note for the SKILLS repository                                                                                                                                                                                    | ~~Medium~~   | ~~S~~  | ~~Tooling~~       |
| ~~f34~~ | ~~erraudit: give the CLI `--max` the premise scoping BuildFlow has (BuildFlow issue 126), so a module requiring neither library is not told it enforces go-error-family; file after source-level verification~~ verdict: TODO_LIST.md T67, the note for the erraudit repository                                                                                                                                           | ~~Low~~      | ~~M~~  | ~~Tooling~~       |
| ~~f35~~ | ~~Fleet `.golangci.yml` template: ship `gci.sections` with the local prefix so `gci` and `goimports` agree from the first dependency~~ verdict: TODO_LIST.md T67, the note for the fleet template in crush-config                                                                                                                                                                                                         | ~~Medium~~   | ~~S~~  | ~~Tooling~~       |
| ~~f36~~ | ~~go-error-family: propose a wrap whose `Error()` does not repeat the cause's `[family:code]` prefix, or document the repetition as intended~~ verdict: TODO_LIST.md T67, the note for go-error-family                                                                                                                                                                                                                    | ~~Low~~      | ~~M~~  | ~~Tooling~~       |
| ~~f37~~ | ~~`AGENTS.md`: a gotcha on parallel sessions and the auto-commit daemon (mid-edit files break other sessions' verification; evidence under `$HOME/.cache`, not `/tmp`)~~ done at `5952f94`, `e10004a`, `96630ef`                                                                                                                                                                                                          | ~~Medium~~   | ~~S~~  | ~~Documentation~~ |
| ~~f38~~ | ~~`README.md` is still the template stub ("A Go project", `go get github.com/username/go-rating`, `just build`); belongs to the docs session~~ verdict: not needed anymore, the stub left `README.md` in `b27d0e4` on 2026-12-07 at 04:19, before this report                                                                                                                                                             | ~~Medium~~   | ~~M~~  | ~~Documentation~~ |
| ~~f39~~ | ~~Dependabot: confirm the weekly `gomod` entry picks up `go-error-family` once the repository has a remote~~ verdict: open and unowned, the dependency graph of GitHub lists `go-error-family` (read on 2026-12-24) and Dependabot opened no pull request, but no weekly check is on record and no TODO row owns it                                                                                                       | ~~Low~~      | ~~S~~  | ~~Quality~~       |
| ~~f40~~ | ~~CI: `go mod download` and `govulncheck` now have a dependency to fetch and scan; verify on the first CI run~~ verdict: verified, CI run `51379804917` passed on `2ee0df5` with the dependency fetched and scanned (FEATURES.md, the CI row)                                                                                                                                                                             | ~~Low~~      | ~~S~~  | ~~Quality~~       |
| ~~f41~~ | ~~Optional: benchmark an error path (`errorfamily.New` reads the clock and allocates a map per error) to confirm the cost is irrelevant for a rejection path~~ the numbers are in ADR 0004; done at `057e1e9`, `ac5c866`                                                                                                                                                                                                  | ~~Low~~      | ~~S~~  | ~~Quality~~       |
| ~~f42~~ | ~~Optional: `erraudit tree ./... --max` once after f6, to read the resulting error hierarchy~~ verdict: not needed anymore, optional and never run: no report records an `erraudit tree` run                                                                                                                                                                                                                              | ~~Low~~      | ~~S~~  | ~~Quality~~       |
| ~~f43~~ | ~~Restart the Go language server: its diagnostics for `internal/errorcontext` are stale (they still show two warnings that `golangci-lint` no longer reports)~~ verdict: not needed anymore, the language server of that session is gone                                                                                                                                                                                  | ~~Low~~      | ~~S~~  | ~~Cleanup~~       |
| ~~f44~~ | ~~After f21: re-run the full `buildflow` gate and baseline what remains, as T03 asks~~ verdict: TODO_LIST.md T03, the gate ran on 2026-12-23 and what remains is owner-gated                                                                                                                                                                                                                                              | ~~Medium~~   | ~~M~~  | ~~Quality~~       |
| ~~f45~~ | ~~Sync the other two sessions: they are rewriting `AGENTS.md`, `STACK.md`, `CONTRIBUTING.md`, `ROADMAP.md`, `CHANGELOG.md` and `docs/DOMAIN_LANGUAGE.md` right now and keep the zero-dependency wording~~ verdict: not needed anymore, the other sessions ended and the zero-dependency wording left with the commits of c6                                                                                               | ~~Critical~~ | ~~S~~  | ~~Documentation~~ |

## g) Questions this session cannot answer itself

1. **Message templates.** Should go-rating ship What/Why/Fix templates for its codes, the
   way `httputil` offers them behind an opt-in `RegisterErrorClassifications()`, or are
   templates strictly the application's job? Tried: read the go-error-family README
   (template resolution, `HTTPHandler` never prints `err.Error()`), `httputil/errors.go`
   (registers templates in an opt-in function) and `go-cqrs-lite/search` (registers none).
   The fleet is inconsistent, so it is a product decision.
2. **Family of the two programmer-error sentinels.** This session classified
   `rating.ErrSkillType` and `rating.ErrResultCount` as `Orchestration` (a bug in the using
   program or in a `System` implementation) and every other sentinel as `Rejection`.
   erraudit's blanket suggestion says `Rejection` for all. The difference is visible to
   consumers: Orchestration maps to HTTP 500 and "report the bug", Rejection to 400 and
   "check your input". Is Orchestration wanted?
3. **Coordination with the other sessions.** Two other sessions (`a7527dfb`, `330ac33b`)
   are editing the same packages and the same documents while this one migrates errors.
   Should this session continue through all six remaining packages now, wait until they
   finish, or should they be told to stay off Go files? Tried: `agent_status` (no
   subagents), the repository's session database (no parent links between the three
   sessions), the process list (three `crush` processes with this repository as working
   directory). There is no tool to see or message them.
