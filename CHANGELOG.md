# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `internal/architecture`: `TestCitedDocumentPathsExist`, the gate for the paths the decision records and the plans cite. A path in inline code under `docs/` in a file of `docs/adr/` or `docs/planning/`, and every relative link of the HTML snapshots under `docs/modularization/` and `docs/reviews/`, must name a file or directory of the tree; a struck span, a placeholder and a path of another repository are skipped.
- The eighth decision record, `docs/adr/0008-the-twenty-one-blocked-rows-ruled-under-the-delegation.md`: the twenty-one blocked rows of the backlog, ruled on 2026-12-30 under the owner's delegation.
- `openskill.Epsilon(epsilon)` and `openskill.PairingWindow(window)`: the draw margin of the two Thurstone-Mosteller models and the window of the two partial pair approximations are options, with the reference's values as defaults. `New` rejects the option on a model that never reads the value, an epsilon that is negative or not finite, and a window below one; eight reference-run cases pin both, and the default path is unchanged.
- `elo.Floor(rating)` and `elo.Schedule(bands...)` with `elo.Band{From, K}`: a rating nobody falls below, and a K-factor keyed on the prior rating in bands, at most eight. Two presets return the options of their federation: `elo.FIDEBands` (`K` 20 under 2400 and `K` 10 from 2400, FIDE Handbook B022024, clause 8.3.3) and `elo.USChessFloor` (no rating below 100, Glickman, The US Chess Rating System). The default path is unchanged.
- `glicko2.RatePeriods` with `glicko2.PeriodGame[K]`: one rating period for every player of a roster at once. It takes a map of priors, where a player the map does not list starts from the newcomer skill, and a list of keyed games, each entered once; both sides of every game are rated against the priors, and a player without a game idles. A game that pits a player against themselves returns the new `glicko2.ErrSelfGame`, and every rejection comes before any rating.
- `trueskill.PredictWin(teams)`: the first-place probability of each team for any number of teams, from the conditional one-dimensional integral on a fixed quadrature of 128 nodes; two teams give `WinProbability`. Verified against constants from an executed independent script and against a seeded Monte Carlo cross-check. `ExpectedScore`, `Quality`, `WinProbability` and `DrawProbability` are unchanged, and the probability of a draw among more than two sides stays out of scope.
- `bradleyterry`, `plackettluce` and `davidson`: a `BenchmarkFit` over a dataset of one comparison between every two of twenty competitors, a fifth of the rounds as ties for Davidson.
- `openskill`: `BenchmarkRateTeams_EveryModel`, one sub-benchmark per Weng-Lin model on the same four-side match.
- The seventh decision record, `docs/adr/0007-the-questions-of-the-roadmap-decided-under-the-delegation.md`: the seventeen questions that stood under Open questions of `ROADMAP.md` are decided under the delegation of 2026-12-26, and the roadmap keeps its two open questions, direction and raw ideas.

### Changed

- **Breaking:** `davidson.Fit` returns the skills of every competitor and the tie parameter as two values, `(map[K]Skill, float64, error)`, and `davidson.LogLikelihood` takes the skills and the tie parameter. The exported `davidson.Result` is removed, and `whr.Ratings` stays the one result type of a fit. Every fitted value is unchanged.
- `internal/architecture`: `TestImportsRunDownward` names the line of a forbidden import, in the form `path:line`.
- `rating.Match`: the doc comment of `Weights` states how each system reads a weight: OpenSkill reads the weights of a team relative to each other and rescales them onto the range 1 to 2, so a weight of 0 does not mean the member did not play, and TrueSkill reads them as participation, with 0 raised to a floor of 0.0001. The hand-derived example of the note and two corner cases from an executed reference run pin the OpenSkill reading.
- `Predictor.ExpectedScore` says what a system answers with more than two sides: the quantity its own doc comment names. Elo, Glicko and Glicko-2 answer the average of the pairwise expected points, TrueSkill two sides only, and OpenSkill the probability of winning the match, normalized to one; no number changed.
- `bradleyterry`, `davidson`, `plackettluce` and `whr`: the six fit-time rejections state what was found. A nil dataset and an empty one return different messages, and a disconnected dataset names its counts; the sentinels, their codes and the rejection order are unchanged.
- `v0.1.0` is a full release since 2026-12-30, and GitHub shows it as the latest release; it had been a pre-release since 2026-12-27.
- TODO_LIST purge (2026-12-27): T06 — closed: closed on the record 2026-12-27: the `trueskill` name was ruled on 2026-12-26 (kept, with a trademark note in the package comment), and the first release was tagged on `3ecff4d` without the seeding-name search, which no session can run until the owner names the platform (ruling under Open questions in `ROADMAP.md`)
- TODO_LIST purge (2026-12-27): T07 — closed: done: `v0.1.0` is an annotated tag on `3ecff4d`, pushed on 2026-12-27; CI run 52033513048 on that commit is green with its nine fuzz jobs, the proxy serves the version and a clean `go get` builds and runs, pkg.go.dev renders `type Game = duel.Game[Skill]` of `glicko2` with its doc comment, and the GitHub release is a pre-release
- TODO_LIST purge (2026-12-27): T93 — closed: filed 2026-12-27 as `Artmann-Technologies/docs-gates#23`, after a check of `internal/docsannotate/items.go` at `0893fc4` and a repro with the installed binary: the number-cell verdict row is merged into the open row above and its path is reported
- TODO_LIST purge (2026-12-27): T125 — closed: filed 2026-12-27 as `Artmann-Technologies/docs-gates#22`, after a check of `internal/docspurge/docspurge_collect.go` at `0893fc4` and a repro with the installed binary: an OPEN row whose evidence cell quotes the marker is refused
- TODO_LIST purge (2026-12-27): T129 — closed: filed 2026-12-27 on `Artmann-Technologies/docs-gates#24`: the purge never replays the removal of a row, so an item the removed words carried comes back as unharvested (the stale-arrow symptom is the issue body, the resurfacing one its comment)
- TODO_LIST purge (2026-12-27): T145 — done 2026-12-27: 45 rows struck with verdicts and five routed, the report of 2026-12-08 13:58 archived with its banner and its manifest row; fifteen live reports remain
- TODO_LIST purge (2026-12-27): T101 — done 2026-12-27: both archived reports of 2026-12-07 pass check-rows --strict and bare-rows, and the items of the reports of 12-09 12:37 and 15:56 that named this row are struck
- TODO_LIST purge (2026-12-27): T135 — done 2026-12-27: seventeen rows of the f table struck with verdicts, row 15 routed to ROADMAP.md, and the Snapshot table marked as a facts table
- TODO_LIST purge (2026-12-27): T143 — done 2026-12-27: the three rules are in AGENTS.md
- TODO_LIST purge (2026-12-27): T146 — done 2026-12-27: the four draft bodies are in the trash
- TODO_LIST purge (2026-12-27): T150 — added 2026-12-27: BenchmarkFit in bradleyterry, plackettluce and davidson and BenchmarkRateTeams_EveryModel in openskill; lint, erraudit and the function budget pass
- TODO_LIST purge (2026-12-27): T142 — the four design notes of the release plan are written: the documentation website and the scores and balance of OpenSkill on 2026-12-27 at 05:00 and 04:40, the TrueSkill 2 and the Elo-MMR research at 19:15 and 19:51; their rulings are the rows T151 to T154
- TODO_LIST purge (2026-12-27): T67 — closed without a filing: four of the five notes are obsolete or false at the heads of the repositories of 2026-12-27, and the fifth has no lint template to point at
- TODO_LIST purge (2026-12-27): T89 — the version probe is the open issue `LarsArtmann/BuildFlow#141`, the cache key of `nix-flake-check` the open issue `#131` with a new comment, and the never-purged `file_hash_memo` table the new issue `#152`; the state database is purged after 90 days
- TODO_LIST purge (2026-12-28): T156 — done 2026-12-28: twenty checks in fourteen test files call mathx.Finite; lint, vet and the tests pass
- TODO_LIST purge (2026-12-28): T155 — done 2026-12-28: the reports of 2026-12-09 02:54, 2026-12-25 15:53 and 2026-12-25 10:10 are annotated, strict-complete and archived; 12 reports are live and the cadence gate is healthy
- Rows that left `TODO_LIST.md` on 2026-12-22 and 2026-12-23 without an entry, closed in substance and traced on 2026-12-28, with T01, which left on 2026-12-15 when the Nix flake passed its full check on a committed tree (the `v0.1.0` entry below): T04 and T05, the reviews of the core and of the algorithm packages (the closeout of 2026-12-22 and the self-review of 2026-12-25); T11, the finite range of `NormalCDFInverse` is documented and pinned in `internal/mathx/limits_test.go`; T15, a `bench_test.go` in every system package; T107, the ordered gate run on the final tree; T110, `.config/metadata.yaml` is documented in `AGENTS.md`; T111, the layer guard of `internal/architecture` forbids the import; T52, which left on 2026-12-22 (`e344e4f`): the README names no package under `internal/`, and `CONTRIBUTING.md` names them for contributors only

