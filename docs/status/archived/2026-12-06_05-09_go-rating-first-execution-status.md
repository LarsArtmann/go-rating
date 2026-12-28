# go-rating: status of the first execution run

> **Live remainder:** TODO_LIST.md T03, T04, T05, T06, T07, T08, T11, T15, T19; ROADMAP.md, theme 1 (the rating-rule presets and the TrueSkill 2 and Elo-MMR research), theme 2 (OpenSkill scores and balance) and theme 3 (the documentation website).
> Update 2026-12-27: sections c, d and g carry their verdicts and a dated audit note; of the rows above only T03 and T19 are still open, and T06, T07 and T15 are closed on the record (`CHANGELOG.md`).
> 2026-12-28: of these rows T03 and T19 are open; T04, T05, T06, T07, T08, T11 and T15 are closed since.

> **Scope.** Written 2026-12-06 05:09 CET from this session's run only. Verified at report
> time with `date`, `git log`, `git status`, `gofmt -l .`, `go build ./...` and one
> `go test -cover` per package, on the committed history plus the uncommitted working tree.
> Committed `HEAD` is `b882a6c`; the tree also holds uncommitted work listed below. Not
> verified at report time: lint (no lint configuration exists yet), `go test -race`, Nix,
> CI, the BuildFlow gates, and anything after the subagent quota ran out. Nothing was
> pushed and no GitHub repository exists.
>
> **Blocking fact.** The Z.ai subagent quota is exhausted until 2026-12-06 12:00:59 CET.
> Three in-flight items died with it; one left a broken file (section d).

## Snapshot

<!-- check-rows:ledger -->

| Measure                   | Value                                                                                                                      |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| Commits                   | 5 (`1e12761` plan, `ab319f8` go.mod fix, `6ad0211` core, `c4318d3` algorithms, `b882a6c` TrueSkill and OpenSkill finished) |
| Packages building         | 11 of 11                                                                                                                   |
| Packages green            | 10 of 11 (`ratingtest` is red)                                                                                             |
| Coverage (green packages) | 91.7% to 100%                                                                                                              |
| Planned items             | 103; about 62 done, 3 partial, about 38 not started                                                                        |
| Pushed                    | nothing                                                                                                                    |

<!-- check-rows:ledger -->

| Package          | Test | Coverage | State                                     |
| ---------------- | ---- | -------- | ----------------------------------------- |
| `internal/mathx` | ok   | 100.0%   | committed                                 |
| `rating`         | ok   | 96.7%    | committed; examples uncommitted           |
| `elo`            | ok   | 95.0%    | committed                                 |
| `glicko`         | ok   | 93.7%    | committed                                 |
| `glicko2`        | ok   | 91.7%    | committed                                 |
| `trueskill`      | ok   | 93.2%    | committed                                 |
| `openskill`      | ok   | 93.5%    | committed                                 |
| `bradleyterry`   | ok   | 96.7%    | uncommitted                               |
| `plackettluce`   | ok   | 96.7%    | uncommitted                               |
| `davidson`       | ok   | 97.2%    | uncommitted                               |
| `ratingtest`     | FAIL | n/a      | uncommitted; `TestSystems_Recover` panics |

## a) Fully done

- **Plan of record** with Pareto tiers, 27 tasks, 103 single-file items, mermaid execution
  graph and the core API contract; committed.
- **Core package**: `Skill`, `Uncertain`, `Outcome`, `Match`, `CheckMatch`, the five
  interfaces, `Pairwise` adapter, `Erase`, `Table` with exact snapshots and restore.
- **Elo**, verified by closed-form values; fuzz target; runnable example.
- **Glicko and Glicko-2**, verified against both of Glickman's worked examples with exact
  expected values recomputed independently; rating periods, inactivity, fuzz targets.
- **TrueSkill**: the real factor-graph algorithm (teams, ties, partial play). 35 cases of the
  reference suite match within 1e-3, including the Microsoft eight-player example; 15
  published match-quality values match within 5e-4; 12.8 million fuzz executions clean.
