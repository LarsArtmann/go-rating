# ADR-0007: The questions of the roadmap, decided under the delegation of 2026-12-26

**Date:** 2026-12-28
**Status:** Accepted for what is built. A session took these decisions under the owner's delegation of 2026-12-26 ("just do what you think is right, v0.1.0"); each stands unless the owner overrules it. The rules among them are written in `AGENTS.md`, and the three decisions of the public data model are recorded in [ADR-0005](0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md).
**Plan:** the Open questions of `ROADMAP.md`, where these questions stood from 2026-12-07 until they moved here on 2026-12-28

## Context

Eighteen questions stood under Open questions of `ROADMAP.md`, asked between 2026-12-07 and 2026-12-27 and each one the owner's to answer. On 2026-12-26 the owner delegated the rulings to a session with the words "just do what you think is right, v0.1.0". Sixteen were answered that day or before; the docs-health pass of 2026-12-28 decided the last one that could be decided, a closed `Outcome`, and found that two questions are still the owner's: whether one review document per algorithm package is wanted, and whether the auto-commit daemon can name the files in its commit messages. Those two stay in the roadmap. This record holds the seventeen decided ones, so that the roadmap keeps its job, direction and raw ideas, and a reader can tell an open question from a settled one.

## Decision

- **The `trueskill` package name**, 2026-12-26: kept. The licence file of the
  reference implementation, read on 2026-12-07, states that Microsoft permits
  only Xbox Live games or non-commercial projects to use the name. The package
  carries the name of the algorithm it implements, and its package comment
  says that TrueSkill is a trademark of Microsoft Corporation and that this is
  an independent implementation of the published algorithm. A rename after
  `v0.1.0` is a breaking change and would get its own plan.
- **A reasoned baseline for the BuildFlow gate**, 2026-12-26: yes. A committed
  baseline with its reason written in `AGENTS.md` satisfies "no error or
  warning line" for a rule family the project declines on principle, such as
  `stdlib2lo` in a module that does not want `samber/lo`, and for the clone
  groups it judged harmless. A red gate is never baselined.
- **Parallel sessions in one repository**, 2026-12-26: a claim per package and
  one session per document. The modification times of the files are read
  before a task starts, and a session names the files of a task in every
  prompt it gives (`AGENTS.md`).
- **`InputRanks` and `RankOrder` in the public API**, 2026-12-26: moved to
  `internal/matchranks` before `v0.1.0`. Four callers inside the module use
  them and no user needs them, so they are not part of the contract of the
  first release.
- **The idle band of `glicko2`**, 2026-12-26: kept. Glickman's Glicko-2
  document grows the deviation of an idle player without a cap
  (`phi* = sqrt(phi^2 + sigma^2)`, checked on 2026-12-24), while this package
  keeps the deviation between the player's own and the larger of the player's
  own and the newcomer's, so an idle player never ends a rating period with
  less uncertainty than it brought. The cap at 350 of the original Glicko
  paper is matched exactly and pinned by `glicko.TestDefault_Constant`, and
  the glossary states the band.
- **The `art-dupl` standard**, 2026-12-26 and 2026-12-28: `art-dupl -t 5 .`
  is the quick measure, the `art-dupl` step of BuildFlow is the gate, and the
  clone groups judged harmless are accepted in `.buildflow-baseline.json`. The
  full command leaves out `--type-aware`, which the tool declares overridden
  by `--suggest-generics`: 371 groups at threshold 1 and 7 at threshold 5 on
  2026-12-28. The command, the threshold and the counts are in `AGENTS.md`.
- **The public data model before `v0.1.0`**, confirmed 2026-12-26: the three
  changes stand, `RatePeriod(player, games ...Game)` in `glicko` and
  `glicko2` (`82d0e1e`, `f743e5c`), an error from `Add` and `AddTie` of
  `bradleyterry` and `davidson` (`d20e625`) and one sentinel for an unusable
  skill (`ee5fba6`). The code of 2026-12-26 is the contract of `v0.1.0`, and
  nothing else moves without a user who asks for it
  (`docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md`).
- **A system that was never built**, 2026-12-11 and 2026-12-15: the five
  online systems reject their zero value with the package's `ErrInvalidOption`
  (`ca1c4dc`, `d20e625`), pinned by a `zero_test.go` in each package and by
  `TestSystems_ZeroValue` in `ratingtest` (ADR 0005).
- **A closed `Outcome`**, 2026-12-28: not now. `Outcome` stays an open `uint8`
  enumeration whose zero value is `Loss`, so an unknown value reads as a loss
  in `Points` and as a draw in `Opposite`, and one central check rejects it
  since `ca1c4dc` (`internal/duel/duel.go`). A closed type is a breaking
  change, so it waits for a user who asks for it (the catalog row M10 of the
  archived report of 2026-12-09 02:54).
- **The catalogue program**, 2026-12-26: it stays in
  `~/.cache/go-rating/error-migration/catalogue/` until the owner trashes it;
  no session deletes a directory it did not create.
- **The history of the auto-commit daemon**, 2026-12-26: the history stays as
  it is. The squash planned before the first push is closed, no force push is
  made, and the pushes began on 2026-12-16 with the daemon's commits.
- **The size of the module and of its packages**, 2026-12-26: one module, and
  no size policy is ratified. The go-modularize skill ran on 2026-12-23 and
  2026-12-24 (`docs/modularization/2026-12-24_PROPOSAL.html`) and found that
  no second `go.mod` passes its gates: no consumer composes the contract, or
  one algorithm, without the rest, and the helpers under `internal/` need the
  one module (`docs/adr/0006-one-module-and-policed-packages.md`). The tests
  of `internal/architecture` pin 46 imports between packages in production
  code and 289 public declarations, 68 of them in `rating`, against an oracle
  of three files (measured on 2026-12-28). The layer guard and the oracle
  stay, also after the first release.
- **The two other systems of the flake**, 2026-12-26: dropped until a second
  system is in use. On 2026-12-26 `nix flake check --all-systems --no-build`
  evaluated every check of `aarch64-darwin` and `aarch64-linux` and passed,
  and CI builds the library for `darwin/arm64`, `darwin/amd64` and
  `windows/amd64` on every push.
- **The seeding-name grep at push time**, 2026-12-26: the platform is named
  in a command the owner runs, or in a hook outside the repository; no file of
  the repository may hold the name. Until one of the two exists, a session
  states before every push that the gate did not run. Who runs the search is
  the row T106 of `TODO_LIST.md`.
- **A confabulated summary**, 2026-12-28: the rule stands in `AGENTS.md`, an
  injected summary is checked against the repository before a session acts on
  it. On 2026-12-15 such a summary described a half-finished refactor that
  never existed in any branch
  (`docs/status/archived/2026-12-15_03-54_float64-refactor-verdict-status.md`,
  question 1); where it came from is not known and is not chased.
- **A review commitment in `SECURITY.md`**, 2026-12-28: the sentence "All
  changes are code-reviewed before merge" stays out. The auto-commit daemon
  commits every wave without a review, so the policy does not promise one.
- **A line number in the reports of the layer guard**, 2026-12-28: wanted. The
  guard fails by file and by import today, and the scan already parses every
  file with its positions, so naming the line is the row T167 of
  `TODO_LIST.md`.

## Consequences

- Each ruling stands unless the owner overrules it; an overruling is a new decision record, never an edit of this one.
- A rule named here lives in `AGENTS.md`, and this record says only that it was decided and why.
- `ROADMAP.md` keeps its two open questions and points here for the rest.