- TODO_LIST purge (2026-12-28): T126 — closed: a recurring duty is a rule, not a row: since 2026-12-28 `AGENTS.md` says that a doc wave ends with `docs-gates run .` green and that a full docs-health audit compares its scores with the last audit, never with a fixed baseline
- TODO_LIST purge (2026-12-28): T161 — done 2026-12-28: the ten live remainders of `docs/status/archived/MANIFEST.md` that named closed rows carry a dated amendment, on the banner of their report and in the manifest, and every row a remainder calls open is open
- TODO_LIST purge (2026-12-28): T164 — done 2026-12-28: the four reports of 2026-12-09 (12:37, 15:56, 16:14 and 23:04) are annotated with a verdict on every work item, strict-complete and archived; nine reports are live and fifteen archived
- TODO_LIST purge (2026-12-28): T149 — done 2026-12-28: measured again with `go test ./... -race -count=1 -cover` and `-coverpkg=./...`, every number equal to the table of `FEATURES.md`, whose snapshot sentence now says so

- TODO_LIST purge (2027-01-01): T03 — ruled on 2026-12-30 in ADR-0008: the warning groups are triaged, and the freshness advisory names the installed binary against its own repository, not this one; `nix develop --command buildflow` is green with that one advisory

- TODO_LIST purge (2027-01-01): T144 — ruled on 2026-12-30 in ADR-0008: subagents run on Z.ai only, at most three at once, one item per prompt, and after one provider failure the session stops and asks; the rule stands in AGENTS.md

- TODO_LIST purge (2027-01-01): T147 — done 2027-01-01: `gh release edit v0.1.0 --prerelease=false` ran on 2026-12-30, and `gh release list` shows `v0.1.0` as the latest full release (ADR-0008)

- TODO_LIST purge (2027-01-01): T175 — done 2027-01-01: measured on 2026-12-30: the host runs Go 1.27.5, and `govulncheck ./...` on the host finds nothing, so GO-2026-7052 is gone (ADR-0008)

- TODO_LIST purge (2027-01-01): T169 — done 2027-01-01: measured on 2026-12-30 on `39b80fa`: `nix flake check` passed and `nix develop --command buildflow` exited 0 with one advisory; the `[0.1.0]` entry is compared with its tag, three numbers corrected in place, and the four later non-auto commits touch documents only

- TODO_LIST purge (2027-01-01): T167 — done 2027-01-01: the layer guard names the line of a forbidden import as `file:line imports ...`, with its control (`2595d8c`, `64af365`)

- TODO_LIST purge (2027-01-01): T170 — done 2027-01-01: `TestCitedDocumentPathsExist` in `internal/architecture` checks every `docs/` path in inline code under `docs/adr/` and `docs/planning/` and every relative link of the HTML snapshots, and the plan of 2026-12-08 carries two inline corrections

- TODO_LIST purge (2027-01-01): T173 — done 2027-01-01: a dated note under the table of each of the two plans corrects the record names their rows cite

- TODO_LIST purge (2027-01-01): T163 — done 2027-01-01: three lessons appended to the lessons file of the crush-config repository, commit `b426d84` there

- TODO_LIST purge (2027-01-01): T136 — ruled on 2026-12-30 in ADR-0008: the clause moves, not the code; with more than two sides a system answers with its own forecast and the doc comment of each system names it; the work is row T176

- TODO_LIST purge (2027-01-01): T137 — ruled on 2026-12-30 in ADR-0008 and done the same day as row T177: `davidson.Fit` returns the skills and the tie parameter, and `Result[K]` is removed

- TODO_LIST purge (2027-01-01): T138 — ruled on 2026-12-30 in ADR-0008: the six fit-time statements of the note get an error context that states what was found; the work is row T178

- TODO_LIST purge (2027-01-01): T139 — ruled on 2026-12-30 in ADR-0008: `TrueSkill.PredictWin(teams)` is built from the conditional one-dimensional integral on a fixed quadrature; the work is row T179

- TODO_LIST purge (2027-01-01): T140 — ruled on 2026-12-30 in ADR-0008: a rating floor and a rating-keyed K-factor schedule as two additive options with preset functions; the work is row T180

- TODO_LIST purge (2027-01-01): T141 — ruled on 2026-12-30 in ADR-0008: the three-slot message rule is written into CONTRIBUTING.md and no existing message is rewritten; the work is row T181

- TODO_LIST purge (2027-01-01): T148 — ruled on 2026-12-30 in ADR-0008: the five filings and the comment are reviewed at the head of each repository and their banners ticked with a sentence that names the delegation; the work is row T182

- TODO_LIST purge (2027-01-01): T151 — ruled on 2026-12-30 in ADR-0008: the site lives at `go-rating.lars.software` in a repository of its own on Firebase with generated pages only; the work is row T183

- TODO_LIST purge (2027-01-01): T152 — ruled on 2026-12-30 in ADR-0008: no change to the arithmetic; two test-only pins, and where a reference run disagrees at a weight of exactly zero the reference wins; the work is row T184

- TODO_LIST purge (2027-01-01): T153 — ruled on 2026-12-30 in ADR-0008: the package `trueskill2` waits for a consumer, the reference run starts now and the Infer.NET repository is not run; the work is row T185

- TODO_LIST purge (2027-01-01): T154 — ruled on 2026-12-30 in ADR-0008: the memoryless Elo-MMR of an infinite rho is entered through the reference runs and a probe outside the tree; the work is row T185

