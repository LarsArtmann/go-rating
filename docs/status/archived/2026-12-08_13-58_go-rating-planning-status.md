# go-rating: status of the planning session

> **Live remainder:** five rows of section f are still open and each one is routed (2026-12-27: the other 45 rows carry a strike or a verdict, and `check-rows --strict` says complete): row 29, the advisory of the BuildFlow gate, to `TODO_LIST.md` T03; row 30, one review document per algorithm package, to the Open questions of `ROADMAP.md`; row 41, the benchmarks of the batch fits and of the five Weng-Lin models, to T150; row 45, the seeding-name search, to T106; row 47, the five notes in other repositories, to T67.
> 2026-12-28: rows 41 and 47 are closed with T150 and T67; open and routed are rows 29, 30 and 45.

> **Scope.** Written 2026-12-08 13:58 CET. It covers this session's run only: the
> Pareto plan for everything left before a public `v0.1.0`, from the owner's
> instruction of 11:10 (the pasted list of eight steps) through the interrupted
> first run, the resumed run from 12:13, to this report. The audit work before
> 11:10 is in `docs/status/2026-12-07_22-42_go-rating-docs-health-audit-status.md`
> and is repeated here only where its state changed. The commit this report
> describes is `38dc8d0` (`git rev-parse --short HEAD` at report time); the tree
> held no change of this session at that moment, the daemon had committed all of
> it.
>
> **Verified at report time.** Every line below was run on 2026-12-08 between
> 13:26 and 13:52 CET:
>
> - `GOWORK=off go build ./...`, `GOWORK=off go vet ./...`, `GOWORK=off go mod tidy
>   -diff`: exit 0 each (13:26).
> - `erraudit lint ./... --max`: exit 0, no output (13:26). On `8199728` the same
>   command reported about 98 findings; the code manager migrated the six
>   packages between 11:58 and 13:15.
> - `docs-gates run .`: 8 PASS, 2 FAIL (`audit-all`, `annotate`); `docs-gates
>   freshness . --audit-all`: 5 reports replayed, 6 unharvested open items (13:52).
> - `dprint check`: clean on the plan and on `TODO_LIST.md`; red over the
>   repository on two files of other sessions (`.buildflow-baseline.json`, the
>   18:05 report).
> - `mmdc` rendered the plan's mermaid graph: exit 0 (13:06).
> - The plan's counts by regular expression: 27 tasks, 148 fine items (13:43).
> - The file times of every Go file changed today, `git log`, `git status`,
>   `git remote -v` (empty), `git tag` (empty).
> - Outputs are saved under `~/.cache/go-rating/docs-health/`: `gates-1215.txt`,
>   `audit-all-1235.txt`, `erraudit-1325.txt`, `gates-1352.txt`, `graph.svg`, and
>   the two scripts of today under `scripts/`.
>
> **Not verified at report time.**
>
> - `go test`, `golangci-lint`, the seven Nix checks: not re-run after the code
>   manager's migration. The last full runs are those of 11:16 to 11:42 on
>   `8199728` (`~/.cache/go-rating/refs/verify-081114.log`).
> - BuildFlow: not re-run. The last dry run is that of 11:36, exit 69.
> - What the code manager changed, beyond what erraudit and the file times show.
> - The code manager's queue file: the plan lists it as a source; this run did
>   not read it.
> - Whether the deduplication session still runs (quiet since 12:13).
> - Anything after 13:52.

## Snapshot

<!-- check-rows:ledger -->

| Measure                    | At 11:10, when the planning started                                                           | At 13:52, report time                                                                                                                      |
| -------------------------- | --------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| Plan of record             | none; the open items of five reports and 43 backlog rows, each in its own wording             | one plan: 27 tasks, 148 items of at most 12 minutes, a mermaid graph that renders                                                          |
| `TODO_LIST.md`             | 43 rows, eight of them work that is done                                                      | 56 rows: thirteen added with this report (T55 to T67); the eight rows of done work are still in                                            |
| docs-gates                 | 3 red (`freshness`, `audit-all`, `annotate`), 16 unharvested open items                       | 2 red (`audit-all` with 6 unharvested open items, `annotate` with 1 finding); `freshness` green since the dedup session's harvest at 12:12 |
| erraudit `--max`           | about 98 findings in 18 files                                                                 | exit 0, no finding (13:26, the code manager)                                                                                               |
| Build, vet, tidy           | green on `8199728`                                                                            | green at 13:26; red at 12:46 on a mid-edit file of another session                                                                         |
| BuildFlow dry run          | 11:36: exit 69, 6 errors, about 400 warnings and info lines; all seven baseline accepts inert | not re-run; the three erraudit errors went with the migration, the three docs-gates errors did not                                         |
| Zero-dependency statements | 13 places in eight files                                                                      | 13 places in eight files                                                                                                                   |
| Decision records           | three                                                                                         | three; ADR-0004 and ADR-0005 are rows T63 and T40                                                                                          |
| Duplication                | `art-dupl -t 1`: 13 groups; BuildFlow's step: 10 findings; the rule is prose                  | unchanged; the code manager is in `internal/duel` and `internal/fit` since 13:30                                                           |
| Repository                 | no remote, no tag, 90 commits                                                                 | no remote, no tag, 119 commits, 100 of them the daemon's                                                                                   |
| Push                       | not done                                                                                      | not possible: no remote (section b)                                                                                                        |

