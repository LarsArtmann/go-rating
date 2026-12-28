# go-rating: status of the second data-model run, checked again in the evening

> **Live remainder:** none open in the tree as of 2026-12-28: every row and every numbered item of sections b, c, e, f and g carries a verdict and the strict check passes. Two rulings its rows point at are still open in `TODO_LIST.md`: T138, the rule for a rejected input at a fit, and T160, the shared home of the dataset errors.

> **Scope.** Written 2026-12-09 at 23:04 CET on the tree of `9e5774e`
> (`git rev-parse --short HEAD` at report time; uncommitted at that minute:
> `TODO_LIST.md` and the 16:14 report, both edited by this session minutes
> earlier). It covers this session only: the resumed run of the data-model
> steps, which worked from 14:03 to 16:45 CET, and its re-verification from
> 22:44 to 23:04, after the owner asked for a status a second time. The
> session did nothing between 16:45 and 22:44. The narrative of the work is in
> `2026-12-09_16-14_data-model-second-run-status.md`; this file restates every
> section with the facts of tonight and names what changed since 16:14. I made
> no commit; the auto-commit daemon made all of them.
>
> **Verified at report time.** Every line was run on 2026-12-09:
>
> - `go test ./... -race -count=1 -cover` at 22:47, on `e13464e`: **exit 0, 16
>   packages `ok`**. The coverage of each package is in section f, item 18.
> - `buildflow -s golangci-lint --build-mode fast` at 22:49: `BuildFlow passed
>   go-rating 1/1 5.4s`, no finding reported.
> - `gofmt -l .` at 22:47: no output.
> - `docs-gates annotate .` at 23:00: **exit 0, `CLEAN`**, 13 files, 238
>   struck items, 0 findings. At 22:50 it had two findings; both are fixed
>   tonight (section a, item 9).
> - `docs-gates freshness . --audit-all` at 22:56: **exit 1, 25 unharvested
>   open items**, 11 in `2026-12-09_12-37_coded-errors-message-rework-status.md`
>   and 14 in `2026-12-09_15-56_coded-errors-rework-manager-run-status.md`; no
>   other report has one.
> - `dprint check` on the six documents edited tonight: exit 0.
> - `git log --oneline 4ef82a1..HEAD`: 68 commits since my last one
>   (`6878688`, 16:45); `git log 4ef82a1..HEAD -- trueskill/match.go
>   trueskill/schedule.go trueskill/trueskill.go`: empty, so the three files of
>   the TrueSkill remodel were not touched by anyone since.
>
> **Not verified here:**
>
> - `nix flake check`, `buildflow` without `-s`, `go mod tidy -diff`, the fuzz
>   targets beyond their seed corpora: not run by this session.
> - The content of the 68 commits of the other sessions. I read their file
>   lists for the paths that carry my work, and nothing else.
> - The two reports of the error session, beyond the count of their unharvested
>   items.
> - `rating/table.go` and `rating/table_teams.go` after the split of another
>   session (T90 is open).
> - Anything after 23:04.

## Snapshot

<!-- check-rows:ledger -->

| Measure                                | 16:14, `4ef82a1`                                 | 23:04, `9e5774e`                                            |
| -------------------------------------- | ------------------------------------------------ | ----------------------------------------------------------- |
| `go test ./... -race -count=1 -cover`  | 16 packages `ok`                                 | 16 packages `ok` (22:47)                                    |
| `golangci-lint` through BuildFlow      | 5 issues, in files of another session            | no finding (22:49)                                          |
| `docs-gates freshness . --audit-all`   | 14 unharvested, none from this session's reports | 25 unharvested, all in the two reports of the error session |
| `docs-gates annotate .`                | not run by me                                    | `CLEAN`, 238 struck items, 0 findings                       |
| Rows of `TODO_LIST.md`                 | T01 to T90 with the gaps                         | 73 rows: T74 is done and gone, T30 is done and gone         |
| Catalog of the data-model review       | 16 rows: 3 closed (M1, M7, M8)                   | the same: 3 closed, 13 open                                 |
| `trueskill`: `match.go`, `schedule.go` | remodelled, tested, linted                       | unchanged since `4ef82a1`                                   |

