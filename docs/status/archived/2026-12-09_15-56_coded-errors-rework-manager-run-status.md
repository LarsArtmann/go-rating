# Status: the coded errors rework, run as a manager session, 2026-12-09 15:56

> **Live remainder:** none open in the tree as of 2026-12-28: every table row outside its facts tables carries a strike or a verdict and the strict check passes; the catalogue program stays under the cache directory by the ruling of 2026-12-26 (its decision row 5).

> **Scope.** Written 2026-12-09 at 15:56 CET. It covers this session only: the
> run that began at about 14:10 CET with the owner's instruction to get the
> rework of the error messages done, as a manager that hands one item to each
> worker. The report of 12:37, `2026-12-09_12-37_coded-errors-message-rework-status.md`,
> stands for everything before it and is not repeated here; its open items are
> mapped to this report in section h.
>
> **Tree at report time.** HEAD is `8a39d8a`. Three files were changed and not
> yet committed: `davidson/davidson.go`, `rating/table.go` and the new
> `rating/table_teams.go`. They are the finished work of two workers. The
> auto-commit daemon swept them at 15:57:10, while this report was written:
> `7eec87e` holds `davidson/davidson.go`, `daf5fe9` adds `rating/table_teams.go`
> and `cb2cd79` cuts `rating/table.go`. **`daf5fe9` alone does not compile**,
> because it declares the five moved names twice; `cb2cd79` and every later
> commit do. At 16:06 another session had `trueskill/match.go` and
> `trueskill/schedule.go` changed and uncommitted.
>
> **Verified at report time** (Go 1.27.4, on the tree just named):
>
> - 15:47 CET, `go build ./...` and `go vet ./...`: no output, exit 0.
>   `go test ./... -count=1 -cover`: **exit 0, all sixteen packages**. The file
>   is `~/.cache/go-rating/error-migration/manager/report-test.txt`.
> - 15:42 CET, the same three commands on the same tree: **exit 1**. Thirteen
>   packages did not build, because a worker stood between the two steps of
>   splitting `rating/table.go` (d1).
> - 14:44 CET, after the first four workers had started: `go test ./... -count=1 -cover`
>   exit 0, all sixteen packages. The file is `manager/go-test-1.txt` in the same
>   directory.
> - 15:53 CET, `go run .` of the catalogue program outside the repository: exit 0,
>   229 lines, the file is
>   `~/.cache/go-rating/error-migration/catalogue/catalogue-2026-12-09-1550.txt`.
>   Against its run of 12:50, seventeen message lines changed, each as planned;
>   they are in the table below, which folds the lines that repeat under a
>   second probe name. The seven panics it reports are the ones the third
>   decision keeps.
> - 15:10 CET, a probe program of the zero value of each system, run outside
>   the repository: `catalogue/zero/main.go`, output `catalogue/zero.txt` (n4).
> - All sixteen workers reported, each with the verification command of its
>   item at exit 0. The last, the split of `rating/table.go`, reported at 16:06:
>   `gofmt -l rating/`, `go vet ./rating/` and `go test ./rating/ -count=1` clean;
>   `rating/table.go` 244 lines, `rating/table_teams.go` 84 lines.
> - `internal/errorcontext`: `go test -coverprofile` at 14:45 showed `NilOption`
>   at 0 percent before its test; the package is at 100.0 percent since.
>
> **NOT verified here:**
>
> - `golangci-lint`, `erraudit lint ./... --max`, `go test ./... -race`, gofmt,
>   goimports, gofumpt, golines, `go mod tidy -diff`, `dprint check`,
>   `nix flake check`, the BuildFlow gate and the docs gates: none ran on this
>   tree. The editor's linter reports warnings in `internal/errcontract/contract.go`
>   (varnamelen three times, wsl_v5 once) and in `internal/errorcontext/errorcontext.go`
>   (wrapcheck at `.WithCause`, goimports at the import block). I did not check
>   whether `golangci-lint` agrees.
> - The error paths the catalogue does not reach: the Glicko-2 volatility that
>   does not converge, the TrueSkill floating point underflow, the OpenSkill
>   overflow from realistic skills, a Bradley-Terry competitor that never loses,
>   a Davidson dataset that is not connected, the no-convergence of Plackett-Luce
>   and Davidson.
> - Three files another session committed at 15:37 in `8a39d8a`: a rework of
>   `trueskill/match.go`, `trueskill/schedule.go` and `trueskill/trueskill.go`
>   with 138 insertions and 166 deletions. They hold error statements of this
>   task. I did not read the diff.
> - What one error costs after the rework. Not benchmarked (e5).

## What this session was asked, and what it did

The owner asked to get the rework done, read, understood, researched, reflected,
broken into steps, executed and verified one at a time, and to act as the
manager, not a worker: dispatch on Z.ai only, `glm-5.3-flash` or GLM-5.4 for hard
tasks, one item per prompt (a single file or a single test, the exact
verification command, a five-line report), at most four workers at once.

### Decisions

The report of 12:37 put three questions to the owner. The standing ruling of
this task is to decide open questions itself, so I decided before the first
dispatch. The owner's "get this all done" came after that report; I read it as
accepting the first decision. Each one can be overruled with one word.

