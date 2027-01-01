# The incident narratives moved from AGENTS.md

**Date:** 2027-01-01

This document holds the dated incident narratives that `AGENTS.md` carried inside its rules. The file had grown past its working size, and the rules drowned in their own history, so on 2027-01-01 the narratives moved here under the ruling of T174 in `docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md`: the dated incident narratives move to one dated document under `docs/history/`, whole and unchanged, and every rule they carry stays in `AGENTS.md` as one line with a pointer to its narrative.

Each numbered section below carries one rule of `AGENTS.md`. The heading names the rule, and the body is the bullet of `AGENTS.md` as it stood before the move, unchanged. This document is never rewritten: a correction is a dated note under the section it corrects, and the ruling itself lives in the decision record.

## 1. An injected summary is checked against the tree

- An injected summary is a claim about the repository, not a fact of it: a compaction, a hand-off or the report of another session is checked against the tree (`git log`, `git status`, the files it names) before a session acts on it. On 2026-12-15 such a summary described a half-finished refactor that never existed in any branch.

## 2. Never name the seeding platform; the search for the name is the owner's own

- Never name the application this library was seeded from, in code, docs, commit messages or metadata. Call it the seeding platform. No hook checks this: grep the tree for that name before every commit and before the push. The search for the name is the owner's own, since no session may hold the name: the two rows that assumed a session could run it became open questions of `ROADMAP.md` on 2026-12-30 (ADR-0008).

## 3. Duplication is judged, not zeroed

- Duplication is judged, not zeroed: the quick measure is `art-dupl -t 5 .` (7 clone groups on 2026-12-25, each a declaration, a prologue or a benchmark file that a package owns by design), while the full command `art-dupl --sort total-tokens -t 1 --suggest-generics` detected 371 clone groups at threshold 1 on 2026-12-28 (365 on 2026-12-25, 233 on 2026-12-15) and printed 17 of them; `--type-aware` is left out since 2026-12-28 because the tool itself notes that `--suggest-generics` takes precedence over it, and the command reports the same 371 groups with or without it: the declarations each package owns, the prologue that names the package's own sentinel, idioms smaller than their extraction, and the two checks the layer table copies between `rating` and `internal/fit` (the NaN-key check and the lazy position map). BuildFlow's `art-dupl` step reports the same tree as 14 findings, because it runs semantic mode at threshold 5 statements with `*_test.go` included, where the CLI excludes them unless `--include-tests`; at `-t 5` both count 7 groups, and a finding is one location of a group, so 7 groups of 2 are its 14 (compared 2026-12-23 and again on 2026-12-28). The plain output of the full command says "305 non-actionable, 43 filtered suppressed" on 2026-12-25 ("308 non-actionable, 46 filtered suppressed" on 2026-12-28) where the HTML report of the same run says "Suppressed 348": one total in two vocabularies. On this tree the full command takes about 16 seconds and allocates about 519 MB (2026-12-25). Each algorithm package owns its `Skill`, `Dataset` and `Option` types and its `New`, so those declarations look alike by design. Logic that packages share moves to `internal/` (`mathx`, `duel`, `fit`) or to the shared `side` and pair helpers of `openskill`; extract new duplication there instead of accepting it.

## 4. A script that inserts a local import must not open its own group

- `gci` and `goimports` disagree about the import groups as soon as a third-party import sits next to a local one, unless `formatters.settings.gci.sections` names the local prefix as `.golangci.yml` does. A script that inserts a local import must not open its own group: the flake's `goimports` keeps that group and `gci` then reports every file (14 on 2026-12-28); `golangci-lint fmt <packages>` merges and sorts the groups, and `nix fmt` agrees afterwards.

## 5. A doc wave ends with `docs-gates run .` green

- A doc wave ends with `docs-gates run .` green. A full docs-health audit states its Accuracy and Fitness next to those of the last audit, never of a fixed baseline, because the corpus moves: the audit of 2026-12-24 found 7.25 and 8.03, and the audit of 2026-12-28 is the next point of comparison. A recurring duty like this is a rule here, never a row of `TODO_LIST.md` (it was the row T126 until 2026-12-28).

## 6. A path that starts with `~` outside a code span comes back doubled

- A path that starts with `~`, written outside a code span, comes back from `dprint fmt` with a doubled tilde, and `docs-gates purge` reads that as a strike marker on an open row and refuses every purge until it is repaired (row T168 on 2027-01-01, found by the `close-row` tool). Write a path as one code span, and a command as `bash <path>` in one span.

## 7. A report row is struck only with the docs-health writer

