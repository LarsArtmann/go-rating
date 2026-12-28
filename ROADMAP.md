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
- The closure of a consumer: a program that imports only `elo` links 210
  packages instead of 63, because the root package of go-error-family imports
  `net/http`. The numbers fall by themselves when that library moves its HTTP
  handler out of the root package.

### 5. Data model

The shape of a match, a game and a rejected value. The bounded work is in
`TODO_LIST.md` (rows T137 and T138 for the two notes of 2026-12-27) and the
decisions in Open questions.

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

- A line number in the reports of the layer guard: a planted import fails by file and import, not by line (`internal/architecture/layers_test.go`), the review of 2026-12-25 left it as is on purpose, and no row owns the question of whether a line is wanted (from the archived report of 2026-12-25 10:10, row F8).
- A closed `Outcome`: today it is an open `uint8` enumeration whose zero value is `Loss` (`rating/rating.go`), so an unknown value reads as a loss in `Points` and as a draw in `Opposite`; one central check rejects it since `ca1c4dc` (`internal/duel/duel.go`), and the question is whether the type should make the unknown value impossible (from the archived report of 2026-12-09 02:54, row M10).
- A review commitment in `SECURITY.md`: whether "All changes are code-reviewed
  before merge" returns. The auto-commit daemon commits every wave without a
  review, so the sentence has stayed out since the question was asked on
  2026-12-07.
- Per-package review documents under `docs/reviews/`. The reviews since
  2026-12-15 covered the packages as a whole: the data-model review of
  2026-12-15, the code quality closeout of 2026-12-22 and the self-review of
  2026-12-25. Is one review document per algorithm package still wanted?
- The `trueskill` package name. The licence file of the reference implementation,
  read on 2026-12-07 at
  <https://github.com/sublee/trueskill/blob/master/LICENSE>, states: "Microsoft
  permits only Xbox Live games or non-commercial projects to use TrueSkill(TM)."
  The owner has to confirm whether a public library may carry the name, or
  whether the package needs a rename before the repository is pushed.
  Update 2026-12-26, decided: the owner delegated the rulings of this list to the
  session ("just do what you think is right, v0.1.0"); each stands unless the owner
  overrules it.
  Update 2026-12-26: kept. The package carries the name of the algorithm it
  implements, and its package comment says that TrueSkill is a trademark of
  Microsoft Corporation and that this is an independent implementation of the
  published algorithm. A rename after `v0.1.0` is a breaking change and would
  get its own plan.
- Does "no error or warning line" for the BuildFlow gate accept a reasoned baseline (`buildflow baseline add <tool:rule>`) for rule families the project declines on principle, such as `stdlib2lo` in a module that does not want `samber/lo`? Until the owner rules, a finding counts as open until it disappears through code and configuration.
  Update 2026-12-26: yes. A committed baseline with its reason written in
  `AGENTS.md` satisfies "no error or warning line" for a rule family the
  project declines on principle and for the clone groups it judged harmless.
  A red gate is never baselined.
- Parallel sessions in one repository. On 2026-12-07 at least four `crush`
  sessions edited this repository at the same time, while the auto-commit daemon
  committed every intermediate state (`docs/status/2026-12-08_11-09_deduplication-run-status.md`,
  d6). The owner has to say whether that is wanted and, if not, which rule
  applies: one session per repository, a per-package claim in `AGENTS.md`, or a
  lock file.
  Update 2026-12-26: a claim per package, one session per document, and the
  modification times of the files are read before a task starts. A session
  names the files of a task in every prompt it gives.
- `rating.InputRanks` and `rating.RankOrder` in the public API. They were added
  on 2026-12-07 for the pairwise adapter, `trueskill`, `openskill` and
  `ratingtest`. Before `v0.1.0` the owner has to decide whether they stay public
  or move to a package under `internal/`.
  Update 2026-12-26: they move to a package under `internal/` before `v0.1.0`.
  Four callers inside the module use them and no user needs them, so they are
  not part of the contract of the first release.
- The idle band of `glicko2`. Glickman's Glicko-2 document grows the deviation
  of an idle player without a cap (`phi* = sqrt(phi^2 + sigma^2)`, checked
  against the document and its implementations on 2026-12-24), while this
  package keeps the deviation between the player's own and the larger of the
  player's own and the newcomer's, so an idle player never loses uncertainty.
  The cap-at-350 of the original Glicko paper is matched exactly and pinned by
  `glicko.TestDefault_Constant`. The owner decides whether `glicko2` keeps the
  extension or follows the uncapped paper before the first tag.
  Update 2026-12-26: kept. An idle player never ends a rating period with
  less uncertainty than it brought, so the band stays and the glossary states
  it.
- The `art-dupl` standard. Three measures exist: the CLI at `-t 1` (13 groups on
  2026-12-08), the default of `-t 5` (3 groups) and BuildFlow's `art-dupl` step
  (10 findings, its flags unknown). The owner has to name the standard and say
  whether the accepted groups are pinned in a committed baseline.
  Update 2026-12-26: `art-dupl -t 5 .` is the quick measure, the `art-dupl`
  step of BuildFlow is the gate, and the clone groups judged harmless are
  accepted in `.buildflow-baseline.json`, with the command, the threshold and
  the count in `AGENTS.md`.
  Update 2026-12-28: the full command drops `--type-aware`, which the
  tool itself declares overridden by `--suggest-generics`; 371 groups at
  threshold 1 and 7 at threshold 5.