| #     | Question of 12:37                                                                                                                                                                                                         | Decision                                                                                                                                                                                                                                                                                   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| ~~1~~ | ~~Keep the flat error, a reversal of ADR-0004 (g1)~~ done — ADR-0004 states the flat statement as the decision and AGENTS.md carries the rule                                                                             | ~~Kept. A statement prints its code once and keeps no chain; `errors.Is` finds the sentinel by code and family. ADR-0004 must be rewritten to say so (c5).~~                                                                                                                               |
| ~~2~~ | ~~Is the wording of a message a contract? (g2, c7)~~ done — the ten errors_test.go tables pin one errcontract.Path per error message (FEATURES.md)                                                                        | ~~Codes, families and `errors.Is` are the contract. The wording is pinned in tests only: every public package gets a `messages_test.go` with one row per error path, the sentinel it matches and its exact message, so that a change of wording is a deliberate edit of that table (c1).~~ |
| ~~3~~ | ~~Nil and zero values (g3, d6)~~ done — the type docs of elo, glicko, glicko2, trueskill and openskill name the zero value; no sentinel was added                                                                         | ~~Documented, no new sentinel. A nil system, a nil or zero-value Dataset and the zero value of a system are faults of the calling program. The docs say so in five places (a4, a10, a12, a13, a14) and must say so in six more (b2).~~                                                     |
| ~~4~~ | ~~A guard that `errorcontext.Of` never gets an `err` (c8)~~ done — internal/errcontract/source_calls_test.go rejects Of and NilOption naming err                                                                          | ~~Yes, as a scan of the sources in `internal/errcontract`, with negative controls (c3).~~                                                                                                                                                                                                  |
| ~~5~~ | ~~The catalogue program in a cache directory (e9)~~ done — ruled 2026-12-26: the catalogue program stays under the cache directory, untracked, until the owner trashes it (ROADMAP.md, Open questions; the purge of T105) | ~~It stays outside the repository, because several of its probes are wrong (n3). The message tables replace it there; then it is trashed.~~                                                                                                                                                |

### The messages that changed, executed at 15:53

The left column is the message of 12:50, the right one the message of 15:53,
both printed by the catalogue program. The code prefix is the same on both
sides and is left out.

<!-- check-rows:ledger -->

| Path                          | Before                                                                               | After                                                                                                 |
| ----------------------------- | ------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------- |
| `rating.result_count`         | the system returned 1 skill, but the match has 2 skills                              | the system returned 1 skill, but the match has 2 sides                                                |
| `glicko2 initial`             | the initial deviation is 0 and the initial volatility is 0.06, they must be positive | the initial deviation is 0, it must be positive                                                       |
| `glicko2 volatility`          | the initial deviation is 200 and the initial volatility is -1, they must be positive | the initial volatility is -1, it must be positive                                                     |
| `openskill model`             | model 9, it must be one of the five Model constants                                  | model is 9, it must be one of the five Model constants                                                |
| `openskill sigma`             | team 0 member 0                                                                      | team 0 member 0: sigma is -1, it must be positive                                                     |
| `openskill nan`               | team 0 member 0                                                                      | team 0 member 0: mu is NaN and sigma is 25, they must be finite                                       |
| `openskill overflow`          | team 0 member 0 came out as mu NaN and sigma NaN                                     | team 0 member 0 came out as mu NaN and sigma NaN, but mu must be finite and sigma finite and positive |
| `bradleyterry no finite`      | competitor ada                                                                       | competitor ada never loses, but every competitor needs at least one win and one loss                  |
| `plackettluce one competitor` | got 1 competitors                                                                    | the ranking has 1 competitor, it needs at least two                                                   |
| `plackettluce twice`          | ada appears twice                                                                    | competitor ada appears twice in the ranking, but every competitor may appear once                     |
| `plackettluce never first`    | competitor bob                                                                       | competitor bob is never first in a ranking, but every competitor needs to be first in one             |
| `davidson no finite`          | competitor bob                                                                       | competitor bob never wins or ties, but every competitor needs a win or tie and a loss or tie          |
| `davidson tie`                | tie parameter is -1, it must not be negative or non-finite                           | tie parameter is -1, it must be finite and not negative                                               |
| `whr nil option`              | a nil pointer panic                                                                  | option 1 is nil, it must be one of the option functions of the package                                |
| `openskill nil option`        | a nil pointer panic                                                                  | option 1 is nil, it must be one of the option functions of the package                                |

The diff of the two outputs holds seventeen changed message lines; the table
folds the lines that repeat under a second probe name.

### What I noticed

- **n1. Another session edits this tree at the same time.** At 14:23:54 it
  committed the first three items of the 12:37 list (`f33de5e`, `8007cda`)
  before my workers reached them. It harvested its own report into `TODO_LIST.md`
  (`6e8ff3a`). At 15:27 it committed `docs/DOMAIN_LANGUAGE.md` (`7841321`),
  `CHANGELOG.md` (`f7295f1`) and `FEATURES.md` with `TODO_LIST.md` (`263ebd6`),
  and at 15:37 the three TrueSkill files of `8a39d8a`. Four of the documents this
  task still has to write are being written by someone else.