## What this session was asked, and what it did

1. **The pasted list of 11:10:** read and understand; break down; Pareto shares
   (20% for 80%, 4% for 64%, 1% for 51%, then the rest); a comprehensive plan of
   tasks of 30 to 100 minutes with every TODO, sorted, reported as a table; a fine
   breakdown of at most 12 minutes each, reported as a table; a plan file with a
   mermaid or d2 graph under `docs/planning/`; `git status`, a commit with a very
   detailed message, and a push.
2. **The message of 13:20:** this status report, then wait.

What happened: the first run read five reports, two plans, the backlog and the
roadmap, measured the tree, and wrote the plan at 11:52 (26 tasks, 128 items); its
context ended before the table views were reported. The resumed run (12:13) found
a fifth status report and 24 new backlog rows written by another session, measured
again, rewrote the plan at 13:00 (27 tasks, 148 items), committed it at 13:19,
revised it at 13:45 for the code manager's finished migration, added thirteen
backlog rows from this report, and wrote this report.

## a) Fully done

1. **The plan of record exists**:
   `docs/planning/2026-12-08_11-52_everything-left-for-a-public-verified-v0.1.0.md`
   (641 lines, dprint clean). Section 5 holds 27 tasks with impact, value, effort,
   dependencies and owner; section 7 holds 148 items of at most 12 minutes with
   wave, type and model; section 5.1 maps every backlog row to a task and lists the
   rows that were missing; section 1.2 collects the eight decisions only the owner
   can take, each with a recommendation; section 1.1 lists seventeen backlog items
   that are already done, with evidence.
2. **The mermaid graph renders.** `mmdc` drew it to
   `~/.cache/go-rating/docs-health/graph.svg`, exit 0.
3. **The plan is committed with a detailed message** (13:19). The daemon had
   committed the file twice under its generic message; a soft reset over a range
   that held only that file turned the two into one commit of this session.
4. **The Pareto question is answered for all three shares**, including the honest
   answer that none of the three levers exists, with the numbers that show it
   (plan, section 4).
5. **The fifth status report is part of the plan:** its 45 items, its three owner
   questions, both `art-dupl` counts, and the ruling "Deduplicate it all".
6. **Six false or stale backlog claims are written down as errata** with their
   evidence: the Nix build is not broken (the seven checks built at 11:42), the
   header of `.buildflow.yml` makes no claim about dependencies, CI pins
   golangci-lint `v2.15.0`, the fuzz job exists, `.buildflow.yml` skips nothing,
   and the BuildFlow baseline suppresses nothing (all seven accepts matched no
   finding in the log of 11:36).
7. **The number collision of two decision records is resolved:** ADR-0004 is coded
   errors with first-party dependencies (asked first, on 2026-12-07), ADR-0005 is
   the shared internal packages (asked on 2026-12-08).
8. **This report's open items are backlog rows the moment it is written:** T55 to
   T67, thirteen rows; `docs-gates freshness` stays green.
9. **From the interrupted run, still standing** (done on 2026-12-07, committed by
   the daemon): seven documents corrected (`CONTRIBUTING.md`, `SECURITY.md`,
   `STACK.md`, ADR-0002, `AGENTS.md`, `ROADMAP.md`, `README.md`); the three
   documents of 2026-12-06 annotated in place (286 rows) with their execution
   logs; the audit status report of 22:42.

## b) Partially done

1. **Step 8 of the instruction.** The commit is done (13:19); the push is not. The
   repository has no remote, and creating the public one waits on three things
   this session cannot do: the name gate command (O1), the decision on the
   `trueskill` name (O2), and the squash of the daemon's commits (S01). Severity:
   the owner asked for the push twice. Remaining: the three prerequisites, then
   S02. Blocker: O1 and O2. Effort: S once they are answered.