## What changed since 16:14, as far as I noticed

1. Another session brought the lint back to zero: the five findings of 16:06
   are gone at 22:49. Row T74 is removed tonight, and the line of
   `CHANGELOG.md` that says every package lints to zero is true again.
2. Other sessions changed `trueskill/errors_test.go` (seven commits, 19:40 to
   20:16) and `trueskill/truncate.go` (20:01). The three files of the remodel
   were not touched.
3. The coverage moved with their work: `rating` 95.5 to 96.5, `trueskill` 94.6
   to 95.1, `elo` 92.2 to 95.5, `glicko2` 91.7 to 93.6, `openskill` 92.1 to
   93.0, `bradleyterry` 95.3 to 96.5, `whr` 97.6 to 98.1. Row T88 carries the
   numbers of 22:47 now.
4. The error session wrote a second report (15:56) and worked on its first
   (12:37). Together they hold the 25 items that keep the freshness gate red.
5. Nobody worked on a row of this session: T68 to T71, T73, T75 to T82, T83 to
   T87 and T88 to T90 all exist with their status unchanged.
6. `docs/reviews/` and `docs/adr/0005` do not exist.

## What I forgot, and what I could have done better

1. **I removed T30 without running the freshness gate.** Two harvest items of
   older reports matched only that row (18:05 item 19 and the item 2 of the
   13:58 planning report); the gate reported both tonight as unharvested.
   Both are annotated with their evidence now.
2. **A spacing finding sat in my 02:54 report**: a plural letter glued to the closing backtick of the inline code `checkSkill`. The
   annotate gate reports a letter glued to inline code. Fixed tonight.
3. **The 16:14 report was stale on three facts when the owner asked again**:
   lint, coverage and the gates had all moved by the evening.
4. **The earlier list stands**: lint after the daemon had committed (fixed in
   `4ef82a1`), `sed` instead of the edit tool on table rows, a probe outside
   the repository, a sentence of the 02:54 report that claims rows T68 to T94.
5. **Three questions have been open for twenty-one hours.** They were asked at
   02:54, repeated at 16:14, and the generic go-ahead did not answer them.
   The session worked around them, which is why the three steps that change
   the public API have not started.

## a) FULLY DONE

<!-- check-rows:ledger -->

| #  | What was done                                                                                                                                                                                                                                                                                                     | Evidence                                                                                                                 |
| -- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| a1 | The head is green: `familyError` in `internal/errorcontext` tells a wrapper from an `Error` of go-error-family; the three expectations that pinned the old wording name the new one                                                                                                                               | `f33de5e`, `8007cda`; `go test ./... -race -count=1 -cover`: 16 `ok` at 22:47                                            |
| a2 | The reports of 02:54, 18:05, 22:42 and 13:58 are harvested or annotated: no item of them is unharvested tonight                                                                                                                                                                                                   | `6e8ff3a`, `263ebd6`, `ec80c8b`, `f40ff92`, `6878688` and tonight's edits; `docs-gates freshness . --audit-all` at 22:56 |
| a3 | Four rows the code had overtaken are removed and logged (T02, T09, T10, T13); T30 and T74 are done and gone; T01, T15 and T16 say what is true today; T72 and T73 were added                                                                                                                                      | `263ebd6`, `f7295f1`, `6878688`; the lint of 22:49                                                                       |
| a4 | The standings fix is documented in `CHANGELOG.md`, `docs/DOMAIN_LANGUAGE.md` and `FEATURES.md`                                                                                                                                                                                                                    | `f7295f1`, `7841321`, `263ebd6`                                                                                          |
| a5 | The factor graph of TrueSkill is a tree of types: `match` holds `sides []side` and `between []difference`; a side holds its team-performance node and its members, each member its prior, its two nodes and its participation; a difference holds its node, its draw margin and its tie flag                      | `8a39d8a`, `4ef82a1`; every golden value of the package passes at 22:47; untouched by anyone since                       |
| a6 | TrueSkill validates every prior once: the second pass inside the graph builder is gone                                                                                                                                                                                                                            | `8a39d8a`                                                                                                                |
| a7 | The lint of the TrueSkill files is clean                                                                                                                                                                                                                                                                          | `4ef82a1`; the lint of 22:49 reports no finding                                                                          |
| a8 | Both docs gates were run and what they reported in my files is fixed: the two orphaned harvest items are annotated with their evidence, the spacing finding is gone, and a verdict of the first plan cites the three decision records by their file names instead of a path that does not exist (`docs/adr/0001`) | `docs-gates annotate .` at 23:00: `CLEAN`; `bd47666` and the working tree at 23:04                                       |
| a9 | This report's own items are harvested: every bounded item has its row in `TODO_LIST.md`, the two decisions are in `ROADMAP.md`, Open questions                                                                                                                                                                    | section f names the row of each item                                                                                     |