- **n2. A negative `openskill.Model` cannot exist.** `Model` is a `uint8`, and
  `New` already rejects every value above `ThurstoneMostellerPartial`. Item e8 of
  the 12:37 report and its "NOT verified" bullet about a negative model are
  moot.
- **n3. The catalogue has wrong probes.** The two probes named "empty team"
  never pass an empty team, although TrueSkill and OpenSkill both reject one;
  the probes named "trueskill partial weight", "trueskill nan weight" and
  "trueskill weight count" all hit the rank count; "plackettluce never loses"
  and "plackettluce no convergence" hit `never_first` first. Its lines are
  evidence only where the probe reaches what its name says.
- **n4. A zero-value system computes with settings that are all zero.**
  Executed: a zero-value `trueskill.TrueSkill` returns ratings from `Rate` and
  `[0.5 0.5]` from `ExpectedScore` with no error; a zero-value `glicko.Glicko`
  and `glicko2.Glicko2` return ratings from `RatePeriod` with no error; a
  zero-value `openskill.OpenSkill` panics in `Rate` and returns `[0.5 0.5]` from
  `ExpectedScore`. No system validates its own settings after `New`.
- **n5. `withMessage` copies four times what a sentinel never carries.** Read in
  the source of go-error-family v0.12.0: every `With` method clones the error
  and its context map. The sentinels of this library have no cause, no context,
  exit code 0 and HTTP status 0, so the four clones of `withMessage` carry
  nothing and cost eight allocations. Not measured.
- **n6. Coverage fell where this session added branches.** `bradleyterry`
  96.5 to 95.3 percent (the "never loses" branch has no test), `openskill` 92.4
  to 92.1 (nil option, empty team, overflow), `whr` 98.1 to 97.6 (nil option).
- **n7. The catalogue at 15:53 reports seven panics left**, all kept by the
  third decision: `Add`, `AddRanking` and `AddGame` on a nil Dataset, `Erase(nil)`,
  `Pairwise(nil)`, `NewTable(nil)` and the zero value of `openskill.OpenSkill`
  in `Rate`.

## What I forgot, and what I could have done better

- **I did not look for the work of another session before I dispatched.** Three
  of my first four workers found their item done and stopped. The fourth
  replaced the other session's version of the `familyError` comment with mine,
  a functionally identical change (`4cc2ee1`). The rule e6 of the 12:37 report
  asked for exists for this case, and I broke it in a milder form within an hour.
- **I let a worker edit two files of one package in a tree that others build
  on.** For about five minutes the module did not build (d1). A split is one
  item that cannot be green in the middle, and I gave no order of steps and no
  instruction to verify at once.
- **I ran no gate again.** Build, vet and tests ran three times; lint, race,
  formatters, erraudit and the flake did not run at all, and ADR-0004 still says
  the opposite of the code, as it has since 2026-12-08.
- **I added branches without tests.** The nil-option guard, the never-loses
  branches, the empty-team and the overflow statements are committed without a
  test that reaches them (n6). The message tables were meant to cover them and
  are not written.
- **I verified messages late.** The workers verified with tests that do not
  print messages; the seventeen new lines were first seen at 15:53, more than
  an hour after the first of them was committed.
- **I spent context on reading that changed no decision.** The session database
  under `/mnt/hot/crush/go-rating` holds nineteen sessions, none of them this
  one: a dead end. The source of go-error-family did change a decision (n5).
- **The session was interrupted at about half of the list.** The code side of
  the rework is done; its tests, its guards and all of its documents are not.

## a) FULLY DONE

