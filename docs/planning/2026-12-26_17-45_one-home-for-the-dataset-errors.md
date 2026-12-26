# Design note: one home for the errors the four datasets share

Status: design note, the request for its own plan (not started)

Written 2026-12-26 against theme 5 of `ROADMAP.md` (lines 61 to 63) and task T4 of
`docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md` (line 203, rows
T4.1 to T4.3 at lines 420 to 422). The words `Dataset`, `Sentinel error`, `Error code`,
`Error family`, `Rejection`, `Error context`, `Fit`, `Convergence`, `Self-comparison` and
`Connected` follow `docs/DOMAIN_LANGUAGE.md`.

## The inventory

The four batch-model packages declare 29 sentinels, every one a `Rejection`: eight each in
`bradleyterry`, `plackettluce` and `davidson`, five in `whr`. Each is declared as
`var ErrX error = errorfamily.NewRejection("<package>.<condition>", "<what is wrong>")` in
the `var` block at the top of the file named below. The `Message` column is the generic
message of the sentinel; the message a caller reads is the call site's `Error context`,
which replaces it (`docs/adr/0004-coded-errors-and-first-party-dependencies.md`, rule 3).
The `Shared` column marks the three the roadmap names and every other sentinel that two or
more packages share in meaning. Four sites pass the sentinel on bare, with nothing to add
(`docs/adr/0004`, rule 4): both `ErrNoGames` and `ErrNoRankings` returns, and both
`ErrDisconnected` returns; every other site wraps with `errorcontext.Of`.

