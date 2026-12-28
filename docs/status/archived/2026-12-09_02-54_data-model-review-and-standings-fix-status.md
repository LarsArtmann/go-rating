# go-rating: status of the data-model review and the standings fix

> **Live remainder:** two items are still open and each one is routed (2026-12-27: every other table row carries a strike or a verdict, the Snapshot table and the table of section d are facts tables, and `check-rows --strict` says complete): row 20 of section f, where the shared errors of the datasets live, and catalog row M16, the sentinel per package, to theme 5 (Data model) of `ROADMAP.md`, the idea "One home for the errors the four datasets share". Row 35 of section f, the `unknown flag: --format` line of the lint step of BuildFlow, is struck: it is the open issue `LarsArtmann/BuildFlow#141`. Two catalog rows keep an open part that no row owns and say so in their verdict: M10, `Outcome` as an open enumeration, and M13, the test files that spell the finite check by hand.
> 2026-12-28: the shared errors of the datasets are bound to the ruling row T160 of `TODO_LIST.md`; M10, a closed `Outcome`, is decided in `docs/adr/0007-the-questions-of-the-roadmap-decided-under-the-delegation.md`; M13 closed with the purge of T156.

> **Scope.** Written 2026-12-09 02:54 CET. It covers this session's run only:
> the question "Can we improve more from a code deduplication and data-model
> (skill: data-model-review) perspective?", the instruction to break the answer
> into steps and execute and verify them one at a time, and what I noticed while
> verifying. The session began on the tree of `856ef17` (2026-12-08, in the
> evening). The commit described is `b70a0a0` (`git rev-parse --short HEAD` at
> report time); the working tree was clean at 02:54. Sixteen commits lie
> between the two, all made by the auto-commit daemon except `6cff843`, another
> session's commit; I made none of them. Three hold my changes: `88edc20` (the
> regression test, without its fix), `f4905ac` and `b70a0a0` (the fix).
>
> **Verified at report time.** Every line below was run between 02:36 and 02:54 CET
> on 2026-12-09 on the tree of `b70a0a0` (Go 1.27, `GOWORK=off`, no `go.work`):
>
> - `go test ./... -race -count=1 -cover`: exit 1. Twelve packages pass, four
>   fail: `internal/duel`, `internal/errorcontext`, `internal/fit` and `rating`.
>   The five failing test functions and their output are in section d.
> - `go test ./rating/ -run TestTable -count=1`: `ok`. The eleven table tests
>   pass, the new `TestTableStandingsAfterRestore` among them.
> - `gofmt -l rating/table.go rating/table_test.go`: no output.
>   `go vet ./rating/`: exit 0.
> - `buildflow -s golangci-lint --build-mode fast`: `0 issues`, exit 0, 7.1
>   seconds (02:48:52 to 02:48:58).
> - `art-dupl . --type-aware --sort total-tokens -t 5 --show-suppressed`: 2
>   groups. The same with `-t 1`: 183 groups detected, 7 shown (162 rated
>   non-actionable, 14 filtered as suppressed). Both ran on `f5d24bb` plus the
>   fix in the working tree, a few minutes before the daemon committed it.
> - Production Go lines, tests excluded, blank lines excluded: 5948 at `b70a0a0`
>   and 5790 at `856ef17` (`git show` of every tracked non-test file, 03:00).
>   `rating/table.go` alone went from 222 to 259.
> - `git status`, `git log`, `git diff --stat 856ef17..HEAD`,
>   `git diff --stat 6cff843~1..HEAD -- openskill bradleyterry plackettluce
>   davidson whr ratingtest` (empty).
> - A scratch program outside the repository (`/tmp/tablecheck`, a module with a
>   `replace` line to this repository), run at about 21:50 CET on 2026-12-08 on
>   the tree of `856ef17`. Its two outputs are quoted in sections d and b.
>
> **Verified earlier in the session, on the tree of `856ef17`** (2026-12-08,
> before 22:10 CET): `GOWORK=off go build ./...` and `go vet ./...`: exit 0
> each; `go test ./... -race -count=1`: 16 packages `ok`, none failed, 54
> seconds, before the other session's edits were visible; `art-dupl` at `-t 5`
> (2 groups) and at `-t 1` (176 detected, 7 shown).
>
> **Not verified at report time.**
>
> - Why the four packages fail beyond what their assertion lines print. I read
>   the output of the five tests, not the tests.
> - `nix flake check`, any CI run, `buildflow` without `-s`, `docs-gates`,
>   `dprint check`, fuzzing beyond the seed corpora: none was run by me in this
>   session.
> - `ratingtest/recovery.go`, `ratingtest/cases.go` from line 200 on, and
>   `ratingtest/systems_test.go`: not read, so the catalog below does not cover
>   them. No test file was read for the catalog except by `grep`.
> - The zero value of `openskill.OpenSkill`: not run. By reading `RateTeams` it
>   calls a nil `model`; I did not execute it.
> - The content of the other sessions' commits between `856ef17` and `b70a0a0`,
>   except what the diff stat lists and what the four failures show.
> - The line numbers in the catalog are those of `856ef17` unless a command at
>   report time printed them. `6cff843` moved lines in `elo`, `glicko`,
>   `glicko2`, `trueskill`, `rating`, `internal/duel` and `internal/fit`.
> - Why the three clone groups of TODO row T36 are no longer reported at `-t 5`:
>   through code or through a filter. No `//art-dupl:accept` directive exists in
>   the tree (`grep`, 02:50).
> - Whether the session that made `6cff843` is still running.
> - Anything after 02:54.

## Snapshot

<!-- check-rows:ledger -->