| #       | What was done                                                                                                                                                                                                                                                | Evidence                                                                                                           |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| ~~a1~~  | ~~`familyError` accepts only an error that is itself the `Error` of go-error-family: a type assertion with a written `nolint:errorlint` reason and a comment on why `errors.Is` is wrong there. The package's tests are green~~ done at `f33de5e`, `4cc2ee1` | ~~`internal/errorcontext/errorcontext.go`; `f33de5e` (the other session's version), `4cc2ee1` (this wording)~~     |
| ~~a2~~  | ~~The three stale expectations are updated: `Example_errors`, `TestCheckSides`, `TestNoConvergence`~~ done at `f33de5e`, `8007cda`                                                                                                                           | ~~`rating/example_test.go`, `internal/duel/duel_test.go`, `internal/fit/fit_test.go`; `f33de5e`, `8007cda`~~       |
| ~~a3~~  | ~~`openskill/validate.go`: the skill error says where with `In`; the overflow and the empty-team statements name the requirement~~ done at `be07d0c`                                                                                                         | ~~`openskill/validate.go`; `be07d0c`; catalogue lines `openskill *`~~                                              |
| ~~a4~~  | ~~`openskill/openskill.go`: a nil option returns the coded error; the model statement has its verb; the docs of `New`, `ErrInvalidOption` and the type name the nil option and the zero value~~ done at `2e56289`                                            | ~~`openskill/openskill.go`; `2e56289`; catalogue lines `openskill model`, `openskill nil option`~~                 |
| ~~a5~~  | ~~`whr/whr.go`: a nil option returns the coded error; an option's error is passed on, not rebuilt; the docs of `Fit` and `ErrInvalidOption` name the nil option~~ done at `6e75fca`                                                                          | ~~`whr/whr.go`; `6e75fca`; catalogue line `whr nil option`~~                                                       |
| ~~a6~~  | ~~`bradleyterry/fit.go`: a competitor that never wins and one that never loses each get a statement~~ done at `fbb9a5f`                                                                                                                                      | ~~`bradleyterry/fit.go`; `fbb9a5f`; catalogue line `bradleyterry no finite`~~                                      |
| ~~a7~~  | ~~`plackettluce/fit.go`: never first and never below first each get a statement~~ done at `8bdb79b`                                                                                                                                                          | ~~`plackettluce/fit.go`; `8bdb79b`; catalogue line `plackettluce never first`~~                                    |
| ~~a8~~  | ~~`plackettluce/plackettluce.go`: the two ranking statements with the right plural; the docs of `ErrInvalidOption` and `NewDataset`~~ done at `7acb837`                                                                                                      | ~~`plackettluce/plackettluce.go`; `7acb837`; catalogue lines `plackettluce one competitor`, `plackettluce twice`~~ |
| ~~a9~~  | ~~`davidson/fit.go`: a competitor that never wins or ties and one that never loses or ties each get a statement~~ done at `6568c5c`                                                                                                                          | ~~`davidson/fit.go`; `6568c5c`; catalogue line `davidson no finite`~~                                              |
| ~~a10~~ | ~~`glicko2/glicko2.go`: the initial deviation and the initial volatility each get their own statement; the type doc names the zero value~~ done at `bf817b2`                                                                                                 | ~~`glicko2/glicko2.go`; `bf817b2`; catalogue lines `glicko2 initial`, `glicko2 volatility`~~                       |
| ~~a11~~ | ~~`internal/errorcontext`: `TestNilOption`; the package is at 100.0 percent~~ done at `b515351`                                                                                                                                                              | ~~`internal/errorcontext/errorcontext_test.go`; `b515351`~~                                                        |
| ~~a12~~ | ~~`davidson/davidson.go`: the docs of `ErrInvalidOption`, `Fit` and `NewDataset`; the tie parameter statement reads like every other one~~ done at `7eec87e`                                                                                                 | ~~`davidson/davidson.go`; `7eec87e`; catalogue line `davidson tie`~~                                               |
| ~~a13~~ | ~~`bradleyterry/bradleyterry.go`: the docs of `ErrInvalidOption` and `NewDataset`~~ done at `018fc26`                                                                                                                                                        | ~~`bradleyterry/bradleyterry.go`; `018fc26`~~                                                                      |
| ~~a14~~ | ~~`rating/table.go` is split into `table.go` (244 lines) and `table_teams.go` (84 lines), which puts it under the line budget again; the result-count statement says sides; `NewTable` names the nil system~~ done at `daf5fe9`, `cb2cd79`                   | ~~`rating/table.go`, `rating/table_teams.go`; `daf5fe9`, `cb2cd79`; catalogue line `rating.result_count`~~         |
| ~~a15~~ | ~~Build, vet and tests are green on the whole module at 15:47~~ done — the recorded run ends GO_TEST_EXIT 0 with all sixteen packages ok (report-test.txt of 15:47)                                                                                          | ~~section Scope~~                                                                                                  |

The split worker uses GLM-5.4; the other fifteen use `glm-5.3-flash` on Z.ai.

## b) PARTIALLY DONE

| #      | What is half done                                                                                                                                                                                                                                                                                                                                     | What is missing                                                                                               |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| ~~b1~~ | ~~The nil-option guard is in all nine functions that take options (`elo.New`, `glicko.New`, `glicko2.New`, `trueskill.New`, `openskill.New`, `fit.Configure` for the three batch models, `whr.Fit`)~~ done — the errors_test.go tables of the nine option packages pin the nil-option message                                                         | ~~A test in each package that passes a nil option; only `errorcontext.NilOption` itself has one (f2 to f11)~~ |
| ~~b2~~ | ~~The nil and zero values are documented for `openskill.OpenSkill`, `glicko2.Glicko2`, the three batch `NewDataset` and `NewTable`~~ done — the docs name the nil and zero values in rating/erase.go, whr/dataset.go and the type docs of elo, glicko and trueskill                                                                                   | ~~`elo.Elo`, `glicko.Glicko`, `trueskill.TrueSkill`; `Pairwise`, `Erase`; `whr.NewDataset` (f15 to f20)~~     |
| ~~b3~~ | ~~The doc of `Fit` names the nil option in davidson~~ done — the Fit docs of bradleyterry and plackettluce name the nil option                                                                                                                                                                                                                        | ~~the same sentence in `bradleyterry/fit.go` and `plackettluce/fit.go` (f21, f22)~~                           |
| ~~b4~~ | ~~The messages of the changed paths are reviewed once, on the catalogue output of 15:53~~ done — the tables pin the unreached paths: glicko2 no convergence, trueskill zero deviation, davidson not connected                                                                                                                                         | ~~a second reading after the message tables exist; the unreached paths (c1)~~                                 |
| ~~b5~~ | ~~The design of the error contract extension is fixed: `violations(pkg, of, in, want...)` with the two helpers handed in, a rule per helper, negative controls through broken stand-ins, and a scan of every call that builds an error~~ done — contract.go carries the rules with the handed-in helpers and contract_test.go passes broken stand-ins | ~~the three files (f12 to f14)~~                                                                              |
| ~~b6~~ | ~~The tree is green and under the line budget~~ done — FEATURES.md records every gate green at `5e9771d` on 2026-12-23                                                                                                                                                                                                                                | ~~every other gate (c6)~~                                                                                     |