2. **The plan's measurements.** Section 1 mixes the run of 11:19 to 11:42 on
   `8199728` with single commands between 12:34 and 13:26 on a tree that other
   sessions were changing. Tests, lint and the seven Nix checks were not re-run
   after the migration; BuildFlow was not re-run. Remaining: D01.1 measures once
   more before the backlog is rewritten. Effort: S.
3. **The backlog.** 56 rows, and still: the eight rows of done work (D01.3), the
   evidence of T01 to T19 dated 2026-12-07 (D01.4), no owner column (D01.2).
   Effort: M.
4. **The reports.** Six open items are unharvested and one verdict is broken
   (plan 1, line 326); about 190 rows of the four newer reports carry no verdict
   or arrow (D02). Effort: M.
5. **The dependency ruling.** It is in the plan and in the backlog (T33, T63,
   T64) and in no document: thirteen statements still say the module requires
   nothing, ADR-0002 still reads "Accepted", two decision records are missing,
   and two answered questions in `ROADMAP.md` are still open (D04, D05, D06).
   Effort: M.
6. **`dprint check`.** Clean on the two files of this session; red on two files
   of other sessions (D10.1, T51).
7. **C01 of the plan.** `erraudit lint ./... --max` exits 0 since 13:26, which is
   the task's definition of done; the tests and lint after the migration were not
   run by this session. The plan keeps its fourteen C01 items as the record of
   what the task held and marks the task done in its errata.

## c) Not started

1. **The document chain of the plan**, which is this session's work: D01.2 to
   D01.4, D02, D04 to D12. It waits for the owner's go (section g).
2. **The code tasks**, as far as the tree shows at 13:43: no `bench_test.go`
   anywhere (C09), no `docs/reviews/` (C07), no
   `rating/readme_test.go` (C08.5); the contract tests are being written by the
   code manager (`internal/errcontract/source_test.go` appeared at 13:58, not read), no treefmt run by hand (C03), the duplication
   work of C12 open except what the code manager may be doing in `internal/duel`
   and `internal/fit` since 13:30 (not read).
3. **The ship tasks:** the history squash, the repository, the push, the tag
   (S01 to S03).
4. **The five notes outside the repository** (T67, X01).
5. **The owner's decisions** O1 to O8 (`ROADMAP.md`, Open questions).

## d) TOTALLY FUCKED UP

1. **The documents are still not "all SUPERB and up to date" after three days of
   sessions.** Thirteen false statements in eight files, two decision records
   missing, `FEATURES.md` and the glossary stale, two documentation gates red.
   Every session wrote the gap down; none closed it. This one planned the closing
   (D04 to D09, about six hours) and did not start it. Root cause: five sessions
   report into the same backlog and each plans instead of executing the document
   chain, which belongs to nobody else. Mitigation: the go of section g, then
   D01 and D02 and D04 in one afternoon.
2. **The previous run died before the owner got the two table views.** The
   report-back was asked for twice and was not delivered for more than two hours;
   the context filled with reading five reports and writing 630 lines of plan.
   Mitigation: the tables are in this report's reply and in the plan; the next
   run writes its status report before the context is two thirds full.
3. **The push cannot happen and I said so too late.** No remote exists; a public
   repository needs the name gate command (O1), the `trueskill` decision (O2)
   and the squash first. The plan of 11:52 knew it and the reply was never sent.
4. **The history describes nothing.** 119 commits, 100 of them
   "chore: auto-commit N changed file(s)", several of trees that do not build
   (`whr/whr.go:15` at 12:46).
5. **Four sessions in one tree and no rule.** This session planned fourteen items
   for the coded-error migration while the code manager was finishing exactly
   that work; the deduplication session planned the same harvest as this one
   (T30) and rowed twenty-four items this plan also lists. Nothing was lost; a
   session per document would have spared the double work.
6. **The BuildFlow baseline suppresses nothing.** All seven accepts matched no
   finding at 11:36: the findings carry other rule and tool names. The gate
   still exits 69.
7. **A composed plan update was lost.** A `write` was refused because the same
   file had been edited with `sed` after it was read; the session ended and the
   update was rebuilt from a summary.
8. **The scratch directory `/tmp/go-rating-docs/` was wiped** between the runs:
   the annotation specs and the eight README programs of 2026-12-07 are gone.
9. **Nine document edits of 2026-12-07 and today's plan revision and backlog rows
   were committed by the daemon** under its generic message; only the plan itself
   (13:19) and this report carry a message of this session.

## e) WHAT WE SHOULD IMPROVE

What I forgot:

1. **The reviews had no output.** C07 listed eight read-only reviews and a fix
   step, and no document under `docs/reviews/`, although the backlog asks for a
   review that exists. Fixed in the plan at 13:45 (section 5 and section 9).
