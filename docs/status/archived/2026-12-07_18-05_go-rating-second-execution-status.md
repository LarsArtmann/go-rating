# go-rating: status of the second execution run

> **Live remainder:** none open in the tree as of 2026-12-24: the executed work of the following days closed the done items, and `docs-gates freshness . --audit-all` on 2026-12-24 replays 19 reports against the living lines with 0 unharvested, so every still-open item of this report is bound to its row (`TODO_LIST.md` T03, T06, T07, T08, T19, T72; `ROADMAP.md`, the themes behind T72). Archived 2026-12-24, when a sixteenth live report passed the cadence threshold.
> Update 2026-12-26: every row of section f carries a verdict with its evidence and
> `check-rows --strict` says complete; row 50, the first release, is routed to
> `TODO_LIST.md` T07 until the tag exists.
> Update 2026-12-27: row 1 is struck with the rulings of 2026-12-26 under
> Open questions in `ROADMAP.md`; the first release is tagged, and row 50 is
> routed to `TODO_LIST.md` T19 for its backlog entry alone.
> 2026-12-28: of the owned rows T03 and T19 are open; T06, T07, T08 and T72 are closed since.

> **Scope.** Written 2026-12-07 18:05 CET. It covers this session's run only: the manager
> session that executed plan 2 (`docs/planning/2026-12-06_08-27_from-first-green-to-a-clean-public-v0.1.0.md`)
> from 2026-12-06 08:27, when plan 2 was written, to 2026-12-07 18:05, plus what I noticed while
> verifying. The commit
> described is `4a502df` (`git rev-parse --short HEAD` at report time); the working tree is clean.
>
> **Verified at report time.** Every line below was run between 17:05 and 17:40 CET on that
> commit, in the dev environment (Go 1.27.4, `GOEXPERIMENT=jsonv2` set, no `go.work`):
>
> - `go build ./...`, `go vet ./...`, `go test ./... -count=1`: exit 0 each, 12 test packages `ok`.
> - `go test -race ./... -count=1`: every package `ok`. `go test ./... -cover`: the table below.
> - `gofmt -l .`: no output. `go mod tidy -diff`: exit 0.
> - `golangci-lint run ./...` (local binary v2.15.0): exit 1, 45 findings in 12 files.
> - `nix flake check --no-update-lock-file`: exit 1 on four of seven checks. The other three
>   checks and the default package were then built one by one (`nix build --no-link --keep-going`)
>   and pass.
> - `env -u GOEXPERIMENT buildflow --dry-run --format finding` (binary built from BuildFlow
>   `6287ca2`): exit 69, 394 findings in 54 files: 2 errors, 364 warnings, 28 info.
> - `docs-gates freshness . --audit-all`: 3 unharvested open items from the first status report.
> - The name gate from the owner ruling: no match.
> - Command outputs are saved outside the repository, under `/home/lars/.cache/go-rating/refs/`
>   (`lint-1705.txt`, `gates-1710.txt`, `nix-check-1710.txt`, `nix-build-1710.txt`,
>   `bf-dry-1710.json`, `bf-dry-1710.err`).
>
> **Not verified at report time.**
>
> - Any CI run. No remote exists, so `.github/workflows/ci.yml` has never executed.
> - The four fuzz targets beyond their seed corpora. No fuzzing time was spent on this commit.
> - `nix flake check` on `aarch64-linux` and `aarch64-darwin`; the cross-compile matrix of `ci.yml`.
> - Which golangci-lint version `nixpkgs` gives the flake's `lint` check. It may differ from the
>   local v2.15.0 and from the v2.14.0 pinned in `ci.yml`.
> - The content of every file another session wrote (section d, item 1). The gates ran over that
>   code; I did not read it.
> - The "lint at zero findings" state of my 01:17 snapshot. It rested on per-package agent reports,
>   not on one whole-repository run. The 17:05 run supersedes it: 45 findings.
> - Whether a finding counts as real or noise. No BuildFlow triage has happened (G43 is not started).

- Anything after 18:05. Three other `crush` sessions started in this repository at 18:24 and are
  changing `openskill` while this report is being finished; none of that is described here.

## Snapshot

<!-- check-rows:ledger -->

| Measure                       | Value                                                                                                                 |
| ----------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| Commits                       | 65. 47 are the daemon's `chore: auto-commit ...`, all 47 after `ead555b`, my last commit verified in a clean worktree |
| Remote, tag, pushes           | none, none, nothing                                                                                                   |
| Go gates                      | build, vet, test, race, gofmt, tidy: green                                                                            |
| Packages green                | 12 of 12 with tests. `internal/duel` and `internal/fit` have no test files                                            |
| Coverage                      | 81.6% to 100% in the 12 tested packages                                                                               |
| golangci-lint                 | 45 findings in 12 files                                                                                               |
| File budget (under 300 lines) | 1 file over: `ratingtest/conformance_test.go`, 350 lines                                                              |
| Function budget (under 30)    | 4 production functions and 52 test functions over                                                                     |
| `nix flake check`             | red: `lint`, `test-race`, `format`, `line-budget` fail. `build`, `test`, `vet` pass                                   |
| BuildFlow                     | red: 2 errors, 364 warnings, 28 info                                                                                  |
| docs-gates                    | red: 3 unharvested items                                                                                              |
| Plan 2 (64 items)             | 30 done, 13 partial, 21 not started, by my mapping of the item table (lines 123 to 221 of the plan)                   |

<!-- check-rows:ledger -->