- TODO_LIST purge (2027-01-01): T157 — ruled on 2026-12-30 in ADR-0008: `glicko2.RatePeriods` beside `RatePeriod`, with `PeriodGame[K]`; a nil map of priors makes every player a newcomer; the work is row T186

- TODO_LIST purge (2027-01-01): T158 — ruled on 2026-12-30 in ADR-0008: the options `Epsilon` and `PairingWindow`, and `New` rejects an option on a model that never reads it; the work is row T187

- TODO_LIST purge (2027-01-01): T159 — ruled on 2026-12-30 in ADR-0008: the relative reading of the weights stays, with a rider in the weight clause and two test-only pins; the work is row T188

- TODO_LIST purge (2027-01-01): T160 — ruled on 2026-12-30 in ADR-0008: one sentinel per package stays, the recipe for a shared recognizer goes into CONTRIBUTING.md, and no error code is renamed; the work is row T189

- TODO_LIST purge (2027-01-01): T174 — ruled on 2026-12-30 in ADR-0008: the dated incident narratives of AGENTS.md move to one dated document under a new  directory of ; the work is row T190

- TODO_LIST purge (2027-01-01): T106 — ruled on 2026-12-30 in ADR-0008: the owner does not recognize the platform, so the search became the open question "The name of the seeding platform" of `ROADMAP.md`

- TODO_LIST purge (2027-01-01): T19 — ruled on 2026-12-30 in ADR-0008: with T106 it became the open question "The name of the seeding platform" of `ROADMAP.md`
- TODO_LIST purge (2027-01-01): T18, T50 — recorded 2027-01-01: both rows left `TODO_LIST.md` without an entry, T50 at `b3c39a8` on 2026-12-22 and T18 at `42bd57c` on 2026-12-23; two live reports cite them, and this line is the record

- TODO_LIST purge (2027-01-01): T165 — done 2027-01-01: the tool close-row under the cache directory of this project closes one row in one step: the strike of the writer, the purge, the repair of the purge entry, the re-pointing of what the freshness audit flags, and the gates; its self-test passes, and it closed the twenty-seven rows of 2027-01-01

- TODO_LIST purge (2027-01-01): T177 — done 2027-01-01: `davidson.Fit` returns the skills of every competitor and the tie parameter, `Result[K]` is removed, the surface oracle counts 286 lines, and the glossary, the roadmap, the feature inventory and this changelog say so

- TODO_LIST purge (2027-01-01): T179 — done 2027-01-01: `TrueSkill.PredictWin(teams)` returns the first-place probability of each team for any number of teams from the conditional integral on a fixed quadrature of 128 nodes; constants from an executed independent script and a seeded Monte Carlo cross-check pin it, and the oracle, the README, the glossary, the feature inventory and this changelog say so

- TODO_LIST purge (2027-01-01): T186 — done 2027-01-01: `glicko2.RatePeriods` with `PeriodGame[K]` rates one period for a whole roster: a player the map of priors does not list starts from the newcomer skill, a player without a game idles, and a self-game returns `ErrSelfGame`; pinned by a golden case, a property against `RatePeriod` and `Idle`, a fuzz target and an example, and the oracle, the README, the glossary, the feature inventory and this changelog say so

- TODO_LIST purge (2027-01-01): T190 — done — the 32 dated narratives of `AGENTS.md` moved whole to `docs/history/2027-01-01_incident-narratives-moved-from-agents-md.md`, every rule they carry stays in `AGENTS.md` as one line with a pointer of the form (narrative: N), the coverage script lists no lost sentence of the 204 before, and the file went from 37377 to 34005 bytes

- TODO_LIST purge (2027-01-01): T180 — done — `elo.Floor(rating)` and `elo.Schedule(bands...)` with `elo.Band{From, K}` key the classic system on the rating, and the presets `elo.FIDEBands` and `elo.USChessFloor` return the options of their federation (clause 8.3.3 of FIDE Handbook B022024; Glickman, The US Chess Rating System); the default path is unchanged, and seven pinned rejections, two preset tests, two fuzz targets, an example, the suite entry, the seven oracle lines, the README, the glossary, the feature inventory and this changelog say so

- TODO_LIST purge (2027-01-01): T171 — done — archive-report, beside close-row in the docs-tools directory under the cache, archives one live report in one step: the row gates before anything is written, the banner, the manifest row, the index counts, the move, the citation repoints, the battery and one commit; its self-test passes on a scratch clone, and six real archives on 2027-01-01 landed as six commits from e9ecfea to d7835e0

- TODO_LIST purge (2027-01-01): T168 — done — the six live reports were annotated with the writer and archived oldest first on 2027-01-01, one commit each from e9ecfea to d7835e0; the strict row check and bare-rows say complete for every one of them, docs/status/README.md counts 0 live and 25 archived

- TODO_LIST purge (2027-01-01): T182 — done — the three filings of docs-gates (22, 23, 24) hold at the head of their repository, and their review banners carry the tick of 2027-01-01 under ADR-0008; the two of BuildFlow (131 and 152) no longer hold and are closed with a comment that names the fixing commits; SKILLS 14 was closed by its fix, which is at the head

- TODO_LIST purge (2027-01-01): T181 — done — `CONTRIBUTING.md` states the wording rule in its section Error Messages: what is wrong, why it is rejected and how to fix it, each slot with what it holds and what it must not hold, three messages quoted character-exact from the pinned rows of `bradleyterry/errors_test.go` and `rating/errors_table_test.go`, the code that builds a message, and the sentence that no existing message is rewritten

- TODO_LIST purge (2027-01-01): T178 — done — the six bare fit-time returns of the batch models carry an error context that states what was found, nil against empty and the counts: two in `bradleyterry/fit.go`, two in `davidson/fit.go`, one in `plackettluce/fit.go` and one in `whr/whr.go`, each with its message row in the errors_test.go of its package, taken from an executed run

- TODO_LIST purge (2027-01-01): T176 — done — the contract of `Predictor.ExpectedScore` names the quantity with more than two sides as the one the doc comment of the system states, and each of the five predicting systems states its quantity: Elo, Glicko and Glicko-2 answer the average of the pairwise expected points, TrueSkill answers two sides only, and OpenSkill the probability of winning the match, normalized to one; the glossary row and the README say the same, and the numbers come from a probe that ran outside the tree

- TODO_LIST purge (2027-01-01): T187 — done — `openskill.Epsilon(epsilon)` sets the draw margin of the two Thurstone-Mosteller models and `openskill.PairingWindow(window)` the window of the two partial pair approximations, with the values of the reference as defaults; `New` rejects the option on a model that never reads the value, an epsilon that is negative or not finite and a window below one; seven pinned rejections, eight reference-run cases at 17 significant digits, an example, three systems of the conformance suite, the oracle lines, the glossary, the feature inventory, the README and this changelog say so

- TODO_LIST purge (2027-01-01): T172 — done — the four HTML snapshots were checked claim by claim against the tree and the commits they name: 135 claims, of which 125 hold now or held at their date, three cannot be checked, six are stale and one is false; each document carries a dated amendment note of 2027-01-01 in its own callout form for what moved, and the evidence tables are kept under the cache directory of this run