2. **The fine table was not sorted by importance.** It went by chain and by
   number. Fixed at 13:45: the rows follow the order of section 5.
3. **The planned total said 149 items where the table had 148.** Caught by the
   regular-expression count before the commit; the count is now part of the
   verification.
4. **The code manager's queue was not read in this run**, although the plan
   names it as a source. Fourteen items of C01 described work in progress
   elsewhere.
5. **The first plan ignored the report another session was writing** at the same
   time; the revision an hour later was the price.
6. **The table views were never reported.** See d2.

What I could have done better:

7. Report the tables and write the status report before the context fills; a
   plan nobody saw is a file, not a report.
8. Commit each finished unit at once; the daemon sweeps every four to six
   minutes and takes the message with it.
9. Never a `sed` between the read and the write of one file; the write tool's
   guard is right and the lost update was mine.
10. Measure on a quiet tree, or stamp every count with its time. The plan now
    does the second; the erraudit count was stale within one hour of writing.
11. Look at `docs/status/`, `docs/planning/` and the file times of other sessions
    before writing a plan of record.

What I can still improve:

12. Close the document chain now: D01, D02, D04, D05 and D06 are about four hours
    of subagent work and turn both documentation gates and the drift check green.
13. A per-package claim for parallel sessions (O6), one line in `AGENTS.md`,
    would have spared the fourteen wasted items and the mid-edit commits.
14. Repair the BuildFlow baseline (C06.9) before any further triage: it decides
    whether about eighty findings are already accepted.
15. A report should carry its backlog rows at birth, as this one does, so that
    the freshness gate never turns red on a new report.
16. A script that rewrites a document asserts every anchor and writes nothing on
    a failed one (the two scripts of today do); it never runs between a read and
    a write of the same file.

Process, in the order it cost time:

17. One session per document. The backlog, the roadmap and the reports of this
    repository were edited by three sessions in two hours.
18. Build after every write, because the daemon commits after every write; a
    tree that does not build becomes a commit within minutes.
19. The annotation tool and a spec file are the fast path for reports: 286 rows
    in three runs on 2026-12-07 against about 190 rows that four reports still
    wait for.

## f) Next things (50, in execution order)

Impact: Critical, High, Medium, Low. Effort: S under 30 minutes, M 30 minutes
to 2 hours, L over 2 hours. "Plan" is the task or item of
`docs/planning/2026-12-08_11-52_everything-left-for-a-public-verified-v0.1.0.md`.
The rows are in `TODO_LIST.md` since 13:50 (T55 to T67) or were already there.