| Package          | Test and race | Coverage | golangci findings | Production functions over 30 lines |
| ---------------- | ------------- | -------- | ----------------- | ---------------------------------- |
| `internal/mathx` | ok            | 100.0%   | 0                 | 0                                  |
| `whr`            | ok            | 98.1%    | 0                 | 1 (`newSystem`, 53)                |
| `davidson`       | ok            | 97.6%    | 4                 | 0                                  |
| `plackettluce`   | ok            | 96.7%    | 3                 | 0                                  |
| `bradleyterry`   | ok            | 96.6%    | 3                 | 0                                  |
| `rating`         | ok            | 95.9%    | 0                 | 0                                  |
| `glicko`         | ok            | 94.7%    | 5                 | 0                                  |
| `elo`            | ok            | 93.5%    | 0                 | 0                                  |
| `trueskill`      | ok            | 93.3%    | 0                 | 0                                  |
| `glicko2`        | ok            | 92.1%    | 3                 | 1 (`RatePeriod`, 31)               |
| `ratingtest`     | ok            | 86.7%    | 0                 | 0, but one file over 300 lines     |
| `openskill`      | ok            | 81.6%    | 27                | 2 (`RateTeams` 35, `New` 32)       |
| `internal/duel`  | no tests      | 0.0%     | 0                 | 0                                  |
| `internal/fit`   | no tests      | 0.0%     | 0                 | 0                                  |

Per-package coverage does not count the exercises that come from other packages, so 0.0% for the
two internal packages means "no test file of its own", not "never executed".

## a) Fully done

- **Rating core** (`rating`): `Skill`, `Uncertain`, `Outcome`, `Match`, `CheckMatch`, the interfaces
  `System`, `Duel`, `TeamSystem`, `Predictor`, `WinPredictor`, the alias `type Any = System[Skill]`,
  the `Pairwise` adapter, `Erase`, `Table` with exact snapshots, restore and the `ErrResultCount`
  guard. Evidence: package tests green under race, coverage 95.9%, 0 lint findings at 17:05.
- **Nine algorithm packages**: `elo`, `glicko`, `glicko2`, `trueskill`, `openskill`, `bradleyterry`,
  `plackettluce`, `davidson`, and the shared `internal/mathx`. Each is checked against values from
  its published source or an executed reference, as recorded in the first status report. Evidence
  at this commit: all green under test and race, coverage 81.6% to 100%.
- **Whole-History Rating** (`whr`), new since the first report: verdict GO from the reference study
  (G24), then `whr.go`, `update.go` and `dataset.go` (G25, G26) and the vector test (G27). The
  vectors come from the author's C++ implementation, executed at a pinned commit; cases A and B
  agree within 0.003 Elo. The package has golden, API and property tests. Evidence: green under
  race, coverage 98.1%, 0 lint findings.
- **Conformance and simulation suite** (`ratingtest`): `Assert` with `Sides`, `SideAdvantage`,
  `Collect` and the extracted case helpers; the recovery simulation; the system tests, in which
  all 11 shipped systems conform, with a strengthened `WinPredictor` check (fair coin for equal
  skills, both orders sum to 1, winner at least 0.5, symmetric draw). Evidence: green, 86.7%.
- **Lint configuration and formatters** (G02, M03): `.golangci.yml` seeded from the fleet standard,
  completed by BuildFlow's auto-configure; formatter baseline committed in `174b931`.
- **File splits** (waves 3 to 5, G05 to G11 and the follow-up splits): 18 files over the budget
  were split, among them `glicko/period.go`, `glicko2/period.go`, `trueskill/{schedule,matrix,
  quality,validate}.go`, `ratingtest/cases.go`. Evidence: at 17:05 the only file over 300 lines is
  a test file that grew after its split.
- **Smaller plan items**: G03 (`Any` alias), G04 (CI policy fix), G11 and G12 (`ErrResultCount`
  guard and its test), G13 (the `RatePeriod` contract comment, read today at `glicko/period.go:19`),
  G22 (tolerance comment at `trueskill/trueskill_test.go:13`), G28 (`.buildflow.yml` is comments
  only; the 17:17 preflight no longer warns about skipped update tools).
- **Docs written by my agents**: `AGENTS.md` with the Go version line (G31), `STACK.md` (G32),
  `docs/DOMAIN_LANGUAGE.md` including the `whr` terms (G33), decision records 0001, 0002 and 0003
  (G34 to G36). Other sessions edited four of these files later (section d, item 1).
- **Race and coverage gate** (M10) in the dev environment: race green, every tested package at or
  above 80%. **Tidy and module-isolated gate** (M11): `go mod tidy -diff` empty; the flake's
  `build` and `test` checks run with `GOWORK=off` and pass.
- **Environment** (part of M14): BuildFlow binary rebuilt from `6287ca2` on 12-07 03:05; the
  `GOEXPERIMENT` preflight warning is gone when the command runs with it unset.

## b) Partially done

- **Lint at zero findings (M07)**. Works: 3 of 14 packages report nothing and all findings have a
  known recipe. Open: 45 findings in 12 files, listed in section d, item 3. Blocker: none
  technically; one ruling on `wrapcheck` (section e, item 5). Effort: S per file, about 6 files.
- **Lint waves A and B (M05, M06)**. Worked: ten packages at zero at my 01:17 snapshot. Open: the
  45 findings split three ways. 18 are in five packages that were at zero (`glicko` 5, `glicko2` 3,
  `bradleyterry` 3, `davidson` 4, `plackettluce` 3). 19 come from the two dead files in `openskill`.
  8 are in the two `openskill` files that were never finished (`thurstonemostellerfull.go` 1,
  `thurstonemostellerpart.go` 7). Effort: covered by the item above.
- **WinPredictor controls in `ratingtest/conformance_test.go` (G15)**. Works: the positive and the
  negative control are written (`conformance_test.go:184` to `:349`), the tests pass. Open: the
  file has 350 lines (budget 300), so the flake's `line-budget` check fails; the agent died before
  its lint pass. Blocker: none. Effort: S.
- **`flake.nix` and `flake.lock` (G29, M08)**. Works: the flake evaluates; apps `test`,
  `test-race`, `build`, `vet`, `lint`, `coverage`; a dev shell; checks `build`, `test` and `vet`
  pass; the default package builds. Open: four checks fail (section d, item 4) and six apps have
  no `meta.description`. Blocker: none. Effort: S per check, M for the format check.