## b) PARTIALLY DONE

| #      | What works now                                                                                                                                                                                                      | What is missing                                                                                                               | Blocker                                    | Effort |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------ | ------ |
| ~~b1~~ | ~~The data-model catalog: 3 of 16 rows closed~~ done — every row of the catalog is closed, ADR 0005 records the contract and the 02:54 report is archived                                                           | ~~13 rows open; the three that change the public API are rows T77, T78 and T79~~                                              | ~~the answer to question 1~~               | ~~M~~  |
| ~~b2~~ | ~~The docs gates: every report except the two of the error session is harvested, and `annotate` is clean~~ done — both reports of the error session are strict-complete and the battery is FRESH (2026-12-28)       | ~~`docs-gates freshness . --audit-all` exits 1 with 25 items in `2026-12-09_12-37_...` (11) and `2026-12-09_15-56_...` (14)~~ | ~~the error session owns the two reports~~ | ~~S~~  |
| ~~b3~~ | ~~The zero value of a system: known and reproduced (`trueskill.TrueSkill{}` returns numbers)~~ done — ruled and built: the five online systems reject their zero value with the package ErrInvalidOption (ADR 0005) | ~~the rule and the guard in the five online systems (T80)~~                                                                   | ~~the answer to question 2~~               | ~~S~~  |
| ~~b4~~ | ~~The TrueSkill remodel is committed, tested and linted~~ done — the policy row T43 is closed and CHANGELOG.md carries the lines of the internal changes                                                            | ~~its `CHANGELOG.md` line, once the policy for internal changes is decided (T43)~~                                            | ~~none~~                                   | ~~S~~  |
| ~~b5~~ | ~~`mathx.Finite`: the sites are listed in T69~~ done — mathx.Finite replaced the hand-spelled checks of fourteen test files (the purge of T156)                                                                     | ~~the replacement; the count must be taken again because other sessions edited two of the five files~~                        | ~~none~~                                   | ~~S~~  |

## c) NOT STARTED

No row of this session was worked on by anyone. In the order of section f:

1. ~~Games of a rating period as pairs (T77, closes T31).~~ done at `82d0e1e`, `f743e5c`
2. ~~One sentinel for an unusable skill value (T78).~~ done at `ee5fba6`, `6002278`
3. ~~Datasets that reject a self-comparison when it is added (T79).~~ done at `d20e625`
4. ~~The guard of the zero value in the five online systems (T80).~~ done — the five online systems reject their zero value with the package ErrInvalidOption
5. ~~One `side` type for OpenSkill (T81, decides T48).~~ done — one side type in OpenSkill; squad and team are gone
6. ~~One first-seen roster for the four datasets (T82).~~ done — the first-seen roster lives in internal/fit and is shared by the four datasets
7. ~~ADR 0005 (T76).~~ done — answered by the delegation of the owner on 2026-12-26; ADR 0005 is written
8. ~~The docs of the signature changes (T86).~~ done — README.md, CONTRIBUTING.md and the glossary follow the signatures
9. ~~The HTML review under `docs/reviews/` (T87).~~ done — docs/reviews/2026-12-15_data-model-review.html
10. ~~`elo.Duel` through `duel.CheckOutcomes` (T70).~~ done at `ca1c4dc`
11. ~~`mathx.Finite` at the hand-written sites (T69).~~ done — mathx.Finite at the hand-written sites (the purge of T156)
12. ~~`json` tags on `whr.Skill` and `davidson.Result` (T68).~~ done — whr.Skill and davidson.Result carry lower-case json tags
13. ~~One round-robin expected-score average (T84).~~ done at `d4ccabc`
14. ~~A type for the transformed Glicko-2 scale (T83).~~ done at `f743e5c`
15. ~~A `TeamSystem` to `System` adapter (T85).~~ done — rating.RateSingles is that adapter; trueskill.Rate and openskill.Rate are it
16. ~~The refresh of the coverage table of `FEATURES.md` (T88).~~ done — the coverage table of FEATURES.md is refreshed and was re-measured on 2026-12-28, every number equal
17. ~~The BuildFlow notes upstream (T89).~~ done — the notes were filed upstream after a source-level check (the purge of T89)
18. ~~The index of `docs/status/` (T71).~~ done at `dfe2425`
19. ~~One run of `nix flake check` (T01).~~ done — nix flake check passed on a committed tree on 2026-12-15 (CHANGELOG.md)

## d) TOTALLY FUCKED UP

1. **Thirteen of sixteen catalog rows are open, and the three that matter most
   have waited for an answer since 02:54.** A game of a rating period is
   still two parallel slices, an unusable skill still has two error
   identities, and two datasets still record a self-comparison and reject it
   later. Severity: this is the owner's actual question, unanswered in code.
   Root cause: the questions of section g were never answered, and a generic
   go-ahead is not a yes to a public API change. Mitigation: none; the first
   step after a yes takes an afternoon.
2. **`docs-gates freshness` is red: 25 unharvested items**, all in the two
   reports of the error session. Severity: every BuildFlow run that includes
   the docs gates is red. Mitigation: none from this session; the reports
   belong to a session that is running.
3. **`trueskill.TrueSkill{}` still rates and returns numbers**, and
   `openskill.OpenSkill{}` still holds a nil model. A caller who forgets `New`
   gets a result, not a rejection. Mitigation: none; T80 and question 2.
4. **The deliverable of the review is still missing.** No HTML review exists
   (`docs/reviews/` does not exist) and no ADR 0005. The catalog lives in two
   status reports.
5. **Resolved today, listed so that nobody hunts for it:** the tree that did
   not build from 15:40 to about 15:49 (a split of `rating/table.go` by
   another session; nothing broken was committed); the five lint findings of
   the first TrueSkill version (fixed in `4ef82a1`); the five findings of
   another session (gone at 22:49); the `CHANGELOG.md` line that was false
   from about 15:30 to the evening (true again); the two harvest items my
   removal of T30 orphaned (annotated tonight); the spacing finding
   (fixed tonight); the broken path in a verdict of the first plan (fixed
   tonight).
6. **`rating/table.go` was split by another session and I have not read the
   result.** The standings test passes in both full runs, which is all I know
   (T90).

## e) WHAT WE SHOULD IMPROVE

