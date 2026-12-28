# Roadmap

> Long-term direction and raw ideas. Items here are NOT actionable tasks.
> When an idea is refined into bounded work, it moves to `TODO_LIST.md`.

## Themes

### 1. More rating systems

The library covers the established published algorithms. The next families are
the ones whose reference material has to be collected and executed first,
because nothing ships without expected values from a published source or an
executed reference implementation.

- Rating-rule presets (FIDE, USCF, five-thirty-eight) on top of `elo`: K-factor schedules and rating floors as ready-made settings. Design note of 2026-12-27: `docs/planning/2026-12-27_04-25_elo-rating-rule-presets.md`; the ruling is `TODO_LIST.md` T140.
- TrueSkill 2 research: the published successor of TrueSkill. Research note of 2026-12-27: `docs/planning/2026-12-27_19-15_trueskill-2-research.md`; the ruling is `TODO_LIST.md` T153.
- Elo-MMR research: a rating system built for massive multiplayer competitions. Research note of 2026-12-27: `docs/planning/2026-12-27_19-51_elo-mmr-research.md`; the ruling is `TODO_LIST.md` T154.
- A Glicko-2 rating-period batching helper that groups games by period and rates every player's period at once. Design note of 2026-12-26: `docs/planning/2026-12-26_15-36_glicko2-rating-period-batching-helper.md`, the request for its own plan.
  The ruling on its design note is `TODO_LIST.md` T157.
- N-sided TrueSkill prediction: an expected score for more than two sides. Design note of 2026-12-27: `docs/planning/2026-12-27_04-10_trueskill-n-sided-prediction.md`; the ruling is `TODO_LIST.md` T139.

### 2. OpenSkill completeness

- OpenSkill scores and balance: the reference implementation's extra outputs for ranking and matchmaking. Research note of 2026-12-27: `docs/planning/2026-12-27_04-40_openskill-scores-and-balance.md`; the ruling is `TODO_LIST.md` T152.
- Make OpenSkill's draw margin and pairing window options; today they are the
  reference's fixed constants.
  Design note of 2026-12-26: `docs/planning/2026-12-26_15-57_openskill-draw-margin-and-pairing-window-options.md`; the ruling is `TODO_LIST.md` T158.
- Absolute weights in OpenSkill. `rating.Match.Weights` says how much of a
  match a member played, and `trueskill` reads them that way; OpenSkill reads
  the weights of a team relative to each other and rescales them onto 1 to 2,
  as the reference implementation does, so a weight of 0 does not mean the
  member did not play. Reading them as participation would part from the
  reference and need reference values of our own. The relative reading is
  documented and pinned by a property test since 2026-12-23.
  Design note of 2026-12-26: `docs/planning/2026-12-26_17-17_openskill-weights-absolute-or-relative.md`; the ruling is `TODO_LIST.md` T159.

### 3. Reach

- Documentation website: a pkg.go.dev companion with the verification story per algorithm. Design note of 2026-12-27: `docs/planning/2026-12-27_05-00_documentation-website-decision.md`; the ruling is `TODO_LIST.md` T151.
- The second release (a raw idea): decide its theme from the ruled design notes of
  2026-12-27, the fit result shape, the rejected-input rule, TrueSkill prediction,
  Elo presets, the error message template and the meaning of the expected score,
  and write it here; until then the code of the first release is the contract.
- Migration of the seeding platform to this library. The work belongs to that
  platform's own backlog, and the platform is never named in this repository.

### 4. Errors

- What, why and fix templates and structured context for the codes of the library,
  as an opt-in registration, once an application asks for them
  (`docs/adr/0004-coded-errors-and-first-party-dependencies.md` keeps them out
  until then).
- The closure of a consumer: a program that imports only `elo` builds 213
  packages, 205 of them of the standard library, because the root package of
  go-error-family imports `net/http` (`go list -deps` on 2026-12-28). The
  numbers fall by themselves when that library moves its HTTP handler out of
  the root package.

### 5. Data model

The shape of a match, a game and a rejected value. The bounded work is in
`TODO_LIST.md` (rows T137 and T138 for the two notes of 2026-12-27) and the
decisions under Decided on the record.

- One rule for rejected input: every value is rejected at the call that
  receives it, with one sentinel per kind of value and a message that names
  the value. Design note of 2026-12-27:
  `docs/planning/2026-12-27_04-10_one-rule-for-rejected-input.md`; the ruling
  is `TODO_LIST.md` T138.
- One shape for the result of a fit: today `map[K]Skill`, `Result[K]` with its
  `Skills` and `Tie`, and `*Ratings[K]`. Design note of 2026-12-27:
  `docs/planning/2026-12-27_04-10_one-shape-for-the-result-of-a-fit.md`; the
  ruling is `TODO_LIST.md` T137.
- One home for the errors the four datasets share (`ErrNoGames`,
  `ErrNoConvergence`, `ErrSelfComparison`), or one per package as ADR 0004
  decides the codes.
  Design note of 2026-12-26: `docs/planning/2026-12-26_17-45_one-home-for-the-dataset-errors.md`; the ruling is `TODO_LIST.md` T160.

## Open questions

Each question here is the owner's to answer; none of them blocks the library.

- Per-package review documents under `docs/reviews/`. The reviews since
  2026-12-15 covered the packages as a whole: the data-model review of
  2026-12-15, the code quality closeout of 2026-12-22 and the self-review of
  2026-12-25. Is one review document per algorithm package wanted?
- The commit messages of the auto-commit daemon. They name the number of the
  changed files, not the files (`chore: auto-commit 2 changed file(s)`), so
  `git log` cannot say what a commit carries. The owner of the daemon says
  whether it can name the files (the question comes from section f, item 44,
  of `docs/status/archived/2026-12-08_13-58_go-rating-planning-status.md`;
  the history cleanup it also asked for is decided below).

## Decided on the record

Each question here was answered under the delegation of 2026-12-26 ("just do
what you think is right, v0.1.0") or by the owner's word before it. Each
stands unless the owner overrules it, and a rule it names is written in
`AGENTS.md` or in a decision record.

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

## Non-goals

- **Dependencies beyond the first-party ones:** `docs/adr/0004-coded-errors-and-first-party-dependencies.md`
  allows a module under `github.com/LarsArtmann/*` when it carries a concrete need
  of this library; any other dependency needs its own decision record, and the
  standard library stays the first choice.
- **A registry of systems:** a package-level `Register` would be mutable global
  state; the seam for a system chosen at runtime is `Erase` plus any map the
  consumer writes.
- **Unverified algorithms:** nothing ships without expected values from a
  published source or an executed reference implementation.
- **Copied reference code:** reference implementations are read for their
  formulas and their numbers only.
- **Rounded or mutated results:** inputs are never mutated and results are never
  rounded.
- **A service or a command:** this is a library only.