- TODO_LIST purge (2027-01-01): T189 — done — `CONTRIBUTING.md` carries the recipe of a shared recognizer: the error codes of the four batch models for a nil or empty dataset and for disconnected or unfittable data, the call `errorfamily.Code` that reads a code, a four-line helper that matches the condition after the dot, and the sentence that `errors.Is` against a package sentinel stays the exact check for one model; the `Sentinel error` row of the domain language says the same, and no sentinel moved

- TODO_LIST purge (2027-01-01): T188 — done — the doc comment of `Weights` in `rating/rating.go` states the relative reading of OpenSkill and the participation reading of TrueSkill; `openskill/weights_test.go` pins the hand-derived example of the note as a numeric table of four rows, and two corner cases of the golden weights scenario, a team of equal weights and a one-member team against two, with vectors from an executed reference run

- TODO_LIST purge (2027-01-01): T162 — done — the five notes were checked at the head of their repositories: the purge that drops the verdict of a writer-struck row, the manifest that no gate reads and the index that no gate counts hold in docs-gates at its head f146f34 and are filed as its issues 25, 26 and 27, each with a reproduction; the writer that strikes a row of another cell count than its table holds in SKILLS at its head 2877ffd and is filed as its issue 15; the freshness flip is docs-gates issue 21, which now carries the instance of go-rating as a comment

- TODO_LIST purge (2027-01-01): T166 — done — the three notes were checked at the head of SKILLS, 2877ffd, and hold: the status-report skill names a script and an index its checkout does not have, the health report format lets a grouped score stand without the pre-grouping count, and no template of an annotation brief exists beside the writer; the three are filed as one issue of that repository

- TODO_LIST purge (2027-01-01): T184 — done — the arithmetic of OpenSkill is pinned with two tests and no change to it: the invariant test of a weight of zero holds on all five models, bitwise, with the vectors of an executed reference run, and one row of `Kappa` at 0.9 on the full-pairing Bradley-Terry model carries the vector of its own reference run

- TODO_LIST purge (2027-01-01): T185 — done — both references ran outside the tree on 2027-01-01, and two notes record every vector with the command that printed it: Elo-MMR from the repository of its authors at f6f83bb under the MIT licence on five hand-written rounds, where the probe in the cache directory agrees within 1e-9 on every round and passes `ratingtest.Assert` and `ratingtest.Recovery`; TrueSkill 2 from the Erlang reference at 62e88a3 under the MIT licence with a green suite, the anchor within the tolerance of `trueskill`, and a second reading from the Kotlin implementation at 6faf553 under the Apache licence that agrees within 1e-8; the two packages wait for their consumers

- TODO_LIST purge (2027-01-01): T183 — done — the documentation website stands in a repository of its own, `LarsArtmann/go-rating.lars.software` (private, because it carries the proprietary licence of the fleet template), scaffolded with the template CLI: its check passes, and a generator writes every page from the published source of v0.1.0 in the module cache, the examples with their asserted output, the verified values of the golden files, the README table of choosing an algorithm, the hero code of one `Example` and the error reference by erraudit, each page pinned by a golden of the site, so no number on the site is typed by hand; the site is deployed at `gorating.web.app` and the go-live of `go-rating.lars.software` is row T191

- TODO_LIST purge (2027-01-01): T191 — done — the site is live at `go-rating.lars.software` on the Firebase site `gorating` of the shared project, because the ruled site ID `go-rating` is reserved by a project outside the owner's and the owner chose `gorating` on 2027-01-01: the built tree is deployed, the custom domain was added by the REST API, its CNAME and ACME records were applied to the zone with a plan of one changed resource, and the domain answered 200 the same evening; the README names the site and the homepage of the repository points at it. The deploy on push stays in `ROADMAP.md`: the project refuses a new service-account key

### Fixed

- `openskill`: the error message test built a skill with `Sigma: 25 / 3`, an integer division that made the sigma 8 where the default is 25 over 3; the four literals read `25.0 / 3` and the pinned message names the real sigma.

## [0.1.0] - 2026-12-27

First release: nine rating systems behind one contract, each one verified against published numbers or an executed reference implementation. The online systems are Elo, Glicko, Glicko-2, TrueSkill and the five Weng-Lin models of OpenSkill; the batch models are Bradley-Terry, Plackett-Luce, Davidson and Whole-History Rating. The code of 2026-12-26 is the contract of this release. Before 1.0 the API may change between minor versions.

### Added

- `rating`: the contract every rating system implements. A `Skill` and its `Score`, an `Uncertain` skill's `Uncertainty`, an `Outcome` with `Points` and `Opposite`, a `Match` with `Tie` and `CheckMatch`, the `Conservative` score and the `Confidence` helper, sentinel errors, and the `System`, `Duel`, `TeamSystem`, `Predictor` and `WinPredictor` interfaces.
- `rating`: the `Pairwise` adapter, which turns a two-sided `Duel` into a `System` for matches with any number of sides.
- `rating`: type erasure for systems chosen at runtime, `Any` and `Erase`, which rejects a wrongly typed skill with `ErrSkillType` before the wrapped system runs.
- `rating`: `ErrNilSystem`, one rule for an adapter whose system is nil or a nil pointer: `Rate` of `Pairwise` and of `Erase`, `RateSingles` and `Record` and `RecordTeams` of a `Table` return an error wrapping it instead of a panic, and a method without an error answers the zero value, so `Newcomer` of `Pairwise` is the zero skill, `Newcomer` of `Erase` is nil and `Skill` of a `Table` without a system is the zero skill for an unknown competitor. The zero value of `Table` is ready: it stores skills without a constructor; only the nil pointer panics.
- `rating`: the keyed `Table`. It records matches with `Record` and `RecordTeams`, returns the prior `Snapshot` of every competitor, undoes a recording with `Restore`, and ranks the competitors with `Standings`.
- `rating`: `ErrInvalidKey`, the rejection of a competitor key that does not compare equal to itself, such as a NaN float: `Set`, `Record` and `RecordTeams` return an error wrapping it before anything changes in the table, because no table could find such a key again. `Set` returns an error for it.
- `internal/matchranks`: `InputRanks` and `RankOrder`, the ranks of a match whose finishing order is its input order and the side indices in rank order. They live in `internal/matchranks` and are not part of the public API; the pairwise adapter, TrueSkill, OpenSkill and the `Recovery` simulation of `ratingtest` share them.
- `ratingtest`: the conformance suite `Assert`, with the `Sides`, `SideAdvantage` and `Collect` options, and the order-recovery simulation `Recovery`.
- `elo`: the classic Elo system with the `K`, `Initial` and `HomeAdvantage` options, verified against closed-form values.
- `glicko`: Glickman's original Glicko system with rating periods and inactivity and the `C` and `Initial` options, verified against the worked example of the 1999 paper.
- `glicko2`: the Glicko-2 system with rating periods, inactivity and volatility and the `Tau` and `Initial` options, verified against the worked example of the 2012 paper.
- `trueskill`: Microsoft's TrueSkill as a factor graph with teams, ties and partial participation. It rates matches and teams, returns the match `Quality` and the conservative `Expose` value, and predicts the win probability, the draw probability and the expected score of two competitors. Verified against the reference test suite, including the example of the Microsoft paper.
- `openskill`: the five Weng-Lin models with team rating, the `PredictWin` and `PredictDraw` forecasts, the conservative `Ordinal` key, and the `Mu`, `Sigma`, `Beta`, `Tau` and `Kappa` options. The rating and prediction values match the reference implementation's data.
- `bradleyterry`, `plackettluce` and `davidson`: the batch models. Each fits every ability at once over a `Dataset` with `Tolerance` and `MaxIterations` options, reports the `LogLikelihood`, predicts a `WinProbability` and converts an ability to the Elo scale. Plackett-Luce records rankings with `AddRanking`; Davidson records ties with `AddTie` and returns one tie parameter.
- `whr`: Whole-History Rating, fitted over a whole history with the `Drift`, `Iterations` and `PriorWins` options. `Ratings` returns one rating per competitor and played day, interpolates between two played days and reports the log-likelihood. Verified against the author's reference implementation.
- Fuzz targets for `glicko`, `glicko2`, `trueskill` and `openskill`.
- Runnable examples for `rating` and for eight algorithm packages.
- The project files: the CI workflow, Dependabot, the lint configuration, `CONTRIBUTING.md`, `SECURITY.md`, `STACK.md`, `AGENTS.md`, the domain language, the first two decision records, `README.md`, `FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md` and this changelog.