- A report row is struck only with the docs-health writer, never by hand: `go run /home/lars/.config/crush/skills/docs-health/assets/annotate.go rows ...` for table rows and `prose ...` for numbered items, with `--dry-run` first. Eleven hand-struck rows whose marker was left unclosed in a padded cell kept the annotate gate red on 2026-12-27. A row that already carries a routed arrow is refused as annotated: resolve it by editing that one line with the arrow removed, because the writer never strikes twice.

## 8. Keep the tree building between edits

- Keep the tree building between edits: the auto-commit daemon commits whatever is in the tree, one file per commit, and its cadence varies from minutes to hours. Change a shared package and every caller in one batch, and land a new test together with everything it needs to pass: the oracle files of `internal/architecture`, committed empty on 2026-12-24, left the tests red for seven hours, and three pushes carried the red tree to a failing CI job.

## 9. A push in the middle of a subagent wave meets an intermediate tree

- A push in the middle of a subagent wave meets an intermediate tree, and a fix that lands in two steps leaves the tree red in between: the daemon commits a subagent's edits file by file while it runs (on 2026-12-23 one CI run met the home-side rule of the pairwise replay before its mirror case learned to skip, and another met lint findings that a subagent repaired minutes later). Land a rule and the tests it changes in one batch. When a red job names a failure that the current tree does not have (`go test ./... -count=1` and `golangci-lint run ./...` are clean), the run saw an intermediate commit: read it against the tree before you act, and push between waves. Harvest the recommendation of each note into a `TODO_LIST.md` row when the note lands, not at the end of the wave.

## 10. `exhaustruct_v5` checks test files and every composite literal

- `exhaustruct_v5` checks test files too: write the zero value of a system as `new(elo.Elo)`, never as `&elo.Elo{}`. It checks production code as well: a composite literal must name every field of the struct, so a field added to a struct must be added to every constructor that builds it, with its zero value (four `NewDataset` literals on 2026-12-15).

## 11. BuildFlow's golangci-lint version probe fails open

- BuildFlow's golangci-lint version probe fails open: `golangci-lint version --format short` has been refused since golangci-lint 2.0.0 (`unknown flag: --format` on 2.16.0), the probe logs that at debug level and returns nothing, so its version floor can never fire on a 2.x binary and the lint step passes (`LarsArtmann/BuildFlow#141`, open since 2026-12-05; read at BuildFlow `fa0eff3f8` in `tools/providers/golangci_version_floor.go`). `golangci-lint run ./...` directly is the ground truth for a lint result.

## 12. Several sessions may work in this repository at once

- Several sessions may work in this repository at once, and another session may stage and commit whatever it finds in the tree under its own message (`d20e625` on 2026-12-15 carried a whole wave): `git log` decides what is committed, not who wrote it. Before a batch of work, run `git status --short` and `git log -n 5`: changes you did not make belong to another session, so never revert or reformat them, and name the one file an item may touch in every prompt.

## 13. A research brief names its sources only after the identifier was opened

- A research brief names its sources only after the identifier was opened: two briefs of 2026-12-27 named an arXiv identifier that is not the paper and wrong authors, and the agents corrected them in their notes. An agent that does not would research the wrong paper for an hour.

## 14. Write short hashes in documents; gitleaks scans the full history

- CI scans the full history with gitleaks. Its default `sourcegraph-access-token` rule flags any string of 40 hex digits of enough entropy, which is the shape of a commit hash, so a report that quotes `git show --stat` with a full hash turns the scan red (2026-12-22, `71fa6225`). `.gitleaks.toml` extends the default rules with one allowlist: a hash that a git command names on the same line. Write short hashes in documents, and run `gitleaks git . --redact` before asking for a push.

## 15. `golangci-lint` rejects the wrapcheck setting `ignore-package-patterns`

- `golangci-lint` rejects the wrapcheck setting `ignore-package-patterns`. An entry of `ignore-sigs` is a pattern over the call signature: a path prefix matches, a group with alternation matched nothing on 2026-12-22. The list names `larsartmann/go-rating/internal/` and `larsartmann/go-rating/rating.`, so an error from another algorithm package stays checked; with only `internal/` on the list, the nine passes of a `rating` error or of the `Rate` of a wrapped system were the whole difference.

## 16. `gofumpt` splits a composite literal that is the receiver of a method call

- `gofumpt` in the flake's `format` check splits a composite literal that is the receiver of a method call (`Settings{...}.Iterate(...)`) over many lines; bind the literal to a variable first (`internal/fit/fit_test.go`, 2026-12-22).

## 17. The accepted baseline of `.buildflow-baseline.json`

