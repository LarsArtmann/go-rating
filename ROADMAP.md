# Roadmap

> Long-term direction and raw ideas. Items here are NOT actionable tasks.
> When an idea is refined into bounded work, it moves to `TODO_LIST.md`.

## Themes

### 1. More rating systems

The library covers the established published algorithms. The next families are
the ones whose reference material has to be collected and executed first,
because nothing ships without expected values from a published source or an
executed reference implementation.

- Rating-rule presets (FIDE, USCF, five-thirty-eight) on top of `elo`: K-factor schedules and rating floors as ready-made settings. Design note of 2026-12-27: `docs/planning/2026-12-27_04-25_elo-rating-rule-presets.md`; ruled in ADR-0008 on 2026-12-30; the work is row T180 of `TODO_LIST.md`.
- TrueSkill 2 research: the published successor of TrueSkill. Research note of 2026-12-27: `docs/planning/2026-12-27_19-15_trueskill-2-research.md`; ruled in ADR-0008 on 2026-12-30. The reference run, the vectors and the second reading exist since 2027-01-01: `docs/planning/2027-01-01_17-05_trueskill2-reference-runs.md`; the package waits for a consumer that holds kills, deaths, squads, quits and timestamps.
- Elo-MMR research: a rating system built for massive multiplayer competitions. Research note of 2026-12-27: `docs/planning/2026-12-27_19-51_elo-mmr-research.md`; ruled in ADR-0008 on 2026-12-30. The reference run and the probe exist since 2027-01-01: `docs/planning/2027-01-01_16-41_elo-mmr-reference-run-and-probe.md` (five rounds agree within 1e-9, the conformance suite and the recovery simulation pass on the probe); the package ships as Elo-MMR of an infinite rho from the plan that note proposes.
- A Glicko-2 rating-period batching helper that groups games by period and rates every player's period at once. Design note of 2026-12-26: `docs/planning/2026-12-26_15-36_glicko2-rating-period-batching-helper.md`, the request for its own plan.
  Ruled in ADR-0008 on 2026-12-30; the work is row T186 of `TODO_LIST.md`.
- N-sided TrueSkill prediction: an expected score for more than two sides. Design note of 2026-12-27: `docs/planning/2026-12-27_04-10_trueskill-n-sided-prediction.md`; ruled in ADR-0008 on 2026-12-30; the work is row T179 of `TODO_LIST.md`.

### 2. OpenSkill completeness

- OpenSkill scores and balance: the reference implementation's extra outputs for ranking and matchmaking. Research note of 2026-12-27: `docs/planning/2026-12-27_04-40_openskill-scores-and-balance.md`; ruled in ADR-0008 on 2026-12-30; the work is row T184 of `TODO_LIST.md`.
- Make OpenSkill's draw margin and pairing window options; today they are the
  reference's fixed constants.
  Design note of 2026-12-26: `docs/planning/2026-12-26_15-57_openskill-draw-margin-and-pairing-window-options.md`; ruled in ADR-0008 on 2026-12-30; the work is row T187 of `TODO_LIST.md`.
- Absolute weights in OpenSkill. `rating.Match.Weights` says how much of a
  match a member played, and `trueskill` reads them that way; OpenSkill reads
  the weights of a team relative to each other and rescales them onto 1 to 2,
  as the reference implementation does, so a weight of 0 does not mean the
  member did not play. Reading them as participation would part from the
  reference and need reference values of our own. The relative reading is
  documented and pinned by a property test since 2026-12-23.
  Design note of 2026-12-26: `docs/planning/2026-12-26_17-17_openskill-weights-absolute-or-relative.md`; ruled in ADR-0008 on 2026-12-30; the work is row T188 of `TODO_LIST.md`.

### 3. Reach

- Documentation website: a pkg.go.dev companion with the verification story per algorithm. Design note of 2026-12-27: `docs/planning/2026-12-27_05-00_documentation-website-decision.md`; ruled in [ADR-0008](docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md) on 2026-12-30, with the subdomain `go-rating.lars.software`, a repository of its own and generated pages first. The first slice is built (2027-01-01): the site repository `go-rating.lars.software` holds the scaffold of the fleet's Go template and a generator that writes every page from the published source of v0.1.0 (the examples with their asserted output, the verified values, the README's choosing table, the error reference by erraudit), so no number on the site is typed by hand. It is live at <https://go-rating.lars.software> since 2027-01-01, on the Firebase site `gorating` of the shared project: the ruled site ID `go-rating` is reserved by a project outside the owner's, and the owner chose `gorating` the same day. The one remaining step of the website-launch skill is the deploy on push: it needs the service-account secret of the site repository, and the shared project refuses a new key (`FAILED_PRECONDITION` on `gcloud iam service-accounts keys create`, 2027-01-01), so the owner supplies an existing key or sets up identity federation for GitHub Actions; a later slice regenerates the pages for each release and decides on a demo video and on written guides.
- The second release: its theme is the follow-up work of the rulings of 2026-12-30,
  rows T176 to T190 of `TODO_LIST.md`
  ([ADR-0008](docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md)),
  among them the second breaking change of the library, the result shape of
  `davidson.Fit`; until then the code of the first release is the contract.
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
`TODO_LIST.md` (rows T177 and T178 for the two notes of 2026-12-27) and the
decisions in [ADR-0005](docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md),
[ADR-0007](docs/adr/0007-the-questions-of-the-roadmap-decided-under-the-delegation.md) and
[ADR-0008](docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md).

- One rule for rejected input: every value is rejected at the call that
  receives it, with one sentinel per kind of value and a message that names
  the value. Design note of 2026-12-27:
  `docs/planning/2026-12-27_04-10_one-rule-for-rejected-input.md`; ruled in ADR-0008 on 2026-12-30; the work is row T178 of `TODO_LIST.md`.
- One shape for the result of a fit: done on 2026-12-30. `davidson.Fit` returns the
  skills of every competitor and the tie parameter as two values, `Result[K]` is
  gone, and `whr.Ratings` stays the one result type. Design note of 2026-12-27:
  `docs/planning/2026-12-27_04-10_one-shape-for-the-result-of-a-fit.md`; ruled in
  ADR-0008.
- One home for the errors the four datasets share (`ErrNoGames`,
  `ErrNoConvergence`, `ErrSelfComparison`), or one per package as ADR 0004
  decides the codes.
  Design note of 2026-12-26: `docs/planning/2026-12-26_17-45_one-home-for-the-dataset-errors.md`; ruled in ADR-0008 on 2026-12-30; the work is row T189 of `TODO_LIST.md`.

## Open questions

Each question here is the owner's to answer; none of them blocks the library.

The seventeen questions this list held until 2026-12-28 are decided in
[ADR-0007](docs/adr/0007-the-questions-of-the-roadmap-decided-under-the-delegation.md),
and the twenty-one blocked rows of the backlog are ruled in
[ADR-0008](docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md);
four are still open:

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
- The name of the seeding platform. This library was seeded from a platform
  whose name must never be written in this repository, and the rule of
  `AGENTS.md` says that somebody searches the tree for that name before a
  push. A follow-up entry for the platform's own rating package belongs in
  that platform's backlog. Asked on 2026-12-30, the owner did not recognize
  the task, so no session holds the name. Does the owner run the search and
  file the entry, or is the rule retired? (The rows T106 and T19 until
  2026-12-30; ADR-0008.)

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
