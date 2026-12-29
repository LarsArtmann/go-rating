# Pareto plan: one answer holds twenty-one of the thirty-three rows

**Scope line.** Written 2026-12-29 at 19:15 CET, the time of the `date` run of the order, against `b3f1d4f`. VERIFIED here: the 33 open rows of `TODO_LIST.md` were read whole (12 `TODO`, 21 `BLOCKED`); `git status --short` was empty when the plan began; every number in the tables is computed from the steps of section 8, and the minutes are estimates at the pace the audit of 2026-12-28 measured (eight reports, about 280 verdicts, in about eleven hours with agents in proposal). NOT verified here: no row was re-traced in the code for this plan, so each row's evidence is the evidence the audit left; the value points are the judgment of this session, shown so that they can be argued with; the estimates of the feature work (the tasks that need a yes) rest on the notes, not on a probe.

This plan covers the whole open backlog of `TODO_LIST.md` on 2026-12-29. It is a snapshot: the rows stay the living source, and a row that closes makes its task moot.

## 1. What was read, and the errata

- `TODO_LIST.md`, all 33 rows; `ROADMAP.md` (two open questions); the status report of 2026-12-29 15:56; the planning notes of 2026-12-26 and 2026-12-27 through their rows.
- No row of the list is already done: every open row was verified against the tree in the audit that ended at 16:30.
- Two rows carry a stale measure: T175 quotes the `buildflow` run of 2026-12-26 and was not re-measured; T148 names five filings since the evening of 2026-12-27, not four.
- T19 is a `TODO` row that only the owner can execute: the platform is never named in this repository.

## 2. The shape of the backlog

Thirty-three rows: 21 are blocked on one person's ruling and 12 a session can execute. The plan sizes the whole list at 2120 minutes (35.3 hours): 1199 minutes (57%) for the part that a yes does not gate, and 921 minutes (43%) for the feature work a yes unlocks.

The value of each row is a number of points, this session's judgment on three questions: does a user of the library feel it (a lie in a contract, a message, a missing function), does it keep the tree trustworthy (a measured gate, a green docs battery after 2027-01-12), or does it serve contributors and process. The points are in the tables of section 6, so a different judgment can be computed from the same plan.

## 3. The Pareto breakdown, measured

The ratios of the 80/20 rule do not hold on this backlog, and the numbers say why: 68% of the value sits behind 21 rulings of one person, and 52% behind 15 hours of feature work that may start only after those rulings. The value is spread thin: no fifth of the effort delivers four fifths of it, and the tables below give the measured shares instead of the proverb.

### The 1%: one answer

| Effort spent on                                            | Minutes | Share of the effort | Value delivered | Value still behind the answer |
| ---------------------------------------------------------- | ------- | ------------------- | --------------- | ----------------------------- |
| The owner's one answer to question 1 of the decision sheet | 15      | 0.7%                | 0.0%            | 68.4%                         |

One answer of the owner, sign the sheet or delegate the rulings as on 2026-12-26, is 0.7% of the effort, and it is the only key to 68% of the value. It delivers nothing by itself: the key is not the treasure, and the table shows the lock, not a gain.

### The 4% slice, measured at 3.1%: the answer, the release flag, the real gates

| Effort spent on                                            | Minutes | Share of the effort | Value delivered | Value still behind the answer |
| ---------------------------------------------------------- | ------- | ------------------- | --------------- | ----------------------------- |
| The owner's one answer to question 1 of the decision sheet | 15      | 0.7%                | 0.0%            | 68.4%                         |
| The full-release flag (`gh release edit`)                  | 5       | 0.9%                | 8.3%            | 60.1%                         |
| P04: the real gates on the audited tree                    | 45      | 3.1%                | 12.4%           | 60.1%                         |

With 3.1% of the effort the first release is the latest release and the word green is a measured fact again: 12.4% of the value delivered, and 60% still behind the record of the rulings, which this slice does not contain.

### The 20% slice, measured at 23.8%: the rulings recorded, their executions, the archive command, the oldest report, the first feature

| Effort spent on                                            | Minutes | Share of the effort | Value delivered | Value still behind the answer |
| ---------------------------------------------------------- | ------- | ------------------- | --------------- | ----------------------------- |
| The owner's one answer to question 1 of the decision sheet | 15      | 0.7%                | 0.0%            | 68.4%                         |
| The full-release flag (`gh release edit`)                  | 5       | 0.9%                | 8.3%            | 60.1%                         |
| P04: the real gates on the audited tree                    | 45      | 3.1%                | 12.4%           | 60.1%                         |
| The rest of P01: the rulings written as ADR-0008           | 60      | 5.9%                | 12.4%           | 60.1%                         |
| P02: the consequences of the sitting                       | 40      | 7.8%                | 12.4%           | 60.1%                         |
| P03: the rest of the verdicts that need no feature work    | 75      | 11.3%               | 21.8%           | 50.8%                         |
| P06: one archive command                                   | 75      | 14.9%               | 24.9%           | 50.8%                         |
| P08: the oldest live report archived                       | 100     | 19.6%               | 29.0%           | 50.8%                         |
| P19: error contexts for the six bare fit-time returns      | 90      | 23.8%               | 35.2%           | 44.6%                         |