## c) NOT STARTED

| #      | What is not started                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| ~~c1~~ | ~~Message tables: a `messages_test.go` in each of the ten public packages, `rating`, `elo`, `glicko`, `glicko2`, `trueskill`, `openskill`, `bradleyterry`, `plackettluce`, `davidson` and `whr`; one row per error path with the sentinel and the exact message. They cover the branches of n6 and the nil option of every package~~ done — the ten public packages carry errors_test.go tables with TestMessages (FEATURES.md)                                                                                                                                                                                                                                                                                                                                                                                    |
| ~~c2~~ | ~~`internal/errcontract/contract.go`: the rule that a statement prints its code once; the rule for `In`; the helpers handed in so that the test can pass broken ones~~ done — contract.go carries the plain-words rule, the code-once rule and the wrap rule, with the helpers handed in                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| ~~c3~~ | ~~`internal/errcontract/source_calls_test.go`: the first argument of `Of` and `NilOption` is never `err` and never a call; the first argument of `In` is never a sentinel; an error is built only in a sentinel declaration, in `internal/errorcontext`, or passed on; negative controls on snippets~~ done — source_calls_test.go carries the scan and source_controls_test.go the negative controls (FEATURES.md)                                                                                                                                                                                                                                                                                                                                                                                                |
| ~~c4~~ | ~~`withMessage` copies only what the error carries, with a test that a rich error keeps its cause, context, exit code and HTTP status; the benchmark; the numbers of ADR-0004~~ done — withMessage copies cause, context, exit code and HTTP status only when carried; the test and the benchmarks exist; ADR-0004 records the numbers                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| ~~c5~~ | ~~The documents: ADR-0004; `AGENTS.md`; `CONTRIBUTING.md`; `docs/DOMAIN_LANGUAGE.md`; `README.md` (line 12 still says the standard library only; no `### Errors` section); `FEATURES.md`; `CHANGELOG.md`; `TODO_LIST.md`; the annotation of the report of 2026-12-07. `FEATURES.md` line 34 and `docs/DOMAIN_LANGUAGE.md` lines 62 to 65 still name `rating/table.go` as the home of `RecordTeams` and of its errors, which moved to `rating/table_teams.go` and `rating/errors.go`~~ done — at `f9ac232`: ADR 0004 states the design that is in the code, the glossary has the rows `Error place` and `Nil option` and names `rating/table_teams.go` and `rating/errors.go` as the home of `RecordTeams` and of its errors, `README.md` and `FEATURES.md` say the same, and the report of 2026-12-07 is annotated |
| ~~c6~~ | ~~The gates: gofmt, goimports, gofumpt, golines; `go test ./... -race`; `golangci-lint run ./...`; `erraudit lint ./... --max`; `go mod tidy -diff`; `nix flake check --no-write-lock-file`; `dprint check`; the BuildFlow gate; `docs-gates freshness . --audit-all`; the stack drift check~~ done — FEATURES.md records every gate of the list green at `5e9771d` on 2026-12-23                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| ~~c7~~ | ~~The diff of `8a39d8a` and `7eec87e`, another session's rework of three TrueSkill files, read against the statements of this task~~ done — trueskill/errors_test.go pins the statements of the three reworked files since `7189afb`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |

## d) TOTALLY FUCKED UP

- **d1. The module did not build for about five minutes, by this session.**
  Measured at 15:42: `go build ./...` exit 1 with five declarations twice
  (`RecordTeams`, `flatten`, `nestRecorded`, `resultCountError`,
  `checkTeamResultCount`), and `go test ./...` exit 1 with thirteen lines
  `FAIL ... [build failed]`. The worker had written `rating/table_teams.go` and
  had not yet cut `rating/table.go`. Any session or gate that ran in that window
  saw a red tree that this session caused. The daemon then committed the first
  step on its own: `daf5fe9` adds the new file and `cb2cd79`, in the same sweep,
  cuts the old one. `daf5fe9` alone does not compile, so a bisect that lands on
  it sees a red tree caused by this session.
- **d2. Duplicate work with a parallel session.** Three dispatches were wasted;
  one worker overwrote the other session's text with equivalent text; the two
  sessions both change `TODO_LIST.md`, `FEATURES.md`, `CHANGELOG.md` and
  `docs/DOMAIN_LANGUAGE.md` without knowing of each other (n1).
- **d3. Branches without tests were committed**, and coverage fell in three
  packages (n6). A location-only statement in any of them would go unnoticed:
  the defect d1 of the 12:37 report, one size smaller.
- **d4. The gates did not run, and ADR-0004 still contradicts the code**, as in
  the 12:37 report. A green `go test ./...` is one gate of about twelve.

## e) WHAT WE SHOULD IMPROVE

