# Design note: one shape for the result of a fit across the four batch models

Status: design note, a recommendation for the owner to rule on (not started)

Written 2026-12-27, after the v0.1.0 tag (`CHANGELOG.md`, the `v0.1.0` heading). The terms follow `docs/DOMAIN_LANGUAGE.md`; every citation was read on this tree on the day of writing.

## Context

The four batch models share one verb and not one noun: each package declares its own `Fit`, and each `Fit` answers a differently shaped result. The release note allows breaking changes between minor versions before 1.0 (`CHANGELOG.md`, the first paragraph under `v0.1.0`), but every changed exported declaration costs an oracle line in the same change (`AGENTS.md`, line 65), and the surface of the four packages is pinned today: the four `Fit` lines sit at internal/architecture/surface_oracle_batch_test.go:29, internal/architecture/surface_oracle_batch_test.go:36, internal/architecture/surface_oracle_batch_test.go:84 and internal/architecture/surface_oracle_batch_test.go:112.

| Package      | Signature of `Fit`                                                            | Result shape                               | Declared at              |
| ------------ | ----------------------------------------------------------------------------- | ------------------------------------------ | ------------------------ |
| bradleyterry | `Fit[K comparable](data *Dataset[K], options ...Option) (map[K]Skill, error)` | one `Ability` per `Competitor`, a bare map | bradleyterry/fit.go:33   |
| plackettluce | `Fit[K comparable](data *Dataset[K], options ...Option) (map[K]Skill, error)` | one `Ability` per `Competitor`, a bare map | plackettluce/fit.go:37   |
| davidson     | `Fit[K comparable](data *Dataset[K], options ...Option) (Result[K], error)`   | the skills map plus the `Tie parameter`    | davidson/davidson.go:235 |
| whr          | `Fit[K comparable](data *Dataset[K], options ...Option) (*Ratings[K], error)` | one rating per `Competitor` and `Day`      | whr/whr.go:159           |

The two map shapes are built by the same helper of the shared fit package: `fit.By(competitors, fit.Abilities(worths), ability)` at bradleyterry/fit.go:55 and plackettluce/fit.go:55, with `By` at internal/fit/fit.go:176. Davidson fills the same map inside its struct (davidson/fit.go:116, the `result` method). `Result[K]` itself is two exported fields, the skills map and the tie, each with its lower-case tag (davidson/davidson.go:182 to 185). `Ratings[K]` is the opposite of a data shape: all three of its fields are unexported (whr/whr.go:150 to 154), and a caller reads it only through methods: `Days` (whr/whr.go:213), `On` (whr/whr.go:230), `At` (whr/whr.go:244) and `LogLikelihood` (whr/whr.go:267).

Where the shapes disagree, axis by axis:

| Axis           | bradleyterry and plackettluce                                                         | davidson                                                                    | whr                                                                                              |
| -------------- | ------------------------------------------------------------------------------------- | --------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| Wrapper        | a bare `map[K]Skill`                                                                  | `Result[K]`, two exported fields (davidson/davidson.go:182)                 | `*Ratings[K]`, unexported fields, a method set (whr/whr.go:150)                                  |
| Log-likelihood | a function over the map (bradleyterry/fit.go:81, plackettluce/fit.go:60)              | a function over `Result[K]` (davidson/davidson.go:261)                      | a method on the fitted value (whr/whr.go:267)                                                    |
| Skill type     | `Skill{Ability}` (bradleyterry/bradleyterry.go:135, plackettluce/plackettluce.go:149) | `Skill{Ability}` (davidson/davidson.go:171)                                 | `Skill{Rating, Deviation}`, a `rating.Uncertain` (whr/whr.go:51, the assertion at whr/whr.go:48) |
| JSON           | no tags on the result, no json test in either package                                 | the whole result pinned, tags `skills` and `tie` (davidson/json_test.go:26) | the `Skill` pinned only; `Ratings` carries no tags (whr/json_test.go:16)                         |
| Options        | over the shared `fit.Settings` (bradleyterry/fit.go:13, plackettluce/fit.go:14)       | over the shared `fit.Settings` (davidson/davidson.go:213)                   | over the private `settings` of the package (whr/whr.go:78)                                       |