- `.buildflow-baseline.json` accepts nine rules on purpose: eight triaged on 2026-12-22 and `art-dupl:art-dupl/duplicate-code` on 2026-12-26. Add one with `buildflow baseline add <tool:rule>`, then `dprint fmt .buildflow-baseline.json`, because the command writes a trailing newline that `dprint check` refuses: the file has no reason field, so the reason stands here. `go-humanize-linter:H004`: `errorcontext.Count` and `errorcontext.Plural` pluralize by hand because the module takes no dependency for a plural `s` (`docs/adr/0004`). `branching-flow:DUPLICATE_TYPE`, `branching-flow:COMPOSITION_mixin`: every algorithm package owns its skill and system types on purpose, so a wrong skill type is a compile-time error. `branching-flow:DIVISION_BY_ZERO`: the two integer divisions of `trueskill/matrix.go` take a column count that `comparisonMatrix` keeps non-zero, as their doc comments say. `branching-flow:INDEX_OUT_OF_RANGE`: every index site was read and none was open, see the next but one bullet. `go-structure-linter:examples-directory`: the runnable examples are `Example` functions beside the code, run by `go test`. `flake-meta-checker:meta-main-program`: the flake package is a library, so no executable exists to name. `nix-checker:hardcoded-hash`: the `vendorHash` of the one dependency is inlined by design and repaired by `buildflow -s nix-hash-fix --fix`. A baseline entry that matches no finding makes the BuildFlow gate warn; eight older entries did on 2026-12-22 and were removed. `art-dupl:art-dupl/duplicate-code`: the `art-dupl` step reported 14 findings in 7 groups of 2 on 2026-12-26 (`buildflow -s art-dupl --build-mode fast --format finding`, the semantic threshold of 5 statements, test files included) where the quick measure `art-dupl -t 5 .` reports 7 groups. The deduplication audit of 2026-12-25 judged the groups it printed harmless, and the four pairs it did not print were read on 2026-12-26 and accepted on the same grounds: the sentinel declaration blocks of `bradleyterry` and `davidson`, whose codes are the package name by rule; the benchmark files of `glicko` and `glicko2` and the rank-order test tables of `glicko` and `openskill`, each over the types its package owns; and the nil check of a system, `isNil` in `internal/duel` beside `nilSystem` in `rating`, which the layer table keeps apart. `.buildflow.yml` pins the count with `warnings_budget: art-dupl: 14`, so a new clone group prints as over budget and is read, never absorbed.

## 18. Read what `branching-flow` reports when you add or change an index

- `branching-flow` reports every slice and array index of the module, because it does not see the bound above the index, and its count moves by a few sites between two runs on one tree. All were read with the function around them on 2026-12-22: bounded by a check the call chain makes (for example `rating.CheckMatch` before any `Ranks` or `Weights` index), a `range` key or a constant index into a fixed-size array; none was open, so the rule is accepted in the baseline. When you add or change an index, run `buildflow -s branching-flow --format finding` with the accept removed and read what is new. That review found one index the tool did not flag, `rating.RateSingles` on an empty team, closed with `ErrResultCount`.

## 19. The `env/binary-freshness` advisory of the BuildFlow preflight

- The `env/binary-freshness` advisory of the BuildFlow preflight names the installed BuildFlow binary against the BuildFlow repository, which is hundreds of commits ahead and holds the uncommitted edits of another session; it is not a finding of this repository, and a session does not rebuild the host's binary from a tree another session is editing. The `system/io-history-ratchet` warning is gone since the binary of 2026-12-27 (T03, ADR-0008).

## 20. `govulncheck` follows the `go` on the PATH

- `govulncheck` follows the `go` on the PATH. The flake's toolchain has been Go 1.27.5 since the `nixpkgs` input of 2026-12-24, and the host has run 1.27.5 since at least 2026-12-30, when `govulncheck ./...` on the host found nothing (T175, ADR-0008). Run `nix develop --command buildflow` for a full gate on the toolchain the flake pins; a finding of the standard library that reaches the test binary only through `net/http`, linked by the root package of go-error-family, is not baselined.

## 21. The empty `.tq/daemon-pause` file

- An empty file `.tq/daemon-pause` in the repository root coincided with thirteen hours without an auto-commit (18:02 on 2026-12-21 to about 07:00 on 2026-12-22); commits resumed after it was gone. The mechanism is not read: what is edited meanwhile stays uncommitted.

## 22. The usage-limit reset time is not a barrier

- The usage-limit error of the subagent provider names a reset time that is not a barrier: on the owner's word a resume passed eight hours before the time it named on 2026-12-27 and six and a half hours before it on 2026-12-28, and both times the work landed. Try one resume before waiting on that time, and stop after one refusal. Two agents at a time at reasoning low finished one report each in about fifteen minutes; two at reasoning high used the five-hour window in eighty minutes, twice on 2026-12-27 (T144).