| #       | Improve                                                                                                                                                                                                                                                                                                                                                                                            | Why                                                                                                         |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| ~~e1~~  | ~~One writer per repository, or one set of files per session, named before the first edit~~ done — the owner ruled a claim per package and one session per document on 2026-12-26 (ROADMAP.md Open questions) and AGENTS.md names the files in every prompt                                                                                                                                        | ~~n1, d2: two sessions changed one tree and the same documents within ten minutes~~                         |
| ~~e2~~  | ~~A worker that moves code between two files writes the new file and cuts the old one back to back, then runs the package test at once; a larger move works on a copy and lands in one step. The daemon commits file by file, so the step must compile after each file~~ done — the rule stands in AGENTS.md: keep the tree building between edits and land a change with its callers in one batch | ~~d1: a shared tree has no room for a step that is red in the middle~~                                      |
| ~~e3~~  | ~~The message tables (c1) before the next change of any wording~~ done — the tables exist and ADR-0004 makes a wording change an edit of the table                                                                                                                                                                                                                                                 | ~~they are the only thing that would catch a place passed to `Of`, and they bring the coverage of n6 back~~ |
| ~~e4~~  | ~~The scan of the sources (c3): errors are built in exactly two places, and `Of` never gets `err`~~ done — internal/errcontract/source_calls_test.go carries the scan                                                                                                                                                                                                                              | ~~the rules of the contract are what stops the old messages from coming back~~                              |
| ~~e5~~  | ~~`withMessage` copies only what is there; then benchmark~~ done — withMessage copies only what is carried and the benchmarks of internal/errorcontext exist                                                                                                                                                                                                                                       | ~~n5: eight allocations per error for nothing on every rejection path~~                                     |
| ~~e6~~  | ~~Decide once for all five systems whether a zero value is rejected or documented, then write it in every type doc (b2, f15 to f17)~~ done — documented: the type docs of the five systems name the zero value                                                                                                                                                                                     | ~~n4: today one panics, three compute with zeros, none says so~~                                            |
| ~~e7~~  | ~~A worker that changes a message prints it from an executed run and quotes it in its report~~ done — the message tables verify every wording from an executed run at test time                                                                                                                                                                                                                    | ~~the new lines were first seen an hour after the first of them was committed~~                             |
| ~~e8~~  | ~~Run the gates after every wave of four workers, not at the end~~ done — AGENTS.md says to keep the tree building between edits and to push between waves                                                                                                                                                                                                                                         | ~~d4: the same gap as in the 12:37 report, in a session that knew about it~~                                |
| ~~e9~~  | ~~Settle the warnings of the editor's linter in the two internal files against `golangci-lint`, or fix them~~ done — golangci-lint printed 0 issues on 2026-12-15 and on 2026-12-23 (FEATURES.md)                                                                                                                                                                                                  | ~~Scope: they are reported and not judged~~                                                                 |
| ~~e10~~ | ~~The next session starts at f1 with four workers and does not read the go-error-family source or the session database again~~ done — the next session ran and its report is docs/status/2026-12-11_01-15_coded-errors-message-tables-and-guards-status.md                                                                                                                                         | ~~this session used its context on both~~                                                                   |

## f) Next things, in execution order