| Shared       | Package      | Sentinel            | Code                              | Family    | Message                                                                              | Declared at                     | Wrapped by                                                                     | Same meaning in                        |
| ------------ | ------------ | ------------------- | --------------------------------- | --------- | ------------------------------------------------------------------------------------ | ------------------------------- | ------------------------------------------------------------------------------ | -------------------------------------- |
| roadmap      | bradleyterry | ErrNoGames          | `bradleyterry.no_games`           | Rejection | the dataset holds no games                                                           | bradleyterry/bradleyterry.go:32 | bradleyterry/fit.go:109 (Fit, LogLikelihood)                                   | davidson, whr, plackettluce by meaning |
| roadmap      | davidson     | ErrNoGames          | `davidson.no_games`               | Rejection | the dataset holds no games                                                           | davidson/davidson.go:32         | davidson/fit.go:29 (Fit, LogLikelihood)                                        | bradleyterry, whr, plackettluce        |
| roadmap      | whr          | ErrNoGames          | `whr.no_games`                    | Rejection | the dataset holds no games                                                           | whr/dataset.go:24               | whr/whr.go:166 (Fit)                                                           | bradleyterry, davidson, plackettluce   |
| same meaning | plackettluce | ErrNoRankings       | `plackettluce.no_rankings`        | Rejection | the dataset holds no rankings                                                        | plackettluce/plackettluce.go:37 | plackettluce/fit.go:91 (Fit, LogLikelihood)                                    | the ErrNoGames of the other three      |
| roadmap      | bradleyterry | ErrNoConvergence    | `bradleyterry.no_convergence`     | Rejection | the fit did not converge                                                             | bradleyterry/bradleyterry.go:49 | bradleyterry/fit.go:52 (Fit)                                                   | plackettluce, davidson                 |
| roadmap      | plackettluce | ErrNoConvergence    | `plackettluce.no_convergence`     | Rejection | the fit did not converge                                                             | plackettluce/plackettluce.go:54 | plackettluce/fit.go:52 (Fit)                                                   | bradleyterry, davidson                 |
| roadmap      | davidson     | ErrNoConvergence    | `davidson.no_convergence`         | Rejection | the fit did not converge                                                             | davidson/davidson.go:49         | davidson/davidson.go:252 (Fit)                                                 | bradleyterry, plackettluce             |
| roadmap      | bradleyterry | ErrSelfComparison   | `bradleyterry.self_comparison`    | Rejection | a competitor was compared with itself                                                | bradleyterry/bradleyterry.go:22 | bradleyterry/bradleyterry.go:76 (Dataset.Add)                                  | davidson, whr by meaning               |
| roadmap      | davidson     | ErrSelfComparison   | `davidson.self_comparison`        | Rejection | a competitor was compared with itself                                                | davidson/davidson.go:22         | davidson/davidson.go:81 (Add), davidson/davidson.go:106 (AddTie)               | bradleyterry, whr by meaning           |
| same meaning | whr          | ErrSelfGame         | `whr.self_game`                   | Rejection | a competitor plays against themselves                                                | whr/dataset.go:20               | whr/dataset.go:57 (AddGame)                                                    | the ErrSelfComparison of the other two |
| shared       | bradleyterry | ErrInvalidKey       | `bradleyterry.invalid_key`        | Rejection | a competitor does not compare equal to itself                                        | bradleyterry/bradleyterry.go:27 | bradleyterry/bradleyterry.go:98, bradleyterry/bradleyterry.go:103 (Add)        | all four                               |
| shared       | plackettluce | ErrInvalidKey       | `plackettluce.invalid_key`        | Rejection | a competitor does not compare equal to itself                                        | plackettluce/plackettluce.go:32 | plackettluce/plackettluce.go:127 (AddRanking)                                  | all four                               |
| shared       | davidson     | ErrInvalidKey       | `davidson.invalid_key`            | Rejection | a competitor does not compare equal to itself                                        | davidson/davidson.go:27         | davidson/davidson.go:133, davidson/davidson.go:138 (Add, AddTie)               | all four                               |
| shared       | whr          | ErrInvalidKey       | `whr.invalid_key`                 | Rejection | a competitor does not compare equal to itself                                        | whr/dataset.go:22               | whr/dataset.go:82, whr/dataset.go:90 (AddGame)                                 | all four                               |
| shared       | bradleyterry | ErrInvalidOption    | `bradleyterry.invalid_option`     | Rejection | invalid option                                                                       | bradleyterry/bradleyterry.go:20 | bradleyterry/fit.go:34 (Fit)                                                   | all four                               |
| shared       | plackettluce | ErrInvalidOption    | `plackettluce.invalid_option`     | Rejection | invalid option                                                                       | plackettluce/plackettluce.go:25 | plackettluce/fit.go:38 (Fit)                                                   | all four                               |
| shared       | davidson     | ErrInvalidOption    | `davidson.invalid_option`         | Rejection | invalid option                                                                       | davidson/davidson.go:20         | davidson/davidson.go:236 (Fit), davidson/davidson.go:263 (LogLikelihood, tie)  | all four                               |
| shared       | whr          | ErrInvalidOption    | `whr.invalid_option`              | Rejection | invalid option                                                                       | whr/whr.go:46                   | whr/whr.go:110, whr/whr.go:114, whr/whr.go:118, whr/whr.go:132 (Fit)           | all four                               |
| shared       | bradleyterry | ErrMissingSkill     | `bradleyterry.missing_skill`      | Rejection | a competitor of the dataset has no skill                                             | bradleyterry/bradleyterry.go:39 | bradleyterry/fit.go:87 (LogLikelihood)                                         | plackettluce, davidson                 |
| shared       | plackettluce | ErrMissingSkill     | `plackettluce.missing_skill`      | Rejection | a competitor of the dataset has no skill                                             | plackettluce/plackettluce.go:44 | plackettluce/fit.go:66 (LogLikelihood)                                         | bradleyterry, davidson                 |
| shared       | davidson     | ErrMissingSkill     | `davidson.missing_skill`          | Rejection | a competitor of the dataset has no skill                                             | davidson/davidson.go:39         | davidson/fit.go:100 (LogLikelihood)                                            | bradleyterry, plackettluce             |
| shared       | bradleyterry | ErrNoFiniteEstimate | `bradleyterry.no_finite_estimate` | Rejection | a competitor that never wins or never loses has no finite maximum-likelihood ability | bradleyterry/bradleyterry.go:44 | bradleyterry/fit.go:68, bradleyterry/fit.go:71 (Fit)                           | plackettluce, davidson                 |
| shared       | plackettluce | ErrNoFiniteEstimate | `plackettluce.no_finite_estimate` | Rejection | a competitor that never loses has no finite maximum-likelihood ability               | plackettluce/plackettluce.go:49 | plackettluce/fit.go:130 (Fit, LogLikelihood)                                   | bradleyterry, davidson                 |
| shared       | davidson     | ErrNoFiniteEstimate | `davidson.no_finite_estimate`     | Rejection | a competitor that never wins or never loses has no finite maximum-likelihood ability | davidson/davidson.go:44         | davidson/fit.go:80, davidson/fit.go:86 (Fit)                                   | bradleyterry, plackettluce             |
| shared       | bradleyterry | ErrDisconnected     | `bradleyterry.disconnected`       | Rejection | the comparison graph is not connected                                                | bradleyterry/bradleyterry.go:34 | bradleyterry/fit.go:111 (Fit, LogLikelihood)                                   | davidson                               |
| shared       | davidson     | ErrDisconnected     | `davidson.disconnected`           | Rejection | the comparison graph is not connected                                                | davidson/davidson.go:34         | davidson/fit.go:45 (Fit, LogLikelihood)                                        | bradleyterry                           |
| none         | whr          | ErrNegativeDay      | `whr.negative_day`                | Rejection | a game is dated before day zero                                                      | whr/dataset.go:18               | whr/dataset.go:53 (AddGame)                                                    | none                                   |
| none         | plackettluce | ErrNeverFirst       | `plackettluce.never_first`        | Rejection | a competitor is never ranked first, so its ability has no finite estimate            | plackettluce/plackettluce.go:39 | plackettluce/fit.go:122 (Fit, LogLikelihood)                                   | none                                   |
| none         | plackettluce | ErrInvalidRanking   | `plackettluce.invalid_ranking`    | Rejection | a ranking needs at least two distinct competitors                                    | plackettluce/plackettluce.go:27 | plackettluce/plackettluce.go:99, plackettluce/plackettluce.go:106 (AddRanking) | none                                   |

