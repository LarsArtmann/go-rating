# go-rating: from a green tree to a tagged v0.1.0, Pareto plan of 2026-12-25

> **Status:** plan for the open backlog, written 2026-12-25 between 15:01 and 16:30 CET
> against `78c3376` (15:28) and the commits after it. It is a snapshot: every count is
> measured again before its task starts. It takes over from the plan of 2026-12-08
> (`docs/planning/2026-12-08_11-52_everything-left-for-a-public-verified-v0.1.0.md`):
> everything of that plan that is left sits in `TODO_LIST.md` or in `ROADMAP.md`, and
> every row and line of the two is placed in a task here (section 5.1 and 5.2).
>
> **Owner rulings this plan executes**, each with where it was given:
>
> - The repository `LarsArtmann/go-rating` is public, and `v0.1.0` is tagged only after
>   everything is done and BuildFlow prints no error or warning line (2026-12-07, header
>   of the plan of 2026-12-06 08:27). R1 asks whether the tag may follow the fuzz fix
>   and the rulings alone.
> - The daemon's commits are squashed before the push (2026-12-07). It never ran: the
>   pusher has pushed since 2026-12-16. R1 asks whether the history stays as it is.
> - All modules under `github.com/LarsArtmann/*` are allowed as dependencies
>   (`docs/adr/0004-coded-errors-and-first-party-dependencies.md`).
> - Duplication is judged, not zeroed: what stays is pinned in a committed baseline.
> - The repository never names the application it was seeded from.
>
> **Working mode.** The auto-commit daemon commits every state of the tree and the
> pusher pushes it; a session commits only on the owner's order. A second session, the
> deduplication audit, was live in the same tree while this was written: it owns
> `AGENTS.md`'s line on duplication, `flake.lock` and its report of 15:53
> (`docs/status/archived/2026-12-25_15-53_deduplication-audit-judged-zero-harmful-status.md`).
> Nothing of this plan touches them. Every task names its files. Evidence lives under
> `~/.cache/go-rating/`, never under `/tmp`.

## 1. Where we are (measured 2026-12-25 15:01 to 16:11)