| #                                                                                                                    | Task                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Impact       | Effort | Category          | Plan                      |
| -------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------ | ------ | ----------------- | ------------------------- |
| ~~1~~                                                                                                                | ~~`TODO_LIST.md` to the truth: the eight rows of done work out, the evidence measured once, an owner column; then harvest or annotate the 18:05 report~~ done — the done rows were purged and the 18:05 report is archived since 2026-12-24; an owner column was not added, the rows carry their status and their evidence instead                                                                                                                                 | ~~Critical~~ | ~~M~~  | ~~Documentation~~ | ~~D01, D02.5 to D02.7~~   |
| ~~2~~ done: `docs-gates freshness . --audit-all` reports no unharvested item of either report on 2026-12-09 at 22:50 | ~~Harvest or annotate the coded-errors report (45 items) and the deduplication report (91 rows)~~                                                                                                                                                                                                                                                                                                                                                                  | ~~Critical~~ | ~~M~~  | ~~Documentation~~ | ~~D02.8 to D02.17~~       |
| ~~3~~                                                                                                                | ~~Harvest or annotate the audit report of 22:42 (22 items); repair the verdict of plan 1 at line 326~~ done — the 22:42 report is archived since 2026-12-24 with every row resolved, and the verdict at line 326 of that plan is repaired                                                                                                                                                                                                                          | ~~Critical~~ | ~~S~~  | ~~Documentation~~ | ~~D02.1, D02.11, D02.12~~ |
| ~~4~~                                                                                                                | ~~Write `docs/adr/0004-coded-errors-and-first-party-dependencies.md`; ADR-0002 superseded by it~~ done at `057e1e9`                                                                                                                                                                                                                                                                                                                                                | ~~Critical~~ | ~~S~~  | ~~Documentation~~ | ~~D04.1, D04.3~~          |
| ~~5~~                                                                                                                | ~~ADR 0005 on the shared internal packages: what moves to `internal/` and what stays package-owned; T40 renamed~~ done at `22f3a07`                                                                                                                                                                                                                                                                                                                                | ~~High~~     | ~~S~~  | ~~Documentation~~ | ~~D04.2~~                 |
| ~~6~~                                                                                                                | ~~`AGENTS.md:8` and `AGENTS.md:70`: bring the dependency and error claims in line; the `%w` rule and the zero-dependency statement replaced~~ done — AGENTS.md names go-error-family as the one dependency and the coded sentinel of every package (read 2026-12-27)                                                                                                                                                                                               | ~~Critical~~ | ~~S~~  | ~~Documentation~~ | ~~D05.1~~                 |
| ~~7~~                                                                                                                | ~~`CONTRIBUTING.md` and `README.md`: the dependency claim gone, the packages that exist named~~ done — CONTRIBUTING.md and README.md name the first-party dependency and the packages that exist (read 2026-12-27)                                                                                                                                                                                                                                                 | ~~Critical~~ | ~~S~~  | ~~Documentation~~ | ~~D05.3, D05.5~~          |
| ~~8~~                                                                                                                | ~~`SECURITY.md:41` and `STACK.md:23`: the dependency and error claims in line with `go.mod:5`~~ done — SECURITY.md says that the module has no third-party dependencies and STACK.md carries the row of go-error-family v0.12.0 (read 2026-12-27)                                                                                                                                                                                                                  | ~~Critical~~ | ~~S~~  | ~~Documentation~~ | ~~D05.4, D05.5~~          |
| ~~9~~                                                                                                                | ~~`ROADMAP.md`: the Dependencies non-goal rewritten now that a first-party library is allowed, and the two answered questions closed~~ done — ROADMAP.md keeps dependencies beyond the first-party ones out, under docs/adr/0004 (read 2026-12-27)                                                                                                                                                                                                                 | ~~High~~     | ~~S~~  | ~~Documentation~~ | ~~D05.6~~                 |
| ~~10~~                                                                                                               | ~~`STACK.md`: the constraints line and a Chosen foundation row for `go-error-family`; the stack drift check exits 0~~ done — STACK.md carries the constraints and the Chosen foundation row of go-error-family, and the stack drift check exits 0 (run 2026-12-27)                                                                                                                                                                                                 | ~~Critical~~ | ~~S~~  | ~~Documentation~~ | ~~D06.1~~                 |
| ~~11~~                                                                                                               | ~~`CHANGELOG.md`: the Added and the Changed entries for the shared helpers `internal/duel`, `internal/fit`, `openskill/team.go` and `openskill/pair.go`~~ done — the entries of 0.1.0 name the shared helpers where a consumer meets them: the Game of a rating period, the shared checks and the first-seen list of the batch models (CHANGELOG.md, read 2026-12-27)                                                                                              | ~~High~~     | ~~S~~  | ~~Documentation~~ | ~~D08~~                   |
| ~~12~~                                                                                                               | ~~`FEATURES.md` and the glossary to the truth of the 15 packages~~ done at `fb9c083`                                                                                                                                                                                                                                                                                                                                                                               | ~~High~~     | ~~M~~  | ~~Documentation~~ | ~~D03, D07~~              |
| ~~13~~                                                                                                               | ~~README: the error example copied in, the eight programs re-run, the status section~~ done — README.md has its Status and its Errors section, and every go block is pinned to an Example by rating/readme_test.go (green 2026-12-27)                                                                                                                                                                                                                              | ~~Medium~~   | ~~S~~  | ~~Documentation~~ | ~~D09~~                   |
| ~~14~~                                                                                                               | ~~`dprint fmt .buildflow-baseline.json` and `docs-gates run .` ten of ten: the gate pass over the documents~~ done — .buildflow-baseline.json is formatted and docs-gates run . passed ten of ten gates on 2026-12-27 at 03:46 and at 08:10                                                                                                                                                                                                                        | ~~High~~     | ~~S~~  | ~~Documentation~~ | ~~D10~~                   |
| ~~15~~                                                                                                               | ~~The inline health report with the Accuracy and Fitness scores of the as-found state~~ done — inline health report delivered in the session of 2026-12-24 recorded in the closeout of 04-50                                                                                                                                                                                                                                                                       | ~~Medium~~   | ~~S~~  | ~~Documentation~~ | ~~D11.1~~                 |
| ~~16~~                                                                                                               | ~~The session rule in `AGENTS.md` once the owner has chosen one~~ done — ruled 2026-12-26: a claim per package and one session per document, in `AGENTS.md` since `ff81a1b`                                                                                                                                                                                                                                                                                        | ~~High~~     | ~~S~~  | ~~Process~~       | ~~D05.2~~                 |
| ~~17~~                                                                                                               | ~~The deduplication rule of `AGENTS.md` with the date and the two numbers~~ done — AGENTS.md carries the rule with the date and the two counts of 2026-12-15                                                                                                                                                                                                                                                                                                       | ~~Low~~      | ~~S~~  | ~~Documentation~~ | ~~D05.2~~                 |
| ~~18~~                                                                                                               | ~~A contract test per package: unique codes, the documented family, `errors.Is` through a wrap; the direct tests for `InputRanks` and `RankOrder`~~ done at `ccc45ad`, `1809545`                                                                                                                                                                                                                                                                                   | ~~High~~     | ~~M~~  | ~~Quality~~       | ~~C04~~                   |
| ~~19~~                                                                                                               | ~~Format the tree with the flake's treefmt, then re-run lint and the line budget~~ done — the format check of the flake passes on 3ecff4d, with lint and the line budget (the gate chain of 2026-12-27)                                                                                                                                                                                                                                                            | ~~High~~     | ~~S~~  | ~~Quality~~       | ~~C03~~                   |
| ~~20~~                                                                                                               | ~~Find the flags of BuildFlow's `art-dupl` step, so its 10 findings can be compared with the two CLI counts~~ done — the findings of the step are budgeted at 14 in .buildflow.yml and judged against the audit of 2026-12-25 15:53                                                                                                                                                                                                                                | ~~Medium~~   | ~~S~~  | ~~Quality~~       | ~~C12.1~~                 |
| ~~21~~                                                                                                               | ~~`duel.Idle` and `duel.CheckPeriod` replace the four prologues of the rating periods~~ done at `fc7a479`                                                                                                                                                                                                                                                                                                                                                          | ~~High~~     | ~~S~~  | ~~Quality~~       | ~~C12.2 to C12.4~~        |
| ~~22~~                                                                                                               | ~~Deduplicate the coded error blocks the error migration created~~ done — the shared checks moved to internal/duel and internal/fit (the entry of the three online systems in CHANGELOG.md), and the audit of 2026-12-25 15:53 judged the remaining prologue clones as declarations each package owns                                                                                                                                                              | ~~Medium~~   | ~~S~~  | ~~Quality~~       | ~~C12.5 to C12.8~~        |
| ~~23~~                                                                                                               | ~~The three clones that `art-dupl -t 5` still reports, and the two test-file clones~~ done — judged, not zeroed: the duplication run of 2026-12-08 11:09 (archived 2026-12-26) and the audit of 2026-12-25 15:53 rule every remaining group accepted                                                                                                                                                                                                               | ~~Medium~~   | ~~S~~  | ~~Quality~~       | ~~C12.9, C12.10~~         |
| ~~24~~                                                                                                               | ~~Re-measure both `art-dupl` tools on one commit; the accepted groups into the baseline with command, threshold and count~~ done at `a64ea85`                                                                                                                                                                                                                                                                                                                      | ~~High~~     | ~~S~~  | ~~Quality~~       | ~~C12.11, C12.12~~        |
| ~~25~~                                                                                                               | ~~Triage the `branching-flow` findings as real or noise, fix what is real~~ done — triaged on 2026-12-22: every index finding was read and none was open, and .buildflow.yml budgets them at 229 (AGENTS.md)                                                                                                                                                                                                                                                       | ~~Critical~~ | ~~L~~  | ~~Quality~~       | ~~C06.1 to C06.4~~        |
| ~~26~~                                                                                                               | ~~Baseline the rest of the `go-auto-upgrade` findings with a reason~~ done — go-auto-upgrade:third-party-json-semantics is in .buildflow-baseline.json with its reason in AGENTS.md                                                                                                                                                                                                                                                                                | ~~Medium~~   | ~~S~~  | ~~Quality~~       | ~~C06.7~~                 |
| ~~27~~                                                                                                               | ~~Fix the `nix flake show` parse failure; add `mainProgram` to the meta block~~ done — nix flake show prints the package again (2026-12-27), and mainProgram is absent on purpose because the flake package is a library, baselined as flake-meta-checker:meta-main-program                                                                                                                                                                                        | ~~Medium~~   | ~~S~~  | ~~Build~~         | ~~C06.8~~                 |
| ~~28~~                                                                                                               | ~~The accepts of `.buildflow-baseline.json` that matched no finding: renamed to the names the findings carry, or removed~~ done — the seven accepts that matched no finding were removed and `go-humanize-linter:H004` accepted on 2026-12-22, with the reason in `AGENTS.md`                                                                                                                                                                                      | ~~High~~     | ~~S~~  | ~~Quality~~       | ~~C06.9~~                 |
| 29                                                                                                                   | The owner's BuildFlow gate prints no error or warning line **→ TODO_LIST High impact section, the "Clear the two preflight warnings of the BuildFlow gate" row (T03)**                                                                                                                                                                                                                                                                                             | Critical     | M      | Quality           | C06.10                    |
| 30                                                                                                                   | Reviews of the core and the algorithm packages, each a document under `docs/reviews/`, then the findings fixed **→ ROADMAP.md, the open question "Per-package review documents"**                                                                                                                                                                                                                                                                                  | High         | L      | Quality           | C07                       |
| ~~31~~                                                                                                               | ~~Bring the three production functions over the 30-line budget under it; `TestIterate` split~~ done — the line-budget check of the flake passes on 3ecff4d and TestIterate is split into TestIterate_Converges and TestIterate_NeverSettles                                                                                                                                                                                                                        | ~~Medium~~   | ~~M~~  | ~~Quality~~       | ~~C05~~                   |
| ~~32~~                                                                                                               | ~~Document or guard the limit of `NormalCDFInverse`~~ done — NormalCDFInverse documents its limit: a p at or below 2^-55 answers minus infinity and one plateau value repeats up to about 5.5e-17 (internal/mathx/mathx.go)                                                                                                                                                                                                                                        | ~~Medium~~   | ~~S~~  | ~~Documentation~~ | ~~C08.1~~                 |
| ~~33~~                                                                                                               | ~~Normalize the error contexts after the coded errors~~ done — every call site states what it found with `errorcontext.Of` since `6cff843` (2026-12-09), and the gap tool of 2026-12-22 reached all 92 call sites                                                                                                                                                                                                                                                  | ~~Medium~~   | ~~M~~  | ~~Quality~~       | ~~C08.11, C08.12~~        |
| ~~34~~                                                                                                               | ~~`whr`: the stale test header and the key ordering through `fmt.Sprint`~~ done — the test header is rewritten, and the order through the printed keys is kept on purpose: orderedGames documents that the order depends on the set of games only (whr/dataset.go)                                                                                                                                                                                                 | ~~Low~~      | ~~S~~  | ~~Quality~~       | ~~C08.2~~                 |
| ~~35~~                                                                                                               | ~~Narrow the `wrapcheck` entry `github.com/larsartmann/go-rating/internal/` to `internal/duel` and `internal/fit`~~ done — ruled 2026-12-22: the entry stays larsartmann/go-rating/internal/ and gains larsartmann/go-rating/rating. (.golangci.yml, AGENTS.md)                                                                                                                                                                                                    | ~~Medium~~   | ~~S~~  | ~~Quality~~       | ~~C08.3~~                 |
| ~~36~~                                                                                                               | ~~A shuffled test run, three times, and the gates with `GOWORK=off` from the root~~ done — three shuffled runs green with 54 packages ok, and build and vet with GOWORK=off from the root exit 0 (2026-12-27)                                                                                                                                                                                                                                                      | ~~Medium~~   | ~~S~~  | ~~Quality~~       | ~~C08.4~~                 |
| ~~37~~                                                                                                               | ~~A test that keeps the README snippets equal to the example tests~~ done at `39f38c1`                                                                                                                                                                                                                                                                                                                                                                             | ~~Medium~~   | ~~S~~  | ~~Feature~~       | ~~C08.5~~                 |
| ~~38~~                                                                                                               | ~~`trueskill`: the zero-value system that bypasses `New`, the divisions by a column count~~ done — every method rejects the zero value with ErrInvalidOption, and the two integer divisions take a column count that comparisonMatrix keeps non-zero, as their doc comments say (AGENTS.md)                                                                                                                                                                        | ~~Medium~~   | ~~S~~  | ~~Quality~~       | ~~C08.6, C08.7~~          |
| ~~39~~                                                                                                               | ~~Use one import alias for `internal/fit`; decide the `branching-flow` hint that `openskill.squad` and `openskill.team` share `rank` and `weights`~~ done — every import of internal/fit uses the package name, and squad and team are one side type since docs/adr/0005 (openskill/common.go)                                                                                                                                                                     | ~~Low~~      | ~~S~~  | ~~Quality~~       | ~~C08.8, C08.10~~         |
| ~~40~~                                                                                                               | ~~An example that shows `errors.Is` with a coded error, for the README~~ done — README.md has its Errors section with errors.Is on a coded error (read 2026-12-27)                                                                                                                                                                                                                                                                                                 | ~~Medium~~   | ~~S~~  | ~~Feature~~       | ~~C08.9~~                 |
| ~~41~~                                                                                                               | ~~Benchmarks per system, the five Weng-Lin models and the two minorization-maximization fits included~~ done — added 2026-12-27: `BenchmarkFit` in `bradleyterry`, `plackettluce` and `davidson` and `BenchmarkRateTeams_EveryModel` in `openskill` (CHANGELOG.md, the purge of T150)                                                                                                                                                                              | ~~Medium~~   | ~~M~~  | ~~Feature~~       | ~~C09~~                   |
| ~~42~~                                                                                                               | ~~Fuzz the refactored hot paths for a few minutes each~~ done — `FuzzRatePeriod` of `glicko` and `glicko2` and `FuzzRate` of `openskill` and `trueskill` ran 180 seconds each on 2026-12-22, four times ok and no failure; the corpus grows with every run                                                                                                                                                                                                         | ~~Medium~~   | ~~S~~  | ~~Quality~~       | ~~C10~~                   |
| ~~43~~                                                                                                               | ~~The flake on the two other systems: `nix flake check --all-systems --no-build`~~ done — nix flake check --all-systems passed on 3ecff4d (the gate chain of 2026-12-27)                                                                                                                                                                                                                                                                                           | ~~Low~~      | ~~S~~  | ~~Build~~         | ~~C02~~                   |
| ~~44~~                                                                                                               | ~~The final matrix on one quiet tree; the history cleanup before the push, grouped commits with real messages~~ done — closed on the record 2026-12-27: the gate matrix ran on `3ecff4d` (the execution log of the plan, section 13.3), and the history cleanup was ruled away on 2026-12-26 (the history stays, no force push; `ROADMAP.md`, Open questions)                                                                                                      | ~~Critical~~ | ~~M~~  | ~~Release~~       | ~~C11, S01~~              |
| 45                                                                                                                   | Name gate, create the public GitHub repository, add the remote and push **→ TODO_LIST Low impact section, the "The seeding-name grep at push time" row (T106)**                                                                                                                                                                                                                                                                                                    | Critical     | S      | Release           | S02                       |
| ~~46~~                                                                                                               | ~~Cut the first release through the release skill: tag `v0.1.0`; `meta set --project go-rating`~~ done — v0.1.0 is an annotated tag on 3ecff4d since 2026-12-27, and .config/metadata.yaml exists since 2026-12-10                                                                                                                                                                                                                                                 | ~~Critical~~ | ~~S~~  | ~~Release~~       | ~~S03~~                   |
| ~~47~~                                                                                                               | ~~Five notes in other repositories, each filed after a source-level check~~ done — closed 2026-12-27 without a filing: at the heads of the repositories four notes are obsolete or false (the skill and the erraudit help already scope `--max`, `WrapOnce` checks the whole chain and documents the two prefixes, `nix flake check` builds its checks on Nix 2.35.6) and the fifth has no template to point at in `crush-config` (CHANGELOG.md, the purge of T67) | ~~Low~~      | ~~S~~  | ~~Process~~       | ~~X01~~                   |
| ~~48~~                                                                                                               | ~~The `trueskill` package name against the trademark note of the reference implementation (owner)~~ done — ruled 2026-12-26: the name is kept, with a trademark note in the package comment (CHANGELOG.md, the purge of T06)                                                                                                                                                                                                                                       | ~~Critical~~ | ~~S~~  | ~~Decision~~      | ~~O2~~                    |
| ~~49~~                                                                                                               | ~~Parallel sessions in one repository: one session per repository, a per-package claim, or a lock file (owner)~~ done — ruled 2026-12-26: a claim per package and one session per document (CHANGELOG.md, the purge of T34 and T72)                                                                                                                                                                                                                                | ~~High~~     | ~~S~~  | ~~Decision~~      | ~~O6~~                    |
| ~~50~~                                                                                                               | ~~The `art-dupl` standard: `-t 5` as the standard and the accepted groups pinned in a committed baseline (owner)~~ done at `a64ea85`                                                                                                                                                                                                                                                                                                                               | ~~High~~     | ~~S~~  | ~~Decision~~      | ~~O8~~                    |

Harvested on 2026-12-08 at 13:50, re-checked at 14:05 after one item was reworded: the bounded items that had no row are T55 to
T67 of `TODO_LIST.md`; the rest map to rows that existed (T03 to T07, T11, T12,
T15, T16, T30 to T53); the three decisions are in `ROADMAP.md` under Open
questions.

## g) Questions I cannot answer myself

1. **The go.** Do I start the document chain of the plan now, D01, D02, D04, D05
   and D06 first (about four hours, at most four Z.ai subagents at a time), or do
   you want the plan changed first?
2. **The `trueskill` name.** Keep the package name for the public repository, or
   rename it before the push? It is the one decision that gets more expensive
   every hour and that I cannot take.
3. **Parallel sessions.** Which rule do you want: one session per repository, a
   per-package claim in `AGENTS.md`, or a lock file? I recommend the per-package
   claim.