- **OpenSkill**: all five Weng-Lin models bit-exact with the reference executed at a pinned
  commit on 20 rating cases, plus 2 prediction cases and a six-team case that exercises the
  partial-pairing window; overflow guard; 6.85 million fuzz executions clean.
- **Batch models** Bradley-Terry, Plackett-Luce and Davidson: closed forms, monotone
  likelihood, agreement with an independent optimizer to 1e-6, every error path.
- **Conformance suite** `ratingtest.Assert` with `Sides`, `SideAdvantage` and `Collect`, and
  its own tests with six negative controls (all confirmed, in isolation).
- **Order-recovery simulation** `ratingtest.Recovery`; measured rank correlations 0.97 to
  1.0 for all eleven shipped systems.
- **Community files**: `.gitignore`, `.gitattributes`, `.editorconfig`, `dprint.json`,
  `git-town.toml` (committed); `AUTHORS`, `SECURITY.md`, `CONTRIBUTING.md`, `.buildflow.yml`,
  `.github/workflows/ci.yml`, `.github/dependabot.yml` (uncommitted).

Bugs that the "implementer and test writer are different subagents" rule caught: a wrong
normal-density exponent, a Glicko-2 step-7 slip, a TrueSkill schedule bug that made every
pair a tie, the OpenSkill NaN overflow, the conformance suite's mirror check, the recovery
NaN loophole, and a stale Bradley-Terry boundary path.

## b) Partially done

| Item                                                                                                                                                                                    | State                                                                                                                                                                                                                                     |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~`ratingtest/systems_test.go`~~ done at `9759d1a`                                                                                                                                      | ~~Half rewritten when the quota hit. Still contains the child-process trick and panics in `TestSystems_Recover` (line 157). Needed: finish the rewrite on `Collect` and `SideAdvantage`.~~                                                |
| ~~`.golangci.yml`~~ done at `9759d1a`, `174b931`                                                                                                                                        | ~~Not created. BuildFlow's auto-configure only rewrites an existing file, so it must be seeded from the fleet standard first.~~                                                                                                           |
| ~~Line budget~~ done — `glicko.go` and `glicko2.go` were split at `0f6f4a3` and `986c0b8`; `ratingtest/conformance_test.go` went over the budget later, TODO_LIST Medium impact T21 row | ~~`glicko/glicko.go` (302 lines) and `glicko2/glicko2.go` (301) exceed the 300-line rule; `trueskill/schedule.go` sits at exactly 300; five more files sit at 299 with no headroom, and some doc comments were compressed to get there.~~ |
| ~~Uncommitted work~~ done at `7cfefd6`                                                                                                                                                  | ~~Four packages and seven community files pass their tests but are not committed.~~                                                                                                                                                       |
| ~~Plan execution log~~ done — appended to both plans on 2026-12-07                                                                                                                      | ~~Not appended to the plan.~~                                                                                                                                                                                                             |

## c) Not started

`flake.nix` and lock, `README.md`, `AGENTS.md`, `STACK.md`, `docs/DOMAIN_LANGUAGE.md`,
the three ADRs, `FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md`, `CHANGELOG.md`, the lint run
and its fixes, `go test -race`, Nix and CI checks, the BuildFlow findings (six error-level
findings in its dry run), both independent reviews, Whole-History Rating (not even the
reference-notes item ran), `meta` registration, the GitHub repository and the push, the
first release tag, the follow-up entry in the seeding platform's backlog, and the
retrospective in `AGENTS.md`.

> Audit note, 2026-12-27: every item of this list exists in the tree, except the follow-up entry in the seeding platform's backlog (`TODO_LIST.md` T19); the retrospective stands in `AGENTS.md`.

## d) Totally fucked up

1. ~~**Shared build cache wiped.** The shared Go build cache filled up mid-run and a~~ done — the lesson is in AGENTS.md: never run go clean -cache, point GOCACHE at a private directory instead
   ~~subagent ran `go clean -cache` on it instead of switching to a private cache. Every other~~
   ~~session on this machine recompiles from scratch. No source data was lost. The run then~~
   ~~moved to a private cache; the instruction should have been in every prompt from the start.~~
