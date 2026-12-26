# ADR-0004: Coded errors through go-error-family, first-party dependencies allowed

**Date:** 2026-12-08
**Status:** Accepted. Supersedes ADR-0002 where the two differ: the module may require a first-party library, and errors are no longer built with the standard library. Everything else ADR-0002 decided stays in force: the standard library remains the default, tests use `testing` only, and a third-party dependency still needs its own record.
**Plan:** [the coded errors migration](../status/archived/2026-12-07_22-40_coded-errors-migration-status.md), [the plan for a public v0.1.0](../planning/2026-12-08_11-52_everything-left-for-a-public-verified-v0.1.0.md)

## Context

ADR-0002 made the module require nothing and built every error with `errors.New` and `fmt.Errorf`. That worked while the library was judged on its own, and it failed at the boundary where a program hands the library's errors to the rest of the fleet.

- An error without a code has no identity. A caller could only read the message, and the message was the only thing that differed between `trueskill: ...` and `openskill: ...`.
- Every boundary built on `github.com/larsartmann/go-error-family`, which 588 modules of the fleet pin at v0.12.0, classifies an uncoded error as `Transient`: retryable, an internal server error at HTTP, "a system issue, not something you caused". A rejected match that left this library uncoded was therefore retried and reported as an outage, although the same input fails every time.
- `erraudit lint ./... --max` reported 152 such construction sites in 26 files on 2026-12-06: 46 `errors.New` and 106 `fmt.Errorf` with `%w`.

On 2026-12-07 the owner chose to adopt the library for error families and ruled that a dependency on a module under `github.com/LarsArtmann/*` is allowed; "zero dependencies" stops being a goal.

## Decision

### Dependencies

A module under `github.com/LarsArtmann/*` is allowed when it carries a concrete need of this library, and it gets a row in `STACK.md`. Any other dependency still needs a decision record that names the need, the candidate and its licence, as ADR-0002 says. The standard library stays the first choice for everything it covers.

### Errors

Every error the library returns is a coded error of go-error-family.

1. **Sentinels.** Each package declares its errors as
   `var ErrX error = errorfamily.NewRejection("<package>.<condition>", "<what is wrong>")`.
   The code names the package and a lower snake case condition; the message says what is wrong and does not repeat the package.
2. **Families.** Data the library cannot use is a `Rejection`: a match, a skill, a setting or a dataset, and nothing changed. Four errors are an `Orchestration`, because the calling program or a `System` broke the contract of the package and the data is not at fault: `rating.ErrSkillType`, `rating.ErrNilSystem`, `rating.ErrNotTeamSystem` and `rating.ErrResultCount`.
3. **Where it arose.** A call site states what it found with `errorcontext.Of(cause, format, args...)`: the result keeps the family and the code of the cause, its message replaces the generic message of the sentinel, and `errors.Is` still finds the sentinel. `errorcontext.In(err, format, args...)` names the place in front of the message of an error. When the sentinel is the generic `invalid option`, the message of the call site also states the requirement, for example `tau is 0.2, it must be finite and in the range from 0.3 to 1.2`.
4. **Seams.** A call site with nothing to add passes the error on unchanged.
5. **Matching.** `errors.Is` stays the way to recognize a sentinel. It is the standard API for matching a value, and the migration to `errors.AsType` that erraudit suggests for it would be wrong here. It matches by code and family: the `Is` method of go-error-family compares the code and the family of the two errors and walks no chain, so the error of a call site matches its sentinel while `errors.Unwrap` returns nil.
6. **Never.** `errors.New`, `fmt.Errorf` and `errors.Join` do not appear in production code.
7. **Wording.** Every call-site message is pinned: the `errors_test.go` of a package lists one `errcontract.Path` per error path, options first, and the `TestMessages` of the package fails when the error of a path does not say exactly the pinned message. Every sentinel of a package is reached by at least one path, and a scan of the production code rejects a call that breaks the shape: `Of` and `NilOption` name a sentinel, `In` takes the error of a call, and an Error of go-error-family is built only by a sentinel declaration.