Eight meanings span two or more packages: the empty dataset (one name in three packages,
a second name in the fourth), `Convergence`, the `Self-comparison` (two names, plus
`plackettluce`'s repeated-competitor rejection inside `ErrInvalidRanking`), the invalid
`Key`, the invalid option, the missing skill, the missing finite estimate and the
disconnected graph (`Connected`).

## What a caller sees today

`errors.Is` matches by code and family and walks no chain (`docs/adr/0004`, rule 5), so a
sentinel of one package never matches the error of another: `bradleyterry.ErrNoGames` does
not match `davidson.no_games`. A program that fits two of the four datasets and wants to
treat one condition the same way names every sentinel of that condition, package by
package:

```go
// emptyDataset reports whether either fit rejected its dataset for holding
// nothing; the same condition is four sentinels in four packages.
func emptyDataset(err error) bool {
	return errors.Is(err, bradleyterry.ErrNoGames) ||
		errors.Is(err, davidson.ErrNoGames) ||
		errors.Is(err, whr.ErrNoGames) ||
		errors.Is(err, plackettluce.ErrNoRankings)
}
```

The names even disagree where the meaning is shared: the empty dataset is `no_games` in
three packages and `no_rankings` in the fourth, and the self-comparison is
`self_comparison` in two packages and `self_game` in `whr`.

## The options

**(a) Keep one sentinel per package.** Nothing moves. The four packages keep their
declarations and their codes; the shared machinery stays sentinel-free by taking the
sentinel as an argument: `fit.Configure(options, ErrInvalidOption)`
(`bradleyterry/fit.go:34`), `settings.NoConvergence(ErrNoConvergence)`
(`bradleyterry/fit.go:52`), `fit.InOrder(competitors, skills, ErrMissingSkill)`
(`bradleyterry/fit.go:87`). Codes: unchanged, so every `errors.Is` a caller wrote keeps
matching. Contract checks: `TestEverySentinelDeclarationKeepsTheContract`
(`internal/errcontract/source_test.go:41`), `TestSentinels` and `TestMessages` of each
package stay green with no edit. Layer table: unchanged. Glossary: unchanged. Cost to the
user: one `errors.Is` per package and condition, the block above.

**(b) One sentinel per condition in a shared package the four import.** A new package
declares `ErrNoGames`, `ErrNoConvergence`, `ErrSelfComparison` and the rest; the four
import and re-export or wrap it, and every wrap site changes. One sentinel carries one
code, so either the code names the shared package (`fiterror.no_games`), which breaks the
rule that the code names the package that rejected (`docs/adr/0004`, rule 1, lines 27 to
29) and hides which model rejected, or each package keeps its own code, which one shared
value cannot carry. A plain re-export (`var ErrNoGames = fiterror.ErrNoGames`) fails the
contract twice: the scan requires an exported `Err` variable built by a `New` constructor
with a literal code (`internal/errcontract/source_test.go`, lines 36 to 40), and
`codeViolations` requires the code to start with the declaring package's name
(`internal/errcontract/contract.go`, lines 78 to 83). So (b) is a change to ADR 0004 and
to the scan, not a code move; the unique-code rule stays, the package-prefix rule needs a
carve-out, and the `TestMessages` path tables move while their triggers stay in the four.
Layer table: the new package must sit where the algorithms may import it, below them,
which puts public API at the helpers or mechanisms rank. Glossary: the `Error code` row
loses its "the code names the package" reading. Cost to the user: shorter checks, paid for
with breaking every existing `errors.Is` before the tag and losing the rejecting
package from the code.

**(c) A shared recognizer that keeps the sentinels where they are.** Nothing moves; a new
public package, or a documented recipe, recognizes a condition across the four by reading
the code: `errorfamily.Code(err)` answers `<package>.<condition>`, so a predicate matches
the condition part and the family beside it. Codes: unchanged. Contract checks:
unchanged for the sentinels; the recognizer carries its own table test and learns a
condition when a batch package gains one, which its test can force by reading the four
`errors_test.go` lists the way the declaration scan reads the tree. Layer table: one new
row, the recognizer at the helpers rank, since it imports nothing of the module; the
oracle and the FEATURES row follow (`AGENTS.md`, lines 64 to 65). Glossary: one row for
the recognizer. Cost to the user: one import and one call instead of the `errors.Is`
list; the cheapest shape is no package at all and the ten-line helper of the example
above, written by whoever needs it and shown in the README.

## Recommendation

Recommend (a), with (c)'s recipe documented and no new package now; marked as a
recommendation for the owner to rule on, since the roadmap bullet is open until the owner
closes it.

1. ADR 0004 decides most of the question already: rule 1 fixes the code as
   `<package>.<condition>`, and the roadmap bullet concedes it ("or one per package as
   ADR 0004 decides the codes", `ROADMAP.md`, lines 61 to 63). A shared sentinel cannot
   carry the rejecting package's name, and that name is what tells a caller which model
   rejected in a program that fits several.
2. The duplication is small, owned and accepted twice: ADR 0005, decision 12, accepts the
   sentinel block of a package "because ADR 0004 wants a code to name its package", and
   its cost section states the batch packages do not share one sentinel for a
   self-comparison and "ADR 0004 decides per-package codes, so this is accepted"
   (`docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md`, lines
   32 and 67).
3. The shared meanings are not perfectly aligned, so one sentinel per condition would
   flatten real differences: `ErrNoFiniteEstimate` means "never wins or never loses" in
   `bradleyterry` and `davidson` and "never loses a ranking" in `plackettluce`, which also
   has `ErrNeverFirst`; `whr` has `ErrNegativeDay` and no graph, so no `ErrDisconnected`;
   `plackettluce` has no `ErrDisconnected` either. A shared empty-dataset sentinel would
   have to mean no games and no rankings at once.
4. The fits already share the machinery without sharing the sentinels: `fit.Configure`,
   `Settings.NoConvergence` and `InOrder` take the sentinel as an argument
   (`internal/fit/fit.go`, lines 57, 93 and 147). That seam is the one home the code rule
   allows: one home for the iteration, each package owning its code.

The one change worth a ruling is cheap now and expensive after the tag: align the
condition names of one meaning, `no_rankings` toward `no_games` and `self_game` toward
`self_comparison`, so every shared meaning has one condition suffix and option (c)
becomes a suffix match a caller writes in five lines. It changes codes a user may already
match on, so the owner decides it, not this note.

## What it must guarantee

Whichever option the owner picks:

- No input mutated: a rejection still happens at the call that receives the value, before
  any write, as the `Add` and `AddGame` bodies do today (`bradleyterry/bradleyterry.go`
  lines 76 to 105, `whr/dataset.go` lines 51 to 74).
- A code stays `<package>.<condition>` unless a decision record says otherwise: ADR 0004
  rule 1, held by `TestEverySentinelDeclarationKeepsTheContract`
  (`internal/errcontract/source_test.go`, lines 36 to 40) and `codeViolations`
  (`internal/errcontract/contract.go`, lines 78 to 83).
- Every sentinel stays listed in the `errors_test.go` of its package, where the scan fails
  until it is (`AGENTS.md`, line 63), and stays reached by at least one pinned path
  (`internal/errcontract/paths.go`, lines 58 to 68).
- No panic: a sentinel is a package-level value built once, and `errorcontext.Of` rebuilds
  the message without mutating the cause, so a rejection path returns, it never panics
  (`AGENTS.md`, line 68).

## Tests it needs

- Under (a), no new test: the guards exist and hold the guarantee section, the sentinel
  tables of the four `errors_test.go`, the declaration scan, the layer table and the
  surface oracle. If the owner aligns the condition names, the renamed packages change
  their `errors_test.go` tables and pinned paths in the same change.
- Under (c): a table test over every condition of the four packages with a negative
  control per shape, a `rating` code (`rating.rank_count`), an online-system code
  (`elo.invalid_option`) and an error built outside the library, plus the guard that fails
  while a batch package has a condition no predicate knows.
- Under (b): everything of (c), plus rewritten contract checks and the updated oracle
  lines of all four packages.

## Open questions for the owner

- Does ADR 0004 rule 1 settle the roadmap bullet for (a), so only the name alignment below stays open?
- Align `no_rankings` to `no_games` and `self_game` to `self_comparison` before the tag, yes or no?
- Is a shared recognizer wanted now, or only when an application asks, as the concrete-need rule reads?
- If a recognizer comes, a public package or the ten-line recipe in the README?
- Does the `Sentinel error` row of the glossary gain a sentence on the shared meanings, owned by the follow-up plan?

## Sources

- `AGENTS.md`, `docs/DOMAIN_LANGUAGE.md`, `ROADMAP.md` (lines 61 to 63), read 2026-12-26.
- `docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md` (line 203, lines 420 to 422), read 2026-12-26.
- `docs/adr/0004-coded-errors-and-first-party-dependencies.md`, `docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md`, read 2026-12-26.
- `bradleyterry/bradleyterry.go`, `bradleyterry/fit.go`, `bradleyterry/errors_test.go`, read 2026-12-26.
- `plackettluce/plackettluce.go`, `plackettluce/fit.go`, `plackettluce/errors_test.go`, read 2026-12-26.
- `davidson/davidson.go`, `davidson/fit.go`, `davidson/errors_test.go`, read 2026-12-26.
- `whr/dataset.go`, `whr/whr.go`, `whr/errors_test.go`, read 2026-12-26.
- `internal/fit/fit.go`, `internal/errcontract/contract.go`, `internal/errcontract/paths.go`, `internal/errcontract/source_test.go`, `internal/architecture/layers_test.go`, read 2026-12-26.
- `docs/planning/2026-12-26_15-36_glicko2-rating-period-batching-helper.md`, read 2026-12-26 for the format of a design note.