| Measure                                         | Previous report, `8199728`       | Now, `b70a0a0`                                                                  |
| ----------------------------------------------- | -------------------------------- | ------------------------------------------------------------------------------- |
| `art-dupl -t 5`, the skill's default            | 3 groups, 6 clones               | 2 groups: one production block art-dupl rates non-actionable, one pair of tests |
| `art-dupl -t 1`                                 | 13 groups, 28 clones, 104 tokens | 7 groups shown; 183 detected, 162 non-actionable, 14 filtered                   |
| Production Go lines, non-blank                  | 5601                             | 5948 (5790 at `856ef17`; the standings fix adds 37)                             |
| `go test ./... -race -count=1 -cover`           | 15 packages `ok`                 | 16 packages: 12 `ok`, 4 fail                                                    |
| `golangci-lint` through BuildFlow               | 0 issues                         | 0 issues                                                                        |
| Bugs known in the core ledger                   | none known                       | one found and fixed: `Table.Standings` after `Restore`                          |
| Public data-model changes designed and executed | none                             | 14 steps designed (section f), 1 executed                                       |

## What this session was asked, and what it did

The owner asked whether more is possible from a deduplication and a data-model
point of view, named the `data-model-review` skill, and then asked for steps
that are executed and verified one at a time. The session did this, in order:

1. Loaded five skills and their references: `data-model-review`,
   `deduplicate-code`, `buildflow`, `how-to-golang`, `status-report`.
2. Read every production Go file that declares a type: `rating` (6 files),
   `internal/mathx`, `internal/duel`, `internal/fit`, `internal/errorcontext`,
   `internal/errcontract`, `elo`, `glicko` (2), `glicko2` (3), `trueskill` (9),
   `openskill` (9), `bradleyterry` (2), `plackettluce` (2), `davidson` (3),
   `whr` (3), and the first 200 lines of `ratingtest/cases.go`.
3. Measured the clones at `-t 5` and at `-t 1`, with and without the suppressed
   groups, and listed the private helpers of the test files by name.
4. Found a bug in the core ledger by reading it, reproduced it with a scratch
   program, and confirmed by the same program that a zero-value `TrueSkill`
   rates without an error.
5. Wrote a catalog of sixteen data-model findings (next section) and a plan of
   fourteen steps.
6. Executed the first step: the regression test and the fix of
   `Table.Standings`.

Then the status request arrived. One step of fourteen is executed.

## The data-model catalog

Severity says what the defect costs today. "Bug" means a wrong answer was
observed. Line numbers are those of `856ef17`.

