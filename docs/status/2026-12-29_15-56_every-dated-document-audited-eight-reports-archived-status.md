# Status: every dated document audited, eight reports archived, the seventh decision record written

**Scope line.** This report was written 2026-12-29 at 15:56 CET, the time of the `date` run of the order, and finished about 16:40; it describes `18686e7`, the commit of 13:40. VERIFIED here, with commands run at report time (15:57 to 16:20) and their output kept under `~/.cache/go-rating/docs-health-2026-12-28/gates-report-time.txt`: `git rev-parse --short HEAD` printed `18686e7`; `go test ./... -race -count=1 -cover` printed 18 `ok` and 0 `FAIL`; `go vet ./...` exited 0; `GOWORK=off go build ./...` and `go mod tidy -diff` printed nothing; `erraudit lint ./... --max` exited 0; `golangci-lint run ./...` printed `0 issues.`; `gitleaks git . --redact` printed `no leaks found`; `docs-gates run .` printed PASS for all ten gates; `dprint check` exited 0; `gh run list --limit 2` showed two runs `success` on the last two pushes; `git rev-list --count origin/master..HEAD` printed 5. The counts of this report were read from the tree at 15:58: 5 live reports and 19 archived, 33 open rows of `TODO_LIST.md`, 62 commits of the auto-commit daemon since `c8564a0` (2026-12-28 13:39).

NOT verified here: `nix flake check` and the full BuildFlow gate ran in no part of this session (the last runs on record are those of the release gate of 2026-12-27); the `[0.1.0]` entry of `CHANGELOG.md` was not compared with the log of the tag; the four HTML documents under `docs/reviews/` and `docs/modularization/` were read once each and amended, not checked claim by claim; the five live reports of 2026-12-22 to 2026-12-28 were not read item by item; no external URL and no commit of another repository was fetched. The first half of this session rests on its compaction summary, not on a re-read.

This report covers one session: the docs-health audit ordered on 2026-12-28 over every dated document of the repository, from its first commit at 13:39 to its last edit at about 00:30 on 2026-12-29. The session was compacted once and interrupted for length three times; every later message was an order to continue.

## Time facts

<!-- check-rows:ledger -->

| Event                                    | CET                | UTC                | Singapore          |
| ---------------------------------------- | ------------------ | ------------------ | ------------------ |
| First commit of this session's work      | 2026-12-28 13:39   | 2026-12-28 12:39   | 2026-12-28 19:39   |
| Last edit of the audit                   | 2026-12-29 00:30   | 2026-12-28 23:30   | 2026-12-29 07:30   |
| Report ordered, `date` run               | 2026-12-29 15:56   | 2026-12-29 14:56   | 2026-12-29 22:56   |
| Report finished                          | 2026-12-29 16:40   | 2026-12-29 15:40   | 2026-12-29 23:40   |

## Verified state of the tree

<!-- check-rows:ledger -->

| Check                                   | Result                                                |
| --------------------------------------- | ----------------------------------------------------- |
| `git rev-parse --short HEAD`            | `18686e7`, 2026-12-29 13:40                           |
| `git status --short`                    | 11 entries, the last archive step, listed in (b)      |
| `go test ./... -race -count=1 -cover`   | 18 `ok`, 0 `FAIL`                                     |
| `go vet ./...`                          | exit 0                                                |
| `GOWORK=off go build ./...`             | no output                                             |
| `go mod tidy -diff`                     | no output                                             |
| `erraudit lint ./... --max`             | exit 0                                                |
| `golangci-lint run ./...`               | `0 issues.`                                           |
| `gitleaks git . --redact`               | `no leaks found`                                      |
| `docs-gates run .`                      | PASS, all ten gates                                   |
| `dprint check`                          | exit 0                                                |
| `git rev-list --count origin/master..HEAD` | 5                                                  |

## What this session did