- **Docs written outside my management** (G30 `README.md`, G37 `FEATURES.md`, G38 `TODO_LIST.md`,
  G39 `ROADMAP.md`, G40 `CHANGELOG.md`). Works: the files exist and read as a coherent set. Open:
  I have not read them; two `FEATURES.md` rows are false today (row 75 "no file over 300 lines",
  row 85 "skips the dependency-update step"); `TODO_LIST.md` carries a done item as open (T09,
  the third decision record exists) and a resolved one (T17, nothing is skipped any more), and
  its T02 numbers are stale. Effort: M.
- **Environment (M14)**. Done: two of the earlier warnings. Open: "no git remote" (two lines, needs
  M12), state DB at 1.30 GB, and two new ones: the `result` symlink is older than `flake.nix`
  (stale vulnix target) and an I/O history ratchet note. Effort: S.
- **`AGENTS.md`, `STACK.md`, `docs/DOMAIN_LANGUAGE.md`, `CHANGELOG.md`**. Mine were finished;
  another session changed 46, 46, 257 and 34 lines in them after that. Open: that delta is unread.

## c) Not started

All 21 are plan 2 items. Nothing was dispatched after the quota hit at about 04:07 on 12-07, and
the queue before that was ordered lint first.

- **Benchmarks** (G16 to G20): no `Benchmark` function exists anywhere in the module. Priority
  high for a rating library.
- **Short fuzz job in `ci.yml`** (G21). Priority high: fuzzing runs only on demand today.
- **README example check** (G23): the README must equal `rating/example_test.go`. Needs the README
  review first.
- **`internal/mathx`: document the inverse's limits** (G14). Priority medium.
- **Independent reviews** (G41 core, G42 algorithms). Priority high.
- **BuildFlow triage** (G43) and **accepted-noise baseline** (G44). Priority critical for the tag.
- **M09**: `stack-drift-check.sh` and the link check. Priority medium.
- **M12**: `gh repo create LarsArtmann/go-rating --public` and the remote. Priority high.
- **M13**: docs gates. Priority high, two BuildFlow errors come from it.
- **M15**: the owner's BuildFlow command until no error or warning line remains. Critical.
- **G45**: lessons of this run in `AGENTS.md`. **M16**: execution logs in both plans. Medium.
- **M17** push and `meta set --project go-rating`. **M18** tag `v0.1.0`. **M19** follow-up entry in
  the seeding platform's backlog. Last three, in that order.

Not in plan 2 but needed before the tag: a ruling and tests for `internal/duel` and `internal/fit`;
treefmt formatting; the golangci-lint version alignment between flake, local binary and CI; the
error-wrap normalization; the history cleanup; untracking `.docs-gates-preflight.json`.

## d) TOTALLY FUCKED UP