- The public data model before `v0.1.0`. May `glicko.RatePeriod` and
  `glicko2.RatePeriod` take the games of a rating period as pairs
  (`RatePeriod(player, games ...Game)`), may `Add` and `AddTie` of
  `bradleyterry` and `davidson` return an error, and may
  `rating.ErrNonFiniteSkill` become one sentinel for every unusable skill
  value? The recommendation is yes to all three, recorded in ADR 0005
  (`docs/status/2026-12-09_16-14_data-model-second-run-status.md`, question 1).
  Update 2026-12-11: the first and the third change are in the tree
  (`82d0e1e`, `f743e5c`, `ee5fba6`), made by a session on its own reading of the
  owner's go; the second is not started. The owner confirms or reverts
  (`docs/status/2026-12-11_04-31_data-model-third-run-status.md`, question 1).
  Update 2026-12-15: the second change is in the tree as well, `Add` and
  `AddTie` return an error wrapping `ErrSelfComparison` and record nothing
  (`d20e625`); all three are recorded in ADR 0005, and the owner confirms or
  reverts before `v0.1.0`.
  Update 2026-12-26: confirmed. The code of 2026-12-26 is the contract of
  `v0.1.0`: all three changes stand and nothing else moves without a user who
  asks for it.
- A system that was never built. `trueskill.TrueSkill{}` rates and returns
  numbers, and `openskill.OpenSkill{}` holds a nil model. Reject the zero
  value of the five online systems with the package's `ErrInvalidOption`, or
  document it as the fault of the calling program
  (`docs/status/2026-12-09_16-14_data-model-second-run-status.md`, question 2).
  Update 2026-12-11: `elo`, `glicko` and `glicko2` reject the zero value
  (`ca1c4dc`); `trueskill` and `openskill` are open.
  Update 2026-12-15: all five online systems reject the zero value with the
  package's `ErrInvalidOption` (`d20e625`), pinned by a `zero_test.go` in each
  package and by `TestSystems_ZeroValue` in `ratingtest`.
- The catalogue program: delete or commit it, or trash it with its outputs. It lives
  in the cache directory `~/.cache/go-rating/error-migration/catalogue/`, outside the
  repository; decision 5 of `docs/status/2026-12-09_15-56_coded-errors-rework-manager-run-status.md`
  keeps it there until the message tables replace it and says it is trashed then, and a
  cache directory is lost with the cache. The owner says whether it is trashed, kept
  or committed (`TODO_LIST.md`, T105).
  Update 2026-12-26: kept where it is until the owner trashes it; no session
  deletes a directory it did not create.
- The seeding-name grep at push time. `AGENTS.md`, in Rules, asks for a search of the tree for
  the name of the seeding platform before every commit and before the push, and this
  repository never names the platform, so a session has nothing to search for until
  the owner names the platform to it. The owner also says who runs the search
  (`TODO_LIST.md`, T106).
  Update 2026-12-26: the platform is named in a command the owner runs, or in
  a hook outside the repository; no file of the repository may hold the name.
  Until one of the two exists, a session states before every push that the
  gate did not run.
- A confabulated summary. On 2026-12-15 a session received an injected
  conversation summary that described a half-finished refactor which never
  existed in any branch (`docs/status/archived/2026-12-15_03-54_float64-refactor-verdict-status.md`,
  question 1). The owner says where that summary came from, and whether the
  rule of that report becomes a rule of `AGENTS.md`: an injected summary is
  checked against the repository before a session acts on it.
- The commit messages of the auto-commit daemon. They name the number of the
  changed files, not the files (`chore: auto-commit 2 changed file(s)`), so
  `git log` cannot say what a commit carries. The owner of the daemon says
  whether it can name the files.
  The history cleanup planned before the first push, grouped commits with real messages, never ran: the pushes began on 2026-12-16 with the daemon's commits, and whether a grouped history is still wanted is the owner's call (`docs/status/archived/2026-12-08_13-58_go-rating-planning-status.md`, section f, item 44).
  Update 2026-12-26: the history stays as it is. The squash planned before the
  first push is closed, and no force push is made. The messages of the daemon
  remain the daemon owner's to answer.

- The size of the module and of its packages. The go-modularize skill ran on
  2026-12-23 and 2026-12-24 (`docs/modularization/2026-12-24_PROPOSAL.html`,
  `docs/adr/0006-one-module-and-policed-packages.md`) and found that no second
  `go.mod` passes its gates: no consumer composes the contract, or one
  algorithm, without the rest, and the helpers under `internal/` need the one
  module. The module stays one, and the tests of `internal/architecture` pin
  its 42 imports between packages in production code and its 291 public declarations. The owner either
  ratifies a size policy, a limit of packages per module or of public
  declarations per package, or accepts on the record one module whose `rating`
  package exports 70 declarations. A limit, once set, decides when the gates
  run again (`TODO_LIST.md`, T124).
  Update 2026-12-26: one module. The layer guard stays, the six files of the
  public-surface oracle stay, also after the first release, and no size policy
  is ratified now.
- The two other systems of the flake. `nix flake check` builds the checks of
  `x86_64-linux` alone; `aarch64-darwin` and `aarch64-linux` would need a
  remote builder or a machine of that system. The owner says whether one is
  set up before the first release.
  Update 2026-12-26: dropped until a second system is in use. On 2026-12-26
  `nix flake check --all-systems --no-build` evaluated every check of the two
  other systems and passed, and CI builds the binaries for `darwin/arm64`,
  `darwin/amd64` and `windows/amd64` on every push.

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