1. **Audited the seven living documents claim by claim** and corrected them: `CHANGELOG.md` (16 bare purge entries filled, 10 entries moved out of `[0.1.0]`, nine rows that left `TODO_LIST.md` without an entry traced in one line, `a5e2c4c`), `FEATURES.md` (the fuzz row, the baseline count, the note on the self-review, measured benchmark numbers, two missing rows), `ROADMAP.md` (`2fb7cc4`), `AGENTS.md` (five rules, `dcb7c29`), `docs/DOMAIN_LANGUAGE.md` (every path and identifier checked, the term `Message table` added, `ffff957`), `TODO_LIST.md` (T126, T149, T161 and T164 closed, T167 added).
2. **Wrote the seventh decision record**, `docs/adr/0007-the-questions-of-the-roadmap-decided-under-the-delegation.md`: the seventeen questions that stood under Open questions of `ROADMAP.md` are decided there and the roadmap holds two (`a3a194c`).
3. **Annotated and archived eight status reports** with about 280 verdicts: the four of 2026-12-09 (12:37, 15:56, 16:14 and 23:04), the two of 2026-12-11 (01:15 and 04:31, `1ac6027`) and the two of 2026-12-15 (07:45 and 08:28, still uncommitted at report time). Five reports are live, nineteen archived.
4. **Repointed twenty references** to reports that had moved into `docs/status/archived/`: in `CHANGELOG.md`, `TODO_LIST.md`, ADR-0005, four plans and two archived reports.
5. **Amended the records the code had overtaken**, each with a dated note: ADR-0002 (nine fuzz targets, not four), ADR-0003 (benchmarks exist since 2026-12-23), ADR-0005 (two "Stays open" bullets closed, one broken link), the data-model review and the brutal self-review (`0459124`), and the coverage comment of `CONTRIBUTING.md` (`99b57a6`).
6. **Reconciled the manifest**: ten live remainders that named closed rows as their owners carry a dated amendment (`0f86b1e`).
7. **Fixed two defects in tests** that the audit found: the error message test of `openskill` built a skill with `Sigma: 25 / 3`, an integer division that made the sigma 8 (`035c68e`), and `TestNoConvergence` of `internal/fit` now asserts its closing clause (`8e4bcda`).
8. **Struck twelve items that resurfaced** when living lines moved: in the live reports of 2026-12-28, 2026-12-27, 2026-12-24 and 2026-12-11, and in three archived ones.

## Brutal self-review of this session

**What I forgot.** I ran the writer's `status-items` with a grammar I had not read: three fields where it takes two. It struck the header of a coverage table with a verdict that `printf` had mangled (`0x0p+0` stood where `and` belonged) and wrote six raw verdicts into bullets; the auto-commit daemon committed that state as `00c6e60`, and it stood in history for 47 minutes until `008a578`. I forgot that a shell `printf` reads `%` as a format. I wrote the annotation brief for the agents with a pointer to a section of `ROADMAP.md` and moved that section to ADR-0007 while four agents were reading it; one of them noticed and cited the record. I did not run `nix flake check` or the full BuildFlow gate in the whole session and wrote "every gate is green" anyway, with the two named in a later paragraph only. I never looked at how the daemon commits a moved file.

**What I could have done better.** I patched my scripts with one-line `sed` and Python replacements and broke three of them before I rewrote each one whole; a script that is idempotent from its first version would have saved an hour. I ran the full race suite five times where twice would do. I let a grouped score stand in the health report without its raw count: ten Medium and ten Low findings compute to 2.25... no such arithmetic was shown, and the reader could not tell that the grouping moved the number from 2.5 to 5.25. I annotated the two reports of 2026-12-11 and the two of 2026-12-15 in four different ways because each had a different layout, and only the last went through one clean path.

**What I can still improve.** The size of `AGENTS.md`, a gate for paths into the archive, one archive command, and the five live reports: (e) and (f) below.

## a) FULLY DONE