- The third decision record, `docs/adr/0003-verified-algorithms-only.md`: an algorithm ships only with expected values from a published source or an executed reference implementation.
- `ratingtest`: the controls of the `WinPredictor` case of `Assert`. A system whose win probability is capped, whose favourite is reversed or whose draw probability depends on the side makes the case report a violation.
- `glicko` and `glicko2`: `Game`, one game of a rating period as the opponent's skill and the player's outcome.
- `rating`: `RateSingles`, the adapter that rates a match of single competitors through a `TeamSystem`, each side as a one-member team; `trueskill.Rate` and `openskill.Rate` are it.
- `ratingtest`: `TestSystems_ZeroValue` in `ratingtest/systems_test.go` lists the zero value of every shipped system next to the system and checks its rejection.
- The fifth decision record, `docs/adr/0005-one-contract-rejections-at-the-boundary-and-shared-helpers.md`: a dataset rejects a self-comparison when it is recorded, the zero value of a system is rejected, one shared first-seen roster, `rating.RateSingles`.
- The fourth decision record, `docs/adr/0004-coded-errors-and-first-party-dependencies.md`: every error is a coded error of go-error-family, and a first-party dependency is allowed when it carries a concrete need.
- `errorfamily` sentinels in the ten packages: each package declares its errors as coded sentinels with an error code of the package and a condition, for example `elo.invalid_option` and `whr.self_game`, rejections, and `rating.skill_type`, `rating.nil_system`, `rating.not_team_system` and `rating.result_count`, orchestrations.
- The message tables: every package with sentinels has an `errors_test.go` whose `TestMessages` pins the exact message of every error path: ten packages with 142 rows in eleven files (the entry first read 141 rows in ten files; measured at the tag on 2026-12-30, T169), the 27 rows of `rating` split between `errors_test.go` and `errors_table_test.go` to stay under the line budget.
- `internal/errorcontext`: `Of` states what is wrong in place of the generic message of a sentinel, `In` names the place where an error arose, `Count` forms the plural of a noun that takes an s, `Plural` the plural of one given in both forms as a `Noun`, whose fields `One` and `Many` are named at every call site so the two forms cannot be swapped by position, as `Plural(2, Noun{One: "entry", Many: "entries"})`, and `NilOption` builds the error for a nil option; `Of`, `In` and `NilOption` keep the family and the code of the error they build on, and `fit.Configure` rejects a nil option with `NilOption`.
- Benchmarks: one `bench_test.go` per system, `rating`, `elo`, `glicko`, `glicko2`, `trueskill`, `openskill` and `whr`, twenty benchmarks beside the two of `internal/errorcontext`, each with `ReportAllocs` and `b.Loop` and without package-level state.
- The contract tests in `internal/errcontract`: `Assert` checks a package's sentinels and `AssertPaths` its message table, `TestEverySentinelDeclarationKeepsTheContract` parses the sentinel declarations of the module and `TestEveryErrorCallKeepsItsShape` scans every production error call, with the controls `TestViolations`, `TestPathViolations`, `TestAssertPassesAFakeSentinel`, `TestAssertPathsPassAFakePath` and `TestSourceScanControls`.
- `whr`: `ErrInvalidKey`, the rejection of a competitor key that does not compare equal to itself, such as a NaN float in a `Dataset[float64]`: `AddGame` returns an error wrapping it before anything is recorded, because no dataset could count such a key again. The day is checked first, then the self game, then the winner, then the loser.
- `bradleyterry`, `davidson` and `plackettluce`: `ErrInvalidKey`, the rejection of a competitor key that does not compare equal to itself, such as a NaN float in a `Dataset[float64]`: `Add`, `AddTie` and `AddRanking` return an error that wraps it before anything is recorded, because no dataset can find such a key again. The self-comparison, or a too short or repeated ranking, is checked first, then the winner, the loser, the first and the second competitor of a tie, then each competitor of a ranking in order, counted from one.
- `elo`: `ErrOverflow`, the rejection of an update that overflowed for the given skills: `Duel` returns it, with two zero skills, when a posterior rating is not finite, as `openskill` returns its `ErrOverflow`.
- `internal/fit`: `SelfEqual`, the shared check behind it: a key that does not compare equal to itself, such as a NaN float or a struct holding one, never finds its entry in a map.
- The sixth decision record, `docs/adr/0006-one-module-and-policed-packages.md`: the module stays one `go.mod`, because no second module passes the five gates of the go-modularize skill, and two tests hold the boundaries of its packages.
- `internal/architecture`: the boundary tests. `TestImportsRunDownward` allows a production import only when the layer table names it, and every allowance of the table runs downward, `TestEveryPackageDeclaresItsLayer` fails for a directory with production code that no layer names, and `TestPublicSurfaceMatchesOracle` compares every exported declaration of the eleven public packages, 289 lines in three oracle files (the entry first read 291; measured at the tag on 2026-12-30, T169), with the tree, and names every line to paste for a public package that no oracle names; `TestPackageHoldsNoProductionCode` keeps the package itself free of production code; each rule has a planted control, and the package takes the place of the one import rule of `internal/errcontract/imports_test.go`.
- The module-boundary review of the go-modularize skill: `docs/modularization/2026-12-24_PROPOSAL.html` and `docs/modularization/2026-12-24_EXECUTION_PLAN.html`.
- Fuzz targets for `elo`, `bradleyterry`, `plackettluce`, `davidson` and `whr`: NaN, infinities and extreme keys and days return an error or a finite result, never a panic. They join the four existing targets, and the CI fuzz job runs all nine.
- The flake check `function-budget`: a `go/parser` program fails the check on any production function over 30 lines, so the file and function budgets are both enforced by `nix flake check`.

### Changed