| #       | Improve                                                                                                                                                                                                                                                              | Why                                                                                                                                   |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| ~~e1~~  | ~~Answer the three questions of section g before any more data-model work~~ done — answered 2026-12-26 by the delegation of the owner; ADR 0005 is written                                                                                                           | ~~three steps have waited since 02:54; everything else is small next to them (d1)~~                                                   |
| ~~e2~~  | ~~Run `docs-gates freshness . --audit-all` before a row of `TODO_LIST.md` is removed, and list the row IDs after a harvest~~ done — the rule stands in AGENTS.md: a report item is struck in place before its TODO row is removed, then the battery runs             | ~~older reports pass the gate through token coincidence with rows they never named; deleting one orphans them (tonight's two items)~~ |
| ~~e3~~  | ~~Run `docs-gates annotate .` too: it is the gate that sees a broken verdict and a spacing finding~~ done — BuildFlow runs the whole docs-gates battery and its rules stand in AGENTS.md                                                                             | ~~both sat for hours in files this session wrote; one run of 30 ms each~~                                                             |
| ~~e4~~  | ~~Lint and test inside every batch, before the daemon commits~~ done — the rule stands in AGENTS.md: the tree builds between edits, and lint runs inside the batch                                                                                                   | ~~five findings of mine were committed at 15:37; fixed at 16:10~~                                                                     |
| ~~e5~~  | ~~One session per package, in writing (T34, T72)~~ done — ruled 2026-12-26: a claim per package and one session per document, in AGENTS.md (the purge of T34)                                                                                                        | ~~`rating/table.go` was split ninety seconds after a clean `git status` (16:14 report, d1)~~                                          |
| ~~e6~~  | ~~A status report re-verifies first and never reuses a number of the same day: lint, coverage and gates moved within six hours~~ done — the rule stands in AGENTS.md: a report or a message states a number it measured on the tree it describes                     | ~~the 16:14 report was stale on three facts at 22:44~~                                                                                |
| ~~e7~~  | ~~Keep probes inside the repository and use the edit tool for table rows~~ done — ruled: a probe never lives in the tree, and a report row is changed only with the docs-health writer, never by hand (AGENTS.md)                                                    | ~~a `go run` outside took 8 minutes; `sed -i` bypasses the read-before-edit guard~~                                                   |
| ~~e8~~  | ~~A rule for rejected input and a rule for the zero value of a system, written into one decision record (ADR 0005)~~ done — ADR 0005 holds both rules, rejections at the boundary and the rejected zero value                                                        | ~~M2, M4, M8 and M15 are four symptoms of two missing rules~~                                                                         |
| ~~e9~~  | ~~The BuildFlow notes upstream: a state DB of 1.28 GB, the `unknown flag: --format` line of its lint step, `SQLITE_BUSY` under load~~ done — the notes were filed upstream after a source-level check (the purge of T89); the state database is purged after 90 days | ~~the tool reports its own errors on every run and still passes (T89)~~                                                               |
| ~~e10~~ | ~~The editor's diagnostics are stale; the command line is the fact~~ **NOT-DO — the diagnostics of the editor are the editor configuration of the owner, not this repository; golangci-lint run ./... is the ground truth (AGENTS.md).**                             | ~~unchanged since the 02:54 report~~                                                                                                  |

## f) Next things (31, in execution order)

Impact: Critical, High, Medium, Low. Effort: S under 30 minutes, M 30 minutes
to 2 hours, L over 2 hours. Every bounded item has its row in `TODO_LIST.md`;
the three decisions are section g and `ROADMAP.md`, Open questions.

| #                                  | Task                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Impact     | Effort  | Kind         | Row               |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ------- | ------------ | ----------------- |
| ~~1~~                              | ~~Answer the three questions of section g; write ADR 0005 from the answers~~ done — answered by the delegation of the owner on 2026-12-26; ADR 0005 is written                                                                                                                                                                                                                                                                                                                                                | ~~High~~   | ~~S~~   | ~~Decision~~ | ~~T76 (BLOCKED)~~ |
| ~~2~~ done at `82d0e1e`, `f743e5c` | ~~Games of a rating period as pairs: `glicko.Game`, `glicko2.Game`, `RatePeriod(player, games ...Game)`, `duel.CheckPeriod`, `duel.Idle`; brings `glicko2.RatePeriod` under 30 lines (closes T31)~~                                                                                                                                                                                                                                                                                                           | ~~High~~   | ~~M~~   | ~~Quality~~  | ~~T77 (BLOCKED)~~ |
| ~~3~~ done at `ee5fba6`, `6002278` | ~~One sentinel for an unusable skill value, replacing `rating.ErrNonFiniteSkill`~~                                                                                                                                                                                                                                                                                                                                                                                                                            | ~~High~~   | ~~M~~   | ~~Quality~~  | ~~T78 (BLOCKED)~~ |
| ~~4~~                              | ~~`bradleyterry.Dataset.Add` and `davidson.Dataset.Add`/`AddTie` reject a self-comparison when it is added; the `broken` flag goes~~ done at `d20e625`                                                                                                                                                                                                                                                                                                                                                        | ~~High~~   | ~~M~~   | ~~Quality~~  | ~~T79 (BLOCKED)~~ |
| ~~5~~                              | ~~The zero value of a system answers with the package's `ErrInvalidOption` and a message that names `New`~~ done — the five online systems reject their zero value with the package ErrInvalidOption                                                                                                                                                                                                                                                                                                          | ~~Medium~~ | ~~S~~   | ~~Bug~~      | ~~T80~~           |
| ~~6~~                              | ~~OpenSkill: one `side` type replaces `squad` and `team` (decides T48)~~ done — one side type in OpenSkill; squad and team are gone                                                                                                                                                                                                                                                                                                                                                                           | ~~Medium~~ | ~~M~~   | ~~Quality~~  | ~~T81~~           |
| ~~7~~                              | ~~One first-seen roster in `internal/fit`, used by the four datasets~~ done — internal/fit.Roster is the first-seen list of the four datasets                                                                                                                                                                                                                                                                                                                                                                 | ~~Medium~~ | ~~M~~   | ~~Quality~~  | ~~T82~~           |
| ~~8~~                              | ~~`README.md`, `CONTRIBUTING.md` and `docs/DOMAIN_LANGUAGE.md` follow the signature changes of items 2, 3 and 4~~ done — README.md, CONTRIBUTING.md and the glossary follow the signatures                                                                                                                                                                                                                                                                                                                    | ~~Medium~~ | ~~M~~   | ~~Docs~~     | ~~T86 (BLOCKED)~~ |
| ~~9~~                              | ~~The HTML review under `docs/reviews/`, with the catalog and the before and after of each change~~ done — docs/reviews/2026-12-15_data-model-review.html                                                                                                                                                                                                                                                                                                                                                     | ~~Medium~~ | ~~M~~   | ~~Docs~~     | ~~T87~~           |
| ~~10~~                             | ~~The error session harvests its two reports: 25 items keep `docs-gates freshness` red~~ done — both reports of the error session are strict-complete and the battery is FRESH (2026-12-28)                                                                                                                                                                                                                                                                                                                   | ~~High~~   | ~~S~~   | ~~Docs~~     | ~~none~~          |
| ~~11~~                             | ~~Re-measure the lint before the tag, or drop the line "Every package lints to zero findings" from `CHANGELOG.md`~~ done — measured before the tag: 0 issues. on 2026-12-19 and on 2026-12-23 (CHANGELOG.md, FEATURES.md)                                                                                                                                                                                                                                                                                     | ~~Medium~~ | ~~S~~   | ~~Docs~~     | ~~T75~~           |
| ~~12~~ done at `ca1c4dc`           | ~~`elo.Duel` through `duel.CheckOutcomes`~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | ~~Low~~    | ~~S~~   | ~~Cleanup~~  | ~~T70~~           |
| ~~13~~                             | ~~`mathx.Finite` at the hand-written sites, after the count is taken again~~ done — mathx.Finite at the hand-written sites (the purge of T156)                                                                                                                                                                                                                                                                                                                                                                | ~~Low~~    | ~~S~~   | ~~Cleanup~~  | ~~T69~~           |
| ~~14~~                             | ~~`json` tags on `whr.Skill` and `davidson.Result`~~ done — whr.Skill and davidson.Result carry lower-case json tags                                                                                                                                                                                                                                                                                                                                                                                          | ~~Low~~    | ~~S~~   | ~~Quality~~  | ~~T68~~           |
| ~~15~~ done at `d4ccabc`           | ~~One round-robin expected-score average in `internal/duel`~~                                                                                                                                                                                                                                                                                                                                                                                                                                                 | ~~Low~~    | ~~S~~   | ~~Quality~~  | ~~T84~~           |
| ~~16~~ done at `f743e5c`           | ~~A type for the transformed Glicko-2 scale~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | ~~Low~~    | ~~M~~   | ~~Quality~~  | ~~T83~~           |
| ~~17~~                             | ~~A `TeamSystem` to `System` adapter for one-member teams~~ done — rating.RateSingles is that adapter; trueskill.Rate and openskill.Rate are it                                                                                                                                                                                                                                                                                                                                                               | ~~Low~~    | ~~S~~   | ~~Cleanup~~  | ~~T85~~           |
| ~~18~~                             | ~~Refresh the coverage table of `FEATURES.md` with the numbers of 22:47: `bradleyterry` 96.5, `davidson` 97.6, `elo` 95.5, `glicko` 93.9, `glicko2` 93.6, `internal/duel` 100.0, `internal/errcontract` 90.7, `internal/errorcontext` 100.0, `internal/fit` 98.2, `internal/mathx` 100.0, `openskill` 93.0, `plackettluce` 96.7, `rating` 96.5, `ratingtest` 86.6, `trueskill` 95.1, `whr` 98.1~~ done — the coverage table of FEATURES.md is refreshed and was re-measured on 2026-12-28, every number equal | ~~Low~~    | ~~S~~   | ~~Docs~~     | ~~T88~~           |
| ~~19~~                             | ~~Read `rating/table.go` and `rating/table_teams.go` after the split of another session~~ done at `c4cb315`                                                                                                                                                                                                                                                                                                                                                                                                   | ~~Low~~    | ~~S~~   | ~~Quality~~  | ~~T90~~           |
| ~~20~~                             | ~~BuildFlow notes upstream, each after a source-level check~~ done — done 2026-12-27: three BuildFlow issues carry the list, `LarsArtmann/BuildFlow#141` open for the version probe, `#131` open for the cache key of `nix-flake-check` with a new comment, `#152` new for the never-purged `file_hash_memo` table; the state database itself is purged after 90 days and needs no purge (CHANGELOG.md, the purge of T89)                                                                                     | ~~Low~~    | ~~S~~   | ~~Tooling~~  | ~~T89~~           |
| ~~21~~                             | ~~Run `nix flake check --no-write-lock-file` once on a committed tree~~ done — nix flake check passed on a committed tree on 2026-12-15 (CHANGELOG.md)                                                                                                                                                                                                                                                                                                                                                        | ~~High~~   | ~~30m~~ | ~~Quality~~  | ~~T01~~           |
| ~~22~~                             | ~~The lessons of the second execution run into `AGENTS.md`~~ done — the lessons stand in the gotchas of AGENTS.md                                                                                                                                                                                                                                                                                                                                                                                             | ~~Medium~~ | ~~S~~   | ~~Docs~~     | ~~T73~~           |
| ~~23~~                             | ~~Direct tests for `InputRanks` and `RankOrder`~~ done — InputRanks and RankOrder live in internal/matchranks with their own tests                                                                                                                                                                                                                                                                                                                                                                            | ~~Medium~~ | ~~S~~   | ~~Quality~~  | ~~T38~~           |
| ~~24~~                             | ~~Fuzz the four targets for a few minutes each, after items 2, 3 and 6~~ done — the CI fuzz job runs nine targets for 45 seconds each on every push                                                                                                                                                                                                                                                                                                                                                           | ~~Medium~~ | ~~S~~   | ~~Quality~~  | ~~T42~~           |
| ~~25~~                             | ~~A rule for `CHANGELOG.md` lines of internal changes, then T43~~ done — the row T43 left TODO_LIST.md on 2026-12-19 with its Changed entry for the shared helpers (6d21aa5)                                                                                                                                                                                                                                                                                                                                  | ~~Low~~    | ~~S~~   | ~~Docs~~     | ~~T43~~           |
| ~~26~~                             | ~~A decision record on what lives under `internal/`, numbered after ADR 0005~~ done — ADR 0006, one module and policed packages                                                                                                                                                                                                                                                                                                                                                                               | ~~Medium~~ | ~~M~~   | ~~Docs~~     | ~~T40~~           |
| ~~27~~                             | ~~An index of `docs/status/`~~ done at `dfe2425`                                                                                                                                                                                                                                                                                                                                                                                                                                                              | ~~Low~~    | ~~S~~   | ~~Docs~~     | ~~T71~~           |
| ~~28~~                             | ~~The `art-dupl` standard, then T32, T36, T37, T49 and T53~~ done — ruled 2026-12-26: art-dupl -t 5 is the quick measure and the BuildFlow step the gate; the harmless clone groups are baselined (the purge of T32)                                                                                                                                                                                                                                                                                          | ~~High~~   | ~~M~~   | ~~Quality~~  | ~~T32 (BLOCKED)~~ |
| ~~29~~                             | ~~The error blocks of the datasets, after item 4~~ done — each dataset declares and pins its own error paths (errors_test.go per package, ADR 0004); the shared home is the ruling row T160                                                                                                                                                                                                                                                                                                                   | ~~Low~~    | ~~S~~   | ~~Quality~~  | ~~T35~~           |
| ~~30~~                             | ~~The remaining bullets of T61: the divisions by a column count and the negative margin of a match with no sides~~ done — CheckMatch rejects a match with fewer than two sides, and comparisonMatrix keeps the column count non-zero (AGENTS.md)                                                                                                                                                                                                                                                              | ~~Medium~~ | ~~S~~   | ~~Bug~~      | ~~T61~~           |
| ~~31~~                             | ~~Benchmarks per system, `elo/bench_test.go` (G16) and `whr/bench_test.go` first~~ done — a bench_test.go in every system package and in internal/errorcontext                                                                                                                                                                                                                                                                                                                                                | ~~Low~~    | ~~L~~   | ~~Feature~~  | ~~T15~~           |

## g) Questions I cannot answer myself

1. ~~**May the public API change for the data model before `v0.1.0`: yes or no?**~~ done — answered: the owner delegated the rulings on 2026-12-26, the three changes are in ADR 0005 and shipped in v0.1.0
   ~~Three steps replace working signatures: `RatePeriod(player, opponents,~~
   ~~outcomes)` becomes `RatePeriod(player, games ...Game)` in `glicko` and~~
   ~~`glicko2`; `Add` and `AddTie` of `bradleyterry` and `davidson` return an~~
   ~~error; `rating.ErrNonFiniteSkill` becomes one sentinel for every unusable~~
   ~~skill value, with a new code. No tag and no remote exist. Tried: the~~
   ~~question stood in the 02:54 and the 16:14 report; ADR 0001 and ADR 0004 do~~
   ~~not cover it. My recommendation: yes to all three, recorded in ADR 0005.~~
   ~~Until you answer I change no public signature.~~
2. ~~**What answers a system that was never built: a rejection or a documented~~ done — ruled: reject, the five online systems reject their zero value with the package ErrInvalidOption
   ~~panic?** `trueskill.TrueSkill{}` rates and returns numbers;~~
   ~~`openskill.OpenSkill{}` holds a nil model. The zero value is the one~~
   ~~invalid state the type system cannot forbid. Tried: reproduced with a~~
   ~~scratch program on 2026-12-08; read `RateTeams`, which never looks at the~~
   ~~settings. My recommendation: the five online systems reject their zero~~
   ~~value with the package's `ErrInvalidOption` and a message that names `New`~~
   ~~or `Default`.~~
3. ~~**Which packages may this session edit while the others run?** Today the~~ done — ruled 2026-12-26: a claim per package and one session per document, in AGENTS.md
   ~~tree did not build for at least four minutes while another session split~~
   ~~`rating/table.go`, and two other sessions work in `rating`, `openskill`,~~
   ~~`whr`, `internal/errorcontext` and the datasets. I cannot see their plans.~~
   ~~Until you answer I stay out of those packages and work in `trueskill`,~~
   ~~`glicko`, `glicko2`, `elo` and `internal/duel`, with lint and test inside~~
   ~~every batch. Is that the split you want, and do you want it written into~~
   ~~`AGENTS.md` (T34, T72)?~~