The JSON row is worth a second look. The house rule says every exported result type carries lower-case tags and a test pins them (`AGENTS.md`, line 67), naming whr/json_test.go and davidson/json_test.go; in fact only davidson pins a result whole, `whr` pins its `Skill` alone, and the two map-returning packages have no json test at all, because a bare map carries no tags of its own.

How callers consume the results, read in the tests and the README:

| Caller                           | Reads the result as                                     | At                              |
| -------------------------------- | ------------------------------------------------------- | ------------------------------- |
| README, the batch example        | `skills, _ := bradleyterry.Fit(data)`, then `skills[k]` | README.md:167                   |
| bradleyterry runnable example    | the map, then `skills["sweden"].Ability`                | bradleyterry/example_test.go:18 |
| plackettluce optimizer test      | feeds the returned map straight into `LogLikelihood`    | plackettluce/maximum_test.go:44 |
| davidson test, negative tie case | rebuilds a `Result` from parts to call `LogLikelihood`  | davidson/davidson_test.go:225   |
| davidson runnable example        | `result.Skills["a"].Ability` and `result.Tie`           | davidson/davidson_test.go:277   |
| whr property tests               | methods only: `On`, `At`, `Days`                        | whr/properties_test.go:198      |

The `whr` shape is not a dressed-up map. `On` answers false away from a played day (whr/whr.go:230), `At` interpolates between two played days and stays constant before the first and after the last (whr/whr.go:244), so there is no single `Skill` per competitor to put in a map, and the domain language defines `Ratings` as one rating per competitor and played day on exactly that ground (docs/DOMAIN_LANGUAGE.md, line 225). The accidental disagreement is the one between the three ability fits: two answer a map, and one wraps the same map in a struct to carry one number, the tie.

## Options

**(a) Keep the shapes as they are.** Benefit: nothing breaks after the tag; every oracle line, every JSON pin and the README example stand, and each shape carries exactly what its model needs. Cost: a program that fits two of the three ability models writes two shapes and two forms of `LogLikelihood` for one concept; generic helper code over a fit result must special-case davidson; the asymmetry is documented nowhere outside this note.

**(b) One map for the three ability fits, the tie travels as a value.** `davidson.Fit` answers the map and the tie beside it, and `LogLikelihood` takes the tie as an argument:

```go
func Fit[K comparable](data *Dataset[K], options ...Option) (map[K]Skill, float64, error)
func LogLikelihood[K comparable](skills map[K]Skill, tie float64, data *Dataset[K]) (float64, error)
```

Every other Davidson function already takes the tie as a plain argument: `WinProbability(winner, loser, tie)` (davidson/davidson.go:189) and `TieProbability(a, b, tie)` (davidson/davidson.go:196), so today the struct is the only place the parameter lives in. `Result[K]` and its whole-result JSON pin disappear; the pin folds into the `Skill`. Breaking surface: five oracle lines of one package (internal/architecture/surface_oracle_batch_test.go, lines 75 to 77 and 84 to 85). Benefit: the shape the README teaches first (README.md, lines 161 to 171) becomes the one shape of every fit that answers one `Ability` per competitor, and user code generic over `map[K]S` with a `Score() float64` constraint covers all three verbatim.

The davidson call sites an option (b) moves, every one read on this tree:

| Call site                                                           | What it does today                                                     |
| ------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| davidson/davidson_test.go:49                                        | `runFit` helper answers `Result[string]`                               |
| davidson/davidson_test.go:60                                        | `logLik` helper takes `Result[string]`                                 |
| davidson/davidson_test.go:197, 225, 239                             | `TestLogLikelihood`, two `Result` literals rebuilt from parts          |
| davidson/davidson_test.go:271                                       | the `Example`, prints `result.Skills[...]` and `result.Tie` (line 277) |
| davidson/maximum_test.go:68                                         | `checkOptimizer` takes `Result[string]`                                |
| davidson/maximum_test.go:151                                        | the tie-free fixed point, a `Result[string]` literal                   |
| davidson/maximum_test.go:158                                        | `handLikelihood` takes `Result[string]`                                |
| davidson/fuzz_test.go:53                                            | `checkResult` takes `Result[float64]`                                  |
| davidson/errors_test.go:47, 61, 75, 89, 116, 179, 194, 208          | eight `Fit` calls that read only the error                             |
| davidson/errors_test.go:103, 222                                    | two `LogLikelihood` calls over `Result` literals                       |
| davidson/invalid_key_test.go:162                                    | one `Fit` call                                                         |
| davidson/zero_dataset_test.go:32                                    | one `Fit` call                                                         |
| davidson/json_test.go:16                                            | the whole-result JSON pin                                              |
| internal/architecture/surface_oracle_batch_test.go:75 to 77, 84, 85 | five oracle lines                                                      |

