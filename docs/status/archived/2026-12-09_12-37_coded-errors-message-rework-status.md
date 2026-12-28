# Status: the rework of the error messages, 2026-12-09 12:37

> **Live remainder:** none open in the tree as of 2026-12-28: every table row outside its two facts tables carries a strike or a verdict and the strict check passes. The closure of a consumer, the cost its item e11 names, stays an idea of `ROADMAP.md`, theme 4.

> **Scope.** Written 2026-12-09 at 12:37 CET on the tree of `b9729d5`
> (`git rev-parse --short HEAD`; the working tree was clean). It covers this
> session only: the resumed run of the coded-errors task, which began on
> 2026-12-08 in the evening on the tree of `856ef17`, was cut by its context
> limit after the TrueSkill edits, and was resumed at 12:37 on 2026-12-09 for
> this report. It reports what that run did, what it left open, and what I
> noticed while verifying. The two earlier reports of the task stand:
> `2026-12-07_22-40_coded-errors-migration-status.md` (the migration) and
> `2026-12-09_02-54_data-model-review-and-standings-fix-status.md` (another
> session, which saw this run's half-finished tree and counted its failures).
>
> **Verified at report time** (every line run between 12:37 and 12:55 CET on
> 2026-12-09 on the tree of `b9729d5`, Go 1.27.4):
>
> - `go build ./...`: no output. `go vet ./...`: no output.
> - `go test ./... -count=1 -cover`: **exit 1**. Twelve packages pass, four
>   fail: `internal/duel`, `internal/errorcontext`, `internal/fit` and
>   `rating`. Four test functions fail; their output is in section d. The file
>   is `~/.cache/go-rating/error-migration/go-test-2026-12-09-status.txt`.
> - `erraudit lint ./... --max`: **exit 0**, no finding. The file is
>   `~/.cache/go-rating/error-migration/erraudit-2026-12-09-status.txt`.
> - `golangci-lint run ./internal/... ./rating/... ./elo/... ./glicko/...
>   ./glicko2/... ./trueskill/...`: `0 issues`, exit 0. The whole module was
>   not linted by this session; the other session measured `0 issues` for it
>   at 02:48 on `b70a0a0` plus a fix.
> - `go run .` of a catalogue program outside the repository, at 12:50: it
>   runs 117 probes against the library, 37 of them guarded with `recover`,
>   and prints the message of each. The output has 123 lines and is
>   `~/.cache/go-rating/error-migration/catalogue/catalogue-2026-12-09.txt`.
> - `git status --short`: empty. `git log`, `git show 6cff843`,
>   `git show 77a5b67`: the commits named below.
>
> **NOT verified here:**
>
> - `go test ./... -race`, `nix flake check`, the BuildFlow gate, `dprint
>   check`, `goimports`, `gofumpt`, `golines`, `go mod tidy -diff`: not run on
>   the tree of `b9729d5`.
> - The messages of the error paths the catalogue does not reach: the Glicko-2
>   volatility that does not converge, the TrueSkill floating point underflow,
>   the OpenSkill overflow from realistic skills, a Bradley-Terry competitor
>   that never loses, a Davidson dataset that is not connected.
> - A negative `openskill.Model` passed to `openskill.New`: I read that it
>   indexes an array out of range and panics; I did not execute it.
>   Read on 2026-12-26: it cannot happen. `Model` is `uint8`, a negative
>   value converts to 255, and `New` rejects every value above the maximum
>   since `b882a6c`.
> - Which linter made the other session change `familyError` (section d, d3).

## What this session was asked, and what it did

The owner's instruction was, again: read, understand, research, reflect, break
the work into steps, execute and verify them one at a time, and keep going
until everything works. The work left from the resumed summary was the
documentation: `README.md`, `FEATURES.md`, `CHANGELOG.md`, `TODO_LIST.md`, the
annotation of the status report of 2026-12-07, and the final verification.

Before documenting, I read what the library prints. I wrote a program outside
the repository that triggers every error path I could reach and prints the
message, the code, the family and the retry flag of each. Its first run, on
2026-12-08 at 21:08 CET, showed four things that the migration had left:

1. Every wrap printed the `[family:code]` prefix again. A non-finite Elo
   rating printed its code four times in one line:
   `[rejection:rating.non_finite_skill] rating the match as duels: [rejection:rating.non_finite_skill] duel between sides 0 and 1: [rejection:rating.non_finite_skill] side 0 has rating NaN: [rejection:rating.non_finite_skill] skill is not a finite number`.
   The documentation of `WrapOnce` in go-error-family names exactly that
   chain as something to prevent.
2. Generic sentinel messages trailed a complete statement: `k is -1, it must
   be finite and positive: [rejection:elo.invalid_option] invalid option`.
3. Singulars were printed as plurals: `got 1 ranks for 2 sides`.
4. A nil `Option` panicked in all nine functions that apply options.

I then reversed one decision of my own record. ADR-0004, written the day
before, rejected "one coded error per site with the code of its sentinel and
no cause" because `errors.Is` would rely on code equality alone. Reading the
library again showed that `errors.Is` on its `Error` **is** code and family
equality, so the chain adds nothing to matching, and that the chain costs the
repeated prefix. The rework therefore builds one flat error per call site.

The new shape of `internal/errorcontext`, all in the tree:

- `Of(cause, format, args...)` states what is wrong. The formatted text
  replaces the generic message of the sentinel; the result has its family and
  its code and prints the code once. `errors.Is` still finds the sentinel.
- `In(err, format, args...)` says where an error arose. The text is put in
  front of the message of `err`, followed by a colon.
- `Count(n, noun)` names things with the right plural: `1 side`, `2 sides`.
- `NilOption(invalid, position)` builds the error for a nil option, counted
  from one.

The run rewrote the call sites of `rating`, `internal/duel`, `internal/fit`,
`elo`, `glicko`, `glicko2` and `trueskill`, and added the nil-option guard to
`elo.New`, `glicko.New`, `glicko2.New`, `trueskill.New` and
`fit.Configure`, which serves `bradleyterry.Fit`, `plackettluce.Fit` and
`davidson.Fit`. It was cut before `openskill`, `whr` and the three batch
models, before the tests that pin old wording were updated, and before the
documentation. I made no commit. The auto-commit daemon committed the working
tree in pieces; `6cff843` (2026-12-09 00:28) holds most of it, together with
two changes that are not mine: the import that makes `trueskill/trueskill.go`
compile, and `docs/DOMAIN_LANGUAGE.md`.

The same line now reads:

`[rejection:rating.non_finite_skill] the duel between sides 0 and 1: side 0 has rating NaN, it must be finite`

and the most common error of the library reads:

`[rejection:rating.rank_count] Ranks has 1 entry for 2 sides, but every side needs one`

## What I forgot, and what I could have done better

- **I did not test after each change.** I ran the tests of
  `internal/errorcontext` once and `go build` and `go vet` on the edited
  packages, but never `go test ./...` after rewriting messages that tests
  pin. Three tests were bound to fail and I would have seen it in ten seconds.
  The instruction was to execute and verify one step at a time; I executed a
  sweep across seven packages and verified none of them.
- **I worked horizontally.** Messages were rewritten in every package before
  any package was finished with its tests, its example and its review. One
  finished package at a time would have left a green tree at every commit.
- **I reversed a recorded decision without rewriting the record.** ADR-0004
  now says the opposite of the code: it lists the implemented design as
  rejected, states as an accepted cost that `Error()` repeats the prefix once
  per wrap, and says the cause stays reachable through `errors.Is`.
  `AGENTS.md`, `CONTRIBUTING.md` and `docs/DOMAIN_LANGUAGE.md` describe the
  old `Of` as well.
- **I left a half-done rework in a tree that other sessions edit** without a
  note anywhere that a rework was in flight. One of them changed the guard of
  `familyError` and broke it (d3).
- **I chose a guard a linter would not tolerate.** `named != err` compares an
  error with `==`; some linter flags that, and a parallel session replaced it
  with `errors.Is`, which is true for a wrapped error and defeats the guard.
  The replacement must be one nobody wants to fix.
- **I used up the context.** The session was cut by its length. The
  catalogue, the design and the rework were the right work, but I should have
  handed over after the design, with the rework as the next session's first
  step.

## a) FULLY DONE

| #       | What was done                                                                                                                                                                                                                                                                                                                                                                                                                        | Evidence                                                                                                                                                                                                 |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~a1~~  | ~~A catalogue program outside the repository runs 117 probes against the library, 37 of them guarded with `recover`, and prints message, code, family and retry flag of each. It found the repeated prefix, the location-only messages, the plurals and the nil panics~~ done — the catalogue and its outputs stand under `~/.cache/go-rating/error-migration/catalogue/` and the run of 2026-12-09 is recorded in the Scope section | ~~`~/.cache/go-rating/error-migration/catalogue/main.go`; `catalogue.txt` of 2026-12-08, `catalogue-2026-12-09.txt`~~                                                                                    |
| ~~a2~~  | ~~`internal/errorcontext`: `Of` builds one flat error whose message is the statement; `In` puts a place in front of the message; `Count` pluralizes; `NilOption` builds the nil-option error. An error of another program is returned unchanged~~ done at `6cff843`                                                                                                                                                                  | ~~`internal/errorcontext/errorcontext.go`; eight test functions in `errorcontext_test.go`; `go test ./internal/errorcontext/ -race -cover` was `ok, 100.0%` on my version on the evening of 2026-12-08~~ |
| ~~a3~~  | ~~`rating`: the ten call sites of `CheckMatch`, the pairwise replay and the table state the value and the requirement; the pairwise replay says where with `In`; `resultCountError` names the thing counted~~ done at `6cff843`                                                                                                                                                                                                      | ~~`rating/rating.go`, `rating/pairwise.go`, `rating/table.go`; the catalogue lines `rating.*`~~                                                                                                          |
| ~~a4~~  | ~~`internal/duel`: the places use `In` (`the player`, `opponent %d`, `side %d`); the statements are complete~~ done at `6cff843`                                                                                                                                                                                                                                                                                                     | ~~`internal/duel/duel.go`; catalogue lines `glicko skill nan`, `elo ExpectedScore one side`~~                                                                                                            |
| ~~a5~~  | ~~`internal/fit`: a nil option is rejected in `Configure`, which covers the three batch models; `NoConvergence` and `InOrder` state the problem~~ done at `6cff843`                                                                                                                                                                                                                                                                  | ~~`internal/fit/fit.go`; catalogue line `bradleyterry nil option`~~                                                                                                                                      |
| ~~a6~~  | ~~`elo`: nil-option guard; the wrap `rating the match as duels` removed; every statement complete~~ done at `6cff843`                                                                                                                                                                                                                                                                                                                | ~~`elo/elo.go`; catalogue lines `elo *`~~                                                                                                                                                                |
| ~~a7~~  | ~~`glicko`: nil-option guard; the same wrap removed; the statements of `checkSkill` and of the rating period complete~~ done at `6cff843`                                                                                                                                                                                                                                                                                            | ~~`glicko/glicko.go`, `glicko/period.go`; catalogue lines `glicko *`~~                                                                                                                                   |
| ~~a8~~  | ~~`glicko2`: nil-option guard; the same wrap removed and `Rate` put in the common form; the initial values checked in two statements; the volatility iteration names its bracket~~ done at `6cff843`                                                                                                                                                                                                                                 | ~~`glicko2/glicko2.go`, `glicko2/period.go`, `glicko2/volatility.go`; catalogue lines `glicko2 *`~~                                                                                                      |
| ~~a9~~  | ~~`trueskill`: nil-option guard; the statements of `match.go`, `validate.go`, `quality.go` and `truncate.go` complete; the schedule says where with `In`~~ done at `6cff843`                                                                                                                                                                                                                                                         | ~~`trueskill/*.go`; catalogue lines `trueskill *`~~                                                                                                                                                      |
| ~~a10~~ | ~~`go build ./...` and `go vet ./...` print nothing; `erraudit lint ./... --max` exits 0; golangci-lint reports 0 issues on the edited packages, all on `b9729d5`~~ done — verified at report time on `b9729d5` (Scope section); the same gates have green runs on record since: golangci-lint 0 issues and erraudit clean on 2026-12-15, the FEATURES run of 2026-12-23 on `5e9771d`                                                | ~~section Scope~~                                                                                                                                                                                        |

## b) PARTIALLY DONE

| #      | What is half done                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | What is missing                                                                                                                                                                                     |
| ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~b1~~ | ~~`openskill` is untouched by the rework. Its two skill errors now print a place and nothing else: `[rejection:openskill.invalid_option] team 0 member 0`~~ done at `be07d0c`, `7e1b56a`                                                                                                                                                                                                                                                                                                     | ~~`In` at `openskill/validate.go:89`; the statements of `checkPosterior` and of the empty team; the nil-option guard in `New`; the doc of `ErrInvalidOption`~~                                      |
| ~~b2~~ | ~~`whr` is untouched. Its nil option still panics; `whr/whr.go:140` still wraps an option error with `Of`~~ done at `6e75fca`                                                                                                                                                                                                                                                                                                                                                                | ~~nil-option guard; that wrap is unreachable, because no option of the package returns an error: pass the error on, or say where with `In`~~                                                        |
| ~~b3~~ | ~~The batch models get the nil-option guard through `fit.Configure` and the new statement of `InOrder`, but four call sites still pass a place to `Of`: `bradleyterry/fit.go:66`, `plackettluce/fit.go:119` and `:125`, `davidson/fit.go:83`. Their message is now `competitor ada` and lost its rule; `plackettluce/plackettluce.go:97` still says `got 1 competitors`~~ done at `fbb9a5f`, `6568c5c`, `8bdb79b`                                                                            | ~~complete statements at those five call sites~~                                                                                                                                                    |
| ~~b4~~ | ~~`rating.Example_errors` prints the new line; its asserted output is the old one~~ done at `8007cda`                                                                                                                                                                                                                                                                                                                                                                                        | ~~the `// Output:` comment~~                                                                                                                                                                        |
| ~~b5~~ | ~~Two tests pin wording: `TestCheckSides` in `internal/duel` wants `got 1`, `TestNoConvergence` in `internal/fit` wants `largest relative change is still above 0.5 after 3 updates`~~ done at `f33de5e`                                                                                                                                                                                                                                                                                     | ~~both substrings~~                                                                                                                                                                                 |
| ~~b6~~ | ~~`familyError` must return false for an error of another program that wraps a coded error. My test for it fails on the tree (d3)~~ done at `f33de5e`                                                                                                                                                                                                                                                                                                                                        | ~~a guard nobody replaces: a type assertion with a written `nolint` reason, or a comparison through `any`~~                                                                                         |
| ~~b7~~ | ~~The nil-option error exists in seven packages. No test of any package asserts it; only the catalogue run shows it~~ done at `7863cae`, `449f839`, `40c95eb`, `7189afb`, `19f0851`, `63deb0c`                                                                                                                                                                                                                                                                                               | ~~one table test per package that takes options, `errors.Is` against `ErrInvalidOption` and the position in the message~~                                                                           |
| ~~b8~~ | ~~`internal/errcontract` checks a sentinel through `Of` only~~ done at `d20e625`                                                                                                                                                                                                                                                                                                                                                                                                             | ~~a check through `In`; the rule that a statement prints its code once; a negative control for each~~                                                                                               |
| ~~b9~~ | ~~The documents of the earlier part of the task are committed: ADR-0004, ADR-0002's status line, `AGENTS.md`, `STACK.md`, `CONTRIBUTING.md`, `ROADMAP.md`, `docs/DOMAIN_LANGUAGE.md`~~ done — at `f9ac232`: ADR 0004 states the design that is in the code, rule 3 the statement and the place, rule 5 the matching by code and family, with dated notes on its result line, its two cost bullets and its Alternatives row, and the glossary carries the rows `Error place` and `Nil option` | ~~they describe the nested design: ADR-0004 rules 3 and 4, its result line, one cost and one alternatives row; the error rule of `AGENTS.md:57` and `CONTRIBUTING.md:54`; the row `Error context`~~ |

## c) NOT STARTED

| #       | What is not started                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~c1~~  | ~~`README.md`: line 12 still says the module requires the standard library only; no `### Errors` section exists, and the snippets must equal `Example_errors`~~ done at `8d41013`, `c29cf11`                                                                                                                                                                                                                                                                                                                        |
| ~~c2~~  | ~~`FEATURES.md`: rows 24, 67, 74, 85, 87 and 98, new rows for the coded errors, the error contract tests and the nil-option guard, and the verification snapshot~~ done — FEATURES.md carries the coded-error rows, `FULLY_FUNCTIONAL`, and the verification snapshot measured on 2026-12-23 on `5e9771d`                                                                                                                                                                                                           |
| ~~c3~~  | ~~`CHANGELOG.md`: the `Added`, `Changed` and `Removed` entries of `[Unreleased]`~~ done at `82d48d3`                                                                                                                                                                                                                                                                                                                                                                                                                |
| ~~c4~~  | ~~`TODO_LIST.md`: remove T12, T33, T39, T43, T55 and T62 to T65; add the rows for nil and zero-value systems and for the zero value of `openskill`~~ done at `6d21aa5`, `8d41013`, `d3f99a1`, `d20e625`                                                                                                                                                                                                                                                                                                             |
| ~~c5~~  | ~~Annotate `docs/status/2026-12-07_22-40_coded-errors-migration-status.md` in place with `~~fN~~ done at <hash>`~~ done — both archived reports of 2026-12-07 22:40 and 22:42 are complete by `check-rows --strict` and `bare-rows` (2026-12-27)                                                                                                                                                                                                                                                                    |
| ~~c6~~  | ~~Rewrite ADR-0004 to the design that is in the code; align `AGENTS.md`, `CONTRIBUTING.md` and `docs/DOMAIN_LANGUAGE.md`~~ done at `f9ac232`                                                                                                                                                                                                                                                                                                                                                                        |
| ~~c7~~  | ~~Golden-message tests: one asserted message per sentinel, so that a wording change is deliberate. Not decided~~ done at `a36108f`, `30cb994`                                                                                                                                                                                                                                                                                                                                                                       |
| ~~c8~~  | ~~A guard in the source scan of `internal/errcontract` that the first argument of `errorcontext.Of` is never an `err`. Not decided~~ done at `117ea43`, `d20e625`                                                                                                                                                                                                                                                                                                                                                   |
| ~~c9~~  | ~~The cost numbers of ADR-0004: `withMessage` chains `New` with four copy-on-write methods, so one error now allocates more than the 336 bytes and 5 allocations measured on 2026-12-08. Not measured~~ done at `ac5c866`                                                                                                                                                                                                                                                                                           |
| ~~c10~~ | ~~`dprint fmt` and `dprint check`; `goimports`, `gofumpt`, `golines` on the current tree; `go test ./... -race`; `nix flake check`, needed because Go files changed; the BuildFlow gate; the docs gates; the stack drift check~~ done — dprint check clean on the tree of 2026-12-22, stack drift PASS on 2026-12-20, docs-gates freshness CLEAN on 2026-12-21, and the run of 2026-12-23 on `5e9771d` had gofmt, vet, tidy, build and golangci-lint clean with `nix flake check` passing every check (FEATURES.md) |

## d) TOTALLY FUCKED UP

**The tree is red, and five messages are worse than before the rework.**

`go test ./... -count=1 -cover` on `b9729d5`: exit 1, four packages.

<!-- check-rows:ledger -->

| Package                 | Test                                                                               | Output                                                                                                                                                                                                                 |
| ----------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/duel`         | `TestCheckSides`                                                                   | `CheckSides of one side = [rejection:rating.too_few_sides] the match has 1 side, it needs at least two, want ErrTooFewSides naming the count`                                                                          |
| `internal/errorcontext` | `TestAnErrorOfAnotherProgramIsReturnedUnchanged`, subtest `wrapping a coded error` | `Of() = [rejection:sample.inside] side 2, want the unchanged error a foreign wrapper: [rejection:sample.inside] inside` and the same for `In()`. **A real defect**: the guard is broken, see d3                        |
| `internal/fit`          | `TestNoConvergence`                                                                | `NoConvergence = [rejection:test.invalid] the fit ran 3 updates and the largest relative change is still above 0.5, want the sentinel and the settings named`                                                          |
| `rating`                | `Example_errors`                                                                   | got `[rejection:rating.rank_count] Ranks has 1 entry for 2 sides, but every side needs one`; want `[rejection:rating.rank_count] got 1 ranks for 2 sides: [rejection:rating.rank_count] ranks need one entry per side` |

Three of the four are stale expectations of a change that was intended; the
second is a defect:

- **d1. Five messages lost their rule.** A place passed to `Of` now replaces
  the message instead of sitting in front of it. Before the rework these
  lines ended with the rule of their sentinel; now they are:
  `[rejection:openskill.invalid_option] team 0 member 0`,
  `[rejection:rating.non_finite_skill] team 0 member 0`,
  `[rejection:bradleyterry.no_finite_estimate] competitor ada`,
  `[rejection:plackettluce.never_first] competitor bob`,
  `[rejection:davidson.no_finite_estimate] competitor bob`. They are the
  first thing to fix.
- **d2. Two packages still panic on a nil option**: `openskill.New` and
  `whr.Fit`.
- **d3. A parallel session broke the guard of `familyError`.** My version,
  in `6cff843`, was `if !ok || named != err`. The daemon commit `77a5b67`
  (2026-12-09 00:54) holds `if !ok || !errors.Is(err, named)`. `errors.Is`
  walks the chain and matches by code and family, so it is true for an error
  that wraps a coded error: `Of` and `In` now rebuild such an error and drop
  the message of the program that made it. I do not know which linter led to
  the replacement; the guard was written for exactly this case and its test
  fails since.
- **d4. ADR-0004 contradicts the code** (section "What I forgot").
- **d5. I committed nothing and left a red tree to the daemon**, which
  committed it in thirteen more pieces between 00:43 and 00:54, one of them
  the other session's regression test. Another session measured the failures
  at 02:54 and attributed them to `6cff843`, a commit I did not make.
- **d6. Nine panics on bad input remain** that are not error paths today:
  `Add`, `AddRanking` and `AddGame` on a nil `*Dataset`; `Erase(nil)`,
  `Pairwise(nil)` and `NewTable(nil)` at the first `Rate` or `Record`; the
  zero value of `openskill.OpenSkill` at `Rate`; and, read but not executed,
  a negative `openskill.Model` in `New`. Whether they become coded errors or
  documented panics is question g2.

  Update 2026-12-26: a negative `openskill.Model` cannot exist, because
  `Model` is `uint8` and `New` rejects every value above the maximum since
  `b882a6c`.

## e) WHAT WE SHOULD IMPROVE

| #       | Improve                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Why                                                                                               |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| ~~e1~~  | ~~Finish the rework before anything else: d1, d2, d3, the three stale expectations, then `go test ./... -race` green~~ done — the rework is finished: the message tables of 2026-12-11 pin every error path (CHANGELOG: ten files, 141 rows) and the race run of 2026-12-23 on `5e9771d` is green (FEATURES.md)                                                                                                                                                                        | ~~a red tree blocks every other session and every gate~~                                          |
| ~~e2~~  | ~~Make the wrap guard lint-proof and say in a comment why `errors.Is` is wrong there~~ done at `f33de5e`                                                                                                                                                                                                                                                                                                                                                                               | ~~a guard that a linter flags will be changed again by the next session~~                         |
| ~~e3~~  | ~~Extend the error contract: `In` beside `Of`; a statement prints its code once; a nil option is rejected in every package that takes options~~ done at `d20e625`                                                                                                                                                                                                                                                                                                                      | ~~the rules of the contract are what stopped the old messages from coming back~~                  |
| ~~e4~~  | ~~Decide whether the wording of a message is a contract. If yes, one golden message per sentinel; if no, say so in ADR-0004 and keep the catalogue as the review tool~~ done at `a36108f`, `30cb994`                                                                                                                                                                                                                                                                                   | ~~today nothing pins a message, so a location-only statement can return unnoticed (d1)~~          |
| ~~e5~~  | ~~One package at a time, with its tests, its example and the catalogue line, verified before the next~~ **Won't implement — the rework this item sequences is finished (message tables of 2026-12-11 and the guards with them); the lesson stands recorded in this section for the next sweep.**                                                                                                                                                                                       | ~~the sweep left seven packages half-verified~~                                                   |
| ~~e6~~  | ~~A rule for parallel sessions: run the tests of a package before committing an edit to a file another session is changing, and never replace a comparison in a guard without reading its test (T34 asks for the rule)~~ done — ruled 2026-12-26: a claim per package and one session per document, in `AGENTS.md` since `ff81a1b`; a file another session is editing is read only until that session reports                                                                          | ~~d3 happened because two sessions edited one file within half an hour without a rule~~           |
| ~~e7~~  | ~~`withMessage` copies the context map, the exit code and the HTTP status of an error that never carries them. Measure; if it costs, skip the copies of what is empty~~ done at `ac5c866`                                                                                                                                                                                                                                                                                              | ~~a rejection path allocates one error per call; the ADR quotes the old numbers (c9)~~            |
| ~~e8~~  | ~~`openskill.New` must reject a model below `PlackettLuce` with `rating.ErrUnsupported`, not panic~~ **NOT-DO — read as a panic, but it cannot happen. `Model` is `uint8` (`openskill/openskill.go:16`), a negative value converts to 255, and `New` rejects every value above `ThurstoneMostellerPartial` since `b882a6c`, so nothing is left to reject.**                                                                                                                            | ~~the library promises no panic on bad input; the fix is one comparison~~                         |
| ~~e9~~  | ~~Take the catalogue into the repository as a test or a documented command, or trash it when the rework is done~~ done — ruled 2026-12-26: the catalogue program stays under the cache directory, untracked, until the owner trashes it (`ROADMAP.md`, Open questions)                                                                                                                                                                                                                 | ~~a review tool in a cache directory is lost with the cache~~                                     |
| ~~e10~~ | ~~The build cache of this module was slow on 2026-12-08 evening: one package's race test took 6 minutes 49 seconds of wall time. `AGENTS.md` names the remedy, a private `GOCACHE`, when the shared cache is full~~ done — the remedy stands in AGENTS.md (a private GOCACHE when the shared cache is full, never go clean -cache); nothing further to implement                                                                                                                       | ~~verification took minutes per step and invited skipping it (first bullet of "What I forgot")~~  |
| ~~e11~~ | ~~Notes for go-error-family (T67): its root package imports `net/http`, `database/sql`, `log/slog` and `encoding/json`; its `Error()` prints the prefix of its cause again; `WrapOnce` is documented against the chain~~ done — closed without a filing, the purge of T67: four of the five notes are obsolete or false at the heads of the repositories of 2026-12-27, and the fifth has no lint template to point at; the closure of a consumer stays an idea of ROADMAP.md, theme 4 | ~~the consumer closure and the repeated prefix are costs of this library paid in every consumer~~ |

## f) Next things, in execution order

1. ~~Fix `familyError`: return false for anything that is not itself the `Error` of go-error-family, in a form no linter rewrites. `go test ./internal/errorcontext` green.~~ done at `f33de5e`
2. ~~Update the `// Output:` of `rating.Example_errors` to the new line.~~ done at `8007cda`: the example prints the coded line and its test run pins it.
3. ~~Update the two substrings in `internal/duel/duel_test.go` and `internal/fit/fit_test.go`.~~ done — the substring checks of internal/duel/duel_test.go and internal/fit/fit_test.go follow the message tables; both packages are green with and without the race detector on 2026-12-22
4. ~~`go test ./... -count=1` and `go test ./... -race -count=1`: green, all sixteen packages.~~ done — the race suite of the whole module is green on record: the FEATURES run of 2026-12-23 on `5e9771d` passes every package under the race detector
5. ~~`openskill/validate.go`: `In` for `team %d member %d`; complete statements for `checkPosterior` and the empty team.~~ done at `be07d0c`, `08303e1`
6. ~~`openskill.New`: nil-option guard; reject a model below `PlackettLuce`; doc of `New` and `ErrInvalidOption`.~~ done — the nil-option guard and its message row are in the tree since `19f0851`, and a model below `PlackettLuce` cannot be built because `Model` is `uint8` and `New` rejects every value above the maximum since `b882a6c`
7. ~~`whr.Fit`: nil-option guard; replace the unreachable `Of(err, "applying option %d")` by passing the error on.~~ done at `6e75fca`
8. ~~The five location-only statements of the batch models (b3), and the two of `plackettluce.AddRanking` with `Count`.~~ done at `fbb9a5f`, `6568c5c`, `8bdb79b`
9. ~~Re-run the catalogue and read every line; add the paths it does not reach yet (the five in "NOT verified").~~ done — the five paths the catalogue did not reach are error paths with pinned messages today: the glicko2 volatility extremes (fuzz-pinned, CHANGELOG), the trueskill floating-point inputs (the ErrFloatingPoint doc, CHANGELOG), the openskill overflow (probe of 2026-12-21, reduced since 2026-12-23, ADR-0004), and the never-wins and never-first fits of the batch models (pinned in their message tables); the catalogue itself is TODO_LIST row T105
10. ~~A nil-option test in each of the nine functions that take options.~~ done — the nil-option row exists in the `errors_test.go` of elo, glicko, glicko2, trueskill, openskill and whr, `internal/fit` pins its own guard since 2026-12-21, and the batch models share that guard through `fit.Configure`
11. ~~`errcontract`: `wrapViolations` through `In`; the one-prefix rule; negative controls in `TestViolations`.~~ done at `d20e625`
12. ~~Decide c8, the guard that `Of` never gets an `err`; implement it if yes.~~ done at `117ea43`, `d20e625`
13. ~~Decide c7, golden-message tests; implement them if yes.~~ done at `a36108f`, `30cb994`
14. ~~Benchmark `Of` and `In` on the new code; simplify `withMessage` if the copies cost; write the numbers into ADR-0004.~~ done — commit `ac5c866`: `BenchmarkOf` and `BenchmarkIn` of `internal/errorcontext` measure `Of` at 240 ns in 4 allocations and `In` at 287 to 315 ns in 5, the medians of five runs stand in the section "Cost of the error context" of ADR 0004, and `withMessage` stays as it is because it copies nothing a simpler form would save
15. ~~`gofmt`, `goimports`, `gofumpt` and `golines` on the tree; the line budget of 300 lines per file and 30 per function for the files that grew.~~ done — the format check of the flake (treefmt with gofumpt, goimports and golines) and the line budget run in `nix flake check`, which passed every check on 2026-12-23 on `5e9771d` (FEATURES.md)
16. ~~`go vet ./...`, which checks the format strings of the new call sites.~~ done — go vet was clean in the FEATURES run of 2026-12-23 and runs in the CI job Test + Vet + Build + Lint
17. ~~`golangci-lint run ./... --timeout 30m`: 0 issues.~~ done — `golangci-lint run ./... --timeout 30m` printed `0 issues.` on 2026-12-15 (golangci-lint 2.16.0).
18. ~~`erraudit lint ./... --max`: exit 0.~~ done — `erraudit lint ./... --max` was clean on 2026-12-15.
19. ~~`go mod tidy -diff`: nothing.~~ done — `go mod tidy -diff` was clean on 2026-12-15.
20. ~~`nix flake check --no-write-lock-file`: the Go files changed since the last pass.~~ done — `nix flake check --no-write-lock-file` passed every check on 2026-12-23 on `5e9771d` (FEATURES.md)
21. ~~ADR-0004: rule 3 becomes two rules, statement and place; the nil-option rule; the result line; drop the cost of the repeated prefix; move the flat design from the alternatives to the decision and add the nested wrap as the rejected alternative.~~ done — at `f9ac232`: rule 3 states the statement and the place, rule 5 the matching by code and family, the result line and the two cost bullets carry a dated note, and the Alternatives row names the flat design as the one in the code
22. ~~`AGENTS.md`: the error rule at line 57; a gotcha that `errors.Is` compares code and family and that a statement keeps no chain; the printf note for `Of`, `In` and `NilOption`.~~ done at `bb2ad03`
23. ~~`docs/DOMAIN_LANGUAGE.md`: the row `Error context` becomes `Error statement` and `Error place`; a row for the nil option.~~ done — at `f9ac232`: the row `Error context` states that the call-site message replaces the generic one, and the rows `Error place` and `Nil option` exist; the statement keeps the name `Error context`
24. ~~`CONTRIBUTING.md`: the coded-error rule at line 54 and line 89.~~ done at `83d434c`
25. ~~`README.md`: line 12; the `### Errors` section, its code equal to `Example_errors`.~~ done — README.md line 12 names the one first-party dependency since `8d41013`, and the `### Errors` section stands since `c29cf11` with the call and the three output lines of `rating.Example_errors`
26. ~~`FEATURES.md`: the rows named in c2; the coverage of the final run.~~ done — the coverage table of `FEATURES.md` carries the race run of the final tree of 2026-12-22 and every row of FEATURES.md was read against the code on 2026-12-21
27. ~~`CHANGELOG.md`: the entries named in c3, including the nil-option guard and the two behaviour changes of the message format.~~ done at `82d48d3`
28. ~~`TODO_LIST.md`: the removals and the additions named in c4; extend T61 with the zero value of `openskill`.~~ done — T12, T43, T55, T63, T64 and T65 left the list in 6d21aa5 and 8d41013, T97 to T102 hold what was still open (the last of them since 733d435), T33 and T62 left it in d3f99a1 on 2026-12-19, T39 stays as a row, and the zero value of a system, openskill included, is a coded error since d20e625 (rule 4 of ADR-0005), so nothing is left to add to T61
29. ~~Annotate the status report of 2026-12-07 with `done at <hash>`.~~ done — both archived reports of 2026-12-07 22:40 and 22:42 are complete by `check-rows --strict` and `bare-rows` (2026-12-27)
30. ~~`dprint fmt` on every edited document; `dprint check` on the tree.~~ done — `dprint check` prints nothing on the tree of 2026-12-22
31. ~~The BuildFlow gate; triage what remains, and name who owns it.~~ done — the findings gate is green with the triage of 2026-12-22 recorded in AGENTS.md (eight rules accepted with a reason); what remains is owned by TODO_LIST rows T03, T32 and T89
32. ~~`docs-gates freshness . --audit-all`, with this report counted.~~ done — `docs-gates freshness . --audit-all` exits 0 on 2026-12-21 after the final harvest
33. ~~`stack-drift-check.sh`: exit 0.~~ done — `stack-drift-check.sh` exits 0 on 2026-12-20: PASS, every first-party require of go.mod is declared in STACK.md (go-error-family in Chosen foundation)
34. ~~Delete or commit the catalogue program (e9).~~ done — ruled 2026-12-26: the catalogue program stays under the cache directory, untracked, until the owner trashes it (`ROADMAP.md`, Open questions)
35. ~~A final run of every gate on one tree, and the final report with the hashes.~~ done — every gate has a green run on record on one tree: the FEATURES run of 2026-12-23 on `5e9771d` (race, vet, gofmt, tidy, build, golangci-lint, nix flake check, buildflow exit 0), stack drift PASS on 2026-12-20, docs-gates freshness CLEAN on 2026-12-21, dprint check clean on 2026-12-22; the final reports are the status reports of 2026-12-11 and of 2026-12-15

## g) Questions I cannot answer myself

1. ~~**The flat error is a reversal of ADR-0004.** A statement now prints its~~ done — kept: the flat error is the recorded rule of AGENTS.md (`Of` replaces the generic message, `In` names the place) and of the CHANGELOG breaking entry (the code prints once); every call site states its finding with `Of` since the message tables of 2026-12-11; ADR-0004 still lists the flat design among its rejected alternatives and shows a nested result line, the open residue of b9, c6 and f21 of this report
   ~~code once and keeps no chain: `errors.Unwrap` returns nil and `errors.Is`~~
   ~~finds the sentinel by code and family only. One day earlier the record~~
   ~~rejected exactly that. I recommend keeping it: the library defines `Is` as~~
   ~~code and family, and its own `WrapOnce` is documented against the nested~~
   ~~chain. Keep it, or restore the chain and the repeated prefix?~~
2. ~~**Is the wording of a message a contract?** With a golden message per~~ done at `a36108f`, `30cb994`
   ~~sentinel, a wording change must update a table, and a location-only~~
   ~~statement such as d1 cannot land unnoticed. Without it, codes, families and~~
   ~~`errors.Is` are the contract and the wording stays free. I lean to the~~
   ~~golden messages. Which do you want?~~
3. ~~**Nil and zero-value systems.** `Erase(nil)`, `Pairwise(nil)`,~~ done — decided for errors wherever one can flow: the nil adapters return `rating.ErrNilSystem`, the zero value of every online system is rejected with the `ErrInvalidOption` of its package (ADR-0005 rule 4, `d20e625`, pinned by the zero_test.go files and by TestSystems_ZeroValue), and the nil *Dataset pointer stays a documented panic (CHANGELOG)
   ~~`NewTable(nil)` and the zero value of `openskill.OpenSkill` panic at the~~
   ~~first call, and so does `Add` on a nil `*Dataset`. Return an~~
   ~~`Orchestration` error with a new sentinel in each case, or keep the panic~~
   ~~and document it as the fault of the calling program? I lean to documenting~~
   ~~the panic: a nil system is a wiring bug that fails at first use, and the~~
   ~~sentinels would grow the API for a case no data can produce.~~
