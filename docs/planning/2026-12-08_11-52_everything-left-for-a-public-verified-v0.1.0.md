# go-rating: everything left for a public, verified v0.1.0

> **Status:** plan of record for finishing the library and its documents. Written
> 2026-12-08 11:52 CET and revised at 13:45 CET. The measurements are those of
> `8199728` (2026-12-07 23:47); the code manager changes the tree while this is
> written, so every count is measured again before its task starts (section 1).
> It supersedes the open items of the two plans of 2026-12-06; their contract and
> conventions still apply and are not repeated here.
>
> **Owner rulings this plan executes**, each with where it was given:
>
> - The GitHub repository `LarsArtmann/go-rating` is public, and `v0.1.0` is tagged only
>   after everything is done and
>   `buildflow --fix --build-mode=full --budget 15m --log-level warn --max-time 15m` prints
>   no error or warning line (header of the plan of 2026-12-06 08:27).
> - "Get this all done": work of other sessions is kept, declined BuildFlow rule families
>   are baselined with a written reason, and the daemon's commits are squashed before the
>   push (owner, 2026-12-07, recorded in the code manager's queue).
> - The errors move to `github.com/larsartmann/go-error-family`. "Zero dependencies is
>   just BS: all LarsArtmann/* dependencies are allowed" (owner, 2026-12-07, recorded in
>   `docs/status/archived/2026-12-07_22-40_coded-errors-migration-status.md`).
> - "Deduplicate it all": the duplication that stays is pinned in a committed baseline,
>   never left to prose (owner, 2026-12-07, recorded in
>   `docs/status/archived/2026-12-08_11-09_deduplication-run-status.md`).
> - Subagents run on Z.ai only, at most four at a time, one file per prompt; the manager
>   runs single commands itself (owner, 2026-12-07, to the docs session).
> - The repository never names the application it was seeded from.
>
> **Working mode.** Three sessions share the tree: `code` (the code manager, its queue is
> `~/.cache/go-rating/refs/manager-queue.md`), a deduplication session that wrote the
> report of 2026-12-08 11:09 and its 24 backlog rows, and `docs` (the docs-health
> session). Every task below names its owner. The docs session executes the `docs`
> tasks and nothing else; the `code`, `ship` and external tasks are listed so that the
> whole backlog sits in one place. A subagent prompt holds one file, the exact text or
> change, one verification command and a five-line report; no numbered lists in prompts.
> Two subagents never edit one file at the same time.
> **Evidence** lives under `~/.cache/go-rating/docs-health/`, never under `/tmp`, which
> is cleaned between sessions (the scratch directory of 2026-12-07 was lost that way).

## 1. Where we are (measured 2026-12-08 11:14 to 12:46 on `8199728` and later)

| Area                       | State                                                                                                                                                                                                                                                                                                     | Evidence                                                                           |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| Go gates                   | build, vet, `gofmt`, `go mod tidy -diff`, `go test -race`: green on all 15 packages on `8199728`; red at 12:46 on the moving tree (`whr/whr.go:15` imported `fmt` without using it, a mid-edit state of the code manager); build, vet and tidy green again at 13:26, the tests not re-run by this session | `x-gates.txt`, 11:19; `go build ./...`, `go vet ./...`, `go mod tidy -diff`, 13:26 |
| Coverage                   | 86.6% (`ratingtest`) to 100% (`internal/duel`, `internal/errorcontext`, `internal/fit`, `internal/mathx`)                                                                                                                                                                                                 | same                                                                               |
| golangci-lint              | `0 issues` on `8199728`                                                                                                                                                                                                                                                                                   | `x-lint.txt`; the dedup session's run of 11:16                                     |
| erraudit `--max`           | green at 13:26: exit 0, no finding; red on `8199728` with about 98 findings in 18 files; the code manager migrated the six packages (`trueskill`, `openskill`, `whr`, `plackettluce`, `bradleyterry`, `davidson`) between 11:58 and 13:15                                                                 | `erraudit-1325.txt`; coded-errors report 22:57; file times                         |
| Line budget                | no Go file at or over 300 lines (`ratingtest/conformance_test.go` is 293)                                                                                                                                                                                                                                 | 11:19                                                                              |
| Function budget            | 3 production functions and 54 test functions over 30 lines; the `funlen` linter allows 200                                                                                                                                                                                                                | dedup report, snapshot and d10                                                     |
| Benchmarks                 | none; the deduplication put an indirect call on the hot paths of `openskill` and `internal/fit`                                                                                                                                                                                                           | `rg 'func Benchmark'`, 12:40; dedup report c3                                      |
| CI workflow                | golangci-lint `v2.15.0` (equal to the local binary); a fuzz job of 45 s per target; never executed, no remote                                                                                                                                                                                             | `.github/workflows/ci.yml`                                                         |
| Nix flake                  | all seven checks (`format`, `build`, `test`, `test-race`, `vet`, `lint`, `line-budget`) are built and valid on `8199728`, after the dependency entered `go.mod`                                                                                                                                           | `nix build .#checks.x86_64-linux.<name>` for each, exit 0, 11:42                   |
| `nix flake check`          | prints "all checks passed" after "running 0 flake checks": on Nix 2.35.6 it evaluates and builds nothing                                                                                                                                                                                                  | `x-nix.txt`, 11:27                                                                 |
| BuildFlow                  | dry run of 11:36: exit 69; 6 errors (`docs-gates` 3, `erraudit` 3); by tool `branching-flow` 277, `erraudit` 98, `go-auto-upgrade` 19, `art-dupl` 10, `nix-checker` 2, `docs-gates` 3; all seven accepts of the baseline matched no finding; `nix flake show` gave no parsable JSON                       | `~/.cache/go-rating/refs/bf-dry-081136.log`                                        |
| `dprint check`             | red on one file: `.buildflow-baseline.json`, written by the tool, ends in a carriage return                                                                                                                                                                                                               | dedup report, 12:15                                                                |
| docs-gates                 | at 12:34: 2 red (`audit-all`: 10 unharvested open items, five in the 18:05 report and five in the audit report; `annotate`: one verdict of plan 1 cites a path that does not exist), 8 green                                                                                                              | `gates-1215.txt`, `audit-all-1235.txt`                                             |
| Duplication                | `art-dupl -t 1`: 13 groups, 28 clones, 104 tokens (from 34, 80 and 243); `-t 5`: 3 groups, 6 clones; BuildFlow's step: 10 findings, its flags unknown; the acceptance is one prose rule in `AGENTS.md`                                                                                                    | dedup report, snapshot and b2                                                      |
| Stack drift check          | red: `go-error-family` has no row in `STACK.md`                                                                                                                                                                                                                                                           | `stack-drift-check.sh`, 11:30                                                      |
| Dependency                 | `go.mod` requires `go-error-family v0.12.0`; every algorithm package imports `internal/errorcontext` (13:26); ADR-0002 still reads "Accepted"                                                                                                                                                             | `rg -l 'internal/errorcontext"'`, 13:26; `docs/adr/`                               |
| Zero-dependency statements | 13 places in eight files still say the module requires nothing (section 3, F2)                                                                                                                                                                                                                            | `rg`, 12:40                                                                        |
| Reports and plans          | five status reports: one resolved in place, one harvested by its own session at 12:12 but not annotated row by row, three not harvested; two plans resolved in place, with execution logs                                                                                                                 | `docs/status/`, `docs/planning/`                                                   |
| `TODO_LIST.md`             | 43 rows (T01 to T19, T30 to T53); eight describe work that is done; the thirteen rows of open items without one (T55 to T67) are added with the status report of 13:40 (section 5.1)                                                                                                                      | read at 12:20                                                                      |
| Repository                 | no remote, no tag; 101 commits at 12:40, 83 of them the daemon's and all after `ead555b`                                                                                                                                                                                                                  | `git remote -v`, `git tag`, `git rev-list --count`, 12:40                          |
| Other sessions             | the code manager migrates packages to coded errors (`trueskill` 11:58, `openskill` 12:35, `whr` 12:45); the dedup session has been quiet since 12:13                                                                                                                                                      | file times, `ps`                                                                   |

### 1.1 Errata: backlog items that are already done

Each was verified against the tree today and is left out of this plan.

| Backlog item                                                    | Where it was listed                   | Evidence                                                                                              |
| --------------------------------------------------------------- | ------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| T01, the flake (open only for the two other systems, C02)       | `TODO_LIST.md`, plan 2 G29            | the seven checks built, 11:42                                                                         |
| T02, lint at zero findings                                      | `TODO_LIST.md`                        | `golangci-lint`: 0 issues at 11:14 and 11:16                                                          |
| T09, the third decision record                                  | `TODO_LIST.md`                        | `docs/adr/0003-verified-algorithms-only.md`                                                           |
| T10, the `WinPredictor` controls                                | `TODO_LIST.md`, plan 2 G15            | `ratingtest/conformance_test.go`, `TestAssert_Passes`, `TestAssert_Rejects`                           |
| T13, one golangci-lint version                                  | `TODO_LIST.md`, dedup report f24      | `ci.yml:50` pins `v2.15.0`                                                                            |
| T14, the fuzz job in CI                                         | `TODO_LIST.md`, plan 2 G21, dedup f33 | `ci.yml`, job `fuzz`, 45 s per target                                                                 |
| T17, the `skip_steps` warning                                   | `TODO_LIST.md`, plan 2 G28, dedup f36 | `.buildflow.yml` skips nothing                                                                        |
| T18, the execution logs of both plans                           | `TODO_LIST.md`, plan 2 M16            | section 12 of plan 1, section 10 of plan 2                                                            |
| T21, `ratingtest/conformance_test.go` over the line budget      | second report, item 6                 | 293 lines, the controls in `winpredictor_test.go`                                                     |
| T25, tests for `internal/duel` and `internal/fit`               | second report, item 26                | `internal/duel/duel_test.go`, `internal/fit/fit_test.go`, 100% each                                   |
| C01, coded errors in the six packages (the planned row T54)     | this plan, section 5, at 13:00        | `erraudit lint ./... --max` exits 0 at 13:26; the code manager's migration, file times 11:58 to 13:15 |
| "The Nix build is probably broken"                              | dedup report d4 and c2                | the seven checks built at 11:42 on `8199728`                                                          |
| "The header of `.buildflow.yml` says no dependencies"           | dedup report d3 and f7                | the header speaks of tools and of skips and makes no claim about dependencies                         |
| "Four production functions over 30 lines"                       | `TODO_LIST.md` T16, dedup f31         | three: `whr/update.go newSystem`, `openskill/openskill.go New`, `glicko2/period.go RatePeriod`        |
| Dead files `openskill/pair.go` and `team.go`; the lint findings | second report, items 2 to 5 and 9     | both files are used by the five models; lint 0 issues                                                 |
| Untracking `.docs-gates-preflight.json`; the empty `reports/`   | second report, item 25, audit report  | `.gitignore`, staged deletion of 2026-12-07                                                           |
| Lessons of the run in `AGENTS.md`; the drift and link checks    | second report, items 44 and 45        | `AGENTS.md` Gotchas; nine links resolve (the drift check is red again, D06)                           |
| `//nolint` reasons                                              | second report, item 38                | 14 directives, each with a written reason                                                             |
| `.buildflow.yml` comment; the README stub                       | coded-errors report f14 and f38       | the comment is gone; `README.md` is written                                                           |

Reframed, not dropped: T41, "build the 37 daemon commits", is pointless once the
history is squashed, because those commits disappear. The check moves to the commits
of the new history (S01.8).

### 1.2 Open owner decisions

| #  | Decision                                                                                                    | Why this session cannot take it                                                        | Recommendation                                                                                                     |
| -- | ----------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| O1 | The command of the name gate                                                                                | The rule forbids writing the name, so no file holds it                                 | Name the command or script, or run the gate over the files of this plan before the push                            |
| O2 | The package name `trueskill` against the trademark note of the reference                                    | A legal question about a public repository (`ROADMAP.md`, open questions)              | Rename before the push if in doubt; the rename is cheap today and expensive after the tag                          |
| O3 | Message templates and the family of the two programmer-error sentinels                                      | Product decisions of the error migration (coded-errors report, questions 1 and 2)      | Templates stay with the application; keep Orchestration for `ErrSkillType`, `ErrResultCount`                       |
| O4 | "All changes are code-reviewed before merge" in `SECURITY.md`                                               | A commitment; commits land on `master` through the daemon                              | Leave it out until pull requests exist                                                                             |
| O5 | The function budget for test functions, and the `funlen` linter that allows 200 lines against the rule's 30 | A rule change in `AGENTS.md`, `CONTRIBUTING.md` and `.golangci.yml` (dedup report f32) | Production code only; test functions stay bounded by the 300-line file budget; `funlen` set to match               |
| O6 | The rule for parallel sessions                                                                              | The owner's process (dedup report g1)                                                  | A per-package claim in `AGENTS.md`, one session per document, and a check of the file times before a task starts   |
| O7 | `rating.InputRanks` and `rating.RankOrder`: public, or in a package under `internal/`                       | A change of the public API before its first release (dedup report g2)                  | Move them: four callers inside the module, no user needs them, and the move is cheap today                         |
| O8 | The `art-dupl` standard: `-t 1`, `-t 5` or the flags of BuildFlow's step; a committed baseline or not       | A rule for the project's quality gate (dedup report g3)                                | `-t 5` as the standard, BuildFlow's step as the gate, the accepted groups pinned with command, threshold and count |

## 2. Definition of done

Plan 2's definition, unchanged: every item is done or moved to the roadmap; `go test
-race ./...` is green; every package has at least 80% coverage; golangci-lint reports zero
findings; the seven flake checks are built; `go mod tidy -diff` and `GOWORK=off go build
./...` are clean; the BuildFlow command of the owner ruling prints no error or warning
line, preflight included; the name gate is clean; the public repository is pushed; only
then is `v0.1.0` tagged through the release skill. Added for the documents: `erraudit lint
./... --max` exits 0; `docs-gates run .` passes all ten gates; the stack drift check exits
0; `dprint check` is clean; every living document was re-read against the tree at a dated
measurement; every report is resolved in place. Added for the duplication: the groups
that stay are pinned in a committed baseline that names the command, the threshold and
the count, and no accept of the BuildFlow baseline suppresses nothing.

## 3. Findings that shape this plan

- **F1. Four independent chains block the tag**, and none can be skipped: the coded
  errors (erraudit, one error style), the BuildFlow findings with the duplication gate,
  the documents (docs-gates, drift check, thirteen false statements), and the ship acts.
  A finishing backlog has no small set of tasks that delivers most of the result on its
  own (section 4).
- **F2. The documents lag the code by one ruling.** "The module requires nothing" lives at
  `AGENTS.md:8` and `:70`, `CONTRIBUTING.md:18`, `:19` and `:33`, `SECURITY.md:41`,
  `README.md:12`, `ROADMAP.md` (one open question and the non-goal "Dependencies"),
  `STACK.md:23`, `:29` and `:49`, `docs/DOMAIN_LANGUAGE.md:9`, and in ADR-0002 as a
  whole. The error rule "sentinel values wrapped with `%w`" (`AGENTS.md:56`) stopped
  being true for six packages on 2026-12-07 evening. The decision records the rulings
  need do not exist.
- **F3. Ten open report items are unharvested** (`audit-all`, 12:35): five in the 18:05
  report and five in the audit report. The dedup session harvested its own report at
  12:12 into rows T30 to T53. `TODO_LIST.md` carried eight rows of done work and missed
  twelve open items (rowed at 13:45, section 5.1); `FEATURES.md` lists 12 packages where the module has 15.
- **F4. `nix flake check` passes vacuously.** On Nix 2.35.6 it prints "all checks passed"
  after "running 0 flake checks". The gate is `nix build` of the seven checks; a session
  that trusts the short command reports a green that was never built.
- **F5. No document may cite a hash after `ead555b`.** 83 daemon commits are to be
  squashed before the push and the count grows every sweep; their hashes will change.
  Evidence after `ead555b` is a date.
- **F6. Four sessions in one tree, and two reports asked for the same record number.**
  A verification run fails on another session's mid-edit file (the build was red at
  12:46 on `whr/whr.go:15`). Every task names its owner and `TODO_LIST.md` gets an owner
  column. The coded-errors report asks for "ADR 0004" on coded errors and dependencies,
  the dedup report for "ADR 0004" on the shared internal packages: this plan numbers
  them 0004 and 0005 in the order they were asked.
- **F7. Tool-written files break `dprint check`.** `.buildflow-baseline.json` did; every
  `buildflow baseline add` has to be followed by `dprint fmt` on that file.
- **F8. Lint is 0 issues today and will move.** The migration of the six packages and the
  treefmt pass change most Go files; lint, the line budget and the flake checks are
  measured once more at the end (C11).
- **F9. The BuildFlow baseline is wired and inert.** At 11:36 all seven accepts matched
  no finding: the findings carry other rule and tool names (`go-auto-upgrade` reports
  the `samber/lo` suggestions). The count after the baseline is 6 errors and about 400
  warnings and info lines.
- **F10. The duplication rule is prose, not a gate.** `AGENTS.md` says "about a dozen
  groups on purpose"; nothing pins the number, and BuildFlow's 10 `art-dupl` warnings
  keep the gate from printing no warning line.
- **F11. Every count in section 1 is a snapshot of a moving tree.** The code manager is
  migrating packages while this is written; D01.1 measures again before any row is
  written, and C11 measures on a quiet tree.

## 4. Pareto breakdown

The result is the definition of done (section 2), split into four parts and weighed by
what a user of the library or the owner gets: every gate green 45, every document true
20, public, pushed and tagged 25, quality beyond the gates 10. Every task of section 5
carries its share of these 100 points (column "Value"); the shares are this session's
estimate. The tiers add the tasks in execution order.

| Share of work          | Share of result | What it is                                                                                                                                                                                                                                                          |
| ---------------------- | --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **3%** (45 min)        | 2%              | D04, the decision records ADR-0004 and ADR-0005. Little by itself; it unlocks six documents and the stack row.                                                                                                                                                      |
| **14%** (195 min)      | 8%              | Plus D01 (the true backlog) and D02 (every report resolved): `docs-gates` turns green.                                                                                                                                                                              |
| **20%** (285 min)      | 18%             | Plus C01 (coded errors in every package): erraudit turns green.                                                                                                                                                                                                     |
| **27%** (375 min)      | 28%             | Plus D05 (six documents of the ruling) and D06 (the stack row): the drift check turns green, the documents tell the truth.                                                                                                                                          |
| **41%** (580 min)      | 45%             | Plus C03, C12 and C06: the BuildFlow findings are at zero, the duplication that stays is pinned.                                                                                                                                                                    |
| **46%** (640 min)      | 52%             | Plus D10 and C11: every gate green and proven on one quiet tree.                                                                                                                                                                                                    |
| **54%** (760 min)      | 77%             | Plus S01, S02 and S03: the library is public, verified and tagged.                                                                                                                                                                                                  |
| **the rest** (645 min) | 100%            | The five documents after the gates (FEATURES, glossary, CHANGELOG, README, the health report), quality beyond the gates (contract tests, function budget, reviews, robustness, benchmarks, the fuzz run, the other systems), the follow-ups outside the repository. |

The tiers were computed at 13:00. C01 was finished by the code manager at 13:26 (section 1.1) and is
left in the table as computed.

The three questions, answered straight:

- **The 1% for 51%: none.** One percent is 14 minutes. The smallest act with a share in
  two digits is the push itself (S02.3, minutes of work, 9 points), and it is locked
  behind C11, O1 and O2.
- **The 4% for 64%: none.** Four percent is 56 minutes. The best 56 minutes are D04:
  2 points by itself, and it unlocks D05 and D06, 10 more. That is a lever inside the
  document chain, not across the backlog.
- **The 20% for 80%: none.** Twenty percent is 281 minutes and delivers 18 points
  (D04, D01, D02, C01). The value is spread the way the gates are: four chains each
  block the tag, and the owner's ruling puts the tag after all of them.
- **What is concentrated instead:** the three owner acts S01 to S03 are 9% of the hours
  and 25% of the result; the gate chain (ten tasks) is 46% of the hours and 52% of the
  result and is the only route to the tag.
- **The other 20% to 100%:** here it is the other 46% of the hours, 645 minutes: the
  five documents after the gates (195 minutes), the quality tasks beyond the gates
  (420 minutes) and the follow-ups outside the repository (30 minutes). None is dropped.

What already acted as a lever, and what still does:

- One owner ruling removed about 80 BuildFlow findings (the baseline of declined rule
  families), but the baseline is inert today (F9); repairing it is one item (C06.9).
- One ruling turned nine dependency documents into a bounded job (ADR-0004 first, then
  six files of exact replacements).
- The annotation tool is the lever of the document chain: 286 report rows were resolved
  by three `repair` runs in minutes. About 190 rows are left, in the four newer reports.
- The six packages of the error migration are mechanical: thirteen files, one flash
  subagent each, two waves, about one hour of wall clock; the code manager did them between
  11:58 and 13:15 (section 1.1).
- Ten minutes of owner time (the repository, the push, the tag) are a quarter of the
  result once the gates are green.

## 5. Comprehensive plan (tasks of 30 to 100 minutes, most important first)

Impact: critical, high, medium, low. Value: the task's share of the 100 points of
section 4. Owner: `docs` is this session, `code` the code manager, `owner` a decision or
an act only the owner can make.

| ID  | Impact   | Value | Effort  | Depends on      | Owner | Task                                                                                                                                                                                                                                                                                         |
| --- | -------- | ----- | ------- | --------------- | ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D01 | critical | 3     | 60 min  | none            | docs  | `TODO_LIST.md` becomes the one true backlog: eight rows of done work go, every open item of the four reports of 2026-12-07 and 2026-12-08 has a row, an owner column names the session, the evidence is the measurement of today                                                             |
| D04 | critical | 2     | 45 min  | none            | docs  | `docs/adr/0004-coded-errors-and-first-party-dependencies.md` and ~~`docs/adr/0005-shared-internal-packages.md`~~ `docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md` (corrected 2026-12-30, T170); ADR-0002 marked superseded by ADR-0004                                                                                                                                         |
| C01 | critical | 10    | 90 min  | none            | code  | Coded errors in the six remaining packages, then `erraudit lint ./... --max` exits 0; done by the code manager at 13:26, section 1.1                                                                                                                                                         |
| D05 | critical | 8     | 60 min  | D04             | docs  | The thirteen zero-dependency statements and the error rule replaced in `AGENTS.md`, `CONTRIBUTING.md`, `SECURITY.md`, `README.md` and `ROADMAP.md`, one file per prompt                                                                                                                      |
| D06 | critical | 2     | 30 min  | D04             | docs  | `STACK.md`: constraints, a Chosen foundation row for `go-error-family`, wiring order, decision log; the stack drift check exits 0                                                                                                                                                            |
| C06 | critical | 12    | 100 min | C01, C03, C12   | code  | BuildFlow to zero: the `INDEX_OUT_OF_RANGE` triage finished, real sites fixed, `go-auto-upgrade` and `nix-checker` answered, the inert baseline repaired, the preflight cleared, one dry run, then the owner's command                                                                       |
| C11 | critical | 4     | 30 min  | C01 to C12, D10 | code  | The final matrix on one quiet tree: build, vet, race, tidy, lint, erraudit, the seven flake checks, `dprint check`, `docs-gates run .`                                                                                                                                                       |
| D02 | high     | 3     | 90 min  | none            | docs  | Every report resolved in place: the first report's prose and the one wrong verdict; the eight routed rows whose work is done; the resolved items of the 18:05 report, the coded-errors report, the audit report and the dedup report                                                         |
| C12 | high     | 4     | 60 min  | O8              | code  | Duplication gated: the rating periods (`duel.Idle`, `duel.CheckPeriod`), the coded error blocks, the three clones at `-t 5`, the two test-file clones, the flags of BuildFlow's step, both counts re-measured, the accepted groups pinned in the baseline                                    |
| C03 | high     | 1     | 45 min  | none            | code  | The tree formatted with the flake's treefmt, then lint and the line budget re-run                                                                                                                                                                                                            |
| D03 | high     | 4     | 60 min  | D01             | docs  | `FEATURES.md` to the truth: every row, a row for the dependency and for coded errors, the verification snapshot over 15 packages                                                                                                                                                             |
| D07 | high     | 3     | 45 min  | D04, C01        | docs  | `docs/DOMAIN_LANGUAGE.md`: error code, family and context, the vision, the sentinel row; every table re-verified against the declarations                                                                                                                                                    |
| D08 | high     | 2     | 30 min  | C01             | docs  | `CHANGELOG.md` complete for the unreleased module: the dependency, coded errors, the new exports, the CI job, the internal packages, the `Changed` entry of the refactor; every line checked against the tree                                                                                |
| D10 | high     | 3     | 30 min  | D01 to D09      | docs  | Gates and consistency: `dprint` clean, `docs-gates run .` ten of ten, links, every arrow names an existing row, README, CHANGELOG and FEATURES agree                                                                                                                                         |
| C04 | high     | 2     | 60 min  | C01             | code  | A contract test per package: every sentinel has a unique code and the documented family, `errors.Is` holds through a wrap; the printf probe for `errorcontext.Of`; direct tests for `InputRanks` and `RankOrder`                                                                             |
| S02 | high     | 9     | 30 min  | C11, O1, O2     | owner | Name gate, `gh repo create LarsArtmann/go-rating --public`, the ssh remote, the push, the first CI run                                                                                                                                                                                       |
| S03 | high     | 10    | 30 min  | S02             | owner | `meta set --project go-rating`; `v0.1.0` through the release skill, only after the owner's BuildFlow command is clean; the follow-up entry in the seeding platform's backlog                                                                                                                 |
| S01 | high     | 6     | 60 min  | C11             | owner | History: the daemon paused, `git reset --soft ead555b`, grouped commits with real messages, the tree proven identical to before and every new commit built                                                                                                                                   |
| C07 | high     | 3     | 100 min | none            | code  | Reviews: `internal/duel`, `internal/fit`, `internal/errorcontext`, `internal/mathx`; the production diffs since `ead555b`; the core and the algorithm packages, each review a document under `docs/reviews/`; the findings fixed                                                             |
| C05 | medium   | 1     | 45 min  | none, O5        | code  | Function budget: the three production functions over 30 lines, `TestIterate`, and the ruling of O5 written into `AGENTS.md`, `CONTRIBUTING.md` and `.golangci.yml` by the docs session once it is taken                                                                                      |
| C08 | medium   | 2     | 90 min  | none            | code  | Robustness and small fixes: the limits of `NormalCDFInverse`, two `whr` fixes, the wrapcheck configuration, a shuffled test run, the README snippets as a test, the latent `trueskill` cases, the error example, the import alias, the `squad` and `team` hint, the error contexts after C01 |
| D09 | medium   | 2     | 30 min  | D05, C08        | docs  | `README.md`: the dependency bullet, the error example copied from its example test, the eight programs re-run, the status section                                                                                                                                                            |
| C09 | medium   | 1     | 60 min  | none            | code  | One `bench_test.go` each for `rating`, `elo`, `glicko`, `glicko2`, `trueskill`, `openskill` (the five Weng-Lin models), `whr`, and the two minorization-maximization fits of `bradleyterry` and `plackettluce`                                                                               |
| C10 | medium   | 1     | 45 min  | none            | code  | The four fuzz targets run with a time budget; a finding is fixed, never filtered                                                                                                                                                                                                             |
| D11 | medium   | 1     | 30 min  | D10, C11        | docs  | The inline health report with Accuracy and Fitness, the final status report, the execution log of this plan, the detailed commit                                                                                                                                                             |
| X01 | low      | 0     | 30 min  | none            | owner | Three follow-ups outside this repository, five notes in all (section 7, X01.1 to X01.3); their value lands in other repositories                                                                                                                                                             |
| C02 | low      | 1     | 20 min  | none            | code  | The flake on the two other systems: `nix flake check --all-systems --no-build` evaluates them; the explicit build command goes into `AGENTS.md` (with D05)                                                                                                                                   |

Update 2026-12-30, 00:58 CET: row D04 names the fifth decision record by a file name it never had; the record is `docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md` (T173).

Twenty-seven tasks, about 23 hours. Order of execution: D01, D02 and D04 start at once;
D05 and D06 follow D04; C01, C03, C07, C09 and C10 run in parallel on the code side;
C12 follows O8 and feeds C06; D03, D07, D08 and D09 follow their inputs; D10 and C11
close; S01, S02 and S03 ship; D11 and X01 last.

### 5.1 Every backlog row and where it went

Rows of `TODO_LIST.md` as it stands (T01 to T19, T30 to T53). The eight rows of done
work are removed by D01.3; the rest map to a task:

| Rows     | Task                          |
| -------- | ----------------------------- |
| T03      | C06, C12                      |
| T04, T05 | C07                           |
| T06      | S02, after S01                |
| T07      | S03                           |
| T08      | S03.1                         |
| T11      | C08.1                         |
| T12      | C08.11, C08.12                |
| T15      | C09                           |
| T16      | C05                           |
| T19      | S03.3                         |
| T30      | D01, D02                      |
| T31      | C12.2 to C12.4                |
| T32      | C12.12                        |
| T33      | D04, D05                      |
| T34      | D05.2, after O6               |
| T35      | C12.5 to C12.8                |
| T36      | C12.9                         |
| T37      | C12.10                        |
| T38      | C04.5                         |
| T39      | C08.3                         |
| T40      | D04.2, as ADR 0005            |
| T41      | S01.8, reframed (section 1.1) |
| T42      | C10.1                         |
| T43      | D08.2                         |
| T44, T50 | C06.8                         |
| T45      | C05.4                         |
| T46      | C08.8                         |
| T47      | D05.1                         |
| T48      | C08.10                        |
| T49      | C12.1                         |
| T51      | C06.9, D10.1                  |
| T52      | D05.3, D09.1                  |
| T53      | C12.11, D05.2                 |

The rows D01.5 adds. Their numbers follow T53, which the dedup session used; T54 is not added
because the code manager finished the coded errors at 13:26 (section 1.1):

| ID  | Task, in the wording of the backlog                                                                                                   | Task     |
| --- | ------------------------------------------------------------------------------------------------------------------------------------- | -------- |
| T55 | A contract test per package: unique codes, the documented family, `errors.Is` through a wrap                                          | C04      |
| T56 | Format the tree with the flake's treefmt, then re-run lint and the line budget                                                        | C03      |
| T57 | `whr`: the stale test header and the key ordering through `fmt.Sprint`                                                                | C08.2    |
| T58 | A test that keeps the README snippets equal to the example tests                                                                      | C08.5    |
| T59 | A shuffled test run, three times, and the gates with `GOWORK=off` from the root                                                       | C08.4    |
| T60 | The flake on the two other systems: `nix flake check --all-systems --no-build`                                                        | C02      |
| T61 | `trueskill`: the zero-value system that bypasses `New`, the divisions by a column count, the negative margin of a match with no sides | C08      |
| T62 | An example that shows `errors.Is` with a coded error, for the README                                                                  | C08.9    |
| T63 | The decision record for coded errors and first-party dependencies (ADR-0004), and ADR-0002 superseded                                 | D04      |
| T64 | `STACK.md`: constraints and a Chosen foundation row for `go-error-family`; the drift check exits 0                                    | D06      |
| T65 | `FEATURES.md` and `docs/DOMAIN_LANGUAGE.md` to the truth of the 15 packages                                                           | D03, D07 |
| T66 | The inline health report with the Accuracy and Fitness scores of the as-found state, the fixed list and the harvest ledger            | D11      |
| T67 | Five notes in other repositories, each filed after a source-level check (section 7, X01.1 to X01.3)                                   | X01      |

The decisions O1 to O8 live in `ROADMAP.md` under Open questions. The follow-ups of
X01 are row T67; they land in other repositories.

## 6. Sources

| Source                                                                        | What it holds                                                                                                      |
| ----------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `docs/status/archived/2026-12-06_05-09_go-rating-first-execution-status.md`   | first run; resolved in place                                                                                       |
| `docs/status/archived/2026-12-07_18-05_go-rating-second-execution-status.md`  | 50 next items, 3 owner questions (answered through the code manager's queue)                                       |
| `docs/status/archived/2026-12-07_22-40_coded-errors-migration-status.md`      | the error migration: 45 next items, the owner's ruling on dependencies                                             |
| `docs/status/archived/2026-12-07_22-42_go-rating-docs-health-audit-status.md` | this session's audit: 22 next items, 3 questions                                                                   |
| `docs/status/archived/2026-12-08_11-09_deduplication-run-status.md`           | the deduplication run: 45 next items, 3 owner questions, harvested by its own session into rows T30 to T53         |
| `docs/planning/2026-12-06_00-28_every-rating-algorithm-in-go-verified.md`     | contract and conventions of the library, section 3                                                                 |
| `docs/planning/2026-12-06_08-27_from-first-green-to-a-clean-public-v0.1.0.md` | definition of done, work orders of the code manager                                                                |
| `~/.cache/go-rating/refs/`                                                    | the code manager's queue and measurements; the BuildFlow dry run of 11:36; both `art-dupl` reports                 |
| `~/.cache/go-rating/docs-health/`                                             | this session's measurements: `x-gates.txt`, `x-nix.txt`, `x-nix-build.txt`, `gates-1215.txt`, `audit-all-1235.txt` |

## 7. Fine breakdown (one file or one command per item, at most 12 minutes)

Type: `M` is a manager command, `S` a subagent's file. Model: `F` is `zai/glm-5.3-flash`
for an exact replacement, `G` is `zai/glm-5.4` where judgment is needed. A wave holds at
most four subagent items, never two on one file. The rows follow the order of section 5: by
importance, then by value per hour, then by item number.

| ID     | Wave | Type | Owner | Model | Item                                                                                                                                                                                                                                                                                                                      |
| ------ | ---- | ---- | ----- | ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D01.1  | 1    | M    | docs  | -     | One measurement run into `~/.cache/go-rating/docs-health/facts-2026-12-08.txt`: Go gates, lint, erraudit, line and function budgets, the seven flake checks, the drift check, `docs-gates run .`, both `art-dupl` counts                                                                                                  |
| D01.2  | 1    | S    | docs  | G     | `TODO_LIST.md`: the `Owner` column, the legend, the date line of the evidence                                                                                                                                                                                                                                             |
| D01.3  | 2    | S    | docs  | G     | `TODO_LIST.md`: the eight rows whose work is done removed (T01, T02, T09, T10, T13, T14, T17, T18); T21 and T25 are never added                                                                                                                                                                                           |
| D01.4  | 3    | S    | docs  | G     | `TODO_LIST.md`: the evidence of every kept row from the fact sheet; T04 extended by the three internal packages; T40 names ADR 0005; T41 gives way to S01.8; T32, T33 and T34 lose `BLOCKED` where the owner ruled                                                                                                        |
| D01.5  | 4    | S    | docs  | G     | `TODO_LIST.md`: the missing rows T55 to T67 (section 5.1); done at 13:50 through the harvest of the status report of 13:58                                                                                                                                                                                                |
| D04.1  | 1    | S    | docs  | G     | `docs/adr/0004-coded-errors-and-first-party-dependencies.md`: context, decision, consequences, alternatives; the owner's ruling quoted                                                                                                                                                                                    |
| D04.2  | 2    | S    | docs  | G     | ~~`docs/adr/0005-shared-internal-packages.md`~~ `docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md` (corrected 2026-12-30, T170): what moved to `internal/`, what stays package-owned and why; the placement of `InputRanks` and `RankOrder` named as the open question O7                                                                                                                                     |
| D04.3  | 2    | M    | docs  | -     | `docs/adr/0002-zero-dependencies.md`: the status line "Superseded by ADR-0004 on 2026-12-08", one exact edit; then `dprint check docs/adr` and the link check over the five records                                                                                                                                       |
| C01.1  | 1    | S    | code  | F     | `trueskill/validate.go`: 15 erraudit findings, if the code manager has not done it                                                                                                                                                                                                                                        |
| C01.2  | 1    | S    | code  | F     | `trueskill/match.go`: 7 findings                                                                                                                                                                                                                                                                                          |
| C01.3  | 1    | S    | code  | F     | `trueskill/truncate.go`: 5 findings                                                                                                                                                                                                                                                                                       |
| C01.4  | 1    | S    | code  | F     | `trueskill/quality.go`: 3 findings                                                                                                                                                                                                                                                                                        |
| C01.5  | 1    | S    | code  | F     | `trueskill/schedule.go` and `trueskill/trueskill.go`: the remaining sites and the package's sentinels in one `errors.go`                                                                                                                                                                                                  |
| C01.6  | 1    | S    | code  | F     | `openskill/validate.go`: 10 findings, the `errors.Join` site decided                                                                                                                                                                                                                                                      |
| C01.7  | 1    | S    | code  | F     | `openskill/openskill.go`: 5 findings and the package's sentinels                                                                                                                                                                                                                                                          |
| C01.8  | 1    | S    | code  | F     | `whr/whr.go`: 8 findings and the package's sentinels                                                                                                                                                                                                                                                                      |
| C01.9  | 1    | S    | code  | F     | `whr/dataset.go`: 6 findings                                                                                                                                                                                                                                                                                              |
| C01.10 | 2    | S    | code  | F     | `plackettluce/plackettluce.go`: 10 findings and the package's sentinels                                                                                                                                                                                                                                                   |
| C01.11 | 2    | S    | code  | F     | `plackettluce/fit.go`: 3 findings                                                                                                                                                                                                                                                                                         |
| C01.12 | 2    | S    | code  | F     | `davidson/davidson.go`: 9 findings and the package's sentinels                                                                                                                                                                                                                                                            |
| C01.13 | 2    | S    | code  | F     | `bradleyterry/bradleyterry.go`: 7 findings and the package's sentinels; `bradleyterry/fit.go`                                                                                                                                                                                                                             |
| C01.14 | 2    | M    | code  | -     | `go test ./...`, `golangci-lint run ./...`, `erraudit lint ./... --max` exits 0                                                                                                                                                                                                                                           |
| D05.1  | 3    | S    | docs  | G     | `AGENTS.md`: lines 8, 56 and 70; `internal/errorcontext` in the architecture list; the gotchas for erraudit, for the formatter pair `gci` and `goimports`, for the vacuous `nix flake check` and the build command of the checks, for the `dprint` step after `buildflow baseline add`, and the two wrapcheck facts (T47) |
| D05.2  | 7    | S    | docs  | G     | `AGENTS.md`: the session rule once O6 is answered (T34); the deduplication rule with the date and the two counts of C12.11 (T53)                                                                                                                                                                                          |
| D05.3  | 3    | S    | docs  | G     | `CONTRIBUTING.md`: lines 18 to 19, 33 and 38; the convention for a new sentinel; the packages that exist (T52)                                                                                                                                                                                                            |
| D05.4  | 4    | S    | docs  | F     | `SECURITY.md`, line 41: one first-party dependency, scanned by `govulncheck`                                                                                                                                                                                                                                              |
| D05.5  | 4    | S    | docs  | F     | `README.md`, line 12: the dependency named, the promise kept to what is true                                                                                                                                                                                                                                              |
| D05.6  | 4    | S    | docs  | G     | `ROADMAP.md`: the dependency question and the baseline question closed by the rulings; the dependency non-goal rewritten                                                                                                                                                                                                  |
| D06.1  | 4    | S    | docs  | G     | `STACK.md`: the constraints line, a Chosen foundation row for `go-error-family`, the wiring order, the decision log; verification: `stack-drift-check.sh` exits 0                                                                                                                                                         |
| C06.1  | 2    | M    | code  | -     | The `INDEX_OUT_OF_RANGE` triage of `whr`                                                                                                                                                                                                                                                                                  |
| C06.2  | 2    | M    | code  | -     | The triage of the three batch models and `internal/fit`                                                                                                                                                                                                                                                                   |
| C06.3  | 2    | M    | code  | -     | The triage of the remaining packages (`rating`, `ratingtest`, `elo`, `glicko`, `glicko2`, `openskill`)                                                                                                                                                                                                                    |
| C06.4  | 4    | S    | code  | G     | Every site the triage calls real, one file per prompt; none so far                                                                                                                                                                                                                                                        |
| C06.5  | 5    | M    | code  | -     | `buildflow --dry-run --format finding` with the baseline: the count, by rule                                                                                                                                                                                                                                              |
| C06.6  | 5    | M    | code  | -     | The preflight: the state DB vacuumed when no BuildFlow process runs; the remote warning goes with S02                                                                                                                                                                                                                     |
| C06.7  | 5    | M    | code  | -     | `go-auto-upgrade`: the `samber/lo` suggestions accepted in the baseline with the reason that `STACK.md` rejects the library; the rest of its 19 findings fixed                                                                                                                                                            |
| C06.8  | 2    | S    | code  | G     | `flake.nix`: the `nix flake show` parse failure (T44), `mainProgram` in the meta block (T50), the `vendorHash` note of `nix-checker`                                                                                                                                                                                      |
| C06.9  | 5    | M    | code  | -     | `.buildflow-baseline.json`: the seven accepts renamed to the rule and tool names the findings carry, or removed; then `dprint fmt` on the file (T51)                                                                                                                                                                      |
| C06.10 | 6    | M    | owner | -     | `env -u GOEXPERIMENT buildflow --fix --build-mode=full --budget 15m --log-level warn --max-time 15m`                                                                                                                                                                                                                      |
| C11.1  | 6    | M    | code  | -     | The matrix on one quiet tree, saved under `~/.cache/go-rating/docs-health/`                                                                                                                                                                                                                                               |
| D02.1  | 1    | S    | docs  | F     | Plan 1, line 326: the verdict names the three record files instead of `docs/adr/0001`                                                                                                                                                                                                                                     |
| D02.2  | 2    | M    | docs  | -     | First report: `prose` for section d (items 1, 2, 8) and section g (items 1 to 3), dry-run first                                                                                                                                                                                                                           |
| D02.3  | 1    | S    | docs  | F     | First report: the note on the section c paragraph, the line "Waiting for instructions.", a dated audit note                                                                                                                                                                                                               |
| D02.4  | 2    | M    | docs  | -     | `repair` spec: the eight routed rows whose work is done become struck rows (first report, section b and items 13 and 24; plan 1, T09 and F81; plan 2, T9, M10 and G21)                                                                                                                                                    |
| D02.5  | 2    | S    | docs  | G     | 18:05 report, items 1 to 17: each checked against the fact sheet; the resolved ones struck with evidence, the rest get their row                                                                                                                                                                                          |
| D02.6  | 3    | S    | docs  | G     | 18:05 report, items 18 to 34: the same                                                                                                                                                                                                                                                                                    |
| D02.7  | 4    | S    | docs  | G     | 18:05 report, items 35 to 50: the same; section g marked answered                                                                                                                                                                                                                                                         |
| D02.8  | 2    | S    | docs  | G     | Coded-errors report, f1 to f15: the resolved ones struck with evidence                                                                                                                                                                                                                                                    |
| D02.9  | 3    | S    | docs  | G     | Coded-errors report, f16 to f30: the same                                                                                                                                                                                                                                                                                 |
| D02.10 | 4    | S    | docs  | G     | Coded-errors report, f31 to f45: the same; the three owner questions marked answered where a ruling exists                                                                                                                                                                                                                |
| D02.11 | 2    | S    | docs  | G     | Audit report of 22:42, items 1 to 11: struck as done, or routed to their row                                                                                                                                                                                                                                              |
| D02.12 | 3    | S    | docs  | G     | Audit report, items 12 to 22: the same                                                                                                                                                                                                                                                                                    |
| D02.13 | 2    | S    | docs  | G     | Dedup report, section a (12 rows): struck with evidence                                                                                                                                                                                                                                                                   |
| D02.14 | 3    | S    | docs  | G     | Dedup report, sections b and c (14 rows): struck where done, routed to their row where open                                                                                                                                                                                                                               |
| D02.15 | 4    | S    | docs  | G     | Dedup report, sections d and e (24 rows): struck where done, routed where open                                                                                                                                                                                                                                            |
| D02.16 | 5    | S    | docs  | G     | Dedup report, section f (45 rows): a routed arrow to the row of `TODO_LIST.md` that exists (T30 to T53), struck where the work is done                                                                                                                                                                                    |
| D02.17 | 5    | M    | docs  | -     | `docs-gates rows`, `dprint fmt`, `docs-gates rows` over the eight report and plan files                                                                                                                                                                                                                                   |
| C12.1  | 2    | M    | code  | -     | The flags of BuildFlow's `art-dupl` step, from its step log or its source, so its 10 findings can be compared with the two CLI counts (T49)                                                                                                                                                                               |
| C12.2  | 2    | S    | code  | F     | `internal/duel/duel.go`: `Idle` (the `CheckIdle` prologue, the zero-periods shortcut, a growth callback) and `CheckPeriod` (length check, `CheckPlayers`, `CheckOutcomes`) (T31)                                                                                                                                          |
| C12.3  | 2    | S    | code  | F     | `glicko/period.go`: the two prologues become one call each (T31)                                                                                                                                                                                                                                                          |
| C12.4  | 2    | S    | code  | F     | `glicko2/period.go`: the same (T31)                                                                                                                                                                                                                                                                                       |
| C12.5  | 3    | S    | code  | F     | `bradleyterry/bradleyterry.go`: the coded error blocks, the same shape in three packages, deduplicated (T35)                                                                                                                                                                                                              |
| C12.6  | 3    | S    | code  | F     | `davidson/davidson.go`: the same shape (T35)                                                                                                                                                                                                                                                                              |
| C12.7  | 3    | S    | code  | F     | `plackettluce/plackettluce.go`: the same shape (T35)                                                                                                                                                                                                                                                                      |
| C12.8  | 3    | S    | code  | F     | `whr/whr.go`: the same shape (T35)                                                                                                                                                                                                                                                                                        |
| C12.9  | 3    | S    | code  | G     | The three clones that `art-dupl -t 5` reports: the fit glue of `bradleyterry/fit.go` and `plackettluce/fit.go`, and `Add`, `Competitors` and `Games` of the `bradleyterry` and `davidson` datasets: extracted, or the acceptance written down (T36)                                                                       |
| C12.10 | 3    | S    | code  | F     | The two test-file clones: `glicko/glicko_test.go` and `openskill/openskill_test.go` (T37)                                                                                                                                                                                                                                 |
| C12.11 | 5    | M    | code  | -     | Both `art-dupl` tools re-measured on one commit; the date and the two numbers handed to D05.2 (T53)                                                                                                                                                                                                                       |
| C12.12 | 5    | M    | code  | -     | `buildflow baseline add` for the groups that stay, with the exact command, the threshold and the count in the reason; then `dprint fmt .buildflow-baseline.json` (T32, after O8)                                                                                                                                          |
| C03.1  | 1    | M    | code  | -     | `nix fmt`: treefmt over the tree; then `golangci-lint run ./...` and the line budget                                                                                                                                                                                                                                      |
| D03.1  | 5    | S    | docs  | G     | `FEATURES.md`: every existing row re-read against the tree (verification, build, CI, documentation); the new rows for the dependency policy, coded errors and the four internal packages                                                                                                                                  |
| D03.2  | 6    | S    | docs  | G     | `FEATURES.md`: the verification snapshot over the 15 packages of `go list ./...`, with the time of the run                                                                                                                                                                                                                |
| D07.1  | 5    | S    | docs  | G     | `docs/DOMAIN_LANGUAGE.md`: the vision line; the rows for error code, error family, error context, Rejection and Orchestration; the sentinel row rewritten                                                                                                                                                                 |
| D07.2  | 6    | S    | docs  | G     | `docs/DOMAIN_LANGUAGE.md`: the Core Entities table re-verified against the declarations                                                                                                                                                                                                                                   |
| D07.3  | 6    | S    | docs  | G     | `docs/DOMAIN_LANGUAGE.md`: the Adapters and Records table and the Verification Terms table re-verified against the declarations                                                                                                                                                                                           |
| D07.4  | 6    | S    | docs  | G     | `docs/DOMAIN_LANGUAGE.md`: the Online Systems table re-verified against the declarations                                                                                                                                                                                                                                  |
| D07.5  | 6    | S    | docs  | G     | `docs/DOMAIN_LANGUAGE.md`: the Batch Models table re-verified against the declarations                                                                                                                                                                                                                                    |
| D07.6  | 6    | S    | docs  | G     | `docs/DOMAIN_LANGUAGE.md`: the Whole-History Rating table re-verified against the declarations; the stamp of the re-verification                                                                                                                                                                                          |
| D08.1  | 5    | S    | docs  | G     | `CHANGELOG.md`, Added: the dependency, coded errors, `internal/errorcontext`, `InputRanks`, `RankOrder`, the fuzz job, the internal packages                                                                                                                                                                              |
| D08.2  | 6    | S    | docs  | G     | `CHANGELOG.md`, Changed: the message format of a rejected input; the shared helpers `internal/duel`, `internal/fit`, `openskill/team.go` and `openskill/pair.go` (T43)                                                                                                                                                    |
| D08.3  | 6    | M    | docs  | -     | Every identifier of the two sections checked against `go doc`                                                                                                                                                                                                                                                             |
| D10.1  | 7    | M    | docs  | -     | `dprint fmt` and `dprint check` over the repository; `docs-gates run .`: ten of ten, the output saved                                                                                                                                                                                                                     |
| D10.2  | 7    | M    | docs  | -     | Every arrow of the eight files names a row of `TODO_LIST.md`; the link check over every tracked document; README status, CHANGELOG head and the release rows of FEATURES agree                                                                                                                                            |
| C04.1  | 3    | S    | code  | F     | `rating/errors_test.go`: the contract test for the eleven coded sentinels of `rating`                                                                                                                                                                                                                                     |
| C04.2  | 3    | S    | code  | F     | the module-wide contract test under `internal/errcontract/`: no code is used twice in the module                                                                                                                                                                                                                          |
| C04.3  | 3    | M    | code  | -     | The printf probe: a deliberate `%d` with a string argument at an `errorcontext.Of` call in a scratch test must be reported by `go vet`                                                                                                                                                                                    |
| C04.4  | 3    | S    | code  | F     | `internal/duel/duel_test.go` and `internal/fit/fit_test.go`: the three sentinels of concrete type declared as `error`                                                                                                                                                                                                     |
| C04.5  | 3    | S    | code  | F     | `rating/rating_test.go`: direct tests for `InputRanks` and `RankOrder`: empty input, nil ranks against the input order, equal ranks keeping input order (T38)                                                                                                                                                             |
| S02.1  | 7    | M    | owner | -     | The name gate (O1)                                                                                                                                                                                                                                                                                                        |
| S02.2  | 7    | M    | owner | -     | `gh repo create LarsArtmann/go-rating --public`, after O2                                                                                                                                                                                                                                                                 |
| S02.3  | 7    | M    | owner | -     | `git remote add origin` with the ssh address; `git push -u origin master`                                                                                                                                                                                                                                                 |
| S02.4  | 7    | M    | owner | -     | The first CI run watched to green; `go mod download` and `govulncheck` now have a dependency                                                                                                                                                                                                                              |
| S03.1  | 8    | M    | owner | -     | `meta set --project go-rating`                                                                                                                                                                                                                                                                                            |
| S03.2  | 8    | M    | owner | -     | `v0.1.0` through the release skill, after C06.10 is clean                                                                                                                                                                                                                                                                 |
| S03.3  | 8    | S    | owner | -     | The follow-up entry in the seeding platform's own backlog (T19)                                                                                                                                                                                                                                                           |
| S01.1  | 7    | M    | owner | -     | The auto-commit daemon paused for this repository; `git reset --soft ead555b`; never `reset --hard`                                                                                                                                                                                                                       |
| S01.2  | 7    | M    | owner | -     | One commit with a real message for the core: `rating`, `ratingtest`                                                                                                                                                                                                                                                       |
| S01.3  | 7    | M    | owner | -     | One commit for the online systems: `elo`, `glicko`, `glicko2`, `trueskill`, `openskill`                                                                                                                                                                                                                                   |
| S01.4  | 7    | M    | owner | -     | One commit for the batch models and `whr`                                                                                                                                                                                                                                                                                 |
| S01.5  | 7    | M    | owner | -     | One commit for the shared packages and the error families                                                                                                                                                                                                                                                                 |
| S01.6  | 7    | M    | owner | -     | One commit for the flake, the CI workflow and the configuration                                                                                                                                                                                                                                                           |
| S01.7  | 7    | M    | owner | -     | One commit for the documents, the plans and the reports                                                                                                                                                                                                                                                                   |
| S01.8  | 7    | M    | owner | -     | `git diff <the head before the reset>` prints nothing; every commit of the new history builds (`git archive`, then `go build ./...`); `go test ./...` green                                                                                                                                                               |
| C07.1  | 2    | S    | code  | G     | Review, read-only: `internal/duel`, `internal/errorcontext`, `internal/mathx`                                                                                                                                                                                                                                             |
| C07.2  | 2    | S    | code  | G     | Review, read-only: `internal/fit`                                                                                                                                                                                                                                                                                         |
| C07.3  | 2    | S    | code  | G     | Review, read-only: `rating` and `ratingtest`, whole and as the production diff since `ead555b`                                                                                                                                                                                                                            |
| C07.4  | 2    | S    | code  | G     | Review, read-only: `elo`, `glicko` and `glicko2`, as the production diff since `ead555b`                                                                                                                                                                                                                                  |
| C07.5  | 2    | S    | code  | G     | Review, read-only: `trueskill`, as the production diff since `ead555b`                                                                                                                                                                                                                                                    |
| C07.6  | 2    | S    | code  | G     | Review, read-only: `openskill`, as the production diff since `ead555b`                                                                                                                                                                                                                                                    |
| C07.7  | 2    | S    | code  | G     | Review, read-only: the four batch models, as the production diff since `ead555b`                                                                                                                                                                                                                                          |
| C07.8  | 4    | S    | code  | G     | Review, read-only: `whr`                                                                                                                                                                                                                                                                                                  |
| C07.9  | 5    | S    | code  | G     | The findings of the eight reviews fixed, one file per prompt                                                                                                                                                                                                                                                              |
| C05.1  | 3    | S    | code  | F     | `whr/update.go`: `newSystem` (53 lines) split into helpers                                                                                                                                                                                                                                                                |
| C05.2  | 3    | S    | code  | F     | `openskill/openskill.go`: `New` and `RateTeams` under 30 lines                                                                                                                                                                                                                                                            |
| C05.3  | 3    | S    | code  | F     | `glicko2/period.go`: `RatePeriod` (31 lines) under the budget                                                                                                                                                                                                                                                             |
| C05.4  | 3    | S    | code  | F     | `internal/fit/fit_test.go`: `TestIterate` (38 lines) split under the budget (T45)                                                                                                                                                                                                                                         |
| C08.1  | 3    | S    | code  | F     | `internal/mathx/mathx.go`: the limits of `NormalCDFInverse` in its doc comment                                                                                                                                                                                                                                            |
| C08.2  | 3    | S    | code  | F     | `whr/whr_test.go`: the header comment, which names a test that moved; `whr/dataset.go`: the key ordering through `fmt.Sprint`, replaced or backlogged with a reason (T57)                                                                                                                                                 |
| C08.3  | 3    | S    | code  | F     | wrapcheck: the three `//nolint:wrapcheck` directives against one config-level entry, the loser removed; `.golangci.yml`: the `.WithCause(` entry narrowed (T39)                                                                                                                                                           |
| C08.4  | 3    | M    | code  | -     | `go test -shuffle=on ./...` three times, and the gates with `GOWORK=off` from the root (T59)                                                                                                                                                                                                                              |
| C08.5  | 3    | S    | code  | F     | `rating/readme_test.go`: the README snippets equal the example tests (T58)                                                                                                                                                                                                                                                |
| C08.6  | 3    | S    | code  | G     | `trueskill`: the zero-value system that bypasses `New` (from the triage of 2026-12-07)                                                                                                                                                                                                                                    |
| C08.7  | 3    | S    | code  | G     | `trueskill`: the divisions by a column count and the negative margin of a match with no sides                                                                                                                                                                                                                             |
| C08.8  | 4    | S    | code  | F     | One import alias for `internal/fit` in `davidson` and `whr`, where a test helper is named `fit` (T46)                                                                                                                                                                                                                     |
| C08.9  | 3    | S    | code  | F     | `rating/example_test.go`: an example that shows `errors.Is` and `errorfamily.Code` (T62)                                                                                                                                                                                                                                  |
| C08.10 | 4    | S    | code  | G     | `openskill/common.go`: `team` embeds the `rank` and `weights` of `squad`, or the hint is accepted with a reason (T48)                                                                                                                                                                                                     |
| C08.11 | 4    | M    | code  | -     | The error contexts re-measured after C01: one rejected input per package, the message written down (T12)                                                                                                                                                                                                                  |
| C08.12 | 4    | S    | code  | F     | The error contexts normalized, one short lower-case phrase per wrap, one file per prompt (T12)                                                                                                                                                                                                                            |
| D09.1  | 7    | S    | docs  | F     | `README.md`: the dependency bullet, the status section, and the error snippet copied from the example of C08.9                                                                                                                                                                                                            |
| D09.2  | 7    | M    | docs  | -     | The eight README programs re-run from the module with the `replace` directive                                                                                                                                                                                                                                             |
| C09.1  | 4    | S    | code  | F     | `rating/bench_test.go`                                                                                                                                                                                                                                                                                                    |
| C09.2  | 4    | S    | code  | F     | `elo/bench_test.go`                                                                                                                                                                                                                                                                                                       |
| C09.3  | 4    | S    | code  | F     | `glicko/bench_test.go`                                                                                                                                                                                                                                                                                                    |
| C09.4  | 4    | S    | code  | F     | `glicko2/bench_test.go`                                                                                                                                                                                                                                                                                                   |
| C09.5  | 4    | S    | code  | F     | `trueskill/bench_test.go`                                                                                                                                                                                                                                                                                                 |
| C09.6  | 4    | S    | code  | F     | `openskill/bench_test.go`: one benchmark per Weng-Lin model, to price the `pairFunc` indirection                                                                                                                                                                                                                          |
| C09.7  | 4    | S    | code  | F     | `whr/bench_test.go`                                                                                                                                                                                                                                                                                                       |
| C09.8  | 4    | S    | code  | F     | `bradleyterry/bench_test.go`: the fit, to price the `step` closure of `internal/fit`                                                                                                                                                                                                                                      |
| C09.9  | 4    | S    | code  | F     | `plackettluce/bench_test.go`: the same                                                                                                                                                                                                                                                                                    |
| C10.1  | 4    | M    | code  | -     | The four fuzz targets, ten minutes each, in the background; a finding is fixed in a follow-up prompt, never filtered (T42)                                                                                                                                                                                                |
| D11.1  | 8    | M    | docs  | -     | The inline health report: Accuracy and Fitness of the as-found state, the fixed list, the harvest ledger                                                                                                                                                                                                                  |
| D11.2  | 8    | M    | docs  | -     | The final status report under `docs/status/`                                                                                                                                                                                                                                                                              |
| D11.3  | 8    | S    | docs  | F     | This plan, section 13: the execution log                                                                                                                                                                                                                                                                                  |
| D11.4  | 8    | M    | docs  | -     | `git status`, one commit of the documents with a detailed message; the push is S02                                                                                                                                                                                                                                        |
| X01.1  | any  | S    | owner | -     | Two notes filed after a source-level check: the `go-error-modernization` skill in the SKILLS repository (`--max` is a boolean shorthand); erraudit (premise scoping for the CLI `--max`)                                                                                                                                  |
| X01.2  | any  | S    | owner | -     | Two fleet notes: the `.golangci.yml` template ships `gci.sections` with the local prefix; `nix flake check` builds nothing on Nix 2.35, so the gate is `nix build` of the checks                                                                                                                                          |
| X01.3  | any  | S    | owner | -     | go-error-family: a wrap whose message does not repeat the cause's prefix, or a note that it is intended                                                                                                                                                                                                                   |
| C02.1  | 6    | M    | code  | -     | `nix flake check --all-systems --no-build`: the flake evaluates on the two other systems                                                                                                                                                                                                                                  |

Update 2026-12-30, 00:58 CET: row D04.2 names the fifth decision record by a file name it never had; the record is `docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md` (T173).

148 items: 51 for the documents, 79 for the code, 15 to ship, 3 outside the repository
(five notes). The ceiling of the skill is 150. The items of C01 were done by the code manager between
11:58 and 13:15 (section 1.1); they stay listed as the record of what the task held. C04 is being written by the code manager since
13:58 (`internal/errcontract/`, ten `errors_test.go` files, not read); its items stay for the same
reason until that work is verified.

## 8. Execution graph

```mermaid
flowchart TD
    M[D01.1 measurement] --> D01[D01 true backlog]
    M --> D02[D02 five reports resolved]
    M --> D04[D04 ADR-0004 and ADR-0005]
    D01 --> D03[D03 FEATURES]
    D02 --> D10[D10 gates and consistency]
    D04 --> D05[D05 six documents of the ruling]
    D04 --> D06[D06 STACK row]
    D06 --> D10

    C01[C01 coded errors, six packages] --> C04[C04 contract tests]
    C01 --> C06[C06 BuildFlow to zero]
    C03[C03 treefmt] --> C06
    C12[C12 duplication gated] --> C06
    O8[O8 art-dupl standard] -.-> C12
    C01 --> D07[D07 glossary]
    C01 --> D08[D08 CHANGELOG]

    D03 --> D10
    D05 --> D09[D09 README]
    C08[C08 robustness and the error example] --> D09
    D07 --> D10
    D08 --> D10
    D09 --> D10

    D10 --> C11[C11 final matrix]
    C06 --> C11
    C04 --> C11
    C05[C05 function budget] --> C11
    C07[C07 reviews] --> C11
    C09[C09 benchmarks] --> C11
    C10[C10 fuzz run] --> C11
    C02[C02 flake on other systems] --> C11

    C11 --> S01[S01 history squash]
    S01 --> S02[S02 name gate, repository, push]
    O1[O1 name gate command] -.-> S02
    O2[O2 trueskill name] -.-> S02
    S02 --> S03[S03 inventory, tag, follow-up]
    C11 --> D11[D11 health report, status, commit]
    S03 --> D11
```

Two chains run at the same time: the documents (D) on the docs session, the code (C) on
the code manager. The dashed arrows are the owner's decisions that gate a task. Both
chains meet in C11, the final matrix on one quiet tree, and ship in order S01, S02, S03.

## 9. Work orders

The prompt of a subagent holds: the repository path; the one file; the exact current
text and its replacement, or the exact text to add; the hard limits (no other file, no
git command that changes state, no nix, buildflow or go test, never revert a change of
another session, no em dashes in new text); one verification command; the five-line
report (file, what was applied, the verbatim output, what did not match, one extra
fact). The manager runs every `M` item itself: measurement, `repair` and `prose` of the
annotation tool with a dry run first, `dprint`, `docs-gates`, the drift check, git. A review writes its
findings to `docs/reviews/<date>_<packages>.md`; those documents are the input of C07.9.

For a report row the verdict is one of: `done at` a hash at or before `ead555b`; `done`
with a dated evidence; `done (docs-health pass <date>)`; or routed, unstruck, to a row
of `TODO_LIST.md` that exists. A verdict cites a full path or a hash, never an
abbreviation (the annotate gate rejected `docs/adr/0001`). For the rows of a report a
subagent writes a spec file (path, line, kind, verdict) under
`~/.cache/go-rating/docs-health/specs/` and never edits the report; the manager applies
it with `repair --assert-aligned` and checks the result with `docs-gates rows`.

## 10. Verification strategy

| Task | Command                                                                                                                             |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------- |
| D01  | `docs-gates freshness . --audit-all` exits 0; every ID an arrow names is a row                                                      |
| D02  | `docs-gates run .` passes `annotate`; `docs-gates rows` clean on every file                                                         |
| D03  | every path of the Evidence column exists; the snapshot equals the measurement                                                       |
| D04  | `docs/adr/0004-...` and `docs/adr/0005-...` exist; ADR-0002 says superseded; the link check passes                                  |
| D05  | `rg -n 'no dependencies\|requires nothing\|standard library only'` names only the history under `docs/status/` and `docs/planning/` |
| D06  | `stack-drift-check.sh` exits 0                                                                                                      |
| D07  | `docs-gates annotate .`, `citations .`, `vocabulary .` pass                                                                         |
| D08  | every identifier of the CHANGELOG is a declaration (`go doc`)                                                                       |
| D09  | the eight programs print the README's output                                                                                        |
| D10  | `dprint check` clean; `docs-gates run .` ten of ten                                                                                 |
| C01  | `erraudit lint ./... --max` exits 0; `go test ./...` green                                                                          |
| C03  | the flake check `format` built after the pass                                                                                       |
| C06  | the owner's BuildFlow command prints no error or warning line; no accept of the baseline is inert                                   |
| C12  | both `art-dupl` counts equal the baseline; BuildFlow reports no `art-dupl` warning                                                  |
| C11  | the matrix file shows exit 0 on every line                                                                                          |
| S01  | `git diff` between the head before and after the squash is empty; every commit of the new history builds                            |
| S02  | `gh run list` shows a green run                                                                                                     |

## 11. Risks and mitigations

| Risk                                                                      | Mitiation                                                                                                                   |
| ------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| Several sessions edit one tree; a verification fails on a stranger's file | Every task names its owner; `TODO_LIST.md` carries the owner column; C11 runs on a quiet tree with no other session editing |
| Hashes after `ead555b` change at the squash                               | No annotation cites them; evidence after `ead555b` is a date                                                                |
| The documents drift again while the six packages migrate                  | D07, D08 and the error part of D05 run after C01; D10 measures at the end                                                   |
| `nix flake check` reports a green that was never built                    | The gate is `nix build` of the seven checks; the gotcha goes into `AGENTS.md`                                               |
| A tool-written file turns `dprint check` red                              | `dprint fmt` follows every `buildflow baseline add`; the gotcha goes into `AGENTS.md`                                       |
| The daemon commits a mid-edit state                                       | Accepted until S01; the squash happens on a quiet tree with the daemon paused, and S01.8 builds every new commit            |
| The context ends before the work does                                     | The status report is written before the context is full; the plan's section 13 is updated after every wave                  |
| The owner is away when O1 or O2 is needed                                 | Everything up to S02 runs without them; the push waits                                                                      |
| The BuildFlow baseline suppresses nothing (F9)                            | C06.9 renames every accept to the names the findings carry; C06.5 proves it by the count                                    |
| Two reports ask for the same record number (F6)                           | ADR-0004 is coded errors and dependencies, ADR-0005 the shared internal packages; T40 is renamed in D01.4                   |
| The owner rules against a recommendation (O5 to O8)                       | The task waits: C12.12, D05.2 and C05's rule change are the only items that write a ruling down                             |

## 12. Decisions taken while planning

- **One plan for the whole backlog, three owners.** The code tasks are the code
  manager's; listing them here is the sync its report asked for (f45), not a takeover.
  The 24 rows the dedup session added (T30 to T53) are kept as they are and not
  renumbered; the rows this plan adds follow at T54.
- **The gate of the flake is the explicit build of its seven checks.** `nix flake check`
  evaluates only on Nix 2.35.6.
- **ADR-0004 and ADR-0005 are written by the docs session** from the owner's ruling and
  the code as it stands; the code manager reviews them. The first ask of a number wins:
  the coded-errors report asked for 0004 on 2026-12-07, the dedup report on 2026-12-08.
- **The ruling is worded as a policy**: dependencies on `LarsArtmann/*` libraries are
  allowed; any other dependency needs a decision record first. Test dependencies stay
  excluded.
- **`TODO_LIST.md` gets an owner column** (`docs`, `code`, `owner`, `any`).
- **Evidence lives under `~/.cache/go-rating/docs-health/`.**
- **ROADMAP's open questions are closed by the rulings the owner gave the other
  sessions** (the dependency, the reasoned baseline); the questions without a ruling stay
  open and are O1 to O8.
- **T41 is reframed**: the daemon's commits are not built one by one; the commits of the
  squashed history are.
- **O4 and O5 are left to the owner**; until then `SECURITY.md` has no review promise and
  the function budget reads as it does.
- **No document cites a count of this plan as current.** Every count is a snapshot with
  its time; D01.1 measures again before a row is written.

## 13. Execution log

Appended by the docs session after every wave.

- 2026-12-08 13:19, docs: the plan revised for the fifth status report and committed with a detailed message.
- 2026-12-08 13:45, docs: D01.5 done through the harvest of the status report of 13:58 (rows T55 to T67). C01 was done by the code manager: `erraudit lint ./... --max` exits 0 since 13:26.