At 23.8% of the effort, 35% of the value is delivered and 45% stays behind the answer. This slice follows the calendar as much as the points: the archive command and the oldest report are in it because the cadence gate fails by age around 2027-01-12. Chosen by points per hour alone, a fifth of the effort (420 minutes: P03, P04, P17, P21, P19, P05) delivers at most 42%, and only after the sitting, which it does not contain. No fifth of this backlog delivers four fifths of its value.

### The rest of the effort (76%), to reach 100%

Everything after the 20% slice: 1615 minutes (76%). It holds the four remaining reports of the archive (P09, P10), the command that closes a row (P07), the link gate (P05), the filings and the lessons (P11 to P14), the HTML verification (P15, P16), and the rest of the feature work after a yes, 50 points, 52% of the value, the largest single block. TrueSkill 2, Elo-MMR and the website continue beyond this plan as roadmap work once their first slices (P21, P27) have their anchors.

## 4. The order of work

1. The owner answers question 1 (15 minutes). Nothing else moves 21 of the 33 rows.
2. A session runs the real gates (P04). Nothing else makes the word green a measured fact.
3. The rulings are written down (P01, P02) and executed where no feature is needed (P03).
4. The archive command (P06), then the reports, oldest first (P08, P09, P10): the cadence gate fails by age around 2027-01-12.
5. The records and filings (P05 to P16).
6. The approved features, in the order of the table: P17, P18, P19, P20, P21, P22, P23, P24, P25, P26, P27.

### The cheapest points first

The same tasks by value per hour, the order a session would take if every row were delegated today. The sitting itself is left out: its worth is the key, not its points.

| Task | Points | Minutes | Points per hour |
| ---- | ------ | ------- | --------------- |
| P03  | 17     | 75      | 13.6            |
| P04  | 4      | 45      | 5.3             |
| P17  | 5      | 60      | 5.0             |
| P21  | 7      | 90      | 4.7             |
| P19  | 6      | 90      | 4.0             |
| P20  | 5      | 90      | 3.3             |
| P22  | 5      | 90      | 3.3             |
| P23  | 5      | 100     | 3.0             |
| P18  | 4      | 82      | 2.9             |
| P24  | 3      | 65      | 2.8             |
| P27  | 4      | 90      | 2.7             |
| P06  | 3      | 75      | 2.4             |
| P07  | 3      | 75      | 2.4             |
| P08  | 4      | 100     | 2.4             |
| P25  | 3      | 82      | 2.2             |
| P26  | 3      | 82      | 2.2             |
| P05  | 2      | 60      | 2.0             |
| P11  | 3      | 90      | 2.0             |
| P09  | 3      | 100     | 1.8             |
| P10  | 3      | 100     | 1.8             |
| P14  | 1      | 40      | 1.5             |
| P12  | 1.5    | 64      | 1.4             |
| P13  | 1      | 60      | 1.0             |
| P15  | 0.5    | 100     | 0.3             |
| P16  | 0.5    | 100     | 0.3             |

## 5. The decision sheet (21 rows, one sitting)

One line per blocked row: what is asked, what the note recommends, what a yes costs, and the one question to answer. A no closes the row as decided; a yes opens the follow-up row named in the fourth column, which is a task of section 6. The owner may also delegate the whole sheet with one sentence, as on 2026-12-26.