No testdata moves with them: the fuzz seeds are plain floats added with `f.Add` (davidson/fuzz_test.go, lines 17 to 25), and the only testdata directory of the tree belongs to `glicko2`.

**(c) One named struct for the three ability fits.** `bradleyterry` and `plackettluce` gain a `Result[K]{Skills map[K]Skill}` and answer it; davidson keeps its richer one. Benefit: a named place to grow per-fit quantities (davidson's `Tie` shows result shapes grow), a method set per result, one JSON contract per package, all additive-shaped in spirit. Cost: a breaking change in two packages instead of one, two new structs of exactly one field today, two new JSON pins and their tests, the README example and `rating/readme_test.go` move, and every map read in the tests becomes a field read.

**(d) One shape for all four, `whr` included.** A shared result type every `Fit` answers: skills per competitor and, for `whr`, per day. Benefit: literally one shape; a caller switches models without learning a new result. Cost: the largest breaking change of the four, and it fights the model. A per-competitor map cannot answer "the rating on day d" without flattening to per-day entries, which the three static fits would fill with junk, or without hiding `At`'s interpolation behind a lookup; the shared `Skill` must merge `Ability` with `Rating` and `Deviation`; and `Ratings.LogLikelihood` is a method on a fitted value, not a function over given skills, so the shared shape cannot carry it.

| Option | Breaking surface                             | New exported declarations         | README                   | Packages touched                           |
| ------ | -------------------------------------------- | --------------------------------- | ------------------------ | ------------------------------------------ |
| a      | none                                         | none                              | unchanged                | none                                       |
| b      | five oracle lines, davidson                  | none; one type is removed         | unchanged                | `davidson` only                            |
| c      | two `Fit` and two `LogLikelihood` signatures | two result structs, two JSON pins | the batch example moves  | `bradleyterry`, `plackettluce`, `davidson` |
| d      | all four `Fit` signatures                    | a shared result type and its home | both batch sections move | all four, plus a new package               |

## Recommendation

Recommend (b): the three ability-based fits answer `map[K]Skill` verbatim, and the `Tie parameter` becomes an argument everywhere, as it already is for `WinProbability` and `TieProbability`.

1. The disagreement it removes is accidental: davidson wraps a map that two other packages return bare, and the wrapper exists to carry one float. The model does not need the wrapper; the tie is a fitted scalar, and one `Fit` call may return it beside the skills.
2. The disagreement it keeps is principled: `whr` fits a strength that changes per day, `At` interpolates, and no map of skills can say that. This note does not fight the model.
3. The cost is one package, before 1.0, when the changelog allows breaking changes between minors (`CHANGELOG.md`, the first paragraph under `v0.1.0`), and the seeds of its fuzz test are plain floats, so no corpus moves.
4. The target is the shape the README teaches first (README.md, lines 161 to 171), so the documents get simpler, not longer.

The change must guarantee:

- Every fit still answers a value that shares nothing with its dataset: the maps are allocated per call (internal/fit/fit.go:176), and `whr` promises it in prose at whr/whr.go:147.
- A rejected fit still answers no skills: `nil` today (bradleyterry/fit.go:36), the zero `Result[K]` today (davidson/davidson.go:238), so a nil map and a zero tie after (b).
- The tie rejection survives unchanged: a tie may be zero but not negative or non-finite (davidson/davidson.go:262), now checked on the new argument.
- No error code moves: the sentinels stay in `davidson` with their codes, per `docs/adr/0004`, and their `errors_test.go` lists stay.
- The oracle changes in the same change as the declarations (`AGENTS.md`, line 65), so `TestPublicSurfaceMatchesOracle` (internal/architecture/surface_test.go:19) stays the guard.

If the owner rules no breaking change until the next minor is due, option (a) applies and this note waits; nothing in it decays.

## Out of scope

- The `whr` shape: this note keeps `Ratings[K]` and its method set as they are.
- Shared accessor interfaces or one result interface across packages: no caller has asked, and the concrete-need rule of `docs/adr/0004` governs new packages.
- New per-fit quantities, such as the log-likelihood of the fitted model or the iteration count at convergence: only `whr` exposes one today, as a method, and adding them is its own decision.
- Unifying the `Option` types, the shared `fit.Settings` against `whr`'s private `settings`: named here as evidence, not proposed.
- The error sentinels of the four datasets: owned by `docs/planning/2026-12-26_17-45_one-home-for-the-dataset-errors.md`.
- Any edit to `FEATURES.md`, `TODO_LIST.md`, `ROADMAP.md` or `CHANGELOG.md`: they are named here as constraints only.

## Steps

Steps 1 to 4 land in one batch, so the tree never builds red (`AGENTS.md`, line 90); each step names the test or command that verifies it.

- [ ] Change `davidson.Fit` to answer `(map[K]Skill, float64, error)`, with the `result` method at davidson/fit.go:115 returning the parts. Verify: `go build ./...` and `go test ./davidson -count=1`.
- [ ] Change `davidson.LogLikelihood` to `(skills map[K]Skill, tie float64, data *Dataset[K])`, keeping the tie rejection of davidson/davidson.go:262 on the new argument. Verify: `go test ./davidson -run TestLogLikelihood`.
- [ ] Delete `Result[K]`, fold the JSON pin of davidson/json_test.go into the `Skill`, and rename its test. Verify: `go test ./davidson -run TestSkillJSON`.
- [ ] Move the in-package call sites of the table above: `runFit`, `logLik`, `TestLogLikelihood`, the `Example` (davidson/davidson_test.go), `checkOptimizer` and `handLikelihood` (davidson/maximum_test.go), `checkResult` (davidson/fuzz_test.go), the `Fit` and `LogLikelihood` calls of errors_test.go, invalid_key_test.go and zero_dataset_test.go. Verify: `go test ./davidson -count=1` and `go vet ./...`.
- [ ] Rewrite the five oracle lines (internal/architecture/surface_oracle_batch_test.go, lines 75 to 77 removed, lines 84 and 85 rewritten) in the same change. Verify: `go test ./internal/architecture -run TestPublicSurfaceMatchesOracle`.
- [ ] Correct the `Result` row of `docs/DOMAIN_LANGUAGE.md` (line 200) in the same change; the file's header says the code wins (docs/DOMAIN_LANGUAGE.md, line 5). Verify: `dprint check docs/DOMAIN_LANGUAGE.md`.
- [ ] Leave the README alone: the only batch example is bradleyterry (README.md, lines 161 to 171) and the whr paragraph stays true (README.md, line 177). Verify: `go test ./rating -run TestReadmeSnippetsMatchExamples`.
- [ ] Run the gates on the finished tree: `go test ./... -race -count=1`, `golangci-lint run ./...`, `dprint check`, `gitleaks git . --redact`.

## Sources and verification

- Read on 2026-12-27: `AGENTS.md`, `docs/DOMAIN_LANGUAGE.md`, `CHANGELOG.md`, `README.md`; `bradleyterry/fit.go`, `bradleyterry/bradleyterry.go`, `bradleyterry/example_test.go`; `plackettluce/fit.go`, `plackettluce/plackettluce.go`; `davidson/davidson.go`, `davidson/fit.go`, `davidson/davidson_test.go`, `davidson/maximum_test.go`, `davidson/fuzz_test.go`, `davidson/json_test.go`; `whr/whr.go`, `whr/json_test.go`, `whr/properties_test.go`; `internal/fit/fit.go`, `internal/fit/roster.go`; `internal/architecture/surface_oracle_batch_test.go`, `internal/architecture/surface_test.go`; `rating/readme_test.go`.
- Every `Fit` call site quoted above comes from `rg 'Fit('` over the tree plus a read of the named file; the oracle line numbers come from a read of the oracle file, not from memory.
- Not verified, and therefore not claimed anywhere above: how pkg.go.dev or any external consumer renders these signatures, since the proxy is outside this tree.