- The NaN-or-infinity checks of fourteen test files call `mathx.Finite`, the check the production code shares; `internal/mathx/limits_test.go` keeps its own because it tests `mathx`.
- Every package lints to zero findings: golangci-lint 2.16.0 reports no issue in the module (`golangci-lint run ./... --timeout 30m` printed `0 issues.` on 2026-12-19; the `buildflow` lint step could not run it because the installed `buildflow` binary calls a flag that 2.16.0 rejects).
- The CI workflow pins golangci-lint `v2.16.0`, the version the local binary reports.
- **Breaking:** `glicko.RatePeriod` and `glicko2.RatePeriod` take the games of a rating period as `...Game`. They used to take two slices, opponents and outcomes, that had to agree.
- **Breaking:** `rating.ErrInvalidSkill` replaces `rating.ErrNonFiniteSkill`. A skill whose uncertainty is not positive wraps it too, where `glicko`, `glicko2`, `trueskill` and `openskill` used to wrap their own `ErrInvalidOption`.
- `elo`, `glicko`, `glicko2`, `trueskill` and `openskill`: the zero value of a system is rejected by `Duel`, `Rate` and `ExpectedScore` and, for the period systems, by `RatePeriod` and `Idle`, by the `RateTeams` and `ExpectedScore` of `trueskill`, and by the `Rate`, `RateTeams`, `PredictWin`, `PredictDraw` and `ExpectedScore` of `openskill`, with an error that wraps the package's `ErrInvalidOption` and a message that ends with "the system is the zero value, build it with New or Default". It used to rate with settings that are all zero.
- `elo`: a skill whose rating is not finite is reported as in Glicko and Glicko-2, naming its side (`side 0: rating is NaN, it must be finite`).
- **Breaking:** `bradleyterry.Dataset.Add` and `davidson.Dataset.Add` and `AddTie` return an error. A comparison of a competitor with themselves returns an error wrapping `ErrSelfComparison` that names the competitor and records nothing; the hidden broken flag and the rejection inside `Fit` are gone.
- **Breaking:** `whr.Skill` and `davidson.Result` have lower-case `json` tags. They used to serialize under their Go field names (`Rating`, `Deviation`, `Skills`, `Tie`) and now serialize as `rating`, `deviation`, `skills`, `tie`, like every other result type.
- `elo`, `glicko` and `glicko2`: each package checks its system and its sides once in one unexported `check`, and the three `Rate` methods are one line through `internal/duel.RatePairwise`; no behaviour change.
- `bradleyterry`, `davidson`, `plackettluce` and `whr`: the batch models share one first-seen list of competitors, `internal/fit.Roster`; they keep their own `Dataset` types but no list of their own, and `Competitors()` and `Players()` still return copies; no behaviour change.
- `openskill`: one unexported `side` type replaces `squad` and `team`; no number changed.
- `mathx.Finite` replaces every hand-written NaN-or-infinity test in validation and in the helpers of `ratingtest`; no behaviour change.
- `rating`: the doc comments of `System`, `Table.Restore` and `Table.Standings` say what the code does: a system comes from `New` or `Default`, the zero value is rejected by every method that can return an error, `Newcomer` returns the zero skill on the zero value, and a forgotten competitor keeps its place in the first-seen order.
- `rating.Recorded` and `rating.Standing` have lower-case `json` tags (`key`, `skill`, `known`), like every other result type; `rating/json_test.go` pins them.
- **Breaking:** `rating.Table.Set` returns an error, which wraps `ErrInvalidKey` for a key that does not compare equal to itself; nothing is stored then.
- `rating`: a count of entries in a message reads "1 entry" and "2 entries"; it read "2 entrys".
- `rating`: the doc comments of `Erase`, `RateSingles`, `Set`, `Record`, `RecordTeams` and `Restore` say what the code does: a nil pointer of a pointer skill type is no skill, a key must compare equal to itself, and `Restore` undoes a recording only when its snapshot is the latest; an older one restores what it saw and leaves every later posterior as it is.
- `rating/json_test.go` pins the `json` keys of `Match`, `ranks` and `weights`, with and without weights; it pinned only `Standing` and `Recorded`.
- The Nix flake passed its full check on a committed tree for the first time: `nix flake check --no-write-lock-file` on 2026-12-15 at 18:20 (format, line budget, build, test, race, vet and lint). The four fuzz targets ran 45 seconds each the same day without a failure.
- **Breaking:** the message of every error changed: the code prints once, in front, and the statement of the call site stands in place of the generic sentinel text; a `rating.ErrRankCount` for 1 entry against 2 sides used to read `rating: ranks need one entry per side: got 3 for 2 sides` and now reads `[rejection:rating.rank_count] Ranks has 1 entry for 2 sides, but every side needs one`; `errors.Is` still finds the sentinel.
- The doc comments of `plackettluce.NewDataset`, `davidson.NewDataset`, `bradleyterry.NewDataset` and `whr.NewDataset` say that the zero value of the dataset is ready as well and that the nil pointer panics on the first record.
- `go.mod` requires `github.com/larsartmann/go-error-family` v0.12.0, the module that gives every error its code and family; the errors are no longer built with the standard library.
- `bradleyterry`, `plackettluce` and `davidson`: the message of a fit that did not converge says the change must end at or below the tolerance, which is the rule the iteration applies. It said below.
- `whr`: the `won` flag of a game of the history, which nothing read, is gone, and `Ratings.At` answers a day after the last played one with the return that follows its loop instead of a second check before the loop and an unreachable return after it; no number changed.

- TODO_LIST purge (2026-12-24): T37 — done at `fe35b4c`: the two test-file clones that BuildFlow's `art-dupl` step reported, in `glicko/glicko_test.go` and `openskill/openskill_test.go`, are the same three-newcomer scenario in each package's own vocabulary, with the shared behaviour pinned once by `ratingtest.Assert`; they are accepted as owned declarations
- TODO_LIST purge (2026-12-24): T41 — done at `fe35b4c`: all 38 commits of `91c3834~1..8199728` build, each extracted into its own directory, so the auto-commit daemon never committed a tree that does not build; the first loop's 18 failures were its own artifact, a shared extraction directory
- TODO_LIST purge (2026-12-24): T44 — done at `fe35b4c`: `nix flake show` succeeds on the tree, so the parse failure of 2026-12-08 no longer reproduces and BuildFlow's nix checker reports only the inlined `vendorHash`
- TODO_LIST purge (2026-12-24): T66 — done at `fe35b4c`: the inline health report of Accuracy 7.25 and Fitness 8.03 was delivered in the conversation of 2026-12-24 and never written to a file
- TODO_LIST purge (2026-12-24): T116 — done at `4dde755`: two rules are in `AGENTS.md`: a TODO row removed as done strikes the report rows it was harvested from in the same step, and a probe lives under `~/.cache/go-rating/`, never in the tree
- TODO_LIST purge (2026-12-24): T117 — done at `2a6dc0a`: the five `zero_test.go` files stay as owned declarations, recorded as decision 12 of ADR 0005
- TODO_LIST purge (2026-12-24): T49 — done at `4dde755`: the flags of BuildFlow's `art-dupl` step stand in `AGENTS.md`: semantic mode, threshold 5 statements, test files included where the CLI excludes them, 14 findings in 7 groups of 2 at `-t 5`
- TODO_LIST purge (2026-12-24): T53 — done at `4dde755`: both `art-dupl` tools were measured on one commit, and the date and the numbers stand in the duplication rule of `AGENTS.md`
- TODO_LIST purge (2026-12-24): T71 — done at `dfe2425`: `docs/status/README.md` indexes the live and the archived reports and says which are live
- TODO_LIST purge (2026-12-24): T113 — done at `ef35071`: the cap of Glicko's idle deviation matches the paper and is pinned by `glicko.TestDefault_Constant`; the band of Glicko-2 is documented as an extension in `glicko2/period.go`, and whether it stays is an open question in `ROADMAP.md`
- TODO_LIST purge (2026-12-24): T114 — done at `258ce54`: the flake check `function-budget` fails on any production function over 30 lines, with a negative control over the test files
- TODO_LIST purge (2026-12-24): T118 — done at `36a54bb`: the rejected update of a tie under `DrawProbability(0)` prints a plain `0` for the draw margin instead of `-0`
- TODO_LIST purge (2026-12-24): T119 — done at `6ad0211`: no change in code; the doc of `rating.Table.Restore` has carried the provenance sentence since the first commit, so the row was stale
- TODO_LIST purge (2026-12-24): T120 — done at `dc03e2d`: the bound is documented from a probe, `newVolatility`'s doc states that the volatility step returns the prior where sigma squared meets the float64 limit; the figure of 709.78 in the row was wrong
- TODO_LIST purge (2026-12-24): T121 — done at `4e41927`: fuzz targets for `elo`, `bradleyterry`, `plackettluce`, `davidson` and `whr`, and the CI fuzz job runs all nine
- TODO_LIST purge (2026-12-24): T123 — done at `f77dd11`: the seven files the subagents wrote on 2026-12-23 were read line by line; five real defects were found and fixed, among them the reference of `internal/mathx/limits_test.go` and the openskill Partial benchmark widened to six sides