| #  | Item                                                                                                                                                                                                | Evidence                                                                 |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| 1  | `CHANGELOG.md` repaired: 16 bare purge entries filled from the struck rows and the history, 10 entries moved from `[0.1.0]` to `[Unreleased]`, nine unlogged rows traced in one line                 | `a5e2c4c`; `CHANGELOG.md`, `[Unreleased]`                                |
| 2  | `FEATURES.md` current: the fuzz row names nine targets and 45 seconds per push, the baseline nine rules, the benchmarks measured, two Documentation rows added                                        | `FEATURES.md`, the tables Core contract, Verification and Documentation  |
| 3  | `ROADMAP.md` holds two open questions, its themes and its non-goals: 7 KB                                                                                                                           | `2fb7cc4`; `wc -c ROADMAP.md` 7186                                      |
| 4  | ADR-0007 written and linked from the roadmap, ADR-0005, the manifest and `FEATURES.md`                                                                                                              | `a3a194c`                                                                |
| 5  | `AGENTS.md` carries five new rules and three corrected gotchas                                                                                                                                      | `dcb7c29`                                                                |
| 6  | `docs/DOMAIN_LANGUAGE.md` re-verified and enlarged by the term `Message table`                                                                                                                      | `ffff957`; the sentence of 2026-12-28 in its header                      |
| 7  | Eight reports annotated and archived with about 280 verdicts, every one reviewed against the tree before the writer applied it                                                                       | `docs/status/archived/MANIFEST.md`, 19 rows; `1ac6027` for two of them   |
| 8  | Twenty references to moved reports repointed                                                                                                                                                       | `repoint_archived_paths.py.sh`, three runs under the cache directory      |
| 9  | ADR-0002, ADR-0003 and ADR-0005 amended with dated notes; the broken link of ADR-0005 repointed                                                                                                     | `docs/adr/`                                                              |
| 10 | The two HTML reviews carry an amendment of 2026-12-28                                                                                                                                              | `0459124`                                                                |
| 11 | The manifest's ten stale remainders amended; `docs/status/README.md` counts 5 live and 19 archived                                                                                                  | `0f86b1e`; `docs/status/README.md`                                       |
| 12 | The sigma literal of the OpenSkill error test and the clause of `TestNoConvergence`                                                                                                                 | `035c68e`, `8e4bcda`; `golangci-lint run ./...` `0 issues.`              |
| 13 | `CONTRIBUTING.md` names no coverage target it cannot keep                                                                                                                                           | `99b57a6`                                                                |
| 14 | The gate chain green at report time                                                                                                                                                                | the table above                                                         |

## b) PARTIALLY DONE

| #  | Item                                                        | What works                                                                                                                      | What remains open                                                                                                     | Owner      |
| -- | ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | ---------- |
| 1  | The status reports                                          | Eight archived, all strict-complete and bare-clean; five live                                                                    | About 310 open rows in the five live reports of 2026-12-22 to 2026-12-28; the cadence gate fails by age around 2027-01-12 | T168       |
| 2  | `AGENTS.md`                                                 | Every rule the audit found missing is in                                                                                        | 33 KB against the 30 KB flag; the dated incident narratives want a home (T174)                                       | T174       |
| 3  | The HTML snapshots                                          | Two amendments; every path they cite into `docs/status/` resolves                                                               | Not one claim of the four documents was checked against the code line by line (T172)                                 | T172       |
| 4  | The plans                                                   | Sixteen moved paths and four changelog anchors corrected                                                                        | Two plans name a decision record by a file name it never had (T173)                                                    | T173       |
| 5  | The archive of the two reports of 2026-12-15                | Banners, manifest rows, counts, the repoint and the battery are done and green                                                   | 11 entries uncommitted at report time: the daemon commits a move late and as two commits ((d), item 4)               | the daemon |
| 6  | The health report of the audit                              | Scores, findings and residuals printed in the session                                                                           | Its as-found accuracy of 5.25 rests on grouped findings; the raw count is ten Medium and ten Low, which computes to 2.5 | none       |

## c) NOT STARTED

| #  | Item                                                                                                   | Why not                                                                                          | Owner  |
| -- | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------ |
| 1  | `nix flake check` and the full BuildFlow gate on the tree of this audit, and `[0.1.0]` against its log | Not run in the session; the host toolchain reports a vulnerability the flake's toolchain has not | T169   |
| 2  | The five live reports, item by item                                                                    | The session ran out of length after the eight older ones                                          | T168   |
| 3  | A gate for paths from `docs/adr/` and `docs/planning/` into `docs/status/`                              | Found on 2026-12-28; no gate exists                                                              | T170   |
| 4  | One command that archives a report                                                                     | Three hand-written variants did the steps instead                                                | T171   |
| 5  | The four HTML documents, claim by claim                                                                | Read once each                                                                                   | T172   |
| 6  | A push                                                                                                 | Never the order of this session; 5 commits waited at report time on a green tree                  | pusher |
| 7  | The rulings and reviews of the owner: T03, T19, T106, T136 to T141, T144, T147, T148, T151 to T154, T157 to T160 | Blocked on the owner                                                                              | owner  |