| Row  | What is asked                            | The note recommends                                                                                                                   | A yes costs                                          | The question to answer                                   |
| ---- | ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- | -------------------------------------------------------- |
| T136 | `ExpectedScore` with more than two sides | Rule which reading is right: expected points averaged, or the first-place probability OpenSkill answers; the clause or the code moves | P17, 60 min; a changed answer is breaking            | Is the clause of the contract the truth?                 |
| T137 | One shape for the result of a fit        | `map[K]Skill` for the three ability fits, the tie parameter of Davidson as a plain second value, `whr.Ratings` the exception          | P22, 90 min, breaking before 1.0                     | May the signature of `davidson.Fit` change now?          |
| T138 | The rejected-input rule                  | The additive option: an error context for the six bare fit-time returns                                                               | P19, 90 min                                          | Only the additive option, or more?                       |
| T139 | `TrueSkill.PredictWin(teams)`            | Additive: the first-place probability of each team on a fixed quadrature                                                              | P20, a first slice of 90 min, a day with its vectors | Additive now, or after the next release?                 |
| T140 | Elo rating-rule presets                  | A rating-keyed K schedule and a rating floor as preset functions that return options                                                  | P18, 82 min and its tests                            | Presets as options, or a second system type?             |
| T141 | One template for the sentinel messages   | Fault, why rejected, how to fix; a changed message is a change for a caller who matches on text                                       | P23, 100 min and every pinned row                    | May every message text change before 1.0?                |
| T144 | The pacing of the subagent waves         | Two agents at a time with low reasoning; a second provider is the owner's choice                                                      | P03, one rule line                                   | Stay on z.ai, or name a second provider?                 |
| T147 | The first release                        | Full release or pre-release                                                                                                           | P03, 5 min                                           | Is `v0.1.0` the latest release?                          |
| T148 | The five filings                         | Read them and tick their review banners                                                                                               | P03, 12 min of the session after the owner's reading | Do the five filings stand as written?                    |
| T151 | A documentation website                  | The fleet template, after the subdomain and site ID, the site home and the content contract                                           | P27, a first slice of 90 min, days after             | Where does the site module live, and on which subdomain? |
| T152 | The scores and the balance of OpenSkill  | No change to the arithmetic; two test-only pins                                                                                       | P24, with the other riders                           | Which omega branch wins at a weight of zero?             |
| T153 | TrueSkill 2                              | A package of its own, the online model only, after a reference run                                                                    | P21, 90 min for the anchors; weeks after             | Is the Infer.NET repository the reference?               |
| T154 | Elo-MMR                                  | The memoryless model of an infinite rho beside `elo`, after the reference ran                                                         | P21, with TrueSkill 2; weeks after                   | Where does the factor history of the full model live?    |
| T157 | The Glicko-2 batching helper             | A package-level function beside `RatePeriod`                                                                                          | P25, 82 min                                          | The open questions of the note's last section            |
| T158 | Two options of OpenSkill                 | The draw margin and the pairing window as options                                                                                     | P26, 82 min                                          | The names the reference uses?                            |
| T159 | The weights of OpenSkill                 | Keep the relative reading, with a documentation rider                                                                                 | P24, with the other riders                           | Does the shared contract state the reading?              |
| T160 | The errors the datasets share            | One sentinel per package, nothing moves; the recipe of a shared recognizer is documented                                              | P24, with the other riders                           | No new package now?                                      |
| T174 | The diet of `AGENTS.md`                  | Move the dated incident narratives to a document under `docs/`, one-line rules left behind                                            | A new row, about 90 min                              | May the file stop being the single file a session loads? |
| T175 | The Go toolchain of the host             | Move the host to the toolchain of the flake                                                                                           | Outside this repository                              | Is a clean `buildflow` on the host wanted?               |
| T106 | The seeding-name search                  | The owner names the platform and who runs the search                                                                                  | P03, 10 min once named                               | Who runs it: you, a session, or a hook?                  |
| T03  | The two preflight warnings of BuildFlow  | Rebuild the binary on the host, or wait for the BuildFlow repository                                                                  | P03, 9 min to read them again                        | Rebuild now, or wait for upstream?                       |

## 6. The comprehensive plan (27 tasks of 30 to 100 minutes)

Sorted by impact, then by customer value (users, owner, contributors, process), then by effort. The tier column says what a task needs: `decide` the owner's answer, `verify` nothing, `green` keeps the docs battery green, `records` the filings and the snapshots, `feature` a yes on the decision sheet.