The result reads `[rejection:glicko2.invalid_option] tau is 0.2, it must be finite and in the range from 0.3 to 1.2`: the prefix once, and the statement of the call site as the whole message. A place named with `In` comes first, as in `[rejection:rating.invalid_skill] opponent 0: deviation is 0 and volatility is 0.06, they must be positive`.

Update 2026-12-26: the error context has been this flat statement since 2026-12-09 (`6cff843`), and rule 3, rule 5 and the example above were corrected to it. The strict reading is that `Of` replaces the message of the sentinel with the message of the call site, that `In` names the place in front of that message, and that `errors.Is` matches an error to its sentinel by code and family, not through a chain.

### What guards it

| Guard                                                                                                              | Fails when                                                                                                                                                                                           |
| ------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `erraudit lint ./... --max`, run by BuildFlow                                                                      | production code builds an error with the standard library or declares a sentinel with a concrete type                                                                                                |
| `TestEverySentinelDeclarationKeepsTheContract` in `internal/errcontract`, which parses the production code         | an exported `Err` variable is not declared as `error`, is not built by a `New` constructor with a literal code of its package, shares a code, or is missing from the `errors_test.go` of its package |
| `TestSentinels` in every package that has sentinels, through `errcontract.Assert`                                  | a sentinel does not carry its code or family, is retryable, says nothing in plain words, or is not found by `errors.Is` after an error context was added                                             |
| `TestViolations` in `internal/errcontract`, the negative control                                                   | a rule of the contract stops failing a sentinel that breaks it                                                                                                                                       |
| `TestMessages` in every package, through `errcontract.AssertPaths`                                                 | the error of a path does not match its sentinel, does not say exactly the pinned message, repeats the code, or a sentinel no path reaches                                                            |
| `TestEveryErrorCallKeepsItsShape` in `internal/errcontract`, with `TestSourceScanControls` as its negative control | a call breaks the shape of an error, or the scan stops reporting a shape it exists for                                                                                                               |

### Decided against, for now

- **What, why and fix templates** are not shipped. They word an error for the end user of an application, and the end user never sees a match or a rating period: the application owns that wording for its own domain. A template registration can be added later as an opt-in without breaking the API.
- **Structured context** (`ErrorContext` entries) is not filled. The detail lives in the message until a consumer reads the entries.

## Consequences

Gained:

- A caller classifies an error without reading it: `errorfamily.Code`, `errorfamily.Classify`, `errorfamily.IsRetryable`, `HTTPStatus` and `ExitCode` answer for every error of the library.
- A rejection is no longer retried or reported as an outage: it maps to the client's side at every boundary of the fleet.
- One message format in every package, and each message says what was found and what is required.
- A new sentinel is checked without anyone remembering to: the scan of the declarations fails until the package's `errors_test.go` lists it.

### Cost of the error context

The wrapper that adds what is wrong and where was measured on 2026-12-22 with the benchmarks of `internal/errorcontext`, `BenchmarkOf` and `BenchmarkIn`, as the medians of five runs on one x86_64 Linux machine: `Of` on a bare sentinel costs 240 ns, 232 bytes in 4 allocations; `In` on that sentinel 287 ns, 288 bytes in 5; `In` on a statement `Of` had built 315 ns, 304 bytes in 5. On a sentinel `withMessage` performs one `New` and no `With` call, so nothing is copied that a simpler form would save; on an error that carries a cause, context or a status, each conditional `With` clone is the only way to swap the message, because go-error-family offers no in-place mutation. The wrapper stays as it is.

Costs, measured on 2026-12-08 and accepted:

- A program that imports only `elo` links 210 packages instead of 63, and its binary grows from 2.4 MB to 5.7 MB. The root package of go-error-family imports `net/http`, `database/sql`, `log/slog` and `encoding/json`, and a compiled check of the library now needs a C compiler for the `net` package. The module graph itself grows by one module, because go-error-family v0.12.0 requires nothing.
- One wrapped error costs a fraction of a microsecond: measured on 2026-12-08 on a loaded machine at 0.7 to 1.7 microseconds, 336 bytes and 5 allocations against 0.6 to 1.0 microseconds for `fmt.Errorf` with `%w`, and re-measured on 2026-12-15 on an idle machine from outside the module through a file overlay (`Of` 471 ns, 288 bytes, 4 allocations; the rebuild with a pre-built message 525 ns, 208 bytes, 3; `fmt.Errorf` 445 ns, 96 bytes, 2; the unchanged sentinel 4.5 ns, 0, 0). A rejection path creates one error per call, so the cost is irrelevant next to the rating it prevented.
- `Error()` repeated the `[family:code]` prefix of its cause once per wrap, which was the format of the library. Update 2026-12-26: this cost is gone; since the flat statement of 2026-12-09 an error prints its prefix once.
- The message of every error changed, before the first tag: `rating: ranks need one entry per side: got 3 for 2 sides` became `[rejection:rating.rank_count] got 3 ranks for 2 sides: [rejection:rating.rank_count] ranks need one entry per side`. Update 2026-12-26: the second message is the nested form of 2026-12-08; the same input, three ranks for two sides, reads `[rejection:rating.rank_count] Ranks has 3 entries for 2 sides, but every side needs one` today, one statement with nothing appended.
- Two behaviours changed with the format. `openskill.New` reports every unusable setting in one error instead of a joined error per setting. `openskill.ErrOverflow` matches only itself; it used to match the sentinel of the posterior skill's defect as well. A probe on 2026-12-21 measured how far a skill must leave the realistic range to reach it: two newcomers, a mean gap of 1000 and a sigma shrunk to 0.1 stay below it in all five models, as does every mean up to 2500 against 25 with any sigma down to 1e-50. Plackett-Luce was the first model to reach it, in every match shape, from a mean of about 9348 on against 25 at the reference sigma (the point where `exp(mu / c)` overflows; the smallest grid point was 2.5e4), and from a mean of about minus 9800 on for a team that finished last, where its exponential vanished. Since 2026-12-23 the model reduces every sum by its largest quotient whenever a quotient `mu / c` leaves the range from -600 to 600, so no model reaches it on a mean alone any more, as far as 1e300 from the others in every probed match shape, and all five models reach it only above a sigma of 1.34e154, where its square overflows.

Revisit triggers:

- go-error-family moves `HTTPHandler`, `LogError` and `RegisterStdlibDefaults` out of its root package: the closure of a consumer shrinks by itself, and this record notes the new numbers.
- An application asks for templates or structured context: add the opt-in registration, and the entries, as a new record.

## Alternatives considered

| Candidate                                                           | Why rejected                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Keep the sentinels of ADR-0002                                      | An uncoded rejection is retryable and a server error at every go-error-family boundary; 152 construction sites carried no identity.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| An own error type that implements the interfaces of go-error-family | Same code and family, but not a `*errorfamily.Error`: `errors.AsType[*errorfamily.Error]` and the tools built on the concrete type do not see it, and the library would leave the house pattern.                                                                                                                                                                                                                                                                                                                                                                                                                         |
| One coded error per site with the code of its sentinel and no cause | Rejected on 2026-12-08 because the sentinel leaves the chain, and chosen after all: since 2026-12-09 (`6cff843`) this is the design in the code. `errors.Is` relies on the code and the family, which is how the `Is` method of go-error-family matches anyway, so the sentinel is still found; `errors.Unwrap` returns nil, and nothing in the library walks a chain. It was chosen over the nested form for the message: one statement of what was found and what is required, with the prefix printed once, where the nested form appended the generic message of the sentinel and repeated the prefix once per wrap. |
| `errors.Join` of coded errors, as `openskill.validate` used it      | `errorfamily.Code` cannot look through a joined error, so the result is uncoded to every consumer. `errorfamily.Compose` is a thin wrapper around `errors.Join` in v0.12.0 and shares the blind spot.                                                                                                                                                                                                                                                                                                                                                                                                                    |
| Templates for every code, registered by the library                 | The templates speak to the end user of an application, who never sees the vocabulary of this library.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `errors.AsType` instead of `errors.Is`                              | `errors.Is` is the standard API for matching a sentinel value; the advisory of erraudit is right for types, not for values.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