## d) TOTALLY FUCKED UP

| #  | What is broken or was broken                                                  | Severity                                             | Root cause                                                                                                         | State                                     |
| -- | ----------------------------------------------------------------------------- | ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ | ----------------------------------------- |
| 1  | A test defended a wrong value: `Sigma: 25 / 3` made the sigma 8 and the pinned message said so | Low: test only, no user reached it                   | An untyped-constant division; the report of 2026-12-11 named it and its item was never struck     | Fixed at `035c68e`                        |
| 2  | The purge tool of docs-gates drops the verdict of a row and files its line under the last release | Medium: the changelog lied in 26 lines within one day | The tool carries only the struck task text; the entries are written back by hand each time         | Repaired; filed, T162                     |
| 3  | I mangled a report with a tool I had not read, and the daemon committed it    | Medium: a table header destroyed in history          | `status-items` takes `key<TAB>verdict`; I gave it three fields, and `printf` ate an `% a`                        | `00c6e60` broken, `008a578` repaired      |
| 4  | A moved report reaches git as two commits twelve hours apart                  | Low: a window in which a commit lacks the report       | The session never commits; `git mv` and unstage leave the deletion and the addition to a file-by-file daemon      | `eb366e8` and `1ac6027`; question g3     |
| 5  | Twenty references to reports broke silently when the reports moved           | Medium: a reader follows a path into nothing           | No gate reads a path from an ADR or a plan into `docs/status/`                                                      | Repointed; the gate is T170               |
| 6  | `AGENTS.md` is 33 KB                                                          | Medium: the context every session loads              | Dated incident narratives joined the rules over three weeks                                                          | T174                                      |
| 7  | The session lost its own first half to a compaction and was cut three times  | Medium: facts before it rest on a summary             | One order covered every dated document at once                                                                      | This report says which claims rest where  |

## e) WHAT WE SHOULD IMPROVE

1. **Read a tool's own test before its first use.** The writer's grammar cost one broken commit and an hour; its test file (`annotate-status-items_test.sh`) shows the line format in its first forty lines.
2. **Write every script idempotent and whole.** Three scripts were patched with one-line replacements and broke; the fourth version of the archive script ran twice without harm.
3. **One archive command** instead of three hand-written variants: banner, manifest, counts, move, repoint, battery (T171).
4. **A gate for paths into `docs/status/`** from the decision records and the plans; today only `docs/DOMAIN_LANGUAGE.md` has a citations gate (T170).
5. **Print the raw count beside a grouped score.** A score that moves 2.75 points by grouping is a judgment, and the reader must see the arithmetic (item b6).
6. **Cut an audit of this size into waves with a written checkpoint after each**, so a compaction loses nothing; this one was cut three times.
7. **Keep the annotation brief in the repository**, as a template beside the writer, not in a cache directory that a wipe removes.
8. **Let the daemon see a rename as one change**: stage the moved pair, or commit the move, once the owner rules (question g3).

## f) Next tasks (35 of the requested up to 50; not padded)

<!-- check-rows:ledger -->