| Task | What                                                                                                                                      | Rows                                                                              | Who                     | Impact   | Value for    | Minutes | Needs   | Points delivered |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- | ----------------------- | -------- | ------------ | ------- | ------- | ---------------- |
| P01  | The decision sitting, part 1: the owner answers the decision sheet or delegates, and the record ADR-0008 is written                       | T136 to T141, T144, T147, T148, T151 to T154, T157 to T160, T03, T106, T174, T175 | Owner, then a session   | Critical | Owner        | 75      | decide  | 0                |
| P02  | The decision sitting, part 2: the consequences, one new row per approved follow-up, the 21 ruled rows purged, the pointers set            | the 21 ruled rows                                                                 | Session                 | Critical | Owner        | 40      | decide  | 0                |
| P03  | The verdicts that need no feature work, executed: the release flag, the filing banners, the pacing rule, the host note, the platform rows | T147, T148, T144, T174, T175, T106, T03, T19                                      | Session and owner       | High     | Owner        | 75      | decide  | 17               |
| P04  | The real gates on the audited tree: `nix flake check`, the full BuildFlow gate, and `[0.1.0]` against the log of the tag                  | T169                                                                              | Session                 | High     | Users        | 45      | verify  | 4                |
| P05  | A gate for every path from the decision records and the plans into `docs/status/`                                                         | T170                                                                              | Session                 | Medium   | Contributors | 60      | green   | 2                |
| P06  | One command that archives a status report: checks, banner, manifest row, counts, move, repoint, battery                                   | T171                                                                              | Session                 | Medium   | Process      | 75      | green   | 3                |
| P07  | One command that closes a TODO row: a strike per cell, the purge entry, the arrows, the manifest, before any formatting                   | T165                                                                              | Session                 | Medium   | Process      | 75      | green   | 3                |
| P08  | The report of 2026-12-22 15:26 annotated and archived (78 open rows)                                                                      | T168                                                                              | Session with two agents | Medium   | Process      | 100     | green   | 4                |
| P09  | The two reports of 2026-12-24 (04:50 with 24 open rows, 15:35 with 60) annotated and archived                                             | T168                                                                              | Session with two agents | Medium   | Process      | 100     | green   | 3                |
| P10  | The two reports of 2026-12-27 08:53 and 2026-12-28 13:21 annotated and archived                                                           | T168                                                                              | Session with two agents | Medium   | Process      | 100     | green   | 3                |
| P11  | The docs-gates notes filed after a source-level check at its head                                                                         | T162                                                                              | Session                 | Medium   | Contributors | 90      | records | 3                |
| P12  | The layer guard names the line of a forbidden import, and the two plans that name a record by a wrong file name are corrected             | T167, T173                                                                        | Session                 | Low      | Contributors | 64      | records | 1.5              |
| P13  | The note to the SKILLS repository filed after a check at its head                                                                         | T166                                                                              | Session                 | Low      | Contributors | 60      | records | 1                |
| P14  | The three cross-project lessons recorded in the crush-config repository                                                                   | T163                                                                              | Session                 | Low      | Process      | 40      | records | 1                |
| P15  | The data-model review and the brutal self-review verified claim by claim                                                                  | T172                                                                              | Session with two agents | Low      | Process      | 100     | records | 0.5              |
| P16  | The two modularization documents verified claim by claim                                                                                  | T172                                                                              | Session with two agents | Low      | Process      | 100     | records | 0.5              |
| P17  | `Predictor.ExpectedScore` with more than two sides: the clause or the code moves, as ruled                                                | T136                                                                              | Session                 | Medium   | Users        | 60      | feature | 5                |
| P18  | Elo rating-rule presets: a rating-keyed K-factor schedule and a rating floor as additive options                                          | T140                                                                              | Session                 | Medium   | Users        | 82      | feature | 4                |
| P19  | Error contexts for the six bare fit-time returns: no games, a disconnected dataset, no rankings, in three packages                        | T138                                                                              | Session                 | Medium   | Users        | 90      | feature | 6                |
| P20  | `TrueSkill.PredictWin(teams [][]Skill)`: the first-place probability of each team, a first slice                                          | T139                                                                              | Session                 | Medium   | Users        | 90      | feature | 5                |
| P21  | The reference runs outside the tree for TrueSkill 2 and Elo-MMR: the anchors, the vectors, a second reading                               | T153, T154                                                                        | Session                 | Medium   | Users        | 90      | feature | 7                |
| P22  | One shape for the result of a fit: the tie parameter of Davidson as a plain second value, `whr.Ratings` the exception                     | T137                                                                              | Session                 | Medium   | Users        | 90      | feature | 5                |
| P23  | One template for the message of every sentinel error: what is wrong, why it is rejected, how to fix it                                    | T141                                                                              | Session                 | Medium   | Users        | 100     | feature | 5                |
| P24  | The riders and the pins: the weights of a match documented, the shared recognizer recipe, two OpenSkill pins                              | T159, T160, T152                                                                  | Session                 | Low      | Users        | 65      | feature | 3                |
| P25  | The Glicko-2 rating-period batching helper beside `RatePeriod`                                                                            | T157                                                                              | Session                 | Low      | Users        | 82      | feature | 3                |
| P26  | The draw margin and the pairing window of OpenSkill as two options                                                                        | T158                                                                              | Session                 | Low      | Users        | 82      | feature | 3                |
| P27  | The documentation website: the three preconditions and the first generated page                                                           | T151                                                                              | Session                 | Low      | Users        | 90      | feature | 4                |

## 7. Execution graph

```mermaid
flowchart TD
  A["P01 and P02: the decision sitting, 115 min"]
  B["P03: the verdicts that need no feature work, 75 min"]
  C["P04: the real gates on the audited tree, 45 min"]
  D["P06: one archive command, 75 min"]
  E["P07: one command that closes a row, 75 min"]
  F["P08: the report of 2026-12-22 archived, 100 min"]
  G["P09 and P10: the four younger reports archived, 200 min"]
  H["P05: the link gate, 60 min"]
  I["P11 to P16: the records, the filings, the HTML snapshots, 454 min"]
  J["P19, P18, P17, P20, P22: five approved features, 412 min"]
  K["P21: the reference runs for TrueSkill 2 and Elo-MMR, 90 min"]
  L["P24, P25, P26: the riders and the two options, 229 min"]
  M["P27: the documentation website, first page, 90 min"]
  A -->|"a yes or a no for every row"| B
  A -->|"a yes"| J
  A -->|"a yes"| K
  A -->|"a yes"| L
  A -->|"a yes"| M
  D --> F
  E --> F
  F --> G
  C --> I
  subgraph T1["1 percent: one answer"]
    A
  end
  subgraph T2["4 percent: verify and release"]
    B
    C
  end
  subgraph T3["20 percent: decide, keep green, the first feature"]
    D
    F
  end
  subgraph T4["The other 80 percent of the effort"]
    E
    G
    H
    I
    J
    K
    L
    M
  end
```

## 8. The fine breakdown (steps of at most 12 minutes)

198 steps, 2120 minutes, in the order of section 6. The pareto-planning skill caps a fine breakdown at 150 steps; that cap cannot hold here, because 2120 minutes do not fit into 150 steps of at most 12 minutes, so the limit of 12 minutes wins and the cap does not.