- TODO_LIST purge (2026-12-25): T115 — done: the first CI run after `2ee0df5` was the push of `701921b` at 2026-12-23 19:52 UTC, success, and the runs of `013a817` and `5ba7c59` passed too; read from `gh run list --limit 12` on 2026-12-25

- TODO_LIST purge (2026-12-25): T127 — closed: the weekly check was on all along; `.github/dependabot.yml` has carried the weekly schedules for `gomod` and `github-actions` since `7cfefd6`, and `gh run list --workflow "Dependabot Updates"` shows the runs `51467747163` and `51467747038` of 2026-12-23 and `49936024193` and `49936024189` of 2026-12-16, all successful; read on 2026-12-25

- TODO_LIST purge (2026-12-25): T08 — closed: the project is known to `meta` since `.config/metadata.yaml` landed at `8b33516` on 2026-12-10; `meta get --project go-rating` answers with the record on 2026-12-25, its tags none and its importance unranked
- TODO_LIST purge (2026-12-25): T130 — closed: both pushes of 2026-12-25 were read; run `51761592710` at 09:17 UTC failed in the fuzz job of `glicko2` alone, which row T132 now holds, while its test, lint and secret-scan jobs were green; run `51795810990` at 13:56 UTC passed whole; read from `gh run list --limit 4` and `gh run view` on 2026-12-25

- TODO_LIST purge (2026-12-26): T131 — closed: the report `docs/status/archived/2026-12-08_11-09_deduplication-run-status.md` carries a verdict on all 45 of its next things (its banner of 2026-12-26 names 39 verdicts and 6 open or routed rows; read again on 2026-12-30, T169) since `cc57e15` and is archived at `98b6a62` on 2026-12-26 with its banner, its manifest row and its index row; `docs-gates cadence .` then prints 15 live reports and ARCHIVE-HEALTHY, where it printed 16 and ARCHIVE-OVERDUE the day before; the next oldest live report, `2026-12-08_13-58_go-rating-planning-status.md`, reaches the limit of 21 days on 2026-12-29

- TODO_LIST purge (2026-12-26): T133 — closed: the sentence stands in the duplication bullet of AGENTS.md since `1318cdb`
- TODO_LIST purge (2026-12-26): T134 — closed: the cost stands in the duplication bullet of AGENTS.md since `1318cdb`

- TODO_LIST purge (2026-12-27): T32 — closed: ruled 2026-12-26: `art-dupl -t 5 .` is the quick measure, the `art-dupl` step of BuildFlow is the gate, and the clone groups judged harmless are accepted in `.buildflow-baseline.json` since `a64ea85`, with the command, the threshold and the reasons in `AGENTS.md`
- TODO_LIST purge (2026-12-27): T34 — closed: ruled 2026-12-26: a claim per package and one session per document, written into `AGENTS.md` since `ff81a1b`
- TODO_LIST purge (2026-12-27): T72 — closed: answered by the rulings of 2026-12-26 under Open questions in `ROADMAP.md`, which the owner delegated to the session
- TODO_LIST purge (2026-12-27): T132 — closed: fixed: `RatePeriod` of `glicko2` checks its result and returns an error wrapping `ErrNoConvergence` when the rating is not finite (`bac0b6c`), the seed is under `glicko2/testdata/fuzz/`, and CI run 51976126286 on `55648b1` is green with its nine fuzz jobs
- TODO_LIST purge (2026-12-27): T128 — closed: ruled 2026-12-26: a push waits for a green tree, written into `AGENTS.md` since `ff81a1b`
- TODO_LIST purge (2026-12-27): T105 — closed: ruled 2026-12-26: the catalogue program stays under the cache directory, untracked, until the owner trashes it
- TODO_LIST purge (2026-12-27): T112 — closed: done: the `nixpkgs` input of the flake has carried Go 1.27.5 since 2026-12-24, and on 2026-12-26 `nix develop --command govulncheck ./...` found nothing, `nix flake check --all-systems --no-build` passed and the full `buildflow` under `nix develop` passed
- TODO_LIST purge (2026-12-27): T122 — closed: closed on the record 2026-12-26: `nix flake check --all-systems --no-build` evaluates every check for the two other systems and passed, and nothing is built on them until a second system is in use (ruling in `ROADMAP.md`, Open questions)
- TODO_LIST purge (2026-12-27): T124 — closed: ruled 2026-12-26: one module, the layer guard stays, the oracle stays also after the first release, and there is no size policy (`ROADMAP.md`, Open questions)
- `rating`: in a pairwise replay the side with the lower input index is the home side of each duel. It used to be the better-ranked side, so `elo.Rate` with `HomeAdvantage` gave the bonus to the winner of every replayed duel and `Rate` of a two-sided match differed from `Duel` with the first side at home. Results of a duel system without a home advantage are unchanged.
- `ratingtest`: `SideAdvantage` also skips the mirror case, because the mirror of a match moves the home side. A system with a side advantage that does not declare it now fails the mirror when its home side gains more on a win.
- `trueskill`: the doc comment of `ErrFloatingPoint` lists the inputs every check accepts and the update cannot rate: two sides about 500 points or more apart in a decided match, a tie about 510 points or more apart, a `Sigma` of 1.3e154 or more, both weights 0 in a decided match of single competitors, and every tie under `DrawProbability(0)`. The error names a draw margin or a standardized difference that is not finite instead of printing NaN, and a tie of such a match returns that error instead of skills that are NaN.
- `openskill`: the documentation of `Rate` and `RateTeams` says what the weights of a match do: the weights of a team are relative to each other and are rescaled onto the range 1 to 2, so a team of one member always counts 2 and a team whose weights are all equal counts 1 for every member, whatever their values; nil counts every member as 1, so a weight of 0 does not mean the member did not play. The behaviour is the reference implementation's and is unchanged; a property test over the five models pins it.
- `internal/mathx`: the doc comment of `NormalCDFInverse` states its limits: the value is finite only for a probability strictly between 0 and 1, 0 answers minus infinity and 1 plus infinity, and a probability at or below 1e-17 also answers minus infinity; a table test pins them.