1. ~~Confirm the split on the committed tree: `cb2cd79` and every later commit compile; `rating/table.go` is 244 lines; `go test ./rating/ -count=1` is green.~~ done — the split stands: rating/table.go is 293 lines and table_teams.go 104 today, both under the budget, and `cb2cd79` is in the history
2. ~~`rating/messages_test.go`: one row per error path of `rating`, `rating.Pairwise`, `rating.Erase` and `rating.Table`.~~ done at `a6b745b`
3. ~~`elo/messages_test.go`.~~ done at `7863cae`
4. ~~`glicko/messages_test.go`.~~ done at `449f839`, `d37533b`
5. ~~`glicko2/messages_test.go`, with the volatility that does not converge.~~ done at `40c95eb`
6. ~~`trueskill/messages_test.go`, with the floating point underflow, read against `8a39d8a` (c7).~~ done at `7189afb`
7. ~~`openskill/messages_test.go`, with the empty team and a realistic overflow.~~ done — the table of openskill/errors_test.go has the empty-team row and the overflow row, and openskill/overflow_test.go pins the realistic bound since 9fc9507
8. ~~`bradleyterry/messages_test.go`, with a competitor that never loses.~~ done at `737b0f8`
9. ~~`plackettluce/messages_test.go`, with the no-convergence.~~ done at `b1a769f`
10. ~~`davidson/messages_test.go`, with a dataset that is not connected and the no-convergence.~~ done at `a36108f`
11. ~~`whr/messages_test.go`.~~ done at `63deb0c`
12. ~~`internal/errcontract/contract.go`: the two new rules, the helpers handed in.~~ done at `ccc45ad`
13. ~~`internal/errcontract/contract_test.go`: a negative control for each new rule.~~ done at `088921e`
14. ~~`internal/errcontract/source_calls_test.go`: the scan and its negative controls.~~ done at `117ea43`
15. ~~`elo/elo.go`: the type doc names the zero value.~~ done at `d20e625`
16. ~~`glicko/glicko.go`: the same.~~ done at `511e824`
17. ~~`trueskill/trueskill.go`: the same.~~ done at `d20e625`
18. ~~`rating/pairwise.go`: `Pairwise` names the nil duel.~~ done at `d77947f`
19. ~~`rating/erase.go`: `Erase` names the nil system.~~ done at `9e6148d`
20. ~~`whr/dataset.go`: `NewDataset` names the zero value and the nil pointer.~~ done at `3e7a7c3`
21. ~~`bradleyterry/fit.go`: `Fit` names the nil option.~~ done at `6e0a472`
22. ~~`plackettluce/fit.go`: the same.~~ done at `6e0a472`
23. ~~`internal/errorcontext/errorcontext.go`: `withMessage` copies only what is there.~~ done at `fa9b18a`
24. ~~`internal/errorcontext/errorcontext_test.go`: a rich error keeps its cause, context, exit code and HTTP status through `Of` and `In`.~~ done at `6cff843`
25. ~~The benchmark of `Of` and `In`, run from outside the repository, three times.~~ done at `ac5c866`
26. ~~gofmt, goimports, gofumpt and golines on the tree; the line budget.~~ done — FEATURES.md records the format gate and the line budget green at `5e9771d` on 2026-12-23
27. ~~`go vet ./...` and `go test ./... -race -count=1`.~~ done — FEATURES.md records vet and the race run green at `5e9771d` on 2026-12-23
28. ~~`golangci-lint run ./... --timeout 30m`: 0 issues.~~ done — `golangci-lint run ./... --timeout 30m` printed `0 issues.` on 2026-12-15 (golangci-lint 2.16.0).
29. ~~`erraudit lint ./... --max`: exit 0.~~ done — `erraudit lint ./... --max` was clean on 2026-12-15.
30. ~~`go mod tidy -diff`: nothing.~~ done — `go mod tidy -diff` was clean on 2026-12-15.
31. ~~`nix flake check --no-write-lock-file`.~~ done — FEATURES.md records nix flake check green at `5e9771d`; T122 adds the other systems
32. ~~ADR-0004, rewritten to the flat error: statement and place as two rules, the nil-option rule, the message tables as the pin, the result line, the cost numbers of f25, and the nested wrap as the rejected alternative.~~ done — docs/adr/0004 states the statement and the place as rules, the nil-option rule, the pinned tables, the result line and the measured costs, with the alternatives table
33. ~~`AGENTS.md`: the error rule; the gotcha that `errors.Is` compares code and family; the printf note for `Of`, `In`, `NilOption` and `Count`; the rule for parallel sessions.~~ done — at `ac29bfb` and `ff81a1b`: the gotcha that `errors.Is` matches by code and family, the printf note for `Of` and `In`, and the rule for parallel sessions are in `AGENTS.md`
34. ~~`docs/DOMAIN_LANGUAGE.md`: the rows `Error statement` and `Error place`, a row for the nil option, after the other session's edit of `7841321`.~~ done — at `f9ac232`: the row `Error context` states that the call-site message replaces the generic one, and the rows `Error place` and `Nil option` exist
35. ~~`CONTRIBUTING.md`: the coded-error rule.~~ done at `83d434c`
36. ~~`README.md`: line 12; an `### Errors` section whose code equals `Example_errors`.~~ done — README.md line 12 names the one first-party dependency since `8d41013`, and the `### Errors` section stands since `c29cf11` with the call and the three output lines of `rating.Example_errors`
37. ~~`FEATURES.md`: the coded errors, the contract tests, the nil-option guard, the message tables, the coverage.~~ done — FEATURES.md lines 28, 73, 74, 75 and 114 carry the coded errors, the contract tests, the source scan, the message tables and the coverage
38. ~~`CHANGELOG.md`: the entries of `[Unreleased]`.~~ done at `caaf5ab`, `82d48d3`, `44e8603`
39. ~~`TODO_LIST.md`: the rows this task finished are removed; T61 is closed by the documentation of the zero values, or kept if question g2 goes the other way; T67 gets n5.~~ done — T61 is gone from TODO_LIST.md, the zero values are documented and T67 holds the wrap note
40. ~~This report and the report of 12:37 are annotated in place with `done at <hash>`.~~ done — this report carries a strike or a verdict on every item (2026-12-27)
41. ~~The report of 2026-12-07 is annotated in place.~~ done — both archived reports of 2026-12-07 22:40 and 22:42 are complete by `check-rows --strict` and `bare-rows` (2026-12-27)
42. ~~`dprint fmt` on the edited documents; `dprint check` on the tree.~~ done — `dprint check` prints nothing on the tree of 2026-12-22
43. ~~The catalogue program and its outputs are trashed.~~ won't implement — ruled 2026-12-26: the catalogue program stays under the cache directory, untracked, until the owner trashes it (`ROADMAP.md`, Open questions)
44. ~~The BuildFlow gate; what remains is triaged and named.~~ done — buildflow exits 0 with the findings gate green on 2026-12-23 (`5e9771d`, FEATURES.md) and the accepted rules carry their reasons in AGENTS.md
45. ~~`docs-gates freshness . --audit-all`.~~ done — `docs-gates freshness . --audit-all` exits 0 on 2026-12-21 after the final harvest
46. ~~The stack drift check: exit 0.~~ done — `stack-drift-check.sh` exits 0 on 2026-12-20: PASS, every first-party require of go.mod is declared in STACK.md (go-error-family in Chosen foundation)
47. ~~One final run of every gate on one tree, and the final report with the hashes.~~ done — on 2026-12-27 the gate chain ran on `3ecff4d` (the execution log of the plan, section 13.3), CI run 52033513048 on that commit is green with its nine fuzz jobs, and `v0.1.0` is an annotated tag on that commit