| Step  | What                                                                                                                                             | Minutes |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------ | ------- |
| P01-1 | Owner: read the decision sheet of this plan (section 5)                                                                                          | 10      |
| P01-2 | Owner: answer question 1: sign the sheet, or delegate the rulings as on 2026-12-26                                                               | 5       |
| P01-3 | Session: `git status --short`, `git log -n 5`; claim `docs/adr/0008-...`, `CHANGELOG.md`, `TODO_LIST.md`                                         | 12      |
| P01-4 | Write the context and the status of ADR-0008: the delegation or the signature, the date, the 21 rows                                             | 12      |
| P01-5 | Decisions part 1: the six contract rulings, one bullet each (T136 to T141)                                                                       | 12      |
| P01-6 | Decisions part 2: the eight note rulings (T151 to T154, T157 to T160)                                                                            | 12      |
| P01-7 | Decisions part 3: T03, T144, T147, T148, T106, T174, T175                                                                                        | 12      |
| P02-1 | Consequences: one new `TODO_LIST.md` row per approved follow-up of section 6                                                                     | 12      |
| P02-2 | Read the record once against the sheet: 21 rows, 21 verdicts, none missing                                                                       | 10      |
| P02-3 | Purge the 21 ruled rows with the writer; one entry per row under `[Unreleased]`                                                                  | 10      |
| P02-4 | Point the roadmap bullets and ADR-0007 at ADR-0008; eight records in `FEATURES.md`; `docs-gates run .`                                           | 8       |
| P03-1 | `gh release edit v0.1.0 --prerelease=false` if ruled; read it back with `gh release view`                                                        | 5       |
| P03-2 | Read the five filings once more and tick their review banners (T148)                                                                             | 12      |
| P03-3 | Write the pacing rule into `AGENTS.md` (T144)                                                                                                    | 8       |
| P03-4 | Record the diet ruling of `AGENTS.md`; a yes opens the row that moves the narratives (T174)                                                      | 8       |
| P03-5 | Record the host toolchain ruling; a yes is a change outside this repository (T175)                                                               | 8       |
| P03-6 | Run the seeding-name search once the owner names the platform and who runs it (T106)                                                             | 10      |
| P03-7 | The entry in the backlog of the seeding platform, by the owner; its link goes into the evidence of T19                                           | 5       |
| P03-8 | Rebuild the BuildFlow binary on the host or read its two warnings again (T03)                                                                    | 9       |
| P03-9 | Purge every executed row; `dprint fmt`; `docs-gates run .`                                                                                       | 10      |
| P04-1 | `nix develop --command buildflow` in the background; keep its output under the cache directory                                                   | 10      |
| P04-2 | `nix flake check` in the background                                                                                                              | 10      |
| P04-3 | `git log --oneline <tag>..HEAD` and the log of the tag, beside the `[0.1.0]` entry                                                               | 10      |
| P04-4 | Record every difference as a line of `CHANGELOG.md` or as a row                                                                                  | 5       |
| P04-5 | Close T169 with the writer; `docs-gates run .`                                                                                                   | 10      |
| P05-1 | Write `TestDocumentsCiteExistingPaths` in `internal/architecture`: every `docs/...md` and `../status/...` path in `docs/adr` and `docs/planning` | 12      |
| P05-2 | The same check for the four HTML documents, tags stripped                                                                                        | 10      |
| P05-3 | Negative control: a planted path fails the test                                                                                                  | 12      |
| P05-4 | Run it on the tree; repoint or fix what it finds                                                                                                 | 10      |
| P05-5 | One rule line in `AGENTS.md`                                                                                                                     | 8       |
| P05-6 | Purge T170; `go test ./internal/architecture/`; `docs-gates run .`                                                                               | 8       |
| P06-1 | Read the three variants under the cache directory and list the steps they share                                                                  | 12      |
| P06-2 | Write `archive-report`: arguments, `--dry-run`, the two strict checks before anything moves                                                      | 12      |
| P06-3 | Banner, manifest row and the counts of `docs/status/README.md` and `FEATURES.md`, idempotent                                                     | 12      |
| P06-4 | The move (`git mv`, then unstage), the repoint of every path, `dprint fmt`                                                                       | 8       |
| P06-5 | `docs-gates run .` as the last step of the command; a red gate stops before the move                                                             | 8       |
| P06-6 | Dry run on the next report; one real run when that report is ready                                                                               | 12      |
| P06-7 | One bullet in `AGENTS.md` replaces three gotchas; purge T171                                                                                     | 11      |
| P07-1 | Read the seven ad-hoc scripts of 2026-12-27 and 2026-12-28; list their shared steps                                                              | 12      |
| P07-2 | Write `close-row`: the strike per cell through the writer, with `--dry-run`                                                                      | 12      |
| P07-3 | The purge entry under the right section of `[Unreleased]`, then `remove-row`                                                                     | 10      |
| P07-4 | Repoint the arrows in the reports and the manifest that named the row                                                                            | 10      |
| P07-5 | `dprint fmt` after the purge; `docs-gates run .`; list the items that resurfaced                                                                 | 8       |
| P07-6 | Dry run on the next row to close, then one real run                                                                                              | 12      |
| P07-7 | One bullet in `AGENTS.md`; purge T165                                                                                                            | 11      |
| P08-1 | `open-items.sh`; dispatch two agents (zai, glm-5.3-flash, low reasoning) with the brief, sections split                                          | 10      |
| P08-2 | Review the proposals for sections b and c against the tree: purges, ADRs, code                                                                   | 12      |
| P08-3 | Review the proposals for sections e and f                                                                                                        | 12      |
| P08-4 | Review section g and every statement the code contradicts today                                                                                  | 12      |
| P08-5 | Apply with the writer, `--dry-run` first; `repair` for unnumbered rows by line                                                                   | 12      |
| P08-6 | `repair-partial`; ledger markers on the facts tables; `dprint fmt`                                                                               | 8       |
| P08-7 | `check-rows --strict` and `bare-rows`; fix what is partial                                                                                       | 10      |
| P08-8 | Archive with the archive command; counts; battery                                                                                                | 12      |
| P08-9 | Every row left open becomes a `TODO_LIST.md` row or a route                                                                                      | 12      |
| P09-1 | Dispatch two agents, one per report, with the brief                                                                                              | 10      |
| P09-2 | Review 04:50: sections b, c, e                                                                                                                   | 12      |
| P09-3 | Review 04:50: sections f, g and the contradictions                                                                                               | 12      |
| P09-4 | Review 15:35: sections b, c, e                                                                                                                   | 12      |
| P09-5 | Review 15:35: sections f, g and the contradictions                                                                                               | 12      |
| P09-6 | Apply both with the writer, dry-run first                                                                                                        | 12      |
| P09-7 | Checks, markers, `dprint fmt`                                                                                                                    | 10      |
| P09-8 | Archive both with the archive command; counts                                                                                                    | 10      |
| P09-9 | Rows left open become rows or routes; battery                                                                                                    | 10      |
| P10-1 | Dispatch two agents, one per report, with the brief                                                                                              | 10      |
| P10-2 | Review 08:53: sections b, c, e                                                                                                                   | 12      |
| P10-3 | Review 08:53: sections f, g and the contradictions                                                                                               | 12      |
| P10-4 | Review 13:21: sections b, c, e                                                                                                                   | 12      |
| P10-5 | Review 13:21: section f, a routed ledger, and the contradictions                                                                                 | 12      |
| P10-6 | Apply both with the writer, dry-run first                                                                                                        | 12      |
| P10-7 | Checks, markers, `dprint fmt`                                                                                                                    | 10      |
| P10-8 | Archive both; counts; battery                                                                                                                    | 10      |
| P10-9 | Rows left open become rows or routes                                                                                                             | 10      |
| P11-1 | Fetch docs-gates at its head under the cache directory                                                                                           | 10      |
| P11-2 | Read the purge: where the verdict of a row is dropped                                                                                            | 12      |
| P11-3 | Read the freshness matcher: the token match against living lines                                                                                 | 12      |
| P11-4 | Read the writer's row acceptance and the missing manifest and index checks                                                                       | 12      |
| P11-5 | Write the issues, each with file and line at head                                                                                                | 12      |
| P11-6 | File them                                                                                                                                        | 6       |
| P11-7 | Walk the verify-before-filing list for each claim                                                                                                | 10      |
| P11-8 | Record the filings in the purge entry of T162 and in `CHANGELOG.md`; battery                                                                     | 10      |
| P11-9 | Read once more what each issue claims against its source line                                                                                    | 6       |
| P12-1 | Read `internal/architecture/imports_test.go` and the `edge` that holds the file                                                                  | 8       |
| P12-2 | Add the position call: the line of the import                                                                                                    | 12      |
| P12-3 | Extend the failure message and the test that expects it; lint                                                                                    | 12      |
| P12-4 | Dated note at line 198 of the plan of 2026-12-06 08:27                                                                                           | 6       |
| P12-5 | Dated note at line 356 of the plan of 2026-12-08 11:52                                                                                           | 6       |
| P12-6 | Every `docs/adr/00...` name in the plans and the reviews against `ls docs/adr`                                                                   | 10      |
| P12-7 | Purge T167 and T173; `go test ./...`; `dprint fmt`; `docs-gates run .`                                                                           | 10      |
| P13-1 | Fetch the SKILLS repository at its head                                                                                                          | 10      |
| P13-2 | Confirm its three findings at head: the script, the grouped score, the missing template                                                          | 12      |
| P13-3 | Draft the note: three findings, each with file and line at head                                                                                  | 12      |
| P13-4 | Cut the draft to the owner's voice                                                                                                               | 6       |
| P13-5 | File it                                                                                                                                          | 5       |
| P13-6 | Purge T166; the entry in `CHANGELOG.md`                                                                                                          | 10      |
| P13-7 | The battery                                                                                                                                      | 5       |
| P14-1 | Open `references/lessons.md` of crush-config                                                                                                     | 10      |
| P14-2 | Write the three lessons: the resume before the reset, the quoted heredoc, the grammar of the writer                                              | 12      |
| P14-3 | Commit there                                                                                                                                     | 8       |
| P14-4 | Purge T163; the entry in `CHANGELOG.md`                                                                                                          | 10      |
| P15-1 | Dispatch two agents, one per document                                                                                                            | 8       |
| P15-2 | Review the findings of the data-model review                                                                                                     | 12      |
| P15-3 | Review the findings of the brutal self-review                                                                                                    | 12      |
| P15-4 | A dated amendment in the data-model review                                                                                                       | 12      |
| P15-5 | A dated amendment in the brutal self-review                                                                                                      | 12      |
| P15-6 | Correct what the tree should correct: paths, counts                                                                                              | 12      |
| P15-7 | `dprint check`; the battery                                                                                                                      | 12      |
| P15-8 | Read both amendments once more                                                                                                                   | 10      |
| P15-9 | The evidence in the row of T172                                                                                                                  | 10      |
| P16-1 | Dispatch two agents: the proposal and the execution plan                                                                                         | 8       |
| P16-2 | Review the findings of the proposal                                                                                                              | 12      |
| P16-3 | Review the findings of the execution plan                                                                                                        | 12      |
| P16-4 | A dated amendment in the proposal                                                                                                                | 12      |
| P16-5 | A dated amendment in the execution plan                                                                                                          | 12      |
| P16-6 | Correct what the tree should correct                                                                                                             | 12      |
| P16-7 | `dprint check`; the battery                                                                                                                      | 12      |
| P16-8 | Purge T172 with the evidence of both tasks; `CHANGELOG.md`                                                                                       | 10      |
| P16-9 | Read both amendments once more                                                                                                                   | 10      |
| P17-1 | Read `rating/system.go` and `openskill/predict.go` once more                                                                                     | 12      |
| P17-2 | Apply the ruling: the clause, or a new row for the code                                                                                          | 12      |
| P17-3 | Edit the clause of the contract                                                                                                                  | 12      |
| P17-4 | The test that pins the reading; the oracle does not move                                                                                         | 12      |
| P17-5 | The row of `docs/DOMAIN_LANGUAGE.md` and the sentence of `README.md`; purge                                                                      | 12      |
| P18-1 | Design the two preset functions beside `K`                                                                                                       | 12      |
| P18-2 | Implement them without a function field on the system (`internal/duel/duel.go` compares with `==`)                                               | 12      |
| P18-3 | The tests: K by rating, the floor                                                                                                                | 12      |
| P18-4 | The `Example` and the oracle lines                                                                                                               | 12      |
| P18-5 | The terms of `docs/DOMAIN_LANGUAGE.md`                                                                                                           | 12      |
| P18-6 | `CHANGELOG.md` and `FEATURES.md`                                                                                                                 | 12      |
| P18-7 | Lint, tests, purge                                                                                                                               | 10      |
| P19-1 | Claim the files; read the six sites and the note of 2026-12-27 04:10                                                                             | 12      |
| P19-2 | `bradleyterry`: the two contexts, nil against empty and the counts                                                                               | 12      |
| P19-3 | `plackettluce`: the two contexts                                                                                                                 | 12      |
| P19-4 | `davidson`: the two contexts                                                                                                                     | 12      |
| P19-5 | The rows of the three `errors_test.go` from executed runs                                                                                        | 12      |
| P19-6 | Tests and the surface oracle: no exported declaration moves                                                                                      | 12      |
| P19-7 | Lint; the sentence in `CONTRIBUTING.md`                                                                                                          | 12      |
| P19-8 | `CHANGELOG.md`; purge the follow-up row                                                                                                          | 6       |
| P20-1 | Read the margins and the integrals of `trueskill`                                                                                                | 12      |
| P20-2 | The skeleton on a fixed quadrature                                                                                                               | 12      |
| P20-3 | The conditional integral of the first place                                                                                                      | 12      |
| P20-4 | Two teams agree with `WinProbability`; n teams sum to one                                                                                        | 12      |
| P20-5 | Golden rows from an executed reference run                                                                                                       | 12      |
| P20-6 | The doc comment and the oracle lines                                                                                                             | 12      |
| P20-7 | The `Example` and the sentence of `README.md`                                                                                                    | 12      |
| P20-8 | Lint, tests, purge                                                                                                                               | 6       |
| P21-1 | Find and clone the reference of TrueSkill 2; note the repository and its licence                                                                 | 12      |
| P21-2 | Run one anchor match outside the tree                                                                                                            | 12      |
| P21-3 | Clone the reference of Elo-MMR at a pinned commit                                                                                                | 12      |
| P21-4 | Run it; record the vectors under the cache directory                                                                                             | 12      |
| P21-5 | A probe module with a `replace` directive: the conformance suite and the recovery simulation                                                     | 12      |
| P21-6 | The measured anchors in the addendum of both notes                                                                                               | 12      |
| P21-7 | A second reading of every number                                                                                                                 | 12      |
| P21-8 | The rows that build the two packages open only now                                                                                               | 6       |
| P22-1 | Read `davidson.Fit` and every caller                                                                                                             | 12      |
| P22-2 | Change the signature                                                                                                                             | 12      |
| P22-3 | The callers in the tests and the examples                                                                                                        | 12      |
| P22-4 | The oracle lines in `internal/architecture`                                                                                                      | 12      |
| P22-5 | The snippet of `README.md` and the output of its `Example`                                                                                       | 12      |
| P22-6 | The rows of `docs/DOMAIN_LANGUAGE.md`; the pointer to ADR-0008                                                                                   | 12      |
| P22-7 | The breaking note in `CHANGELOG.md` and the row in `FEATURES.md`                                                                                 | 12      |
| P22-8 | Lint, tests, purge                                                                                                                               | 6       |
| P23-1 | List every sentinel with `grep -rn 'NewRejection' --include='*.go'`                                                                              | 12      |
| P23-2 | Write the template and the three worked messages of the note beside it                                                                           | 12      |
| P23-3 | Rewrite batch 1: `elo`, `glicko`, `glicko2`                                                                                                      | 12      |
| P23-4 | Rewrite batch 2: `trueskill`, `openskill`, `rating`                                                                                              | 12      |
| P23-5 | Rewrite batch 3: the batch models, `whr`, `internal/fit`                                                                                         | 12      |
| P23-6 | The pinned messages of every `errors_test.go` from executed runs                                                                                 | 12      |
| P23-7 | The note for a caller who matches on text in `CHANGELOG.md`                                                                                      | 12      |
| P23-8 | The sentences of `README.md` that quote a message                                                                                                | 6       |
| P23-9 | Lint, tests, purge                                                                                                                               | 10      |
| P24-1 | The documentation rider on `Match.Weights`, as ruled                                                                                             | 12      |
| P24-2 | The recipe of the shared recognizer in `CONTRIBUTING.md`                                                                                         | 12      |
| P24-3 | The invariant test of OpenSkill for a weight of zero                                                                                             | 12      |
| P24-4 | One `Kappa` row from an executed reference run                                                                                                   | 12      |
| P24-5 | `docs/DOMAIN_LANGUAGE.md`; the three purge entries                                                                                               | 12      |
| P24-6 | Lint, tests                                                                                                                                      | 5       |
| P25-1 | Design the function from the last section of its note                                                                                            | 12      |
| P25-2 | Implement the grouping per player                                                                                                                | 12      |
| P25-3 | Tests: equals `RatePeriod` per player; an unknown player                                                                                         | 12      |
| P25-4 | The doc comment, the `Example` and the oracle lines                                                                                              | 12      |
| P25-5 | A fuzz seed and the snippet of `README.md`                                                                                                       | 12      |
| P25-6 | `docs/DOMAIN_LANGUAGE.md`, `CHANGELOG.md`                                                                                                        | 12      |
| P25-7 | Lint, tests, purge                                                                                                                               | 10      |
| P26-1 | Read the constants of `openskill` the note names                                                                                                 | 12      |
| P26-2 | The two `Option` functions in the style of `Mu` and `Kappa`                                                                                      | 12      |
| P26-3 | The zero-value check and the validation of each value                                                                                            | 12      |
| P26-4 | Tests: the golden tables unchanged at the defaults                                                                                               | 12      |
| P26-5 | The doc comments and the oracle lines                                                                                                            | 12      |
| P26-6 | The `Example`, `docs/DOMAIN_LANGUAGE.md`, `CHANGELOG.md`                                                                                         | 12      |
| P26-7 | Lint, tests, purge                                                                                                                               | 10      |
| P27-1 | Read the three preconditions of the note                                                                                                         | 12      |
| P27-2 | Collect the `Example` outputs and the golden tables as the content sources                                                                       | 12      |
| P27-3 | The site home as ruled; an amendment of ADR-0006 if it lives in this repository                                                                  | 12      |
| P27-4 | Scaffold from the fleet template, outside the tree                                                                                               | 12      |
| P27-5 | Generate the first page, the Elo page, from an `Example`                                                                                         | 12      |
| P27-6 | Build it; check every link                                                                                                                       | 12      |
| P27-7 | The site ID and the subdomain in the roadmap                                                                                                     | 12      |
| P27-8 | The row of the next page; the purge entry                                                                                                        | 6       |

## 9. Rules of execution

- A task that touches code ends with `go test ./... -race -count=1 -cover`, `go vet ./...` and `golangci-lint run ./...` green; a task that touches documents ends with `docs-gates run .` and `dprint check` green.
- A changed exported declaration changes its oracle line in the same change; a new package declares its layer.
- Reports are annotated with the writer, never by hand; the spec of `status-items` is `key<TAB>verdict`, two fields.
- Two agents at a time, zai with low reasoning, proposals only; the main session reviews every row against the tree before the writer applies it.
- The auto-commit daemon commits; a session commits only on the owner's order, and a push waits for a green tree.
- A probe, a scratch file or a test of a tool never lives in the tree: it runs from `~/.cache/go-rating/`.