| Area             | State                                                                                                                                                                                                                                | Evidence                                                                                                |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------- |
| Repository       | No tag. `origin/master` equal to the local branch at 15:05; the pusher pushed at 09:17 and 13:56 UTC on 2026-12-25                                                                                                                   | `git status -sb`, `gh run list --limit 4`                                                               |
| CI               | Red once, green once today: run `51761592710` (09:17 UTC) failed in one job, `Fuzz (glicko2 / FuzzRatePeriod)`; run `51795810990` (13:56 UTC) passed whole. The test, lint and secret-scan jobs were green in both                   | `gh run view 51761592710`, its failed log under `~/.cache/go-rating/modularize/review/ci-fuzz-fail.txt` |
| The fuzz finding | New: `glicko2_test.go:229: rating +Inf is not finite` after 1,224,635 executions. Reproduced in a scratch copy in 123 seconds, seed `39b7fb5e3e622758`: player 1500, 350, volatility `1e155` against 135000, 131.25, 0.02, outcome 2 | `~/.cache/go-rating/pareto-2026-12-25/fuzz-glicko2.txt`                                                 |
| Tests            | `GOWORK=off go test ./... -count=1`: 17 packages `ok` on `78c3376`; with `-race` 17 `ok` on `e60e94d` (07:14)                                                                                                                        | `~/.cache/go-rating/pareto-2026-12-25/battery-78c3376.txt`, `.../review/final-e60e94d.txt`              |
| Lint and format  | `golangci-lint run ./...` "0 issues.", `erraudit lint ./... --max` exit 0, `dprint check` exit 0 on `199a308` (10:15); no Go file at or over 300 lines                                                                               | `.../review/final-199a308.txt`                                                                          |
| Nix flake        | `nix flake check --no-write-lock-file`: all checks passed on `78c3376`, with Go 1.27.5 in the locked nixpkgs since the other session's update at 15:28                                                                               | `.../pareto-2026-12-25/battery-78c3376.txt`; `nix eval` of `go_1_27.version`                            |
| BuildFlow        | 29 findings: `art-dupl` 14, `govulncheck` 14, one info; the preflight warning `env/binary-freshness`; 16 steps slower than the timing baseline. The last run exited 69 on the other session's report, not on a finding of the tools  | same file, lines 5399 to 5469                                                                           |
| `govulncheck`    | One standard-library vulnerability, GO-2026-7052, reported 14 times under the host's Go 1.27.4; the flake already builds with 1.27.5                                                                                                 | `go version` in the same file; `AGENTS.md`, Gotchas                                                     |
| `docs-gates`     | Passed on this session's edits at 15:5x; red at 16:02 on the report of 15:53 (two unharvested items) and on the cadence (16 live reports, threshold 15), both the other session's                                                    | `docs-gates run .`, 15:58 and 16:02                                                                     |
| `TODO_LIST.md`   | 22 rows after this session: T115, T127, T130 and T08 closed as done, T132 added for the fuzz finding. 12 rows are `BLOCKED` on the owner or on an external event                                                                     | `grep -c '^                                                                                             |
| Status corpus    | 16 live reports, the oldest 17 days old; none passes `check-rows --strict` since the report of 2026-12-23 20-29 was archived at 10:03                                                                                                | `check-rows --strict` over `docs/status/*.md`, 09:4x and 10:02                                          |
| Guard package    | 11 files, 1,627 lines, 15 top-level tests; the oracle of six files pins 291 public declarations; 42 imports between packages at `39dd9f4`                                                                                            | `docs/reviews/2026-12-25_06-40_brutal-self-review.html`                                                 |
| Other session    | The deduplication audit judged the printed clone groups of `art-dupl` and refreshed the acceptance record in `AGENTS.md` at 15:27; its report of 15:53 lists 22 next tasks, unharvested at 16:02                                     | its report, its scope line                                                                              |

### 1.1 Errata: backlog items that are already done

Each was verified against the tree or against GitHub today.

| Item                                                              | Where it was listed          | Evidence                                                                                                                                |
| ----------------------------------------------------------------- | ---------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| T115, the first CI run after `2ee0df5`                            | `TODO_LIST.md`               | Green on the push of `701921b`, 2026-12-23 at 19:52 UTC; closed at 09:36                                                                |
| T127, the weekly dependency check                                 | `TODO_LIST.md`               | On since `7cfefd6` (2026-12-06); four successful `Dependabot Updates` runs; closed at 09:54                                             |
| T130, the CI run of the push after `9c3be97`                      | `TODO_LIST.md`               | Both runs of 2026-12-25 read; closed at 15:44                                                                                           |
| T08, the fleet inventory                                          | `TODO_LIST.md`               | `.config/metadata.yaml` landed at `8b33516` on 2026-12-10; `meta get --project go-rating` answers with the record; closed at 15:44      |
| T112, first half: the `nixpkgs` input with Go 1.27.5              | `TODO_LIST.md`               | `flake.lock` moved to a nixpkgs of 2026-12-25 at `78c3376` (15:28), by the other session; what remains is the host toolchain, task C6   |
| The zero value of the five online systems                         | `ROADMAP.md`, Open questions | All five reject it since `d20e625` (2026-12-15), pinned by `zero_test.go` and `TestSystems_ZeroValue`; the bullet is a dated record now |
| The confabulated summary                                          | `ROADMAP.md`, Open questions | The rule stands in `AGENTS.md` since the report of 2026-12-15; the bullet is a record now                                               |
| The coded errors, the documents, the stack row, the function gate | the plan of 2026-12-08       | Its C01 to C12 and D01 to D11 are in `CHANGELOG.md` and `FEATURES.md`; S02 (the repository and the push) is done                        |

Reframed, not dropped: S01 of that plan, the squash of the daemon's commits before the push,
cannot run as written, because nine days of pushes carry those commits. It is ruling O7 in R1.

### 1.2 Open owner decisions

A session cannot take any of these: each is the owner's doctrine, trademark or process.

| #   | Decision                                                                                                                                    | Why a session cannot take it                                                   | Recommendation                                                                                                     |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| O1  | The package name `trueskill` against the trademark note of the reference implementation                                                     | A legal question about a public repository (`ROADMAP.md`, first open question) | Rename before the tag if in doubt; the rename is cheap today and a breaking change after the tag                   |
| O2  | The idle band of `glicko2`: keep the extension, or follow the uncapped paper                                                                | A choice between two defensible readings of Glickman's document                | Keep the extension and record it: an idle player's uncertainty must not shrink                                     |
| O3  | The public data model before `v0.1.0`: the games of a period as pairs, the errors of `Add` and `AddTie`, one sentinel for an unusable skill | A change of the public API before its first release                            | Take the code of today as the contract and write it down; change nothing without a user who asks                   |
| O4  | `rating.InputRanks` and `rating.RankOrder`: public, or under `internal/`                                                                    | The same                                                                       | Move them: four callers inside the module, no user needs them                                                      |
| O5  | Whether a committed baseline with a written reason satisfies "no error or warning line" for BuildFlow                                       | The owner's ruling of 2026-12-07 sets the bar                                  | Yes for the 14 `art-dupl` findings and the timing regressions; never for a red gate                                |
| O6  | Whether `v0.1.0` follows the fuzz fix and the rulings alone, before the long tail of the backlog                                            | The owner's ruling of 2026-12-07 puts the tag after everything                 | Yes: the library is usable the day it is fetchable; the themes are work for `v0.2.0`                               |
| O7  | The history: keep the daemon's per-file commits, or squash them with a force push                                                           | A force push is the owner's act alone                                          | Keep it; close the ruling of 2026-12-07 with a dated note                                                          |
| O8  | The pusher: does an automatic push wait for a green tree (T128)                                                                             | The pusher is the owner's tool; no session of this tree changes it             | A push waits for a green gate run, or does not happen                                                              |
| O9  | The command of the name gate: the platform is named outside the tree (T106)                                                                 | No file may hold the name, and no session has it                               | Name it in a command the owner runs, or in a hook outside the repository                                           |
| O10 | The rule for parallel sessions (T34)                                                                                                        | The owner's process                                                            | A claim per package in `AGENTS.md`, one session per document, the file times read before a task                    |
| O11 | The size of the module and the fate of the oracle (T124)                                                                                    | A doctrine call                                                                | Keep the layer guard; keep the oracle until `v0.1.0`; ratify no size policy now                                    |
| O12 | The catalogue program under the cache (T105)                                                                                                | The owner was asked to rule                                                    | Trash it with its outputs                                                                                          |
| O13 | The `art-dupl` standard behind the 14 findings (T32)                                                                                        | A rule for the project's quality gate                                          | `-t 5` as the standard, BuildFlow's step as the gate, the accepted groups pinned with command, threshold and count |
| O14 | The remote builder for the two other systems (T122)                                                                                         | Needs a machine this tree does not have                                        | Drop it until a second system is in use                                                                            |

## 2. Definition of done

For the release: `go test -race ./...` green; every package at 80% coverage or more;
`golangci-lint run ./...` at zero findings; the flake checks built; `go mod tidy -diff` and
`GOWORK=off go build ./...` silent; `erraudit lint ./... --max` exits 0; the fuzz matrix
green in three CI runs in a row; BuildFlow prints no error line, and no warning line or only
what O5 accepts; then `v0.1.0` is tagged through the release skill, `go list -m` answers for
the tag, and pkg.go.dev renders the package and the `Game` alias. For this plan: every task is
executed or declined by the owner on the record; `TODO_LIST.md` holds no row this plan placed;
`docs-gates run .` passes; every report of 2026-12-25 is annotated in place.

## 3. Findings that shape this plan

- **F1. The tag is one short chain now, not four.** Since the plan of 2026-12-08 the coded
  errors, the documents, the stack row and the function gate are done. What blocks the tag is
  one real defect, the owner's rulings and the warning lines of BuildFlow.
- **F2. CI found a defect today.** `glicko2` returns a rating of plus infinity for one input
  out of about a million; the fuzz job is red in roughly one run of four, so every push is a
  coin flip until it is fixed.
- **F3. The 14 `govulncheck` findings belong to the host, not to the repository.** The flake
  builds with Go 1.27.5 since `78c3376`; BuildFlow's `govulncheck` runs under the host's Go
  1.27.4. No edit of this repository removes them.
- **F4. Four rows described work that was done** (T115, T127, T130, T08), one of them for
  nineteen days. A row that says that nothing is on record must name the list it read.
- **F5. Two sessions share the tree.** The deduplication audit is live; its report of 15:53
  is the sixteenth live report and carried unharvested items at 16:02, so `docs-gates` and
  BuildFlow are red on it, not on the files of this plan.
- **F6. Two rulings drifted from practice.** The pushes run without the name gate and
  without the squash ruled on 2026-12-07. The owner re-rules in R1 and R3.
- **F7. The purge tool does not see what a removed row carried.** Its pre-flight judges the
  drafted bullets only; today two purges turned `audit-all` red until the item was routed
  (09:39 and 15:44). Route the item first, then purge, then `docs-gates run .`.
- **F8. Every count is a snapshot of a moving tree.** The daemon and the other session commit
  while this is written; each task measures again before it starts.

## 4. Pareto breakdown

The result is a library a user can fetch and trust, split into eight parts and weighed by
what a user of `v0.1.0` and the owner get. The shares are this session's estimate.

| Part of the result                                            | Points |
| ------------------------------------------------------------- | ------ |
| `v0.1.0` tagged, fetchable, rendered on pkg.go.dev            | 35     |
| Correct under fuzzing: the `glicko2` finding fixed, CI stable | 16     |
| The API settled before the first release (O1 to O4, O11)      | 10     |
| The gates clean as ruled (BuildFlow without warning lines)    | 10     |
| Usable in the fleet: the inventory and the platform's backlog | 4      |
| Documents true and the corpus healthy                         | 5      |
| The tool defects filed upstream                               | 3      |
| The roadmap themes built                                      | 17     |

The work is 1,619 minutes in the 33 tasks of section 5 and about 200 hours in the builds
that follow the thirteen theme notes. The tiers add the tasks in execution order.

| Share of work         | Share of result | What it is                                                                                                                                                                                                         |
| --------------------- | --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **1.5%** (210 min)    | 51%             | R1, C1, R2: the six rulings, the fuzz fix, the tag                                                                                                                                                                 |
| **4.2%** (575 min)    | 71%             | Plus C2 to C7: the API rulings executed, the 14 `art-dupl` findings and the host's `govulncheck` answered, the gate matrix proven on a quiet tree                                                                  |
| **19.4%** (2,639 min) | 92%             | Plus R3, D1, C8, D2, X4, D3 to D5, X1 to X3, the notes T1 to T7, and the four cheapest theme builds: the Glicko-2 batching helper, the OpenSkill options, the weights decision and one home for the dataset errors |
| **the rest** (80.6%)  | 100%            | The notes T8 to T13, and the nine builds behind them: presets, TrueSkill 2, Elo-MMR, the N-sided prediction, OpenSkill's scores, the website, the templates, the rejected-input rule, the consumer closure         |

The three questions, answered straight:

- **The 1% for 51%.** One percent is 136 minutes. The 210 minutes of R1, C1 and R2 come
  closest and do reach 51 points, but only if the owner amends the ruling of 2026-12-07 in
  O6: under the standing ruling the tag waits for the whole chain of section 5, and the 1%
  delivers 16 points (the fuzz fix) and nothing fetchable.
- **The 4% for 64%.** Four percent is 545 minutes. The 575 minutes of the first nine tasks
  deliver 71: the tag, the fix, the API settled and the gates clean.
- **The 20% for 80%.** Twenty percent is 2,724 minutes. The 2,639 minutes of the first three
  tiers deliver 92; the last of them is 40 hours of the cheapest themes, after the tag.
- **The other 20% to 100%.** Here it is the other 80% of the hours: about 183 hours in nine
  themes. None is dropped; each gets a 30-minute note in this plan and its own plan after the
  tag.

What acts as a lever:

- One hour of owner time (R1) decides whether 51 points take 210 minutes or the whole chain.
- Ninety minutes of code (C1) end a coin flip on every push.
- The flake already has the Go that fixes the vulnerability; pointing one tool at it (C6)
  removes 14 warning lines without an edit of the library.
- The docs-health writer resolves a report's rows in minutes once the verdicts are known;
  the knowing is the work (D3, D4).

## 5. Comprehensive plan (tasks of 24 to 100 minutes, most important first)

Impact: critical, high, medium, low. Value: the task's share of the 100 points of section 4.
Owner: `owner` is a decision or an act only the owner can make, `code` and `docs` are
sessions, `tooling` files notes in other repositories.

| ID  | Impact   | Value         | Effort  | Depends on                | Owner    | Task                                                                                                                                                                                                                                                                                                                                                                             |
| --- | -------- | ------------- | ------- | ------------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| R1  | critical | 0, unlocks 51 | 60 min  | none                      | owner    | Six rulings that unlock the tag, each written into `ROADMAP.md` under Open questions with its date: O1 the `trueskill` name; O2 the idle band of `glicko2`; O3 the public data model before `v0.1.0`, with O4; O5 whether a committed baseline satisfies "no error or warning line"; O6 that `v0.1.0` follows the fuzz fix and these rulings; O7 that the history stays as it is |
| C1  | critical | 16            | 90 min  | none                      | code     | `glicko2`: the fuzz input that returns a rating of plus infinity gets an error or a finite result; the seed is pinned, the target fuzzes five minutes, the documents follow (T132)                                                                                                                                                                                               |
| R2  | critical | 35            | 60 min  | R1, C1                    | owner    | `v0.1.0` through the release skill on a green tree; the rendering of `type Game = duel.Game[Skill]` on pkg.go.dev checked; the CI run read (T07)                                                                                                                                                                                                                                 |
| C2  | critical | 5             | 100 min | R1                        | code     | The ruling on the public data model executed: the signatures it changes, their callers, the golden tests, the README snippets, the glossary (O3, O4)                                                                                                                                                                                                                             |
| C3  | high     | 1             | 30 min  | R1                        | code     | The ruling on the `trueskill` name executed: a dated decision, or a rename that gets its own plan if chosen (T06)                                                                                                                                                                                                                                                                |
| C4  | high     | 4             | 45 min  | R1                        | code     | The ruling on the idle band of `glicko2` executed: the extension kept and recorded, or the paper followed with new expected values                                                                                                                                                                                                                                               |
| C5  | critical | 5             | 100 min | none                      | code     | BuildFlow's 14 `art-dupl` findings: each fixed, extracted or accepted with a reason, the accepted ones pinned in the baseline with command, threshold and count (T32; the audit of 15:53 is read first)                                                                                                                                                                          |
| C6  | critical | 5             | 60 min  | none                      | code     | BuildFlow's remaining lines: `govulncheck` under the flake's Go 1.27.5 (T112), the binary rebuilt and the preflight warning gone (T03), the timing regressions triaged                                                                                                                                                                                                           |
| C7  | high     | 0, the proof  | 30 min  | C1, C5, C6                | code     | The gate matrix on one quiet tree, then three green CI runs in a row, the nine fuzz jobs included                                                                                                                                                                                                                                                                                |
| R3  | high     | 0, unlocks 12 | 60 min  | C7                        | owner    | Six process rulings: O8 the pusher (T128); O9 the command of the name gate (T106); O10 parallel sessions (T34); O11 the size of the module and the oracle (T124); O12 the catalogue program (T105); O14 the remote builder (T122)                                                                                                                                                |
| D1  | high     | 1             | 30 min  | R3                        | docs     | The rulings in the living documents: `AGENTS.md` carries the session rule and the pusher rule, `ROADMAP.md` closes its answered questions with dated notes, and the rows T34, T72, T105, T106, T122, T124 and T128 leave through the purge                                                                                                                                       |
| C8  | medium   | 1             | 60 min  | R3                        | code     | The size ruling on the guard package: the six oracle files deleted or kept until `v0.1.0`, and a line number in the import violations if wanted                                                                                                                                                                                                                                  |
| D2  | medium   | 3             | 30 min  | R2                        | owner    | The follow-up entry in the backlog of the seeding platform about its in-house rating package; the platform is never named here (T19)                                                                                                                                                                                                                                             |
| X1  | low      | 1             | 90 min  | C6                        | tooling  | Four BuildFlow notes upstream, each after a source-level check: the state DB of 1.28 GB, the `--format` line, the cache keyed on `flake.nix` alone, the timing regressions after a cache bypass (T89)                                                                                                                                                                            |
| X2  | low      | 1             | 60 min  | none                      | tooling  | Three docs-gates notes upstream: the purge false positive (T125), the pre-flight that never judges the removal of a row (T129), the strike-merge defect (T93)                                                                                                                                                                                                                    |
| X3  | low      | 1             | 90 min  | none                      | tooling  | Five notes in other repositories (T67), among them the consumer closure: a program that imports only `elo` links 210 packages through the root package of go-error-family                                                                                                                                                                                                        |
| D3  | medium   | 1             | 90 min  | none                      | docs     | The reports of 2026-12-09 12:37 and 15:56 annotated in place with the writer, each verdict read from its emitted key (T101)                                                                                                                                                                                                                                                      |
| D4  | medium   | 2             | 90 min  | none; deadline 2026-12-29 | docs     | The oldest live report annotated and archived before the cadence gate turns red on 2026-12-29 (T131)                                                                                                                                                                                                                                                                             |
| D5  | medium   | 1             | 30 min  | D1, D3, D4                | docs     | The health audit after the doc wave, Accuracy and Fitness against 7.25 and 8.03, and the verification snapshot of `FEATURES.md` re-measured (T126)                                                                                                                                                                                                                               |
| X4  | low      | 0             | 24 min  | R3                        | infra    | The remote builder: the flake's two other systems evaluated, or the row closed on the record (T122)                                                                                                                                                                                                                                                                              |
| T1  | medium   | 1             | 30 min  | R2                        | code     | Design note for the Glicko-2 rating-period batching helper: signature, callers, tests                                                                                                                                                                                                                                                                                            |
| T2  | medium   | 1             | 30 min  | R2                        | code     | Design note for OpenSkill's draw margin and pairing window as options, with today's constants as the defaults                                                                                                                                                                                                                                                                    |
| T3  | medium   | 1             | 30 min  | R2                        | code     | Decision note on absolute weights in OpenSkill: participation, or the relative reading of the reference                                                                                                                                                                                                                                                                          |
| T4  | medium   | 1             | 30 min  | R2                        | code     | Design note for one home for the errors the four datasets share                                                                                                                                                                                                                                                                                                                  |
| T5  | medium   | 1             | 30 min  | R2                        | code     | Design note for one shape for the result of a fit                                                                                                                                                                                                                                                                                                                                |
| T6  | medium   | 1             | 30 min  | R2                        | docs     | Decision note for the documentation website: generator, hosting, the verification story per algorithm                                                                                                                                                                                                                                                                            |
| T7  | low      | 1             | 30 min  | R2                        | docs     | Design note for the what, why and fix templates of the error codes                                                                                                                                                                                                                                                                                                               |
| T8  | low      | 1             | 30 min  | R2                        | code     | Design note for the rating-rule presets on `elo`: K-factor schedules and rating floors                                                                                                                                                                                                                                                                                           |
| T9  | low      | 1             | 30 min  | R2                        | code     | Design note for one rule for rejected input                                                                                                                                                                                                                                                                                                                                      |
| T10 | low      | 1             | 30 min  | R2                        | code     | Design note for the N-sided TrueSkill prediction                                                                                                                                                                                                                                                                                                                                 |
| T11 | low      | 1             | 30 min  | R2                        | code     | Design note for OpenSkill's scores and balance                                                                                                                                                                                                                                                                                                                                   |
| T12 | low      | 1             | 30 min  | R2                        | research | Research note on TrueSkill 2: what it needs, what it changes, its reference numbers                                                                                                                                                                                                                                                                                              |
| T13 | low      | 1             | 30 min  | R2                        | research | Research note on Elo-MMR                                                                                                                                                                                                                                                                                                                                                         |

Thirty-three tasks, about 27 hours. Order of execution: R1 and C1 start at once, the owner
and a code session; C5 and C6 run in parallel from the start, since they wait for no ruling;
R2 follows R1 and C1; C2, C3 and C4 follow R1; C7 closes the gate chain and R3 follows it;
D1, C8 and X4 follow R3; D2 and T1 to T13 follow the tag; X1 to X3 and D3 run whenever a
session is free; D4 runs before 2026-12-29; D5 closes the document work.

### 5.1 Every row of `TODO_LIST.md` and where it went

| Row  | Task                                                     |
| ---- | -------------------------------------------------------- |
| T03  | C6                                                       |
| T06  | R1 (the ruling), C3 (its execution)                      |
| T07  | R2                                                       |
| T19  | D2                                                       |
| T32  | C5, after the audit of 15:53                             |
| T34  | R3 (the ruling), D1 (the row leaves)                     |
| T67  | X3                                                       |
| T72  | R1 and R3 take its questions; D1 closes the umbrella row |
| T89  | X1                                                       |
| T93  | X2                                                       |
| T101 | D3                                                       |
| T105 | R3 (the ruling), D1 (the row leaves)                     |
| T106 | R3 (the ruling), D1 (the row leaves)                     |
| T112 | C6 (its first half is done at `78c3376`)                 |
| T122 | R3 (the ruling), X4                                      |
| T124 | R3 (the ruling), C8                                      |
| T125 | X2                                                       |
| T126 | D5                                                       |
| T128 | R3 (the ruling), D1 (the row leaves)                     |
| T129 | X2                                                       |
| T131 | D4                                                       |
| T132 | C1                                                       |

### 5.2 Every line of `ROADMAP.md` and where it went

| Line of the roadmap                                                 | Task                                                        |
| ------------------------------------------------------------------- | ----------------------------------------------------------- |
| Theme 1: the rating-rule presets                                    | T8, then its own plan                                       |
| Theme 1: TrueSkill 2 research                                       | T12, then its own plan                                      |
| Theme 1: Elo-MMR research                                           | T13, then its own plan                                      |
| Theme 1: the Glicko-2 rating-period batching helper                 | T1, then its own plan                                       |
| Theme 1: the N-sided TrueSkill prediction                           | T10, then its own plan                                      |
| Theme 2: OpenSkill scores and balance                               | T11, then its own plan                                      |
| Theme 2: the draw margin and the pairing window as options          | T2, then its own plan                                       |
| Theme 2: absolute weights in OpenSkill                              | T3, then its own plan                                       |
| Theme 3: the documentation website                                  | T6, then its own plan                                       |
| Theme 3: the migration of the seeding platform                      | D2 carries the request; the work belongs to that platform   |
| Theme 4: the what, why and fix templates                            | T7, then its own plan                                       |
| Theme 4: the closure of a consumer                                  | X3, the note in go-error-family                             |
| Theme 5: one rule for rejected input                                | T9, then its own plan                                       |
| Theme 5: one shape for the result of a fit                          | T5, then its own plan                                       |
| Theme 5: one home for the errors the four datasets share            | T4, then its own plan                                       |
| Open question: the `trueskill` name                                 | O1 in R1, C3                                                |
| Open question: the BuildFlow baseline                               | O5 in R1, C5, C6                                            |
| Open question: parallel sessions                                    | O10 in R3, D1                                               |
| Open question: `InputRanks` and `RankOrder`                         | O4 in R1, C2                                                |
| Open question: the idle band of `glicko2`                           | O2 in R1, C4                                                |
| Open question: the `art-dupl` standard                              | O13: C5 executes the recommendation; the owner may overrule |
| Open question: the public data model before `v0.1.0`                | O3 in R1, C2                                                |
| Open question: the zero value of the online systems                 | a dated record since 2026-12-15; D1 lets it leave the list  |
| Open question: the catalogue program                                | O12 in R3, D1                                               |
| Open question: the seeding-name grep                                | O9 in R3, D1                                                |
| Open question: the confabulated summary                             | a record since 2026-12-15; D1 lets it leave the list        |
| Open question: the daemon's commit messages and the history cleanup | O7 in R1; the messages are the daemon owner's to answer     |
| Open question: the size of the module                               | O11 in R3, C8                                               |

## 6. Sources

| Source                                                                                        | What it holds                                                                                   |
| --------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `TODO_LIST.md` at `f994440`                                                                   | the 21 open rows before T132                                                                    |
| `ROADMAP.md`                                                                                  | five themes and thirteen open questions                                                         |
| `docs/status/archived/2026-12-25_10-10_module-boundary-work-reviewed-and-harvested-status.md` | this session's status report: what is done, what is open, 42 next things                        |
| `docs/status/archived/2026-12-25_15-53_deduplication-audit-judged-zero-harmful-status.md`     | the other session's audit of the clone groups                                                   |
| `docs/planning/2026-12-08_11-52_everything-left-for-a-public-verified-v0.1.0.md`              | the plan of record this one takes over from: rulings, definition of done, errata                |
| `docs/reviews/2026-12-25_06-40_brutal-self-review.html`                                       | the numbers of the guard package                                                                |
| `gh run view 51761592710 --log-failed`                                                        | the fuzz failure of `glicko2`, the seed's shape on the runner                                   |
| `~/.cache/go-rating/pareto-2026-12-25/`                                                       | the reproduction (`fuzz-glicko2.txt`), the battery of 15:42 (`battery-78c3376.txt`), the purges |

## 7. Fine breakdown (at most 12 minutes each)

One command, one file or one answer per step. A step that edits runs its own check before
the next one starts. 150 steps, 1,619 minutes.

| ID    | Step                                                                                                                                                                       | Min |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- |
| R1.1  | O1: the `trueskill` name, kept or renamed before the tag; the dated answer goes into `ROADMAP.md`                                                                          | 10  |
| R1.2  | O2: the idle band of `glicko2`: the extension kept, or the uncapped paper followed                                                                                         | 10  |
| R1.3  | O3 and O4: the public data model before `v0.1.0`, and whether `InputRanks` and `RankOrder` stay public                                                                     | 10  |
| R1.4  | O5: whether a committed baseline with a written reason satisfies "no error or warning line"                                                                                | 10  |
| R1.5  | O6: whether `v0.1.0` follows the fuzz fix and these rulings, before the long tail; this amends the ruling of 2026-12-07                                                    | 10  |
| R1.6  | O7: whether the history stays as it is; the squash ruled on 2026-12-07 never ran                                                                                           | 10  |
| C1.1  | Copy the seed `39b7fb5e3e622758` from the scratch copy into `glicko2/testdata/fuzz/FuzzRatePeriod/`; `go test ./glicko2/ -run FuzzRatePeriod` fails with the message of CI | 10  |
| C1.2  | Print the rating, the deviation and the volatility after every step of `RatePeriod` for the seed; name the step that leaves the float64 range                              | 12  |
| C1.3  | Read Glickman's steps 3 to 5 for a volatility near the float64 limit; write down why the update has no finite value there                                                  | 12  |
| C1.4  | Decide where the input is stopped: a bound in `checkSkill`, or a guard on the result; the reason goes into the doc comment                                                 | 10  |
| C1.5  | Implement it: an error that wraps the fitting sentinel of the package and names the value                                                                                  | 12  |
| C1.6  | A table case with the seed and its exact message in `period_test.go`; it fails without the fix                                                                             | 12  |
| C1.7  | `go test ./glicko2/ -fuzz FuzzRatePeriod -fuzztime 300s` in a scratch copy, then `go test ./... -race` and lint in the tree                                                | 12  |
| C1.8  | The CHANGELOG line, a glossary row if a sentinel was added, the FEATURES row; T132 leaves through the purge                                                                | 10  |
| R2.1  | `git status --short` is empty; `nix flake check`, `buildflow` and `go test ./... -race` are green on the commit to tag                                                     | 12  |
| R2.2  | Read the go-release skill; fix the version and the tag message                                                                                                             | 12  |
| R2.3  | Tag through the release skill and push the tag                                                                                                                             | 12  |
| R2.4  | `go list -m github.com/larsartmann/go-rating@v0.1.0` answers; pkg.go.dev renders the package and the `Game` alias                                                          | 12  |
| R2.5  | Read `gh run list`; the CHANGELOG heading and FEATURES carry the tag; T07 leaves through the purge                                                                         | 12  |
| C2.1  | Read the ruling; list every signature it changes, with the callers found by `rg`                                                                                           | 11  |
| C2.2  | Write the before and after of each signature in a scratch note                                                                                                             | 11  |
| C2.3  | Change `RatePeriod` of `glicko` and `glicko2` if the ruling says so                                                                                                        | 11  |
| C2.4  | Change `Add` and `AddTie` of `bradleyterry` and `davidson` if the ruling says so                                                                                           | 11  |
| C2.5  | Move `InputRanks` and `RankOrder` under `internal/` if the ruling says so                                                                                                  | 11  |
| C2.6  | Update the callers and the tests; `GOWORK=off go build ./...` and `go vet ./...` are silent                                                                                | 11  |
| C2.7  | The golden tests and the examples pass; `rating/readme_test.go` passes with the README snippets                                                                            | 11  |
| C2.8  | The glossary, FEATURES, the CHANGELOG and the decision record say what changed                                                                                             | 11  |
| C2.9  | The full gates are green; commit                                                                                                                                           | 12  |
| C3.1  | Keep: the dated decision goes into `ROADMAP.md` and the question of T06 closes                                                                                             | 10  |
| C3.2  | Rename: `git mv trueskill` to the new name, and the imports through the language server                                                                                    | 10  |
| C3.3  | Rename: the glossary, README, FEATURES and CHANGELOG follow; or, if kept: one sentence in the decision record                                                              | 10  |
| C4.1  | Read the band comment of `glicko2/period.go` and the question of the roadmap                                                                                               | 11  |
| C4.2  | Keep: the reason goes into the decision record and the glossary; the question closes                                                                                       | 11  |
| C4.3  | Follow the paper: the band goes, and the idle tests get the paper's values                                                                                                 | 11  |
| C4.4  | `go test ./glicko2/`, a two-minute fuzz, the CHANGELOG line                                                                                                                | 12  |
| C5.1  | Read the deduplication report of 15:53 and its verdicts; redo nothing it judged                                                                                            | 11  |
| C5.2  | `buildflow -s art-dupl --format finding`; list the 14 findings                                                                                                             | 11  |
| C5.3  | One verdict per finding: fix, extract, or accept with a reason                                                                                                             | 11  |
| C5.4  | Fix or extract the harmful ones, one package at a time, the tests green after each                                                                                         | 11  |
| C5.5  | Measure again: `art-dupl -t 5 .` and the full command with its flags                                                                                                       | 11  |
| C5.6  | Pin the accepted groups: `buildflow baseline add` with the command, the threshold and the count                                                                            | 11  |
| C5.7  | `dprint fmt .buildflow-baseline.json`; the reasons go into `AGENTS.md`                                                                                                     | 11  |
| C5.8  | `buildflow`: the `art-dupl` step prints no warning                                                                                                                         | 11  |
| C5.9  | The FEATURES and CHANGELOG lines; the standard question of the roadmap closes; T32 leaves                                                                                  | 12  |
| C6.1  | In `nix develop`: `govulncheck ./...` under Go 1.27.5; expect no finding                                                                                                   | 12  |
| C6.2  | Make BuildFlow's `govulncheck` run under the flake's toolchain, or record that the host's Go 1.27.4 causes the 14 findings                                                 | 12  |
| C6.3  | Rebuild the installed BuildFlow binary; `buildflow doctor`; the preflight warning is gone                                                                                  | 12  |
| C6.4  | `buildflow timings --regressions`: accept the regressions of the cache bypass, or set a new baseline                                                                       | 12  |
| C6.5  | The owner's BuildFlow command on the tree; write down the lines it still prints                                                                                            | 12  |
| C7.1  | On a quiet tree: `nix flake check`, `buildflow`, `go test ./... -race`, `golangci-lint run ./...`, `docs-gates run .`                                                      | 10  |
| C7.2  | Push on the owner's order, or wait for the pusher; read `gh run list`                                                                                                      | 10  |
| C7.3  | `gh run rerun` twice: three green runs in a row, the nine fuzz jobs included                                                                                               | 10  |
| R3.1  | O8: the pusher waits for a green tree, or a session lands green before it runs (T128)                                                                                      | 10  |
| R3.2  | O9: the command of the name gate; the platform is named outside the tree (T106)                                                                                            | 10  |
| R3.3  | O10: parallel sessions: a claim per package and one session per document (T34)                                                                                             | 10  |
| R3.4  | O11: the size of the module and the fate of the oracle (T124)                                                                                                              | 10  |
| R3.5  | O12: the catalogue program under the cache: trashed with its outputs, or kept (T105)                                                                                       | 10  |
| R3.6  | O14: the remote builder for the two other systems: built, or dropped (T122)                                                                                                | 10  |
| D1.1  | `AGENTS.md`: one bullet for the session rule and one for the pusher rule                                                                                                   | 10  |
| D1.2  | `ROADMAP.md`: every answered question gets its dated note, or leaves the list                                                                                              | 10  |
| D1.3  | The rows T34, T72, T105, T106, T122, T124 and T128 leave through the purge; `docs-gates run .` passes after it                                                             | 10  |
| C8.1  | Drop: delete the six oracle files; the layer table test stays                                                                                                              | 12  |
| C8.2  | Keep: nothing changes in the tree; the recommendation stands until `v0.1.0`                                                                                                | 12  |
| C8.3  | Decide whether an import violation names its line; if yes, print `file:line` and pin it with a test                                                                        | 12  |
| C8.4  | ADR 0006, FEATURES, CONTRIBUTING and `AGENTS.md` say what the ruling is                                                                                                    | 12  |
| C8.5  | `go test ./internal/architecture/` and `docs-gates run .` pass; commit                                                                                                     | 12  |
| D2.1  | Write the entry for the backlog of the seeding platform: its rating package against this library                                                                           | 10  |
| D2.2  | Enter it there; the platform is never named in this repository                                                                                                             | 10  |
| D2.3  | Close T19 with the link; the CHANGELOG line                                                                                                                                | 10  |
| X1.1  | Reproduce the state DB of 1.28 GB and read the source that writes it                                                                                                       | 11  |
| X1.2  | Reproduce the `unknown flag: --format` line of the lint step                                                                                                               | 11  |
| X1.3  | Reproduce the cache keyed on `flake.nix` alone; cite the source lines                                                                                                      | 11  |
| X1.4  | Reproduce the timing regressions after a cache bypass                                                                                                                      | 12  |
| X1.5  | Draft each note with its command, its output and the version of the binary                                                                                                 | 11  |
| X1.6  | File the notes upstream, each after its source-level check                                                                                                                 | 11  |
| X1.7  | The issue links go into the evidence of T89                                                                                                                                | 11  |
| X1.8  | Close T89 through the purge; `docs-gates run .`                                                                                                                            | 12  |
| X2.1  | Read the source of the purge: the marker scan over the prose of a row                                                                                                      | 12  |
| X2.2  | Read the source of the pre-flight: it judges the bullets, never the removal                                                                                                | 12  |
| X2.3  | Read the source of the strike-merge of `docs-gates annotate`                                                                                                               | 12  |
| X2.4  | Draft and file the three notes upstream                                                                                                                                    | 12  |
| X2.5  | Close T125, T129 and T93 with the links; `docs-gates run .`                                                                                                                | 12  |
| X3.1  | The `go-error-modernization` skill against erraudit: check the rule at its source                                                                                          | 12  |
| X3.2  | File that note in the SKILLS repository and in erraudit                                                                                                                    | 11  |
| X3.3  | The fleet `.golangci.yml` template: check and file                                                                                                                         | 11  |
| X3.4  | The `nix flake check` note: check and file                                                                                                                                 | 11  |
| X3.5  | The fifth note of T67: read its evidence, check and file                                                                                                                   | 11  |
| X3.6  | The consumer closure: confirm the 210 linked packages with `go list -deps`                                                                                                 | 11  |
| X3.7  | File it in go-error-family: the root package imports `net/http`                                                                                                            | 11  |
| X3.8  | Close T67 with the links; `docs-gates run .`                                                                                                                               | 12  |
| D3.1  | `check-rows` on the report of 2026-12-09 12:37; list its bare rows                                                                                                         | 11  |
| D3.2  | Verify the work of each row against the tree                                                                                                                               | 11  |
| D3.3  | `emit-keys`, then `status-items --verify`; read the whole output                                                                                                           | 11  |
| D3.4  | Apply the verdicts; `check-rows`, `dprint fmt`, `check-rows` again                                                                                                         | 11  |
| D3.5  | The report of 15:56: list its bare rows and verify each                                                                                                                    | 11  |
| D3.6  | Emit, verify, apply; `check-rows`, `dprint fmt`, `check-rows` again                                                                                                        | 11  |
| D3.7  | `docs-gates run .`; archive both reports if they are complete                                                                                                              | 12  |
| D3.8  | Close T101 through the purge; `docs-gates run .` again                                                                                                                     | 12  |
| D4.1  | `check-rows --strict` over the live reports; find the oldest complete one                                                                                                  | 12  |
| D4.2  | If none is complete: annotate the oldest, 2026-12-08 11-09, first                                                                                                          | 11  |
| D4.3  | The banner `> **Live remainder:**` names the rows that own what is open                                                                                                    | 11  |
| D4.4  | `git mv` into `archived/`, unstaged at once                                                                                                                                | 11  |
| D4.5  | The manifest row; the live row leaves the index; the counts follow                                                                                                         | 11  |
| D4.6  | `docs-gates cadence .`: 15 live reports or fewer                                                                                                                           | 11  |
| D4.7  | The report of 15:53 belongs to its own session; note it in T131 if it still blocks the cadence                                                                             | 11  |
| D4.8  | Close T131 through the purge; `docs-gates run .`                                                                                                                           | 12  |
| D5.1  | `docs-gates run .` after the doc wave; fix what is red and mine                                                                                                            | 10  |
| D5.2  | The health-audit spot check: Accuracy and Fitness against 7.25 and 8.03                                                                                                    | 10  |
| D5.3  | Re-measure the verification snapshot of `FEATURES.md`; close T126                                                                                                          | 10  |
| X4.1  | Do: `nix flake check --all-systems --no-build` evaluates the two other systems                                                                                             | 12  |
| X4.2  | Do or drop goes into the evidence of T122; the row closes on the record                                                                                                    | 12  |
| T1.1  | Read the period code of `glicko2` and the paper's definition of a rating period                                                                                            | 10  |
| T1.2  | Design note: the helper's signature, whom it serves, its tests                                                                                                             | 10  |
| T1.3  | File the note under `docs/planning/` as the request for its own plan                                                                                                       | 10  |
| T2.1  | Read the constants of the draw margin and the pairing window in `openskill` and the reference's defaults                                                                   | 10  |
| T2.2  | Design note: the option names, today's constants as the defaults, the tests                                                                                                | 10  |
| T2.3  | File the note as the request for its own plan                                                                                                                              | 10  |
| T3.1  | Read `rating.Match.Weights` and the relative reading of OpenSkill                                                                                                          | 10  |
| T3.2  | Decision note: participation or the relative reading, with the reference values it needs                                                                                   | 10  |
| T3.3  | File the note as the request for its own plan                                                                                                                              | 10  |
| T4.1  | List the sentinels of the four datasets and where each is declared                                                                                                         | 10  |
| T4.2  | Design note: a shared package or one per package, as ADR 0004 allows                                                                                                       | 10  |
| T4.3  | File the note as the request for its own plan                                                                                                                              | 10  |
| T5.1  | List the three shapes of a fit's result and their callers                                                                                                                  | 10  |
| T5.2  | Design note: the one shape and the moves it needs                                                                                                                          | 10  |
| T5.3  | File the note as the request for its own plan                                                                                                                              | 10  |
| T6.1  | Read the website-launch skill and what pkg.go.dev leaves unsaid                                                                                                            | 10  |
| T6.2  | Decision note: the generator, the hosting, the verification story per algorithm                                                                                            | 10  |
| T6.3  | File the note as the request for its own plan                                                                                                                              | 10  |
| T7.1  | List the error codes and their messages                                                                                                                                    | 10  |
| T7.2  | Design note: what, why and fix per code, and the structured context                                                                                                        | 10  |
| T7.3  | File the note as the request for its own plan                                                                                                                              | 10  |
| T8.1  | Read the K-factor rules of FIDE, of the USCF and of FiveThirtyEight                                                                                                        | 10  |
| T8.2  | Design note: the option names, the schedules and the rating floors                                                                                                         | 10  |
| T8.3  | File the note as the request for its own plan                                                                                                                              | 10  |
| T9.1  | List where a value is rejected away from the call that receives it                                                                                                         | 10  |
| T9.2  | Design note: the rule and the moves it needs                                                                                                                               | 10  |
| T9.3  | File the note as the request for its own plan                                                                                                                              | 10  |
| T10.1 | Read the two-side `ExpectedScore` and the schedule of the factor graph                                                                                                     | 10  |
| T10.2 | Design note: an expected score for more than two sides, with its reference numbers                                                                                         | 10  |
| T10.3 | File the note as the request for its own plan                                                                                                                              | 10  |
| T11.1 | Read the reference implementation's extra outputs for ranking and matchmaking                                                                                              | 10  |
| T11.2 | Design note: scores and balance, their types and their tests                                                                                                               | 10  |
| T11.3 | File the note as the request for its own plan                                                                                                                              | 10  |
| T12.1 | Read the paper of TrueSkill 2 and its differences from TrueSkill                                                                                                           | 10  |
| T12.2 | Research note: what it needs, what it changes, its reference numbers                                                                                                       | 10  |
| T12.3 | File the note as the request for its own plan                                                                                                                              | 10  |
| T13.1 | Read the paper of Elo-MMR                                                                                                                                                  | 10  |
| T13.2 | Research note: what it needs, what it changes, its reference numbers                                                                                                       | 10  |
| T13.3 | File the note as the request for its own plan                                                                                                                              | 10  |

## 8. Execution graph

```mermaid
flowchart TD
    R1["R1 Six rulings that unlock the tag, owner, 60 min"]
    C1["C1 glicko2: plus infinity becomes an error, code, 90 min"]
    C5["C5 art-dupl: 14 findings fixed or pinned, 100 min"]
    C6["C6 govulncheck, preflight, timing regressions, 60 min"]
    R2["R2 Tag v0.1.0 and check pkg.go.dev, owner, 60 min"]
    C2["C2 Public data model ruling executed"]
    C3["C3 trueskill name ruling executed"]
    C4["C4 glicko2 idle band ruling executed"]
    C7["C7 Gate matrix on a quiet tree, three green CI runs"]
    R3["R3 Six process rulings, owner"]
    D1["D1 Rulings written into the living documents"]
    C8["C8 Size ruling on the guard package"]
    X4["X4 Remote builder: do or drop"]
    D2["D2 Seeding platform backlog entry"]
    D3["D3 Reports of 12-09 annotated"]
    D4["D4 Oldest report archived before 12-29"]
    D5["D5 Health audit after the doc wave"]
    X1["X1 BuildFlow notes upstream"]
    X2["X2 docs-gates notes upstream"]
    X3["X3 Five notes in other repositories"]
    T["T1 to T13: design notes for the roadmap themes"]
    B["After the tag: the theme builds, each on its own plan"]

    R1 --> R2
    C1 --> R2
    R1 --> C2
    R1 --> C3
    R1 --> C4
    C1 --> C7
    C5 --> C7
    C6 --> C7
    C7 --> R3
    R3 --> D1
    R3 --> C8
    R3 --> X4
    R2 --> D2
    R2 --> T
    T --> B
    D3 --> D4
    D4 --> D5
    D1 --> D5
    C6 --> X1
    C5 -.-> X1
    D4 -.-> X2
    X3 -.-> D1
```

## 9. Work orders

- **The owner, first hour:** R1, the six rulings. They are the lever of section 4: with O6
  the tag follows C1; without it, the tag waits for C2 to C7.
- **A code session, first:** C1, alone, since every push is a coin flip until it is done.
  Then C5 and C6 in any order; then C2, C3 and C4 as the rulings come in; C7 closes.
- **The owner, again:** R2 the tag, on a green tree; then R3, the six process rulings.
- **A docs session, in this order:** D4 before 2026-12-29; D3; D1 after R3; D5 last.
- **Whoever is free, after the tag:** X1 to X3, D2, C8, X4, then T1 to T13.
- **The other session:** its own report's next tasks; C5 reads its audit before it starts.

## 10. Verification strategy

- Every step that edits runs the test of its package before the next step starts; every
  task ends with the gates of the tree: `go test ./... -race -count=1`, `golangci-lint run
  ./...`, `dprint check`, `docs-gates run .`, `nix flake check --no-write-lock-file`,
  `buildflow`.
- C1 is proven by the seed: `go test ./glicko2/ -run FuzzRatePeriod` fails before and passes
  after, and C7's three green runs prove the fuzz matrix.
- C5 is proven by the gate itself: the `art-dupl` step prints no warning line.
- C6 is proven by `govulncheck` under the flake's toolchain and by `buildflow doctor`.
- Every purge is followed by `docs-gates run .` (F7): route the report item first.
- R2 is proven from outside the repository: `go list -m` and pkg.go.dev.
- A task that a ruling leaves empty (C3 keep, C4 keep, C8 keep) is closed on the record
  with the dated note, not left open.

## 11. Risks and mitigations

- **The owner does not amend the ruling of 2026-12-07.** Then R2 waits for C2 to C7 and the
  plan runs in the order of section 9 without change; the tag moves by about ten hours.
- **The trueskill ruling is a rename.** It is a breaking change of the import path; C3 then
  becomes its own plan before the tag, and C2 runs after it.
- **The other session's harvest and this plan touch the same rows.** Each task reads
  `TODO_LIST.md` and `git log -n 5` before it edits, and names its files.
- **CI turns red on a push before C1 lands.** The fuzz job fails about once in four runs;
  a red run with `glicko2` in its job name is this finding and nothing else.
- **A count of section 1 is stale when a task starts.** Every task measures again (F8).
- **The purge unharvests an item again.** Route the item in its report first, purge, then
  `docs-gates run .` (F7).

## 12. Decisions taken while planning

- The plan is a Markdown file with a Mermaid graph, as the owner asked, not the styled HTML
  report the pareto-planning skill proposes.
- It has 33 tasks where the skill caps at 27, because the owner asked for every TODO: the
  thirteen theme notes are the extra tasks, at 30 minutes each.
- The fine breakdown has 150 steps of at most 12 minutes, the owner's number, where the
  skill allows 15.
- The result is weighed in section 4 by this session's estimate; the shares are argued
  there, not measured.
- The tag is proposed to follow the fuzz fix and the rulings (O6). That is a proposal for
  the owner, not a decision of this plan.
- The themes are not built here. Each gets a 30-minute note that turns the raw idea into a
  plan of its own; the builds are the other 80% of the hours.
- The row T132 was added for the fuzz finding; T130 and T08 were closed as done, and the
  three report items they carried are struck in place.
- The name gate was not run before this plan's commit and push: no session holds the name
  (O9), and the owner ordered the push. Everything else in the push was already on GitHub
  through the pusher.
- Corrected on 2026-12-25 at 16:51 CET, before any task ran: T122 leaves through X4, not through D1, whose list names it by mistake; and in the last row of the tier table of section 4 the ninth build is the one shape of a fit's result, not the consumer closure, which is the note of X3.

## 13. Execution log

The plan was written, committed and pushed on 2026-12-25 with the line "nothing of this plan was executed". The execution began on 2026-12-26 at about 03:00 CET: one manager session that ran single commands itself and dispatched one item per subagent on z.ai. This log was brought current on 2026-12-27 at 01:15 CET; the release line below is completed when the tag exists.

### 13.1 Delegation

At about 13:52 CET on 2026-12-26 the owner answered the request for the two sets of rulings with "resume all and just do what you think is right v0.1.0". The manager took the recommendations of this plan as the rulings and recorded each under Open questions in `ROADMAP.md` on 2026-12-26:

- O1. The `trueskill` name stays. Its package comment says that TrueSkill is a trademark of Microsoft Corporation and that this is an independent implementation of the published algorithm.
- O2. The idle band of `glicko2` stays: an idle player never ends a rating period with less uncertainty than it brought.
- O3. The code of 2026-12-26 is the contract of the first release.
- O4. `InputRanks` and `RankOrder` leave the public API for a package under `internal/`.
- O5. A reasoned, committed baseline satisfies "no error or warning line". A red gate is never baselined.
- O6. The tag follows the fuzz fix, the rulings and the gate chain: nothing is tagged on a tree that is not green.
- O7. The history stays as it is. No squash, no force push.
- O8. A push waits for a green tree. The rule is in `AGENTS.md`.
- O9. The seeding platform is named in a command the owner runs or in a hook outside the repository, never in a file of the repository. Until one exists, a session states before a push that the gate did not run.
- O10. A claim per package and one session per document. The rule is in `AGENTS.md`.
- O11. One module. The layer guard stays, the public-surface oracle stays until the first release, and no size policy is ratified.
- O12. The catalogue program stays under the cache directory until the owner trashes it.
- O13. `art-dupl -t 5 .` is the quick measure and the `art-dupl` step of BuildFlow is the gate; the clone groups judged harmless are accepted in `.buildflow-baseline.json`.
- O14. A remote builder is dropped until a second system is in use; the checks of the two other systems are evaluated, not built.

### 13.2 What ran

The hashes are the commits of the auto-commit daemon, which gave each change its own generic message.

| Plan item      | State    | What ran and what proves it                                                                                                                                                                                                                                                                                                                              |
| -------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| C1             | done     | The fuzz seed `glicko2/testdata/fuzz/FuzzRatePeriod/39b7fb5e3e622758` (`442ac33`); `RatePeriod` checks its result and returns an error wrapping `ErrNoConvergence` when the rating is not finite (`bac0b6c`); the message is pinned (`43e3575`); a five-minute fuzz found no new seed; CI run 51976126286 on `55648b1` is green with its nine fuzz jobs. |
| C2             | done     | `InputRanks` and `RankOrder` moved to `internal/matchranks`, a package of the helpers layer; the oracle is 289 lines with `rating` at 68; the four callers and the layer table were updated. The agent named the package `internal/ranks` and the manager renamed it, because three callers hold a local named `ranks`.                                  |
| C3             | done     | The trademark sentence is in the package comment of `trueskill`.                                                                                                                                                                                                                                                                                         |
| C4             | done     | The glossary row `Idle` states the band; the ruling stands under Open questions.                                                                                                                                                                                                                                                                         |
| C5             | done     | `.buildflow-baseline.json` accepts the `art-dupl` clone groups (`a64ea85`) and `AGENTS.md` gives the reason of each accepted rule; in strict mode the findings gate prints all remaining findings accepted.                                                                                                                                              |
| C6             | done     | The flake's toolchain is Go 1.27.5, and under `nix develop` the full `buildflow` passes with `govulncheck` clean; `lychee` joined the development shell; the fifteen timing regressions are cache-hit artefacts; the BuildFlow binary was not rebuilt, because its repository is another session's active tree.                                          |
| C7             | done     | The gate matrix of 13.3 on the tree of the release, and the backlog swept: eleven rows closed with their evidence.                                                                                                                                                                                                                                       |
| D1             | done     | The session rule and the pusher rule are in `AGENTS.md`.                                                                                                                                                                                                                                                                                                 |
| D3             | done     | The reports of 2026-12-07 18:05, 2026-12-09 12:37 and 2026-12-09 15:56 carry a verdict on every row; the glossary and ADR 0004 were aligned with the error design in the code.                                                                                                                                                                           |
| D4             | done     | The oldest report is archived with every row resolved.                                                                                                                                                                                                                                                                                                   |
| X4             | done     | `nix flake check --all-systems --no-build` passed for the two other systems.                                                                                                                                                                                                                                                                             |
| R2             | see 13.4 | The release.                                                                                                                                                                                                                                                                                                                                             |
| T1 to T4       | done     | Design notes for the Glicko-2 batching helper, the OpenSkill options, the OpenSkill weights and one home for the dataset errors, under `docs/planning/`.                                                                                                                                                                                                 |
| T5, T7 to T10  | done     | Design notes under `docs/planning/`, each with a recommendation for the owner to rule on.                                                                                                                                                                                                                                                                |
| T6, T11 to T13 | open     | Not written: the usage limit of the subagent provider stopped them on 2026-12-27 at about 05:40 CET; the reset is at 14:53 (`TODO_LIST.md` T142).                                                                                                                                                                                                        |

### 13.3 The gate chain

Run on 2026-12-26 and repeated on 2026-12-27 on the release commit, after the last code change: `GOWORK=off go test ./... -race -count=1` green for all eighteen packages, `GOWORK=off go vet ./...` silent, `GOWORK=off go build ./...` green, `go mod tidy -diff` empty, `go mod verify` with all modules verified, no `replace` directive in `go.mod`, `golangci-lint run ./...` with 0 issues, `erraudit lint ./... --max` at exit 0, `gitleaks git . --redact` with no leak, `nix flake check --all-systems --no-write-lock-file` green, `buildflow` under `nix develop` green, `docs-gates run .` green, `dprint check` silent. The outputs are under `~/.cache/go-rating/pareto-2026-12-25/c7-final/`.

### 13.4 The release

Cut on 2026-12-27. The release commit is `3ecff4d`: the `[Unreleased]` block of `CHANGELOG.md` became `0.1.0`, and README, SECURITY and FEATURES describe a released module. The branch was pushed, and CI run 52033513048 on `3ecff4d` is green in all sixteen jobs, the nine fuzz jobs among them. The annotated tag `v0.1.0` points at `3ecff4d` and was pushed. The module proxy serves the version and names it `@latest`; a clean module outside the repository runs `go get github.com/larsartmann/go-rating@v0.1.0`, and a program of it that rates one duel builds and runs; pkg.go.dev serves the packages of `v0.1.0` and renders `type Game = duel.Game[Skill]` of `glicko` and `glicko2` with its doc comment; the GitHub release is marked as a pre-release. The same workflow was run twice more on the same commit for the stability of the fuzz jobs: all three runs, attempts 1 to 3 of run 52033513048, are green in every job.

The seeding-name search did not run before the push or the tag: no session holds the name of the seeding platform, as ruling O9 records. The search is the owner's: `git grep -il '<the name>'` in a checkout answers it in one command.

### 13.5 What stayed open

- D2, the entry in the seeding platform's own backlog (`TODO_LIST.md` T19), is the owner's: it cannot be done from this repository.
- The seeding-name grep (`TODO_LIST.md` T106) waits for the owner to name the platform to a session or to install a hook.
- The BuildFlow binary (`TODO_LIST.md` T03) is rebuilt by whoever works in the BuildFlow repository; its freshness advisory is not this repository's to clear.
- Five design notes are written under `docs/planning/`, one per subagent after the reset of the provider: one shape for the result of a fit (T5), one rule for rejected input (T9), prediction for TrueSkill with more than two sides (T10), rating-rule presets on `elo` (T8) and the message template of the error codes (T7). Each carries a recommendation for the owner to rule on (`TODO_LIST.md` T137 to T141) and T136 holds the question the TrueSkill note found: OpenSkill answers `ExpectedScore` with a first-place probability while the contract promises an average over the round robin. Four notes are not written (T6, T11, T12, T13, `TODO_LIST.md` T142): the usage limit of the provider stopped them again.
- X1 and X3, the notes to BuildFlow, erraudit, the fleet lint template and go-error-family (`TODO_LIST.md` T67, T89), each after a source-level check of its claim.

X2 is filed, each note after a source-level check at `0893fc4` and a repro with the installed binary: `Artmann-Technologies/docs-gates#22` (purge refuses an open row that quotes the strike marker in its evidence), `#23` (annotate merges a row with its verdict in the number cell into the open row above), `#24` (purge never replays the removal of a row: routed arrows go stale and items the removed words carried come back), and `LarsArtmann/SKILLS#14` (the Unreleased placeholder of the release skill lacks a Changed section). X1 and X3 stay open (`TODO_LIST.md` T67, T89).

- The health audit of the documentation (`TODO_LIST.md` T126).

Update 2026-12-27, 19:10 CET: the reset of the provider at 14:53 let two more notes land, the documentation website (T6, `docs/planning/2026-12-27_05-00_documentation-website-decision.md`, its ruling rowed as T151) and the scores and balance of OpenSkill (T11, `docs/planning/2026-12-27_04-40_openskill-scores-and-balance.md`, its ruling rowed as T152). Two agents at a time at high reasoning, and the usage limit stopped the next two, the TrueSkill 2 research (T12) and the Elo-MMR research (T13), at 16:26; their sessions keep the reading they did, and they resumed at 19:05 on the owner's word and both landed the same evening: `docs/planning/2026-12-27_19-15_trueskill-2-research.md` and `docs/planning/2026-12-27_19-51_elo-mmr-research.md`, their rulings rowed as T153 and T154, so all thirteen notes of this plan exist and T142 is purged. Update 2026-12-28, 08:00 CET: X1 and X3 are settled (T89 purged: the open issue `LarsArtmann/BuildFlow#141` covers the version probe, `#131` the cache key with a new comment, and `#152` is new for the never-purged `file_hash_memo` table; T67 closed without a filing: four notes obsolete or false at the heads of the repositories, one without a template to point at). The four notes of 2026-12-26 have their ruling rows T157 to T160. Three old reports are annotated and archived (the rows T155), twelve are live, the hand-spelled finite checks of fourteen test files call `mathx.Finite` (T156), and the benchmarks of the batch fits and of the five Weng-Lin models exist (the former row T150). Beside the notes: the status report of 08:53 is written, the oldest live report is annotated and archived and the cadence gate is green at fifteen (T145), both archived reports of 2026-12-07 pass the strict row check (T101, T135), three rules went into `AGENTS.md` (T143), the duplicate draft bodies are gone (T146), and the benchmarks of the three batch fits and of the five Weng-Lin models exist (the row T150, purged).