| #       | Sev.                                                                                                                                                                                                                                                                                                                                                                                                   | Finding                                                                                                                                                                                                                                                                                                                                     | Where                                                                                                                                                  |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| ~~M1~~  | ~~Bug~~ done at `f4905ac`, `b70a0a0`                                                                                                                                                                                                                                                                                                                                                                   | ~~`Table` tracked membership in two collections with different lifetimes: `forget` deleted the key from the skills map and kept it in the order slice, and the next `store` appended it again, so `Standings` listed a restored newcomer twice. Fixed in `f4905ac` and `b70a0a0`.~~                                                         | ~~`rating/table.go`~~                                                                                                                                  |
| ~~M2~~  | ~~High~~ done — one sentinel, `rating.ErrInvalidSkill` in `rating/errors.go`, covers both cases in the five online packages since `ee5fba6` and `6002278` (ADR 0005, decision 2)                                                                                                                                                                                                                       | ~~An unusable skill value has two error identities. A non-finite skill wraps `rating.ErrNonFiniteSkill`; a non-positive uncertainty wraps the package's `ErrInvalidOption`, which is the sentinel of a bad setting. A skill value is not an option, and no single `errors.Is` answers "unusable skill".~~                                   | ~~`glicko/glicko.go`, `glicko2/glicko2.go`, `trueskill/validate.go`, `openskill/validate.go`, each `checkSkill` or `checkSkills`~~                     |
| ~~M3~~  | ~~High~~ done at `82d0e1e`, `f743e5c`                                                                                                                                                                                                                                                                                                                                                                  | ~~A rating period's games are two parallel slices that must agree. The disagreement is a runtime error, and two sentinels (`glicko.ErrMismatchedResult`, `glicko2.ErrMismatchedResult`) exist only because of it. A game is one concept: an opponent and an outcome.~~                                                                      | ~~`glicko/period.go`, `glicko2/period.go`, `internal/duel/duel.go`~~                                                                                   |
| ~~M4~~  | ~~Med.~~ done at `d20e625`                                                                                                                                                                                                                                                                                                                                                                             | ~~The four datasets validate a record at two different times. `bradleyterry.Dataset.Add` and `davidson.Dataset.Add`/`AddTie` record a self-comparison, set a `broken` flag and return nothing; `Fit` rejects the dataset later without naming the competitor. `plackettluce.AddRanking` and `whr.AddGame` reject at the call and name it.~~ | ~~`bradleyterry/bradleyterry.go`, `bradleyterry/fit.go`, `davidson/davidson.go`, `davidson/fit.go`, `plackettluce/plackettluce.go`, `whr/dataset.go`~~ |
| ~~M5~~  | ~~Med.~~ done at `077f8e0`                                                                                                                                                                                                                                                                                                                                                                             | ~~"Competitors in first-seen order" is one concept written four times: `firstSeen` in three datasets and inline in `plackettluce.AddRanking`; two store an index map, two test a nil row of a count map. `art-dupl -t 1` flags `davidson/davidson.go:72-74` against `:82-84`.~~                                                             | ~~the four `Dataset` types~~                                                                                                                           |
| ~~M6~~  | ~~Med.~~ done at `905da7c`                                                                                                                                                                                                                                                                                                                                                                             | ~~OpenSkill models one side of a match as three types: `squad` (skills, rank, weights), `teamRating` and `team` (`teamRating` plus rank and weights again). `teamsOf` copies rank and weights into `team`, `updatedSquad` builds a `squad` back. This is TODO row T48's hint.~~                                                             | ~~`openskill/common.go`, `openskill/team.go`, `openskill/openskill.go`~~                                                                               |
| ~~M7~~  | ~~Med.~~ done at `8a39d8a`, `4ef82a1`                                                                                                                                                                                                                                                                                                                                                                  | ~~TrueSkill's `match` is five parallel slices indexed by team or by adjacent pair: `teams`, `weights`, `diffs`, `margins`, `ties`, three of them one element shorter than the others. `fold` reads three of them at one index.~~                                                                                                            | ~~`trueskill/match.go`, `trueskill/schedule.go`~~                                                                                                      |
| ~~M8~~  | ~~Med.~~ done at `8a39d8a`                                                                                                                                                                                                                                                                                                                                                                             | ~~TrueSkill validates every prior twice, with two rules. `checkSkills` rejects a non-finite mean with `rating.ErrNonFiniteSkill`; `addTeam` then re-checks each prior with `!(Sigma > 0)~~                                                                                                                                                  | ~~~~                                                                                                                                                   |
| ~~M9~~  | ~~Low~~ done at `c4cb315`                                                                                                                                                                                                                                                                                                                                                                              | ~~The serialization contract is not uniform: eight skill types and `rating.Match` carry JSON tags; `whr.Skill` and `davidson.Result` carry none, so they serialize as `Rating`, `Deviation`, `Skills` and `Tie`.~~                                                                                                                          | ~~`whr/whr.go:50-55`, `davidson/davidson.go:127-130`~~                                                                                                 |
| ~~M10~~ | ~~Low~~ done — the two hand-written checks are one since `ca1c4dc`, `elo.Duel` validates through `duel.CheckOutcome` in `internal/duel/duel.go`; what is left, owned by no row: `Outcome` stays an open `uint8` enumeration whose zero value is `Loss` (`rating/rating.go`)                                                                                                                            | ~~`Outcome` is an open `uint8` enumeration whose zero value is `Loss`. An unknown value is rejected by two hand-written checks, and when one is forgotten `Points` reads it as a loss and `Opposite` as a draw.~~                                                                                                                           | ~~`elo/elo.go` (`Duel`), `internal/duel/duel.go` (`CheckOutcomes`), `rating/rating.go`~~                                                               |
| ~~M11~~ | ~~Low~~ done at `f743e5c`                                                                                                                                                                                                                                                                                                                                                                              | ~~The transformed Glicko-2 scale (mu and phi, steps 2 and 8 of the paper) is not a type: two divisions and two reverse expressions are written inline six times.~~                                                                                                                                                                          | ~~`glicko2/period.go`, `glicko2/glicko2.go`~~                                                                                                          |
| ~~M12~~ | ~~Low~~ done at `d4ccabc`                                                                                                                                                                                                                                                                                                                                                                              | ~~The expected score of a round robin (the sum over the other sides, divided by their number) is written three times with different precomputation, so no clone tool sees it.~~                                                                                                                                                             | ~~`elo/elo.go`, `glicko/glicko.go`, `glicko2/glicko2.go`~~                                                                                             |
| ~~M13~~ | ~~Low~~ done — the seven production sites call `mathx.Finite` since `d20e625` and `c4cb315` (`openskill/validate.go`, `whr/whr.go`, `davidson/davidson.go`); what is left, owned by no row: twelve test files still spell the NaN-or-infinity check by hand, and `davidson/fit.go` and `trueskill/messages.go` keep four `math.IsInf` calls that test infinity alone on purpose (ADR 0005, decision 8) | ~~`mathx.Finite` exists; seven sites still spell the NaN-or-infinity check.~~                                                                                                                                                                                                                                                               | ~~`openskill/validate.go` (3), `whr/whr.go` (2), `davidson/davidson.go` (1)~~                                                                          |
| M14     | Low **→ routed to TODO_LIST Medium impact section, the "Rule on one shape for the result of a fit" row (T137)**                                                                                                                                                                                                                                                                                        | The result of a fit has three shapes: `map[K]Skill`, `Result[K]{Skills, Tie}`, `*Ratings[K]`; `LogLikelihood` takes the map in two packages and the `Result` in the third. Informative for Davidson only.                                                                                                                                   | `bradleyterry`, `plackettluce`, `davidson`, `whr`                                                                                                      |
| ~~M15~~ | ~~Low~~ done — all five online systems reject the zero value with an error that wraps the ErrInvalidOption of its package since `ca1c4dc` and `d20e625`; `TestSystems_ZeroValue` in `ratingtest/systems_test.go` and a `TestZeroValue` in each package pin it                                                                                                                                          | ~~A system built without `New` is representable and not detected. `trueskill.TrueSkill{}` rates and returns numbers (section d). `openskill.OpenSkill{}` holds a nil model. Tracked as T61.~~                                                                                                                                               | ~~`trueskill/trueskill.go`, `openskill/openskill.go`~~                                                                                                 |
| M16     | Info **→ routed to ROADMAP.md, theme 5 (Data model), the idea "One home for the errors the four datasets share"**                                                                                                                                                                                                                                                                                      | The same dataset conditions are declared once per package with package codes: `ErrNoGames` three times, `ErrNoConvergence` three times, `ErrMissingSkill`, `ErrNoFiniteEstimate`, `ErrDisconnected` and `ErrSelfComparison` two or three times. ADR 0004 decides per-package codes, so this is a decision to revisit.                       | `bradleyterry`, `plackettluce`, `davidson`, `whr`                                                                                                      |

What I checked and found sound, so that nobody repeats the search: the per-package
`Skill`, `Option` and `New` shapes (ADR 0001 decides them); `Recorded`, `Snapshot`
and `Restore` (the `Known` flag carries two facts that are both needed); the
TrueSkill and OpenSkill truncated-normal functions (the same mathematics, but each
follows its own reference implementation's behaviour at underflow, and both are
pinned by golden values: extracting one would trade verified edge behaviour for
about sixty lines); the three `validate` methods of the online systems (each states
its paper's own rules with its own words).

## What I forgot, and what I could have done better

1. **I left a failing test in a tree that the daemon commits.** The regression
   test went in at 22:08 on 2026-12-08 and failed as intended; the turn ended
   there. The daemon committed it in `88edc20` at 00:54:59. The fix landed at
   02:36 to 02:48. For one hour and forty-two minutes the committed head held a
   test that fails. In this repository a test and its fix belong in one batch of
   edits, and a turn must not end between them.
2. **The slowest possible probe.** I reproduced the ledger bug with a scratch
   module outside the repository. It took 6 minutes and 53 seconds because it
   compiled the dependency closure of `go-error-family`. A throwaway test inside
   `rating` takes under a second.
3. **Seventy minutes of reading before the first change.** Reading every
   production file was the review the owner asked for, but the ledger bug was
   visible after the first ten minutes. I should have fixed it at once and read
   on afterwards.
4. **Fourteen steps planned, one executed.** The plan is heavier than one
   session carries, above all with a second session rewriting error messages in
   the same packages. Steps that touch `internal/duel`, `internal/fit`,
   `rating`, `glicko` and `glicko2` are blocked while those packages fail.
5. **The fix is committed, its documentation is not.** No `Fixed` entry in
   `CHANGELOG.md`, no row in `docs/DOMAIN_LANGUAGE.md` for the rule that a
   forgotten competitor keeps its first-seen position (section f, item 2).
6. **I did not re-read the files that `6cff843` moved.** The catalog is true for
   `856ef17`; four of its rows cite line numbers that may have moved.
7. **I planned public API changes before the owner's answers.** Three questions
   of the previous report are unanswered, two of them about the public API and
   parallel sessions. Proceeding with the catalog was right; putting three
   API-breaking steps at the top of the plan was not.
8. **No HTML report.** The `data-model-review` skill delivers its review as a
   styled page under `docs/reviews/`. The catalog exists in this file only.

## a) Fully done

1. **`Table.Standings` lists every known competitor once more.** The table now
   keeps one ordered list of entries (key, stored skill, a `known` flag) and an
   index from key to position; `Restore` keeps the entry of a forgotten newcomer
   with its flag off, so a later record puts it back at its first-seen position
   and never appends it twice. Evidence: `rating/table.go` at `f4905ac` and
   `b70a0a0`; `go test ./rating/ -run TestTable -count=1` on `b70a0a0`: `ok`;
   `go vet ./rating/`: exit 0; `buildflow -s golangci-lint --build-mode fast`:
   `0 issues`.
2. **The regression test.** `TestTableStandingsAfterRestore` in
   `rating/table_test.go` (`88edc20`) records two matches, restores the second,
   records it again and wants the standings `x, p, y, q` and `Len() == 4`. Before
   the fix it failed with `Standings length = 6, want 4: [{x {11}} {p {11}}
   {p {11}} {y {9}} {q {9}} {q {9}}]`. After the fix it passes.
3. **The bug is reproduced outside the tests.** The scratch program printed
   `standing "a" {26 8}` twice for one record, restore and a second record
   (`/tmp/tablecheck/main.go`, kept).
4. **Every production type was read and catalogued** (sixteen rows above), and
   each clone group that `art-dupl` shows at `-t 5` and at `-t 1` was read.
5. **The plan of fourteen steps** exists as the session's task list and as
   section f.

## b) Partially done

1. **The deduplication of the rating periods (T31).** Still open: `art-dupl -t 1`
   reports `glicko/period.go:30-35` against `glicko2/period.go:27-32` (02:45).
   Designed as section f, item 4; not written.
2. **The error blocks of the batch models (T35).** The one production group at
   `-t 5`: `bradleyterry/bradleyterry.go:18-42` against
   `davidson/davidson.go:20-44`. Needs the decision of catalog row M16.
3. **The three groups of T36.** None of them is reported at `-t 5` any more; the
   fit glue (`bradleyterry/fit.go:13-27` against `plackettluce/fit.go:14-28`)
   is still reported at `-t 1`. I did not find out what removed them from `-t 5`.
4. **The two test clones (T37).** `glicko/glicko_test.go:157-165` against
   `openskill/openskill_test.go:158-167`, still reported at `-t 5`: two
   `t.Parallel()` table tests of the same shape.
5. **The zero-value system (T61).** The TrueSkill half is confirmed by a run
   (section d, item 4); the other two bullets of the row were not looked at.
6. **The error messages (T12), another session's work.** Commit `6cff843`
   (2026-12-09 00:28:49, "refactor: rewrite error messages, add nil-option
   checks, and introduce errorcontext.Count") rewrote messages in `rating`,
   `internal/duel`, `internal/fit`, `elo`, `glicko`, `glicko2` and `trueskill`.
   `openskill`, `bradleyterry`, `plackettluce`, `davidson`, `whr` and
   `ratingtest` are untouched by it. Four packages fail since (section d, item
   1). Not my change; reported because it is the state of the tree.
7. **T39 is stale.** `wrapcheck.ignore-sigs` in `.golangci.yml` holds
   `github.com/larsartmann/go-rating`, the whole module, with a comment that
   says so; the row speaks of `.../internal/`.

## c) Not started

1. Step "games": `glicko.Game` and `glicko2.Game`, `duel.CheckPeriod` and
   `duel.Idle`, `ErrMismatchedResult` removed (closes T31).
2. Step "one skill sentinel": a core sentinel for an unusable skill value
   replaces `rating.ErrNonFiniteSkill` and takes the non-positive-uncertainty
   cases off `ErrInvalidOption`.
3. Removing TrueSkill's second validation pass inside the schedule.
4. Step "datasets": `Add` and `AddTie` of `bradleyterry` and `davidson` return
   an error; the `broken` flag goes.
5. Step "roster": one first-seen order shared by the four datasets.
6. Step "side": OpenSkill's `squad` and `team` merged.
7. Step "match": TrueSkill's parallel slices grouped into a side struct and a
   difference struct.
8. Step "scale": a type for the transformed Glicko-2 scale.
9. Step "round robin": one expected-score average for `elo`, `glicko` and
   `glicko2`.
10. Step "JSON tags" on `whr.Skill` and `davidson.Result`.
11. Step "`mathx.Finite`" at the seven hand-written sites.
12. Step "outcome": `elo.Duel` reuses `duel.CheckOutcomes`.
13. The decision record for the data-model changes (ADR 0005).
14. The HTML review under `docs/reviews/`.
15. The `CHANGELOG.md`, glossary and `FEATURES.md` lines for the standings fix.

## d) TOTALLY FUCKED UP

1. **The committed head fails in four packages.** `go test ./... -race -count=1`
   on `b70a0a0` exits 1. Not caused by my change: it touches `rating/table.go`
   only, and the failing test of `rating` prints a message from
   `rating/rating.go`. All four packages were rewritten by `6cff843`. The five
   failing tests:

   <!-- check-rows:ledger -->

   | Package                 | Test                                                                               | What it prints                                                                                                                                                                                                                      |
   | ----------------------- | ---------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
   | `internal/duel`         | `TestCheckSides`                                                                   | `CheckSides of one side = [rejection:rating.too_few_sides] the match has 1 side, it needs at least two, want ErrTooFewSides naming the count`                                                                                       |
   | `internal/errorcontext` | `TestAnErrorOfAnotherProgramIsReturnedUnchanged`, subtest `wrapping a coded error` | `Of() = [rejection:sample.inside] side 2, want the unchanged error a foreign wrapper: [rejection:sample.inside] inside`; the same for `In()` with `the player: inside`                                                              |
   | `internal/fit`          | `TestNoConvergence`                                                                | `NoConvergence = [rejection:test.invalid] the fit ran 3 updates and the largest relative change is still above 0.5, want the sentinel and the settings named`                                                                       |
   | `rating`                | `Example_errors`                                                                   | got `[rejection:rating.rank_count] Ranks has 1 entry for 2 sides, but every side needs one`; want the old text `got 1 ranks for 2 sides: [rejection:rating.rank_count] ranks need one entry per side` (`rating/example_test.go:28`) |

   Severity: it blocks every "all green" claim and the three steps of mine that
   edit those packages. The CI workflow has never run; if it runs the tests, its
   first run is red. Root cause, as far as the output shows: four tests pin the wording
   that `6cff843` replaced; the `errorcontext` case is a behaviour question (a
   foreign wrapper around a coded error is rebuilt instead of returned). Mitigation:
   none. It is the other session's work in progress or left behind; I can't tell
   which (section g, question 3).
2. **The ledger listed a restored newcomer twice.** Before `f4905ac`, record a
   match of two newcomers, restore its snapshot, record one of them again: the
   competitor appeared twice in `Standings()`. Any undo-and-redo flow on a
   `Table` was hit. Found by
   reading, reproduced, fixed, tested (section a). Its documentation is missing
   (section f, item 2).
3. **My regression test was committed red.** `88edc20` (00:54:59) held a failing
   test for one hour and forty-two minutes until `f4905ac` (02:43:56). The daemon
   commits whatever is in the tree; the mistake was ending a turn between the
   test and its fix.
4. **A zero-value TrueSkill rates silently.** `trueskill.TrueSkill{}.Rate` on two
   newcomers returned `[{29.51351666838205 6.605162169412451}
   {20.486483331617947 6.605162169412451}]` and no error, with every setting at
   zero. A caller who forgets `New` gets numbers, not a rejection. T61 names it;
   `openskill.OpenSkill{}` most likely panics on its nil model (not run).
5. **The error identity of an unusable skill is wrong in four packages** (M2).
   Not a wrong number, but a caller cannot tell a bad skill from a bad setting,
   and the sentinel's name lies.
6. **The auto-commit daemon committed a half-finished tree again.** Fourteen
   files of another session were uncommitted at 22:07 while I planned edits in
   ten of them; then `88edc20` committed my red test. The previous report's
   question 1 is unanswered and it cost time twice today.

## e) WHAT WE SHOULD IMPROVE

1. **Green at every commit.** Every step ends with `go test ./...` before the
   next edit, and a test never enters the tree without its fix. Two sessions
   broke this rule today, mine included.
2. **One session per package at a time.** Today's collisions were all avoided by
   re-reading before each edit, at the cost of an hour. A per-package claim in
   `AGENTS.md` (T34) would remove the guesswork.
3. **Decide the data-model API changes before they are built.** Three planned
   steps change public signatures (`RatePeriod`, `Dataset.Add`, a renamed
   sentinel). They are cheap before `v0.1.0` and impossible after it; they need
   the owner's yes and a decision record.
4. **One policy for rejected input.** Today a bad match is rejected when it is
   rated, a bad game of a dataset when it is added in two packages and when it
   is fitted in two others, a bad skill with two different sentinels, and a
   system that was never built not at all. The rule to write down: every value
   is rejected at the call that receives it, with one sentinel per kind of value
   and a message that names the value.
5. **A fix is done when its `CHANGELOG.md` line and its glossary row are in.**
   The standings fix is not.
6. **The review's deliverable is missing.** The catalog should be the HTML
   review the skill prescribes, with the before and after of each change.
7. **The editor's diagnostics are stale.** The language server of the editor
   reports ten findings at line numbers that no longer exist (for example
   `openskill/thurstonemostellerfull.go:56` in a file of 17 lines) and a
   typecheck error in `internal/duel/duel_test.go:69`, while the command line
   reports `0 issues`. Whoever trusts the panel is misled; `golangci-lint run`
   from the shell is the fact.
8. **BuildFlow prints an error it recovers from.** Its golangci-lint step logs
   `Error: unknown flag: --format` and `The command is terminated due to an
   error: unknown flag: --format`, then `0 issues` and passes. A tool bug to
   file upstream after a source-level check, not to patch here.
9. **The coverage table of `FEATURES.md` is a week old and nine rows moved**: `elo`
   95.0 to 92.2, `openskill` 94.6 to 92.4, `ratingtest` 85.6 to 86.6, and six
   more by a tenth. Measured today on a tree where four packages fail, so
   refresh it when the tree is green.
10. **`docs/status/` has six reports and no index.** Every report is a liability
    until its items are harvested; a `README.md` that lists the live reports
    would make that visible.

## f) Next things (36, in execution order)

Impact: Critical, High, Medium, Low. Effort: S under 30 minutes, M 30 minutes to
2 hours, L over 2 hours. Rows T68 to T94 of `TODO_LIST.md` carry the bounded
items; the two decisions are in `ROADMAP.md`, Open questions.

| #                                             | Task                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Impact       | Effort | Kind         |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------ | ------ | ------------ |
| ~~1~~ done at `f33de5e`, `8007cda`, `4cc2ee1` | ~~Make the head green: update the four tests and the example that pin the old error messages, and settle whether `errorcontext.Of` and `In` return a foreign wrapper unchanged; verify with `go test ./... -race`~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | ~~Critical~~ | ~~M~~  | ~~Bug~~      |
| ~~2~~ done at `f7295f1`, `7841321`, `263ebd6` | ~~Document the standings fix: a `Fixed` entry in `CHANGELOG.md`, the first-seen rule in `docs/DOMAIN_LANGUAGE.md` (`Known`, `Standings`) and in the `Table` row of `FEATURES.md`~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | ~~High~~     | ~~S~~  | ~~Docs~~     |
| ~~3~~                                         | ~~Answer the four open questions in `ROADMAP.md` (section g); they block items 4, 5, 7 and 13~~ done — the questions of section g are answered on the record: the public data model before `v0.1.0` is confirmed under Open questions in `ROADMAP.md` (`d7eecc7`), the sentinel is `rating.ErrInvalidSkill` by ADR 0005, decision 2 (`ee5fba6`, `6002278`), and the four red packages are green since item 1                                                                                                                                                                                                                                                                                                                                                                               | ~~High~~     | ~~S~~  | ~~Decision~~ |
| ~~4~~ done at `82d0e1e`, `f743e5c`            | ~~Games of a rating period as pairs: `glicko.Game`, `glicko2.Game`, `RatePeriod(player, games ...Game)`, `duel.CheckPeriod`, `duel.Idle`; `ErrMismatchedResult` goes (closes T31)~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | ~~High~~     | ~~M~~  | ~~Quality~~  |
| ~~5~~ done at `ee5fba6`, `6002278`            | ~~One core sentinel for an unusable skill value, replacing `rating.ErrNonFiniteSkill`; the four `checkSkill` functions wrap it for a non-positive uncertainty too~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | ~~High~~     | ~~M~~  | ~~Quality~~  |
| ~~6~~ done at `8a39d8a`                       | ~~Remove TrueSkill's second validation pass (`addTeam`, the count checks of `buildMatch`)~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | ~~Medium~~   | ~~S~~  | ~~Cleanup~~  |
| ~~7~~                                         | ~~`bradleyterry.Dataset.Add` and `davidson.Dataset.Add`/`AddTie` reject a self-comparison when it is added and name the competitor; the `broken` flag goes~~ done at `d20e625`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | ~~High~~     | ~~M~~  | ~~Quality~~  |
| ~~8~~                                         | ~~OpenSkill: one `side` type (skills, collective rating, rank, weights) replaces `squad` and `team` (decides T48)~~ done at `905da7c`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | ~~Medium~~   | ~~M~~  | ~~Quality~~  |
| ~~9~~ done at `8a39d8a`, `4ef82a1`            | ~~TrueSkill: a `side` struct (team node, weights) and a `difference` struct (node, margin, tie) replace the parallel slices of `match`~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | ~~Medium~~   | ~~M~~  | ~~Quality~~  |
| ~~10~~ done at `f743e5c`                      | ~~A type for the transformed Glicko-2 scale, with the two conversions of steps 2 and 8 as functions~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | ~~Low~~      | ~~M~~  | ~~Quality~~  |
| ~~11~~ done at `d4ccabc`                      | ~~One round-robin expected-score average in `internal/duel`, used by `elo`, `glicko` and `glicko2`~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | ~~Low~~      | ~~S~~  | ~~Quality~~  |
| ~~12~~                                        | ~~One first-seen roster in `internal/fit`, used by the four datasets~~ done at `077f8e0`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | ~~Medium~~   | ~~M~~  | ~~Quality~~  |
| ~~13~~                                        | ~~ADR 0005: what changes in the public data model and why (items 4, 5, 7), after item 3~~ done at `22f3a07`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | ~~High~~     | ~~M~~  | ~~Docs~~     |
| ~~14~~                                        | ~~`README.md`, `CONTRIBUTING.md` and `docs/DOMAIN_LANGUAGE.md` follow the signature changes of items 4, 5 and 7 (the README snippet at `README.md:163` calls `data.Add`)~~ done — the glossary since `219bedf` and `README.md` and `CONTRIBUTING.md` since `e10004a`: the snippet of a rating period takes a `glicko2.Game`, and the batch example of `README.md` still discards the error of `data.Add`, as `ExampleFit` in `bradleyterry/example_test.go` does, which `TestReadmeSnippetsMatchExamples` in `rating/readme_test.go` pins                                                                                                                                                                                                                                                  | ~~Medium~~   | ~~M~~  | ~~Docs~~     |
| ~~15~~                                        | ~~The HTML review under `docs/reviews/`, with the catalog and the before and after of each change~~ done at `14f4012`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | ~~Medium~~   | ~~M~~  | ~~Docs~~     |
| ~~16~~                                        | ~~`json` tags on `whr.Skill` and `davidson.Result`~~ done at `c4cb315`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | ~~Low~~      | ~~S~~  | ~~Quality~~  |
| ~~17~~                                        | ~~`mathx.Finite` at the seven hand-written sites~~ done at `d20e625`, `c4cb315`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | ~~Low~~      | ~~S~~  | ~~Cleanup~~  |
| ~~18~~                                        | ~~`elo.Duel` validates its outcome through `duel.CheckOutcomes`~~ done at `ca1c4dc`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | ~~Low~~      | ~~S~~  | ~~Cleanup~~  |
| ~~19~~                                        | ~~A system that was never built answers with an Orchestration error: `trueskill.TrueSkill{}` today returns numbers, `openskill.OpenSkill{}` holds a nil model (T61)~~ done — all five online systems reject the zero value with an error that wraps the ErrInvalidOption of their package, a rejection and not the Orchestration this row asked for, since `ca1c4dc` and `d20e625`; `TestSystems_ZeroValue` in `ratingtest/systems_test.go` and a `TestZeroValue` in each package pin it                                                                                                                                                                                                                                                                                                   | ~~Medium~~   | ~~S~~  | ~~Bug~~      |
| 20                                            | Decide where the datasets' shared errors live: one set in `rating` or one per package (closes T35) **→ routed to ROADMAP.md, theme 5 (Data model), the idea "One home for the errors the four datasets share"**                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Low          | S      | Decision     |
| ~~21~~                                        | ~~A `TeamSystem` to `System` adapter for one-member teams, shared by `trueskill.Rate` and `openskill.Rate`; public or internal follows the `RankOrder` answer~~ done — `rating.RateSingles` in `rating/rate_singles.go` is public by ADR 0005, decision 5, and is the one call of `trueskill.Rate` and `openskill.Rate` since `d20e625`; `TestRateSingles` in `rating/rate_singles_test.go`                                                                                                                                                                                                                                                                                                                                                                                                | ~~Low~~      | ~~S~~  | ~~Cleanup~~  |
| ~~22~~                                        | ~~T38: direct tests for `InputRanks` and `RankOrder` (still none at 02:50)~~ done — `TestInputRanks` and `TestRankOrder` were written on 2026-12-21 (`74cd75a`) and live in `internal/matchranks/ranks_test.go` since `1809545`, where the two functions went when they left the public API                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | ~~Medium~~   | ~~S~~  | ~~Quality~~  |
| ~~23~~                                        | ~~T32: fix or baseline BuildFlow's `art-dupl` findings, once the standard is named~~ done — closed in the purge of 2026-12-27 (`CHANGELOG.md`, T32): the standard was ruled on 2026-12-26 and the clone groups judged harmless are accepted in `.buildflow-baseline.json` since `a64ea85`, with the reasons in `AGENTS.md`                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | ~~High~~     | ~~M~~  | ~~Quality~~  |
| ~~24~~                                        | ~~T39: decide the `wrapcheck` ignore (it covers the whole module today) and correct the row~~ done at `68d39c9`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | ~~Medium~~   | ~~S~~  | ~~Quality~~  |
| ~~25~~                                        | ~~T37: the two test clones; accept them as table noise or extract a helper~~ done — accepted as owned: the two table tests are the same three-newcomer scenario in the words of each package, the group is one of the seven that `.buildflow-baseline.json` accepts since `a64ea85`, and T37 was purged on 2026-12-24 (`CHANGELOG.md`)                                                                                                                                                                                                                                                                                                                                                                                                                                                     | ~~Low~~      | ~~S~~  | ~~Cleanup~~  |
| ~~26~~                                        | ~~T36: find out why its three groups left `-t 5`, then close or reword the row~~ done — closed on the record: the fit glue of `bradleyterry/fit.go` and `plackettluce/fit.go` and the two pairs of `bradleyterry/bradleyterry.go` and `davidson/davidson.go` are four of the seven clone groups of `art-dupl -t 5 .` on 2026-12-27, each accepted in `.buildflow-baseline.json` since `a64ea85`; the T36 row left `TODO_LIST.md` in `6d922de` on 2026-12-21 without a log line                                                                                                                                                                                                                                                                                                             | ~~Low~~      | ~~S~~  | ~~Cleanup~~  |
| ~~27~~                                        | ~~T40: a decision record on what lives under `internal/`, numbered after ADR 0005~~ done — ADR 0005 (`22f3a07`) decides what the datasets keep and what they share under `internal/` (decisions 6, 8, 10 and 12), and the layer table of `docs/adr/0006-one-module-and-policed-packages.md` (`76b80a7`) names every package under `internal/` and what it may import; the T40 row left `TODO_LIST.md` in `6d922de`                                                                                                                                                                                                                                                                                                                                                                         | ~~Medium~~   | ~~M~~  | ~~Docs~~     |
| ~~28~~                                        | ~~T42: fuzz the four targets for a few minutes each after items 4, 5, 8 and 9~~ done — the four targets ran 45 seconds each on 2026-12-15 and on 2026-12-22 without a failure (`CHANGELOG.md`), five more targets came on 2026-12-23 and the fuzz job of `.github/workflows/ci.yml` runs all nine; the T42 row left `TODO_LIST.md` in `08c6173`                                                                                                                                                                                                                                                                                                                                                                                                                                            | ~~Medium~~   | ~~S~~  | ~~Quality~~  |
| ~~29~~                                        | ~~T33, T63, T64, T65: the dependency and error claims in `AGENTS.md`, `STACK.md`, `README.md`, `CONTRIBUTING.md` and `FEATURES.md`; I verified none of them today~~ done — the claims were corrected before this report was written (rows c5, c6, d2, f8 and f10 of `docs/status/archived/2026-12-07_22-40_coded-errors-migration-status.md`: `057e1e9`, `1cd7b1c`, `bb2ad03`, `f5156dd`) and were read again on 2026-12-27: `AGENTS.md` and `README.md` name go-error-family as the one dependency, `STACK.md` has its foundation row, `CONTRIBUTING.md` and `FEATURES.md` the coded errors, and `docs/adr/0002-zero-dependencies.md` is superseded in part by `docs/adr/0004-coded-errors-and-first-party-dependencies.md`; the four rows left `TODO_LIST.md` in `6d21aa5` and `d3f99a1` | ~~High~~     | ~~M~~  | ~~Docs~~     |
| ~~30~~ done at `263ebd6`                      | ~~T01, T09, T10: the rows the code overtook (`flake.nix`, ADR 0003 and `ratingtest/winpredictor_test.go` exist); drop or reword them~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | ~~Medium~~   | ~~S~~  | ~~Docs~~     |
| ~~31~~ done at `6e8ff3a`                      | ~~T30: re-run `docs-gates freshness . --audit-all` after this report's harvest~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | ~~High~~     | ~~S~~  | ~~Docs~~     |
| ~~32~~                                        | ~~`nix flake check` once, by anyone: I never ran it and the CI never ran~~ done — `nix flake check --no-write-lock-file` printed `all checks passed!` on `b918ede` on 2026-12-15, on `44e8603` on 2026-12-19 and on `054428e` on 2026-12-21                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | ~~High~~     | ~~M~~  | ~~Quality~~  |
| ~~33~~                                        | ~~Refresh the coverage table of `FEATURES.md` when the tree is green~~ done — the coverage table of `FEATURES.md` carries the race run of the final tree of 2026-12-22                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | ~~Low~~      | ~~S~~  | ~~Docs~~     |
| ~~34~~                                        | ~~An index of `docs/status/` (a `README.md` with the live reports)~~ done at `29e73e4`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | ~~Low~~      | ~~S~~  | ~~Docs~~     |
| ~~35~~                                        | ~~File the `unknown flag: --format` message of BuildFlow's golangci-lint step upstream, after a source-level check~~ done — done 2026-12-27: the line is the open issue `LarsArtmann/BuildFlow#141`, filed on 2026-12-05; at BuildFlow `fa0eff3f8` the probe fails open and the lint step passes (CHANGELOG.md, the purge of T89)                                                                                                                                                                                                                                                                                                                                                                                                                                                          | ~~Low~~      | ~~S~~  | ~~Tooling~~  |
| ~~36~~                                        | ~~T15: benchmarks per system, unchanged~~ done — one benchmark file per system since 2026-12-23 (`b78c9ab`, `1e4297d`, `ffaa4af`, `2b906ff`, `b7bc2ac`, `f2483a1`, `8f3e392`) and the three batch fits since 2026-12-27 (`e2f5487`, `9e99352`, `1fc415d`), listed in `CHANGELOG.md`; the T15 row left `TODO_LIST.md` in `b5e501f`                                                                                                                                                                                                                                                                                                                                                                                                                                                          | ~~Low~~      | ~~L~~  | ~~Quality~~  |

## g) Questions I cannot answer myself

1. **May the public API change for the data model before `v0.1.0`?** Two steps
   replace working signatures: `RatePeriod(player, opponents, outcomes)` becomes
   `RatePeriod(player, games ...Game)` in `glicko` and `glicko2`, and `Add`,
   `AddTie` of `bradleyterry` and `davidson` return an error. No tag and no
   remote exist, so it is possible today and expensive tomorrow. ADR 0001 and
   ADR 0004 do not cover it, and the previous report's question about public
   helpers is still open. Do you want these two changes?
2. **Which sentinel rejects a skill whose uncertainty is not positive?** Today
   it is the package's `ErrInvalidOption`; I propose one core sentinel for an
   unusable skill value, which renames `rating.ErrNonFiniteSkill`. ADR 0004
   lists a skill and a setting as different kinds of rejected data but keeps one
   family for both, so the record does not decide it. Do you want one sentinel,
   and may the old name go?
3. **Who owns the four red packages?** Commit `6cff843` of another session
   changed the messages and left five tests failing. I can see the failures, not
   whether that session is still running and about to fix them. If nobody is,
   item 1 of section f is a thirty-minute fix and I would do it first; if
   somebody is, my editing the same five files would collide.