| #   | Task                                                                                                                                 | Impact   | Effort | Category     |
| --- | ------------------------------------------------------------------------------------------------------------------------------------ | -------- | ------ | ------------ |
| 1   | Annotate and archive the five live status reports of 2026-12-22 to 2026-12-28, oldest first (T168) **→ routed to TODO_LIST Medium impact section, the "Annotate and archive the five live status reports, oldest first" row (T168)** | Medium   | M      | Documentation |
| 2   | Run `nix flake check` and the full BuildFlow gate on this tree; compare `[0.1.0]` with the log of the tag (T169) **→ routed to TODO_LIST Medium impact section, the "Run `nix flake check` and the full BuildFlow gate on the tree after the docs-health audit" row (T169)** | Medium   | S      | Quality      |
| 3   | A gate for every path from `docs/adr/` and `docs/planning/` into `docs/status/` (T170) **→ routed to TODO_LIST Medium impact section, the "Check every path from `docs/adr/` and `docs/planning/` into `docs/status/` with a gate" row (T170)** | Medium   | S      | Quality      |
| 4   | One command that archives a status report (T171) **→ routed to TODO_LIST Low impact section, the "Write one command that archives a status report" row (T171)** | Low      | S      | Process      |
| 5   | Verify the four HTML snapshots claim by claim (T172) **→ routed to TODO_LIST Low impact section, the "Verify the four HTML snapshots claim by claim" row (T172)** | Low      | M      | Documentation |
| 6   | Correct the two plans that name a decision record by a file name it never had (T173) **→ routed to TODO_LIST Low impact section, the "Correct two plans that name a decision record by a file name it never had" row (T173)** | Low      | S      | Documentation |
| 7   | Rule on a diet for `AGENTS.md` (T174) **→ routed to TODO_LIST Medium impact section, the "Rule on a diet for `AGENTS.md`" row (T174)** | Medium   | S      | Process      |
| 8   | Rule on the Go toolchain of the host (T175) **→ routed to TODO_LIST Low impact section, the "Rule on the Go toolchain of the host" row (T175)** | Low      | S      | Process      |
| 9   | File the docs-gates notes of 2026-12-28 after a source-level check at its head (T162) **→ routed to TODO_LIST Low impact section, the "File the docs-gates notes of 2026-12-28 after a source-level check at its head" row (T162)** | High     | S      | Process      |
| 10  | Record the cross-project lessons of 2026-12-28 in the crush-config repository, with the grammar of the writer as a third (T163) **→ routed to TODO_LIST Low impact section, the "Record the two cross-project lessons of 2026-12-28 in the crush-config repository" row (T163)** | Low      | S      | Process      |
| 11  | One manager script that closes a TODO row in one step (T165) **→ routed to TODO_LIST Low impact section, the "Write one manager script that closes a TODO row in one step" row (T165)** | Medium   | S      | Process      |
| 12  | The note to the SKILLS repository: its status-report skill names a script that is not in its checkout (T166) **→ routed to TODO_LIST Low impact section, the "File the note to the SKILLS repository that its status-report skill names" row (T166)** | Low      | S      | Process      |
| 13  | Name the line of a forbidden import in the layer guard (T167) **→ routed to TODO_LIST Low impact section, the "Name the line of a forbidden import in the layer guard" row (T167)** | Low      | S      | Quality      |
| 14  | Clear the two preflight warnings of the BuildFlow gate (T03) **→ routed to TODO_LIST Low impact section, the "Clear the two preflight warnings of the BuildFlow gate" row (T03)** | Medium   | S      | Quality      |
| 15  | The follow-up entry in the backlog of the seeding platform (T19) **→ routed to TODO_LIST Low impact section, the "Follow-up entry in the seeding platform's own backlog" row (T19)** | Low      | S      | Release      |
| 16  | The seeding-name grep at push time (T106) **→ routed to TODO_LIST Low impact section, the "The seeding-name grep at push time" row (T106)** | Critical | S      | Release      |
| 17  | The meaning of `Predictor.ExpectedScore` with more than two sides (T136) **→ routed to TODO_LIST Medium impact section, the "Decide the meaning of `Predictor.ExpectedScore` with more than two sides" row (T136)** | Medium   | M      | Feature      |
| 18  | One shape for the result of a fit (T137) **→ routed to TODO_LIST Medium impact section, the "Rule on one shape for the result of a fit" row (T137)** | Medium   | M      | Feature      |
| 19  | The rejected-input rule: the six bare fit-time error returns (T138) **→ routed to TODO_LIST Low impact section, the "Rule on the rejected-input rule" row (T138)** | Medium   | S      | Quality      |
| 20  | An additive `TrueSkill.PredictWin(teams)` (T139) **→ routed to TODO_LIST Low impact section, the "Rule on an additive" row (T139)** | Medium   | M      | Feature      |
| 21  | Elo rating-rule presets (T140) **→ routed to TODO_LIST Low impact section, the "Rule on Elo rating-rule presets" row (T140)** | Medium   | M      | Feature      |
| 22  | One template for the message of every sentinel error (T141) **→ routed to TODO_LIST Low impact section, the "Rule on one template for the message of every sentinel error" row (T141)** | Medium   | S      | Quality      |
| 23  | The pacing of the subagent waves for notes (T144) **→ routed to TODO_LIST Low impact section, the "Decide the pacing of the subagent waves for notes" row (T144)** | Low      | S      | Process      |
| 24  | The first release as a full release or a pre-release (T147) **→ routed to TODO_LIST Low impact section, the "Mark the first release as a full release or keep it as a pre-release" row (T147)** | High     | S      | Release      |
| 25  | Review the four filings of 2026-12-27 and tick their banners (T148) **→ routed to TODO_LIST Low impact section, the "Review the four filings of 2026-12-27 and tick their banners" row (T148)** | Medium   | S      | Process      |
| 26  | A documentation website (T151) **→ routed to TODO_LIST Low impact section, the "Rule on a documentation website" row (T151)** | Medium   | L      | Documentation |
| 27  | The scores and the balance of OpenSkill (T152) **→ routed to TODO_LIST Low impact section, the "Rule on the scores and the balance of OpenSkill" row (T152)** | Low      | M      | Feature      |
| 28  | TrueSkill 2 (T153) **→ routed to TODO_LIST Low impact section, the "Rule on TrueSkill 2" row (T153)** | Medium   | L      | Feature      |
| 29  | Elo-MMR (T154) **→ routed to TODO_LIST Low impact section, the "Rule on Elo-MMR" row (T154)** | Medium   | L      | Feature      |
| 30  | The Glicko-2 rating-period batching helper (T157) **→ routed to TODO_LIST Low impact section, the "Rule on the Glicko-2 rating-period batching helper" row (T157)** | Low      | M      | Feature      |
| 31  | The draw margin and pairing window of OpenSkill as options (T158) **→ routed to TODO_LIST Low impact section, the "Rule on OpenSkill's draw margin and pairing window as options" row (T158)** | Low      | M      | Feature      |
| 32  | The absolute weights of OpenSkill (T159) **→ routed to TODO_LIST Low impact section, the "Rule on the absolute weights of OpenSkill" row (T159)** | Low      | S      | Feature      |
| 33  | One home for the errors the four datasets share (T160) **→ routed to TODO_LIST Low impact section, the "Rule on one home for the errors the four datasets share" row (T160)** | Low      | S      | Quality      |
| 34  | Print the raw count of findings beside every grouped score of a health report, in the docs-health skill (item e5) **→ routed to ROADMAP.md, the raw idea "The method of the health score"** | Low      | S      | Process      |
| 35  | A template of the annotation brief beside the writer, in the docs-health skill (item e7) **→ routed to ROADMAP.md, the raw idea "An annotation brief in the skill"** | Low      | S      | Process      |

## g) Questions for you

1. **The diet of `AGENTS.md` (T174).** At 33 KB the file is above the 30 KB flag, and most of its weight is dated incident narratives: the BuildFlow result cache, the staged entry of the daemon, the provider fallbacks, the red windows of the CI. May a session move them into one dated document under `docs/` and leave a one-line rule behind for each, or do you want `AGENTS.md` to stay the single file a session loads? I tried: the rules and the pruning of five gotchas (33,135 bytes after it); what leaves the file is your call.
2. **The Go toolchain of the host (T175).** On 2026-12-26 `buildflow` on the host reported GO-2026-7052 because the host has Go 1.27.4 while the flake has 1.27.5; I did not re-measure it. Do you want the host moved to the toolchain of the flake, so that a gate run on the host is clean, or should every session keep running the full gate under `nix develop` only?
3. **The commit of a moved report (item d4).** A session never commits, so after a `git mv` it unstages the pair and the auto-commit daemon commits the deletion and the addition as two commits, on 2026-12-29 twelve hours after the move (`eb366e8` and `1ac6027`); at report time the two reports of 2026-12-15 have waited fifteen hours. May a session commit the move itself in one commit, or leave the rename staged for the daemon, or is the present behaviour what you want?