- **Other sessions edited the same repository while I managed it, and I did not notice for
  hours.** Three `crush` processes had the repository as working directory at 04:25; none at 16:49
  and 17:05. They added `internal/duel/duel.go` (91 lines) and `internal/fit/fit.go` (160 lines),
  neither with a test file, moved `glicko`, `glicko2`, `bradleyterry`, `davidson` and
  `plackettluce` onto them, edited `openskill`, `trueskill`, `elo` and `rating/pairwise.go`, and
  left `openskill/pair.go` and `openskill/team.go` behind as dead code. They also wrote the five
  documents of section b and `flake.nix`. Severity: nothing breaks at runtime (build, tests, race
  and the golden vectors are green), but the lint state of six packages went backwards, `openskill`
  coverage fell from 93.5% to 81.6%, and 251 lines of untested shared code sit under five
  packages. Root cause: I dismissed
  the first signal (an agent's note about interference at 12-06 11:22) and never checked for other
  sessions before a dispatch. Mitigation: gates run over the result today; the keep-or-revert
  decision is question 1.
- **Four agents died mid-item on the Z.ai five-hour quota (the third hit) and nothing of theirs
  was finished for thirteen hours.** State now: `.buildflow.yml` is in the wanted state;
  `flake.nix` is written
  with four red checks; `thurstonemostellerfull.go` keeps one finding; `conformance_test.go` is
  over the budget. Severity: medium. Root cause: I ran four `glm-5.4` agents in parallel into a
  quota I knew had been hit twice, and did not apply the fallback rule (retry the failed agents
  through another provider). Mitigation: their sessions are kept and can be resumed.
- **Lint is at 45 findings in 12 files**, against the tag rule:
  - `openskill/pair.go` (11) and `openskill/team.go` (8): `unused`. Both files are dead in full.
  - `wrapcheck` (17): errors from `internal/duel` and `internal/fit` are returned unwrapped
    (`glicko` 5, `glicko2` 3, `bradleyterry` 3, `davidson` 3, `plackettluce` 3). Before the move
    these were calls inside the same package, which the linter does not flag.
  - `varnamelen` (6): `thurstonemostellerpart.go` 4, `thurstonemostellerfull.go` 1,
    `davidson/maximum_test.go` 1.
  - `thurstonemostellerpart.go`: `ireturn` 1, `nonamedreturns` 2.
- **`nix flake check` is red on four of seven checks**, and no run I know of had it green (the two
  `result` links from 03:56 show two outputs built then, not these checks):
  - `lint`: `mkdir /homeless-shelter: permission denied`. The check sets `GOCACHE` but not
    `GOLANGCI_LINT_CACHE`, so the linter wants a cache under a home that does not exist.
  - `test-race`: `cgo: C compiler "gcc" not found`. The race detector needs cgo, and the check
    does not declare a C compiler.
  - `format` (treefmt with gofumpt, goimports, golines, nixfmt): the tree is not in treefmt's
    shape. The log shows golines re-wrapping long `t.Errorf` calls in `whr/whr_test.go` and more.
    Only `gofmt -l` had been used as the format gate until now.
  - `line-budget`: `ratingtest/conformance_test.go: 350 lines (budget is under 300)`.
  - Severity: blocks the flake gate and the BuildFlow full run, which executes `nix flake check`.
    The format fix will add lines to files near the budget, so the line budget must be re-run
    after it.
- **The BuildFlow gate is far from the owner's rule** ("no error or warning line"):

  <!-- check-rows:ledger -->
  | Tool and rule                            | Severity | Count | Note                                                |
  | ---------------------------------------- | -------- | ----- | --------------------------------------------------- |
  | `branching-flow` `INDEX_OUT_OF_RANGE`    | warning  | 267   | not triaged; by package below                       |
  | `erraudit` `generic_return`              | warning  | 56    | "returns bare error interface"                      |
  | `art-dupl` duplicate code                | warning  | 15    | the five OpenSkill models and the batch models      |
  | `branching-flow` `DUPLICATE_TYPE`        | warning  | 10    |                                                     |
  | `stdlib2lo` (`reduce`, `slicetomap`)     | warning  | 11    | wants `samber/lo`; the module has zero dependencies |
  | `stdlib2lo` `lo-dependency-missing`      | warning  | 1     | same rule                                           |
  | `branching-flow` `PHANTOM-COLLISION`     | warning  | 2     |                                                     |
  | `branching-flow` `FLAG_PARAM`            | warning  | 1     |                                                     |
  | `go-structure-linter` examples-directory | warning  | 1     |                                                     |
  | `docs-gates` `audit-all`, `freshness`    | error    | 2     | 3 unharvested items of the first report (3, 10, 16) |
  | `stdlib2lo` (4 rules, info)              | info     | 12    |                                                     |
  | `branching-flow` `COMPOSITION_mixin`     | info     | 13    |                                                     |
  | `branching-flow` `DIVISION_BY_ZERO`      | info     | 2     |                                                     |
  | `branching-flow` `FLAG_PARAM`            | info     | 1     |                                                     |

  All `branching-flow` rules by package: `trueskill` 98, `openskill` 65, `whr` 54, `davidson` 26,
  `plackettluce` 12, `ratingtest` 12, `bradleyterry` 10, `rating` 10, `internal/fit` 4, `glicko`
  3, `glicko2` 2. The largest files for these rules are `whr/update.go` (45),
  `trueskill/matrix.go` (28), `trueskill/schedule.go` (27) and `davidson/fit.go` (16). My 04:07
  dry run counted 250 findings; the likely causes of the growth are files it could not parse at
  the time and `erraudit`, which it did not list. Preflight warnings of the 17:17 run: no remote (twice), state DB 1.30 GB, stale `result`
  symlink, I/O history ratchet. Severity: the largest block between here and the tag. Root cause:
  G43 and G44 were never started.
- **History**: 65 commits, 47 from the daemon, several of them mid-edit states; `8278fef` did not
  build. My 18 commits with real messages sit before and between them. For a public repository
  this reads as noise. Mitigation: planned soft reset and grouped commits before the push
  (question 3).
- **Tracked tool artifact**: `.docs-gates-preflight.json` is committed (daemon commit `fba77c4`,
  file mode 0600). The root also holds `result` and `result-1` symlinks into the nix store and an
  empty `reports/` directory. Severity: low; a private-mode tool snapshot does not belong in a
  public repository.
- **What I forgot, and what I could have done better** (the answer to the first request):
  - I dismissed the first signal of a concurrent session and never looked again.
  - I committed once while the tree was mid-edit: a `;` chain let the commit run after a failed
    check.
  - I wrote a contradictory brief for `AGENTS.md` (a title with an em dash against the no-em-dash
    check) and assumed `testing/quick` in the ADR-0002 brief. Both were corrected in the brief;
    ADR-0002 still names fuzz files that later moved.
  - I underestimated line growth after formatting and after `t.Parallel()`: 6 files became 18.
  - I never produced one whole-repository lint run. "Zero findings" was a sum of agent reports.
    This report closes that gap, with the result above.
  - I ran four agents into a known quota limit and did not apply the provider fallback.
  - I let the daemon create 47 commits, one of them broken.
  - I accepted design smells without writing them down: `whr` orders its keys through
    `fmt.Sprint`, and the header comment of `whr/whr_test.go` still mentions an interpolation that
    moved.
  - Error contexts were left in two shapes: of 91 `fmt.Errorf` calls in production code most put
    the detail after the wrapped error (`%w: competitor %v`), a few put it before
    (`rating period: %w`, `player: %w`, `rating the match as duels: %w`).
  - The status report demanded at 16:49 was not written before that session ran out of context. I
    verified first and never wrote. A report should be written first and verified after.

## e) WHAT WE SHOULD IMPROVE

- **One writer per repository.** Impact: today's 45 lint findings, 251 unread lines and the
  unread documents. Fix: before every dispatch batch, list the `crush` processes whose working
  directory is the repository (one command); on any hit, stop and ask.
- **One whole-repository gate run after every wave.** Impact: regressions from any source would
  surface in minutes, not hours. Fix: one saved chain (build, vet, test, race, lint, line and
  function budgets), run by the manager, never reported from memory.
- **Quota discipline.** Impact: thirteen lost hours and four half-finished files. Fix: apply the
  fallback rule from the global instructions (resume a failed agent through another provider, at
  most four in flight); keep one item to one file so a kill loses one file.
- **Decide lint policy once per finding class instead of per site.** Impact: 17 `wrapcheck` sites
  and 81 BuildFlow warnings (`stdlib2lo` 24, `erraudit` 56, `go-structure-linter` 1) hang on such
  rulings. Fix: a written ruling that errors from the module's own `internal/` packages need no
  extra wrap, that a public function may return a bare `error`, and that `samber/lo` rewrites are
  refused by the zero-dependency rule; then configure or baseline, with the reason.
- **Function budget: scope it.** Impact: 52 test functions are over 30 lines, 4 production
  functions are. Fix: write the budget as "production code; test functions are bounded by the
  300-line file budget" into `AGENTS.md` and `CONTRIBUTING.md`, or plan 52 table-test splits.
  Default until told otherwise: production code only.
- **Coverage of internal packages.** Impact: two packages show 0.0% although nine packages
  exercise them. Fix: measure with `-coverpkg=./...` once, add tests where that shows a gap.
- **The flake's format check must be the format gate.** Impact: `gofmt` alone let the tree drift
  from treefmt's shape. Fix: format with the flake's own formatter before each commit wave.
- **Daemon noise in a soon-public history.** Impact: 47 of 65 commits carry no information. Fix:
  group commits per wave while nothing is pushed, or keep the daemon out of this repository until
  the first push.
- **Write the report first.** Impact: the demanded report is 76 minutes late. Fix: scope line and
  snapshot from the last saved gate output, verification after.

## f) Next things (50, in execution order)

Impact: C critical, H high, M medium, L low. Effort: S under 30 min, M 30 min to 2 h, L over 2 h.

| #                                                                                                                                            | Task                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Impact | Effort | Category          |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ----------------- |
| ~~1~~                                                                                                                                        | ~~Owner answers the three questions in section g~~ done — answered by the rulings of 2026-12-26 under Open questions in `ROADMAP.md`, which the owner delegated to the session                                                                                                                                                                                                                                                                                                   | ~~C~~  | ~~S~~  | ~~Decision~~      |
| ~~2~~                                                                                                                                        | ~~`openskill/pair.go` and `openskill/team.go`: delete the two dead files (19 findings) or wire them back in~~ done — `openskill/team.go` is gone from the tree and `openskill/pair.go` is wired in: its helpers serve the Bradley-Terry and Thurstone-Mosteller models through `fullPairing` and `partialPairing` of `openskill/side.go`, and the `unused` linter that flagged both files here reports nothing since the lint reached zero findings on 2026-12-19 (CHANGELOG.md) | ~~C~~  | ~~S~~  | ~~Cleanup~~       |
| ~~3~~ done on 2026-12-09: no finding in `openskill/` at the lint of 16:06                                                                    | ~~`openskill/thurstonemostellerpart.go`: 7 findings (`varnamelen` 4, `nonamedreturns` 2, `ireturn` 1)~~                                                                                                                                                                                                                                                                                                                                                                          | ~~H~~  | ~~S~~  | ~~Quality~~       |
| ~~4~~ done on 2026-12-09: no finding in `openskill/` at the lint of 16:06                                                                    | ~~`openskill/thurstonemostellerfull.go`: 1 `varnamelen`; `davidson/maximum_test.go`: 1 `varnamelen`~~                                                                                                                                                                                                                                                                                                                                                                            | ~~H~~  | ~~S~~  | ~~Quality~~       |
| ~~5~~                                                                                                                                        | ~~`wrapcheck`: one ruling, then `.golangci.yml` for the module's own `internal/` packages or 17 wrapped sites~~ done — the ruling was made and configured: `.golangci.yml` excludes go-error-family, `internal/` and `rating` from wrapcheck with the reason written in its comment, and every package lints to zero findings since 2026-12-19 (CHANGELOG.md, `.golangci.yml` read 2026-12-26)                                                                                   | ~~H~~  | ~~S~~  | ~~Quality~~       |
| ~~6~~                                                                                                                                        | ~~`ratingtest/conformance_test.go`: move the WinPredictor control into its own file (350 lines to under 300)~~ done — the WinPredictor controls live in their own files (`ratingtest/winpredictor_test.go`, `ratingtest/negative_controls_test.go`), and `conformance_test.go` is 288 lines, under the budget (checked 2026-12-26)                                                                                                                                               | ~~H~~  | ~~S~~  | ~~Quality~~       |
| ~~7~~                                                                                                                                        | ~~`openskill/openskill.go`: `RateTeams` (35 lines) and `New` (32) under 30; `glicko2/period.go` `RatePeriod` (31)~~ done — the three functions are within the budget today: `AGENTS.md` pins the rule that production functions stay under 30 lines and the flake function-budget check runs green with every check (nix flake check green at the closeout of 2026-12-22; BuildFlow exit 0 on 2026-12-23, T03 note)                                                              | ~~M~~  | ~~S~~  | ~~Quality~~       |
| ~~8~~                                                                                                                                        | ~~`whr/update.go`: `newSystem` (53 lines) split into helpers~~ done at `3fece0b`                                                                                                                                                                                                                                                                                                                                                                                                 | ~~M~~  | ~~S~~  | ~~Quality~~       |
| ~~9~~                                                                                                                                        | ~~Whole-repository `golangci-lint run ./...` prints `0 issues`, output saved~~ done — golangci-lint 2.16.0 printed `0 issues.` for the whole module on 2026-12-19 (CHANGELOG.md) and again in the Verified section of the closeout of 2026-12-22                                                                                                                                                                                                                                 | ~~C~~  | ~~S~~  | ~~Gate~~          |
| ~~10~~                                                                                                                                       | ~~`flake.nix`: `lint` check exports `GOLANGCI_LINT_CACHE` under the sandbox temp dir~~ done — the `lint` check exports `GOLANGCI_LINT_CACHE="$TMPDIR/golangci-lint-cache"` (flake.nix, read 2026-12-26) and the check passes with the full flake check green since 2026-12-15 (CHANGELOG.md)                                                                                                                                                                                     | ~~C~~  | ~~S~~  | ~~Bug~~           |
| ~~11~~                                                                                                                                       | ~~`flake.nix`: `test-race` check declares a C compiler~~ done at `208347d`                                                                                                                                                                                                                                                                                                                                                                                                       | ~~C~~  | ~~S~~  | ~~Bug~~           |
| ~~12~~                                                                                                                                       | ~~Format the tree with the flake's treefmt, then re-run lint and the line budget~~ done — the tree is in treefmt shape: the flake format check passes with the whole check green (first full green 2026-12-15, CHANGELOG.md; re-verified at the closeout of 2026-12-22), with lint and the line budget re-run green after it                                                                                                                                                     | ~~H~~  | ~~M~~  | ~~Quality~~       |
| ~~13~~                                                                                                                                       | ~~`flake.nix`: `meta.description` on the six apps; re-check whether a flake-level `meta` block is asked for~~ done — each of the six apps carries its description through `mkApp` in `flake.nix`, and `flake-meta-checker` reported only `meta-main-program` on 2026-12-22, accepted in the baseline for a library; no flake-level `meta` block is asked for                                                                                                                     | ~~M~~  | ~~S~~  | ~~Quality~~       |
| ~~14~~                                                                                                                                       | ~~`nix flake check` green on `x86_64-linux`; evaluate on the two other systems~~ done — `nix flake check` passes every check on x86_64-linux (first full green 2026-12-15, CHANGELOG.md; closeout of 2026-12-22) and `--all-systems` evaluated clean on aarch64-linux and aarch64-darwin on 2026-12-23 (T122 note in TODO_LIST.md; the builds there stay open in T122)                                                                                                           | ~~H~~  | ~~S~~  | ~~Gate~~          |
| ~~15~~                                                                                                                                       | ~~One golangci-lint version for flake, local binary (v2.15.0) and `ci.yml` (v2.14.0)~~ done — the CI workflow pins golangci-lint v2.16.0, the version the local binary reports (CHANGELOG.md), and the flake lint check runs green with the rest of the checks (closeout of 2026-12-22)                                                                                                                                                                                          | ~~M~~  | ~~S~~  | ~~Quality~~       |
| ~~16~~                                                                                                                                       | ~~BuildFlow triage (G43): classify all 394 findings as real or noise, per group with a reason, `INDEX_OUT_OF_RANGE` first~~ done — the triage is complete: every `INDEX_OUT_OF_RANGE` site was read on 2026-12-22 and none was open, and the baseline accepts the rule families with a reason each (AGENTS.md, `.buildflow-baseline.json`; T03 note: the triage of 2026-12-22 and 2026-12-23 complete)                                                                           | ~~C~~  | ~~L~~  | ~~Quality~~       |
| ~~17~~                                                                                                                                       | ~~Fix every `INDEX_OUT_OF_RANGE` site the triage calls real~~ done — the triage left no open index: the one real site it surfaced, `rating.RateSingles` on an empty team, is closed with `ErrResultCount` (AGENTS.md, read 2026-12-26)                                                                                                                                                                                                                                           | ~~C~~  | ~~M~~  | ~~Bug~~           |
| ~~18~~                                                                                                                                       | ~~`buildflow baseline add <tool:rule>` with a reason per accepted family, after question 2 (G44)~~ done — `.buildflow-baseline.json` accepts the eight rules with a reason each, triaged 2026-12-22 (AGENTS.md lists them), and the owner ruling of 2026-12-26 confirms a reasoned baseline satisfies the gate (ROADMAP.md, Open questions)                                                                                                                                      | ~~H~~  | ~~S~~  | ~~Quality~~       |
| ~~19~~ done: `docs-gates freshness . --audit-all` reports no unharvested item of the first three reports on 2026-12-09 at 16:41 and at 22:50 | ~~docs-gates: harvest or annotate the first report's items 3, 10 and 16; then harvest this report (M13)~~                                                                                                                                                                                                                                                                                                                                                                        | ~~H~~  | ~~S~~  | ~~Documentation~~ |
| ~~20~~                                                                                                                                       | ~~Preflight: remove the stale `result` and `result-1` symlinks, vacuum the state DB when no BuildFlow process runs, add the remote~~ done — the stale `result` and `result-1` symlinks are gone from the root (checked 2026-12-26), the origin remote and the pushes exist since 2026-12-16 (T06 note), and the state-DB warning no longer appears: T03 counts two preflight warnings left (env/binary-freshness, system/io-history-ratchet)                                     | ~~M~~  | ~~S~~  | ~~Cleanup~~       |
| ~~21~~                                                                                                                                       | ~~Review `internal/duel` and `internal/fit`: API, error semantics, convergence loop; then decide their tests~~ done — both packages were reviewed and their tests decided: they carry their own tests today (`internal/duel/duel_test.go`, `is_nil_test.go`, `rate_pairwise_test.go`; `internal/fit/fit_test.go`, `roster_test.go`), each at 100.0% through its own tests (closeout of 2026-12-22; tree checked 2026-12-26)                                                      | ~~H~~  | ~~M~~  | ~~Quality~~       |
| ~~22~~                                                                                                                                       | ~~Review the production diffs since `ead555b` in `glicko`, `glicko2`, `bradleyterry`, `davidson`, `plackettluce`, `openskill`, `trueskill`, `elo` and `rating`~~ done — the packages were kept (ROADMAP.md, Open questions, the parallel-sessions bullet, ruled 2026-12-26) and every one of the nine was read again by the independent core and algorithm reviews of 2026-12-23, which closed 25 findings in the current code (closeout report of 2026-12-22, last section)     | ~~H~~  | ~~M~~  | ~~Quality~~       |
| ~~23~~                                                                                                                                       | ~~Read `README.md`, `FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md`, `CHANGELOG.md`; fix the two false `FEATURES.md` rows and the stale `TODO_LIST.md` rows~~ done — `FEATURES.md` states the file budget measured true on 2026-12-23 and its CI and Dependabot row states exactly what was verified, and TODO_LIST.md was read against the code on 2026-12-22 with three stale rows rewritten (closeout of 2026-12-22, item 11)                                                     | ~~H~~  | ~~M~~  | ~~Documentation~~ |
| ~~24~~                                                                                                                                       | ~~Read the later edits to `AGENTS.md`, `STACK.md`, `docs/DOMAIN_LANGUAGE.md`~~ **NOT-DO — the delta it names no longer exists: `AGENTS.md`, `STACK.md` and `docs/DOMAIN_LANGUAGE.md` were rewritten many times since 2026-12-07, and the corpus is audited per doc wave since the closeout of 2026-12-24 (T126 note in TODO_LIST.md).**                                                                                                                                          | ~~H~~  | ~~M~~  | ~~Documentation~~ |
| ~~25~~                                                                                                                                       | ~~Untrack `.docs-gates-preflight.json` and ignore it; decide on the empty `reports/` directory~~ done — both paths are untracked and in `.gitignore` (lines 76 and 102) on 2026-12-22; `reports/` holds only a coverage artifact of a local run and stays ignored                                                                                                                                                                                                                | ~~L~~  | ~~S~~  | ~~Cleanup~~       |
| ~~26~~                                                                                                                                       | ~~Coverage with `-coverpkg=./...` for `internal/duel` and `internal/fit`; tests for the gaps it shows~~ done — `go test -coverpkg=./...` covered 96.2% of all statements at the closeout of 2026-12-22 with the gap tool listing 92 lines, and both internal packages carry their own tests since (tree checked 2026-12-26)                                                                                                                                                      | ~~M~~  | ~~M~~  | ~~Feature~~       |
| ~~27~~ routed: `TODO_LIST.md` T15                                                                                                            | ~~`elo/bench_test.go` (G16)~~                                                                                                                                                                                                                                                                                                                                                                                                                                                    | ~~M~~  | ~~S~~  | ~~Feature~~       |
| ~~28~~                                                                                                                                       | ~~`glicko2/bench_test.go` (G17)~~ done — `glicko2/bench_test.go` exists with `Benchmark` functions (tree checked 2026-12-26)                                                                                                                                                                                                                                                                                                                                                     | ~~M~~  | ~~S~~  | ~~Feature~~       |
| ~~29~~                                                                                                                                       | ~~`trueskill/bench_test.go` (G18)~~ done — `trueskill/bench_test.go` exists with `Benchmark` functions (tree checked 2026-12-26)                                                                                                                                                                                                                                                                                                                                                 | ~~M~~  | ~~S~~  | ~~Feature~~       |
| ~~30~~                                                                                                                                       | ~~`openskill/bench_test.go` (G19)~~ done — `openskill/bench_test.go` exists with `Benchmark` functions (tree checked 2026-12-26)                                                                                                                                                                                                                                                                                                                                                 | ~~M~~  | ~~S~~  | ~~Feature~~       |
| ~~31~~                                                                                                                                       | ~~`glicko/bench_test.go` and `rating/bench_test.go` (G20)~~ done — `glicko/bench_test.go` and `rating/bench_test.go` exist with `Benchmark` functions (tree checked 2026-12-26)                                                                                                                                                                                                                                                                                                  | ~~M~~  | ~~S~~  | ~~Feature~~       |
| ~~32~~ routed: `TODO_LIST.md` T15                                                                                                            | ~~`whr/bench_test.go`~~                                                                                                                                                                                                                                                                                                                                                                                                                                                          | ~~M~~  | ~~S~~  | ~~Feature~~       |
| ~~33~~                                                                                                                                       | ~~`ci.yml`: short fuzz job for the four targets (G21)~~ done — the fuzz job runs the four targets at 45 s each in `.github/workflows/ci.yml` (read 2026-12-26) and ran without a failure on 2026-12-15 (CHANGELOG.md)                                                                                                                                                                                                                                                            | ~~H~~  | ~~S~~  | ~~Feature~~       |
| ~~34~~                                                                                                                                       | ~~Fuzz run with a time budget on the four targets before the tag~~ done — the four fuzz targets ran 45 seconds each without a failure on 2026-12-15 (CHANGELOG.md) and the CI fuzz job repeats the run on every push                                                                                                                                                                                                                                                             | ~~M~~  | ~~M~~  | ~~Quality~~       |
| ~~35~~                                                                                                                                       | ~~`internal/mathx/mathx.go`: document the inverse's limits (G14)~~ done — `NormalCDFInverse` documents its limits in `internal/mathx/mathx.go`: finite only for p strictly between 0 and 1, with the plateau near the lower end spelled out (read 2026-12-26)                                                                                                                                                                                                                    | ~~M~~  | ~~S~~  | ~~Documentation~~ |
| ~~36~~                                                                                                                                       | ~~Error contexts: one shape, then fix the six sites that use the other~~ done — the error contexts were reworked onto coded errors: `AGENTS.md` pins the one shape (`errorcontext.Of` at the call site, sentinels of go-error-family) and `erraudit` keeps `errors.New`, `fmt.Errorf` and `errors.Join` out of production code (AGENTS.md, read 2026-12-26)                                                                                                                      | ~~M~~  | ~~S~~  | ~~Quality~~       |
| ~~37~~                                                                                                                                       | ~~ADR-0002 fuzz file names, `whr/whr_test.go` header comment, `whr` key ordering through `fmt.Sprint` (fix or backlog)~~ done — ADR-0002 names no moved fuzz file (no `whr/` or `rating/` path in it, checked 2026-12-26), the header of `whr/whr_test.go` states what the file tests today, and the `fmt.Sprint` key order stands as the documented determinism mechanism of `Dataset.orderedGames` (the order depends on the set of games only)                                | ~~L~~  | ~~S~~  | ~~Documentation~~ |
| ~~38~~                                                                                                                                       | ~~Review the 9 `//nolint` directives (7 production, 2 tests) against their written reasons~~ done — every `//nolint` in the tree carries its written reason (13 sites read 2026-12-26): the five openskill constructors and the two seams of `rating/erase.go` (ireturn), the errorlint checks of `internal/errorcontext`, the gosec seeded source of `ratingtest`, and the dupl and unparam test helpers                                                                        | ~~M~~  | ~~S~~  | ~~Quality~~       |
| ~~39~~                                                                                                                                       | ~~Function budget for tests: write the ruling into `AGENTS.md` and `CONTRIBUTING.md`~~ done — the ruling stands in both files: `AGENTS.md` (functions in production code stay under 30 lines; a test table may run longer) and `CONTRIBUTING.md` (files under 300 lines, functions under 30 in production code; read 2026-12-26)                                                                                                                                                 | ~~M~~  | ~~S~~  | ~~Documentation~~ |
| ~~40~~                                                                                                                                       | ~~README examples equal `rating/example_test.go`, as a test (G23)~~ done — `rating/readme_test.go` pins the `go` blocks of the README to contiguous runs of the `Example` functions (AGENTS.md; file in the tree, read 2026-12-26)                                                                                                                                                                                                                                               | ~~M~~  | ~~S~~  | ~~Feature~~       |
| ~~41~~                                                                                                                                       | ~~`go test -shuffle=on` a few times, and the gates with `GOWORK=off` from the repository root~~ done — three shuffled runs (`-shuffle=on -count=1`) printed 16 ok each and one shuffled run with `GOWORK=off` printed 16 ok (closeout of 2026-12-22, Verified section; the ordered gate run, T59)                                                                                                                                                                                | ~~M~~  | ~~S~~  | ~~Quality~~       |
| ~~42~~                                                                                                                                       | ~~Independent review of the core: `rating`, `ratingtest`, `whr` (G41); fix the findings~~ done — the independent core review ran read-only and closed 12 findings with four new negative controls in `ratingtest` (closeout of 2026-12-22, last section item 1; the closeout report of 2026-12-23 20-29, item 1)                                                                                                                                                                 | ~~H~~  | ~~L~~  | ~~Quality~~       |
| ~~43~~                                                                                                                                       | ~~Independent review of the eight algorithm packages (G42); fix the findings~~ done — the algorithm review of the eight packages closed 13 findings as row T05, section a item 2 of the archived closeout report of 2026-12-23 20-29                                                                                                                                                                                                                                             | ~~H~~  | ~~L~~  | ~~Quality~~       |
| ~~44~~                                                                                                                                       | ~~`stack-drift-check.sh` and the link check (M09)~~ done — `stack-drift-check.sh` exits 0 and every relative Markdown link resolves, both checked on 2026-12-20 (22 links; the script finds go-error-family declared in Chosen foundation)                                                                                                                                                                                                                                       | ~~M~~  | ~~S~~  | ~~Documentation~~ |
| ~~45~~                                                                                                                                       | ~~`AGENTS.md`: lessons of this run (G45)~~ done at `9759d1a`                                                                                                                                                                                                                                                                                                                                                                                                                     | ~~M~~  | ~~S~~  | ~~Documentation~~ |
| ~~46~~                                                                                                                                       | ~~Execution log appended to both plans (M16)~~ done at `a0dc050`                                                                                                                                                                                                                                                                                                                                                                                                                 | ~~M~~  | ~~S~~  | ~~Documentation~~ |
| ~~47~~                                                                                                                                       | ~~History cleanup after question 3: `git reset --soft ead555b`, then grouped commits with real messages~~ **Won't implement — the owner closed it on 2026-12-26: the history stays as it is, the squash planned before the first push is closed and no force push is made (ROADMAP.md, Open questions, the daemon commit messages bullet).**                                                                                                                                     | ~~H~~  | ~~M~~  | ~~Cleanup~~       |
| ~~48~~                                                                                                                                       | ~~`gh repo create LarsArtmann/go-rating --public`, ssh remote, push, first green CI run (M12, M17)~~ done — the public repository, the origin remote and the pushes exist since 2026-12-16 and CI runs on every push, green since the secret-scan fix (T06 note; the run of 2026-12-25 13:56 UTC passed whole, CHANGELOG.md)                                                                                                                                                     | ~~H~~  | ~~S~~  | ~~Feature~~       |
| ~~49~~                                                                                                                                       | ~~`env -u GOEXPERIMENT buildflow --fix --build-mode=full --budget 15m --log-level warn --max-time 15m` prints no error or warning line (M15)~~ done — `buildflow` exits 0 with the findings gate green on the committed tree (2026-12-23, T03 note), and the owner ruling of 2026-12-26 accepts the committed baseline with its reason for the families the project declines (ROADMAP.md, Open questions)                                                                        | ~~C~~  | ~~M~~  | ~~Gate~~          |
| ~~50~~                                                                                                                                       | ~~`meta set --project go-rating`; tag `v0.1.0` through the release skill, only after 49; follow-up entry in the seeding platform's backlog (M18, M19)~~ done — closed 2027-01-01: ruled on 2026-12-30 in ADR-0008: with T106 it became the open question "The name of the seeding platform" of `ROADMAP.md` (the purge of T19 in `CHANGELOG.md`)                                                                                                                                 | ~~C~~  | ~~S~~  | ~~Feature~~       |

## g) Questions I cannot answer myself

1. **Are the other sessions that worked in this repository yours, and do I keep or revert what
   they wrote?** Tried: the process list at 04:25 showed three `crush` processes with the
   repository as working directory, none at 16:49 and 17:05; their commits carry only the daemon's
   message; nothing in the repository names an author. Affected: `internal/duel`, `internal/fit`,
   the five moved packages and the four edited ones (section d, item 1), `README.md`,
   `FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md`,
   `CHANGELOG.md`, `flake.nix`, and edits in `AGENTS.md`, `STACK.md`,
   `docs/DOMAIN_LANGUAGE.md`. My recommendation: keep and review. Tests, race and the golden
   vectors stay green, and a shared option handler for the three batch models looks like the right
   intent from the exported names (I have not read the code). Reverting would restore the lint
   state of six packages and drop whatever the documents are worth.

2. **Does "no error or warning line" accept a reasoned `buildflow baseline` for rule families the
   project declines on principle, or must those findings disappear through code and
   configuration?** Affected: `stdlib2lo` (24 findings, the module has zero dependencies),
   `erraudit` bare `error` returns (56), `art-dupl` across the five OpenSkill models (15, the
   models are deliberate twins), `go-structure-linter` examples-directory (1). Tried: I can
   triage the 267 index warnings myself; this ruling decides the size of everything else. My
   recommendation: baseline those four families with a written reason each, and fix every finding
   that names a real risk.

3. **History before the first push: do I squash the 47 daemon commits into grouped commits with
   real messages, and can you pause the auto-commit daemon for this repository during that
   window?** The route is `git reset --soft ead555b` followed by grouped commits: no rebase, no
   file discarded, reversible until the push. The daemon commits every few minutes and would
   capture the regrouping halfway. Tried: nothing; this is your preference on a public history,
   and the daemon is not mine to stop. If you prefer the history as it is, I push it unchanged.

**Defaults I will take unless you say otherwise:** the function budget applies to production code;
`wrapcheck` is configured for the module's own `internal/` packages instead of wrapping 17 sites;
the two internal packages get tests only where `-coverpkg` shows a gap; the status report is
harvested into `TODO_LIST.md` after you answer, not before.