2. ~~**Subagent quota exhausted.** Three items died at the five-hour limit; one left~~ done — the rule of the session context since 2026-12-02 is to stop after one provider failure and ask; the auto-commit daemon now commits every wave
   ~~`ratingtest` broken. Work was not committed after every wave, so about an hour of~~
   ~~finished work sits uncommitted.~~
3. ~~**My own wrong specifications.** Expected values I computed by hand were wrong four~~ done — AGENTS.md rules that expected values come from a published vector or an executed reference implementation, never from a hand computation
   ~~times (pairwise three-side case, three Elo tables). Two update equations were wrong:~~
   ~~the Plackett-Luce minorization step I specified diverges, and the Davidson fixed point~~
   ~~had to be taken on the square root of the worth. The "expected scores sum to one"~~
   ~~contract was false for Glicko. The OpenSkill tie-averaging I assumed is dead code in the~~
   ~~reference, and the reference rescales weights to the range 1 to 2. Subagents corrected~~
   ~~all of these; none shipped.~~
4. ~~**An invalid `go.mod` comment** (`#` instead of `//`) blocked every build until a~~ done — go.mod carries only the comment syntax Go reads; go mod tidy -diff prints nothing
   ~~subagent reported it.~~
5. ~~**The conformance suite rejected every correct system** (mirror check compared the same~~ done — the mirror check was rewritten and every online system passes ratingtest.Assert (green 2026-12-27)
   ~~index) and its tie check never ran for any system. Both are fixed; nothing was verified~~
   ~~against the suite before the fix.~~
6. ~~**Unexplained write race.** Two subagent instances edited `plackettluce.go` at the same~~ done — one session per document since the ruling of 2026-12-26 (CHANGELOG.md, the purge of T34)
   ~~time. The file on disk is consistent and tested, but the cause is unknown.~~
7. ~~**A subagent ran `git stash` and `git stash pop`** inside the repository. The stash list~~ done — no repeat is recorded since; one session per document (ruling of 2026-12-26) removes the shared-tree case
   ~~is empty and nothing was lost, but it was never allowed.~~
8. ~~**Community files copied before their targets existed.** `CONTRIBUTING.md` and `ci.yml`~~ done — CONTRIBUTING.md and .github/workflows/ci.yml exist beside flake.nix, .golangci.yml and AGENTS.md (read 2026-12-27)
   ~~reference `flake.nix`, `.golangci.yml` and `AGENTS.md`, none of which exist yet.~~

## e) What we should improve

- Never put a hand-computed number in a work order. Require the writer to compute expected
  values with an independent tool; that rule caught every wrong value I did ship in prompts.
- Execute the reference implementation for vectors instead of trusting checked-in data or
  my memory of the paper. It settled three disputes in one step.
- Commit after every wave. Uncommitted finished work is the largest avoidable risk here.
- Split files by concern up front. The 300-line budget forced compressed comments, merged
  import groups and dead helpers in five packages.
- State the forbidden commands in every prompt: no `go clean`, no `git stash`, private
  `GOCACHE` only.
- Give a new gate its negative controls before relying on it. The conformance suite needed
  the same proof it demands from others.
- Plan subagent work around the five-hour quota window and say so in the plan.

## f) Next things, most valuable first