## g) Questions I cannot answer myself

1. ~~**Two sessions write this repository.** Another session committed fixes~~ done — answered in ROADMAP.md Open questions on 2026-12-26: a claim per package, one session per document
   ~~of my first three items at 14:23, four documents at 15:27 and a rework of~~
   ~~three TrueSkill files at 15:37. I cannot see that session or talk to it, and~~
   ~~section f changes files it may be changing. Which session continues this~~
   ~~task, and may the other one be told to keep out of the files of section f~~
   ~~until it is done?~~
2. ~~**A zero-value system computes with settings that are all zero** (n4). I~~ done — decided: documented; the type docs of the five systems name the zero value and no sentinel was added
   ~~decided to document it, in the type doc of every system (b2), because the~~
   ~~fix would validate the settings on every call to `Rate`. Do you want the~~
   ~~documentation, or a coded `ErrInvalidOption` from a zero-value system?~~

## h) The items of the report of 12:37, mapped

| Item of 12:37                                                                                                                                                                | State here                                                                                                                                     |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~d1~~                                                                                                                                                                       | ~~done: a3, a6, a7, a8, a9~~ done — the a rows carry verified hashes and the files exist                                                       |
| ~~d2~~                                                                                                                                                                       | ~~done: a4, a5~~ done — see a4 and a5                                                                                                          |
| ~~d3~~                                                                                                                                                                       | ~~done: a1~~ done — see a1                                                                                                                     |
| ~~d4~~                                                                                                                                                                       | ~~open: c5~~ done — ADR-0004 states the flat design and FEATURES.md records the gates green on 2026-12-23                                      |
| ~~d6~~                                                                                                                                                                       | ~~decided (row 3); half documented: b2~~ done — decided as row 3 says and the type docs carry it                                               |
| ~~b1, b2, b3~~                                                                                                                                                               | ~~done: a3 and a4, a5, a6 to a9~~ done at `be07d0c`, `2e56289`, `6e75fca`                                                                      |
| ~~b4, b5, b6~~                                                                                                                                                               | ~~done: a2, a2, a1~~ done at `f33de5e`, `8007cda`, `4cc2ee1`                                                                                   |
| ~~b7~~                                                                                                                                                                       | ~~open: c1~~ done — the ten tables exist (c1)                                                                                                  |
| ~~b8~~                                                                                                                                                                       | ~~open: c2, c3~~ done — see c2 and c3                                                                                                          |
| ~~b9~~                                                                                                                                                                       | ~~open: c5~~ done at `f9ac232`: ADR 0004 states the flat design with dated notes, and the glossary has the rows `Error place` and `Nil option` |
| ~~c1 to c6~~                                                                                                                                                                 | ~~open: c5~~ done at `f9ac232`: c5, b9, c6, f21 and f23 of the report of 12:37 carry their verdict                                             |
| ~~c7, c8~~                                                                                                                                                                   | ~~decided (rows 2 and 4); open: c1, c3~~ done (rows 2 and 4 stand; the tables and the scan exist)                                              |
| ~~c9~~                                                                                                                                                                       | ~~open: c4~~ done — see c4                                                                                                                     |
| ~~c10~~                                                                                                                                                                      | ~~open: c6~~ done — see c6                                                                                                                     |
| ~~e1, e2~~                                                                                                                                                                   | ~~done~~ done (verified against the struck rows of the report of 12:37)                                                                        |
| ~~e3~~                                                                                                                                                                       | ~~open: c2, c3~~ done — see c2 and c3                                                                                                          |
| ~~e4~~                                                                                                                                                                       | ~~decided (row 2)~~ done — row 2 stands                                                                                                        |
| ~~e5~~                                                                                                                                                                       | ~~kept as a rule; broken once (d2)~~ done — the rule stands in AGENTS.md                                                                       |
| ~~e6~~                                                                                                                                                                       | ~~kept; this report's e1~~ done — the rule stands in AGENTS.md and ROADMAP.md answers it                                                       |
| ~~e7~~                                                                                                                                                                       | ~~open: c4~~ done — see c4                                                                                                                     |
| ~~e8~~                                                                                                                                                                       | ~~moot: n2~~ **NOT-DO — moot: Model is a uint8 and New rejects every value above ThurstoneMostellerPartial (openskill/openskill.go).**         |
| ~~e9~~                                                                                                                                                                       | ~~decided (row 5)~~ done — decided as row 5 says; ROADMAP.md reconfirmed it on 2026-12-26                                                      |
| ~~e10, e11~~ done — closed without a filing: the five notes were checked at the heads of their repositories on 2026-12-27 and four were obsolete or false (the purge of T67) | ~~unchanged; T67 holds the notes~~                                                                                                             |