### Removed

- `glicko.ErrMismatchedResult` and `glicko2.ErrMismatchedResult`. A rating period is a list of games, so it can no longer hold an outcome without an opponent.
- `rating.ErrNonFiniteSkill`, replaced by `rating.ErrInvalidSkill`.
- `internal/fit`: `Roster.Len` is removed; nothing called it.
- `internal/errcontract/imports_test.go`, the one import rule of the error-contract package; the layer table of `internal/architecture` keeps its rule and covers every production import of the module.

### Fixed

- `rating`: `Record` and `RecordTeams` return an error that wraps `ErrResultCount` and leave the table unchanged when a system returns a wrong number of skills or teams. They used to panic.
- `rating`: `RateSingles` returns an error that wraps `ErrNilSystem` and no result when the team system is nil or a nil pointer, before the skills are looked at. It used to panic.
- `rating`: `Rate` of an erased system rejects a nil pointer of the wrapped system's pointer skill type with an error that wraps `ErrSkillType`, as it rejects a nil skill. It used to hand it to the wrapped system, which panicked on a field access.
- `rating`: a competitor key that does not compare equal to itself, such as `math.NaN()` in a `Table[float64, S]`, is rejected by `Set`, `Record` and `RecordTeams` with an error that wraps `ErrInvalidKey`, before anything changes in the table. It used to be stored once per call, so `Len` and `Standings` listed rows that `Known` and `Skill` denied.
- `internal/matchranks`: `InputRanks` answers nil for a number of sides that is not positive, as `Tie` answers a match without ranks. It used to panic on a negative count.
- `rating`: `RateSingles` returns an error that wraps `ErrResultCount` and no result when the team system returns another number of teams than the match has sides, or a team of another size than one. An empty team used to panic with an index out of range.
- `rating`: `Standings` lists every known competitor once. A newcomer that was recorded, forgotten by a restore and recorded again used to appear twice; it now keeps its first-seen position.
- `ratingtest`: a case of `Assert` that does not apply to the system records nothing while `Collect` is used, and the next case runs. The case used to call `Skip` on the test that runs the suite, which ended it at the first inapplicable case and dropped every violation collected before it.
- `whr`: a competitor key that does not compare equal to itself, such as `math.NaN()` in a `Dataset[float64]`, is rejected by `AddGame` with an error that wraps `ErrInvalidKey`, and nothing is recorded. It used to be appended to the players on every call and to get no node, so `Players()` listed it again and again and `Fit` panicked with an index out of range.
- `bradleyterry` and `davidson`: `Add(NaN, 1)` with a float dataset used to panic with "assignment to entry in nil map", and `Add(1, NaN)` used to record a phantom competitor that `Fit` then blamed for never winning. Both are rejected with an error that wraps `ErrInvalidKey` and record nothing.
- `plackettluce`: `AddRanking([]float64{NaN, NaN})` used to be accepted although a repeated competitor is rejected. It now returns an error that wraps `ErrInvalidKey` and records nothing.
- `trueskill`: `ExpectedScore` returns an error that wraps `rating.ErrInvalidSkill` for a competitor whose deviation is not positive, as `RateTeams` does for a member; it used to answer a score. `Expose` answers 0 on the zero value, as `Quality` does; it used to answer NaN.
- `openskill`: `ErrOverflow` from a large mean in the Plackett-Luce model. A quotient `mu / c` outside the range from -600 to 600 makes every sum reduce its terms by its own largest quotient, which cancels in every ratio the model forms; within the range nothing changes and every pinned vector stays bit for bit as it was. A mean of 1e4 at a sigma of 8.33 against a newcomer, and a mean of minus 1e4 that finishes last, returned `ErrOverflow` and now return finite skills in all five models.
- `glicko2`: `Idl

e` grows the deviation in one step, `sqrt(phi^2 + periods*sigma^2)`, instead of once per idle period, so a large `periods` returns at once (`math.MaxInt` used to run for minutes), and caps it at the larger of the player's own deviation and the newcomer's instead of at the newcomer's alone, so an idle player never loses uncertainty: with `Initial(1500, 50, 0.06)`, `Idle(Skill{1500, 300, 0.06}, 1)` returned deviation 50. The one-step deviation equals the loop to the last bit for one period and within 3 ulps for two, five and ten.
- `glicko2`: the volatility iteration computes `a = ln(sigma^2)` as `2 ln(sigma)`, so an accepted extreme volatility no longer ends the period at 0 or infinity with no error: 1e-170 gave 0, which the next period rejected, and 1e155 gave plus infinity. Both now give a finite posterior volatility, and a result that is not positive and finite is an error wrapping `ErrNoConvergence`.
- `glicko2`: `RatePeriod` never returns a skill no later period could use. A period whose steps 6 to 8 have no finite float64 value, which only a skill near the edges of the float64 range reaches, returns the zero skill and an error wrapping `ErrNoConvergence` that names the three values. CI's fuzz job found one input in about a million whose rating came back as plus infinity with no error (seed `39b7fb5e3e622758`: a volatility of 1e155 against an opponent rated 135000, won); the same path was open with a normal volatility and a deviation of 1e156 or more. The seed is pinned under `glicko2/testdata/fuzz`, `period_test.go` holds it as a rejection and the message table of the package pins the message. Five minutes of fuzzing after the fix, 40.7 million executions, found nothing.
- `trueskill`: the message of the rejected update of a tie under `DrawProbability(0)` prints a plain `0` for the draw margin. The inverse of the median could come back as negative zero, and the message printed it.
- `trueskill`: a nil pointer to a system is treated as the zero value: `Rate`, `RateTeams` and `ExpectedScore` return the error that wraps `ErrInvalidOption` and ends with "the system is the zero value, build it with New or Default", and `Newcomer`, `Quality`, `Expose`, `WinProbability` and `DrawProbability` answer what the zero value answers. Every method but `Rate` used to panic with a nil pointer dereference.
- `openskill`: a nil pointer to `OpenSkill` is treated exactly like the zero value by every exported method: each method that can return an error answers an error wrapping `ErrInvalidOption` with the message of the zero value instead of a nil pointer dereference, and `Newcomer` answers the zero skill.
- `elo`, `glicko` and `glicko2`: a nil pointer to a system is treated exactly like the zero value by every exported method: `Duel`, `Rate`, `ExpectedScore` and, for `glicko` and `glicko2`, `RatePeriod` and `Idle` return the error that wraps `ErrInvalidOption` and ends with "the system is the zero value, build it with New or Default", and `Newcomer` answers the zero skill; every exported method of the three packages used to panic with a nil pointer dereference. The check is the shared `duel.CheckSystem`, which rejects a nil pointer before any field is read.