| #                                                                                                                                                                                  | Item                                                                                  | Why                                                                          |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| ~~1~~ done at `9759d1a`                                                                                                                                                            | ~~Finish `ratingtest/systems_test.go` on `Collect` and `SideAdvantage`~~              | ~~only red package~~                                                         |
| ~~2~~ done at `7cfefd6`                                                                                                                                                            | ~~Commit the four packages and the community files after the name gate~~              | ~~protect finished work~~                                                    |
| ~~3~~ done at `9759d1a`, `174b931`                                                                                                                                                 | ~~Seed `.golangci.yml` from the fleet standard, then run BuildFlow's auto-configure~~ | ~~every later fix depends on it~~                                            |
| ~~4~~ done — whole-repository lint run printed `0 issues` on 2026-12-07 19:41                                                                                                      | ~~Lint each package and fix the findings~~                                            | ~~known: dead `btpGamma`, import grouping in `openskill.go`, magic numbers~~ |
| ~~5~~ done at `d38c4b4`, `986c0b8`, `b99df6d`, `174b931`                                                                                                                           | ~~Split `glicko.go`, `glicko2.go` and `openskill.go`; restore normal formatting~~     | ~~line budget and style~~                                                    |
| 6 **→ routed to TODO_LIST High impact T01 row (the flake exists; four of its seven checks were red on 2026-12-07 17:10)**                                                          | `flake.nix` and lock, then `nix flake check`                                          | fleet requirement, CI needs it                                               |
| ~~7~~ done (docs-health pass 2026-12-07)                                                                                                                                           | ~~`README.md` with the algorithm table, quick start and the verification story~~      | ~~adoption~~                                                                 |
| ~~8~~ done at `9759d1a`                                                                                                                                                            | ~~`AGENTS.md` (with the Go-version line the CI trio check reads)~~                    | ~~sessions and CI~~                                                          |
| ~~9~~ done — the stack drift check exits 0 (docs-health audit, 2026-12-07)                                                                                                         | ~~`STACK.md` plus the drift check~~                                                   | ~~fleet requirement~~                                                        |
| ~~10~~ done — re-verified against the declarations of every package on 2026-12-07 (docs-health audit)                                                                              | ~~`docs/DOMAIN_LANGUAGE.md`~~                                                         | ~~shared vocabulary~~                                                        |
| ~~11~~ done — the first two records at `b99df6d`; the third, `docs/adr/0003-verified-algorithms-only.md`, exists since 2026-12-07                                                  | ~~ADRs: typed cores and erased seam; zero dependencies; verified algorithms only~~    | ~~durable decisions~~                                                        |
| ~~12~~ done (docs-health pass 2026-12-07)                                                                                                                                          | ~~`FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md`, `CHANGELOG.md`~~                       | ~~honest inventory~~                                                         |
| 13 **→ routed to TODO_LIST Medium impact T25 row (tests for `internal/duel` and `internal/fit`); race and total coverage were green on 2026-12-07 18:47**                          | `go test -race ./...` and total coverage                                              | gate                                                                         |
| ~~14~~ done — `go mod tidy -diff` empty and `GOWORK=off go build ./...` clean on 2026-12-07                                                                                        | ~~`go mod tidy -diff` and `GOWORK=off go build ./...`~~                               | ~~CI drift guard~~                                                           |
| 15 **→ routed to TODO_LIST High impact T03 row**                                                                                                                                   | Work the six BuildFlow findings                                                       | CI gate                                                                      |
| ~~16~~ done — the directory is ignored by the BuildFlow-managed block of `.gitignore` and holds a local coverage file only (2026-12-07)                                            | ~~Decide about the `reports/` directory BuildFlow created~~                           | ~~ignore or commit~~                                                         |
| 17 **→ routed to TODO_LIST High impact T04 row**                                                                                                                                   | Independent review of core, adapters and ledger; fix findings                         | catches what tests miss                                                      |
| 18 **→ routed to TODO_LIST High impact T05 row**                                                                                                                                   | Independent review of the algorithm packages; fix findings                            | same                                                                         |
| ~~19~~ done at `f629e72`                                                                                                                                                           | ~~`Table.Record`: return an error when a system returns the wrong number of results~~ | ~~today it would panic~~                                                     |
| ~~20~~ done at `0f6f4a3`, `986c0b8`, `d38c4b4`                                                                                                                                     | ~~Document the Glicko period contract in the `RatePeriod` comment~~                   | ~~a test writer misread it~~                                                 |
| 21 **→ routed to TODO_LIST Medium impact T11 row**                                                                                                                                 | Document or guard `NormalCDFInverse` returning infinity below 1e-16                   | known limit                                                                  |
| ~~22~~ done — a positive control and three negative controls in `ratingtest/conformance_test.go` (`TestAssert_Passes`, `TestAssert_Rejects`); the tests passed on 2026-12-07 18:47 | ~~Add a `WinPredictor` control to the conformance tests~~                             | ~~no test system implements it~~                                             |
| 23 **→ routed to TODO_LIST Medium impact T15 row**                                                                                                                                 | Benchmarks per system                                                                 | none exist                                                                   |
| 24 **→ routed to TODO_LIST Medium impact T14 row**                                                                                                                                 | Short fuzz job in CI                                                                  | fuzz targets exist but only run as seeds                                     |
| ~~25~~ done at `0f6f4a3`, `2865122`                                                                                                                                                | ~~Whole-History Rating: reference notes, then implementation or roadmap~~             | ~~no Go library has it~~                                                     |
| ~~26~~ done — appended to both plans on 2026-12-07                                                                                                                                 | ~~Append the execution log to the plan~~                                              | ~~traceability~~                                                             |
| ~~27~~ done — in `AGENTS.md` since `9759d1a`; the lessons of the second run were added on 2026-12-07                                                                               | ~~Record lessons in `AGENTS.md`~~                                                     | ~~next session~~                                                             |
| 28 **→ routed to TODO_LIST Medium impact T08 row**                                                                                                                                 | `meta set --project go-rating`                                                        | fleet inventory                                                              |
| 29 **→ routed to TODO_LIST High impact T06 row**                                                                                                                                   | Name gate, create the GitHub repository, push                                         | delivery                                                                     |
| 30 **→ routed to TODO_LIST Low impact T19 row**                                                                                                                                    | Follow-up entry in the seeding platform's backlog                                     | no lost work                                                                 |
| ~~31~~ done — documented as fixed constants in `docs/DOMAIN_LANGUAGE.md` (draw margin, pairing window) and in `FEATURES.md`                                                        | ~~OpenSkill: expose the draw margin and the window size, or document the constants~~  | ~~hardcoded today~~                                                          |
| ~~32~~ done at `b882a6c`                                                                                                                                                           | ~~TrueSkill: note the 1e-5 three-side tolerance in the test~~                         | ~~reference iteration differs~~                                              |
| ~~33~~ done — on `ROADMAP.md`, theme 1                                                                                                                                             | ~~Rating-rule presets (FIDE, USCF)~~                                                  | ~~roadmap~~                                                                  |
| ~~34~~ done — on `ROADMAP.md`, theme 1                                                                                                                                             | ~~TrueSkill 2 and Elo-MMR research~~                                                  | ~~roadmap~~                                                                  |
| ~~35~~ done — on `ROADMAP.md`, theme 2                                                                                                                                             | ~~OpenSkill scores and balance~~                                                      | ~~roadmap~~                                                                  |
| ~~36~~ done — on `ROADMAP.md`, theme 3                                                                                                                                             | ~~Documentation website~~                                                             | ~~roadmap~~                                                                  |
| 37 **→ routed to TODO_LIST High impact T07 row**                                                                                                                                   | First release through the release skill                                               | needs owner go                                                               |

## g) Questions I cannot answer myself

1. ~~Should `LarsArtmann/go-rating` be created as a **public** repository and pushed to, or~~ done — answered by the owner: the repository is public and pushed, and v0.1.0 is out since 2026-12-27
   ~~private first? The plan says push; visibility was never stated.~~
2. ~~Should the first tag (`v0.1.0`) be cut right after the push? Publishing to the Go module~~ done — the tag waited for a green tree and a green CI run; it is an annotated tag on 3ecff4d since 2026-12-27
   ~~proxy is irreversible.~~
3. ~~While the Z.ai quota is exhausted (until 12:00:59 CET today), should I wait, or may~~ done — ruled in the session context of 2026-12-02: the provider is the owner's choice, so a session stops and asks after one failure
   ~~subagents run on another provider for that time?~~

~~Waiting for instructions.~~ The instructions came: the repository went public, the tag was cut and the provider question is ruled (verdicts above, 2026-12-27).