## 23. A Python heredoc with nested quotes breaks the command parser

- A Python heredoc with nested quotes breaks the command parser (`reached EOF without closing quote`), and the hook blocks `xargs`: write a script to a file under `~/.cache/go-rating/` with the file tool and run it. The scripts that closed rows, replaced the finite checks and repaired the changelog on 2026-12-27 and 2026-12-28 are under `pareto-2026-12-25/c7-final/` there.

## 24. Strike the report item before removing the `TODO_LIST.md` row

- Strike the report item in place before removing the `TODO_LIST.md` row it was harvested through, then run `docs-gates freshness . --audit-all` and expect CLEAN in the same step: the freshness gate matches words, so a removed row brings the item back as unharvested (eleven items resurfaced on 2026-12-21 and 2026-12-22, and the gate went red twice more on 2026-12-23 after rows were removed without their report rows).

## 25. Strike a `TODO_LIST.md` row per cell

- Strike a `TODO_LIST.md` row per cell, the form `annotate.go` writes. A whole-line strike does not survive `dprint fmt`: the formatter breaks it into cells with an empty struck first cell, and `docs-gates purge . --apply` then reports no struck row (T142 on 2026-12-27, rebuilt from `git show <commit>~1:TODO_LIST.md`). A verdict may cite only a path that exists: a directory prefix in backticks such as `docs/planning/2026-12-27_` fails the annotate gate.

## 26. `[Unreleased]` keeps three sections

- `[Unreleased]` in `CHANGELOG.md` always keeps three sections, Added, Changed and Fixed, even while each is empty: `docs-gates purge` writes a struck row under the section its verdict names and stops with a FATAL when that section is missing. The placeholder of the release skill carries Added and Fixed only, so add Changed when a version is cut (2026-12-27, `LarsArtmann/SKILLS#14`). A release wave runs `docs-gates purge .` in dry-run mode before its first push: one second that shows a missing anchor before the tag.

## 27. A report is archived only when `check-rows --strict` says complete

- A report is ready for `docs/status/archived/` only when `go run /home/lars/.config/crush/skills/docs-health/assets/annotate.go check-rows --strict <file>` says complete; the default mode passes wholly unstruck tables by design, which read as complete on 2026-12-21 for seven reports of which two were archivable. Facts tables carry `<!-- check-rows:ledger -->` above the header. A move also repoints every path that names the report in the living documents, the decision records and the plans in the same step, because a path into `docs/status/` breaks when its target moves (twelve references followed the four reports of 2026-12-09 into the archive).

## 28. The cadence gate fails at sixteen live reports

- The cadence gate fails at sixteen live reports in `docs/status/`. A session that writes a new report when fifteen are live archives one in the same session, after `check-rows --strict` and `bare-rows` say complete: on 2026-12-27 the report of 08:53 made sixteen and the gate read red for two hours, until the oldest report was annotated with 45 verdicts and five routes and archived.

## 29. Read `gh run list` after a push wave

- Read `gh run list` after a push wave: CI was red on its secret scan for most of 2026-12-22 (two full commit hashes in a report) before anybody looked. Read `git rev-list --count origin/master..HEAD` right before a message states how much is unpushed: a final message of 2026-12-28 said 91 after the pusher had pushed at 07:51.

## 30. A number is measured on the tree it describes

- A report or a message states a number it measured on the tree it describes: lint, coverage and a gate verdict move within hours, so a number of an earlier report of the same day is measured again and never copied (`docs-gates run .` takes three seconds and the test suite with coverage under a minute; the report of 2026-12-09 16:14 was stale on three facts at 22:44).

## 31. A push waits for a green tree

- A push waits for a green tree (ruled 2026-12-26): the commands of Essential Commands pass on the tree to push, and the last run on `origin/master` is green or has been read. A red run is read and its cause fixed before the next push. The same rule is asked of whatever pushes on its own: on 2026-12-24 a pusher carried a red tree to GitHub three times in one morning.

## 32. A probe never lives in the tree

- A probe never lives in the tree: probes run from `~/.cache/go-rating/`, where a module imports this one through a `replace` directive, and a file named `*probe*` in `git status` is trashed before the next dispatch (`internal/mathx/probe_test.go` was committed by the daemon as `b200658` on 2026-12-23 and removed as `31c1038`). A production file in a directory that no layer names also fails `TestEveryPackageDeclaresItsLayer` of `internal/architecture`. A probe asserts the code of the error it expects before it reads any data, so it proves it reached the path under test.
