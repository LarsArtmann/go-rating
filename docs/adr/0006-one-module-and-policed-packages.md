# ADR-0006: One module, policed packages

**Date:** 2026-12-24
**Status:** Accepted for what is built: a session took these decisions under the order to finish the work and built the two guards the same day. The size-policy question at the end is the owner's and stays open.
**Plan:** [the module-boundary proposal](../modularization/2026-12-24_PROPOSAL.html), [the execution plan](../modularization/2026-12-24_EXECUTION_PLAN.html)

## Context

The go-modularize skill ran on 2026-12-23 and 2026-12-24 against commit `39dd9f4`. The module is one `go.mod` with sixteen packages: eleven public, the contract `rating`, the suite `ratingtest` and nine algorithms, and five packages under `internal/`. It has 58 production files with 8,490 lines and 42 imports between its packages: 32 from the nine algorithms down to the contract or a helper, and 10 from the contract, the suite and the packages under `internal/` to a helper or the contract; no algorithm imports another. It builds, vets and tests green on its own from a clean `git archive` with `GOWORK=off`, in 5.4 s of wall time under the race detector.

The five gates of the skill ran on every place a second `go.mod` could go.

- **The contract as a module**, `rating` alone. It passes the gate of purpose, one verb: it defines the contract. It fails the gate of payoff. No consumer composes the contract without an algorithm: a search of every `.go` and `go.mod` file under `~/projects` and `~/forks` finds no importer of the module, and the one planned consumer, the seeding platform (`ROADMAP.md`, theme 3), imports `trueskill` together with `rating`. It would also fail the gates of direction and of the solo build as the tree stands: `rating` imports `internal/errorcontext` and `internal/mathx`, and a nested module cannot import the `internal/` of its parent.
- **One module per algorithm, or one per family.** Each passes the gate of purpose and fails the gate of payoff. Composition without siblings already holds at the granularity of the package, because Go compiles only the packages a program imports: `go list -deps` of `elo` holds five packages of the module and no other algorithm. No size, ownership or CI policy relies on the seam: the suite takes 5.4 s and one owner owns every package.
- **The suite as a nested test module**, `ratingtest`. It fails the gate of payoff as well: `Assert` takes a `rating.System`, so its consumer imports the contract with the suite, and the production `go.mod` carries no test framework that a test module would isolate.

A split would also cut against what the repository already decided: ADR 0005, decision 12, keeps the shared helpers under `internal/`, written once; `.gitignore` ignores `go.work`; the drift-guard job of CI requires `go mod tidy -diff` to print nothing, which a train of sibling modules cannot keep between releases; and T07 plans one tag, `v0.1.0`, on the root.

The same gates, run on the packages, found two things to do. The import guard lived in `internal/errcontract`, a package whose one job is the error contract, and it covered one class of the 42 imports. And the 291 exported declarations of the eleven public packages were listed by no test.

## Decision

One module. Its boundaries are packages, and two tests hold them.

1. **No second `go.mod`.** The repository stays one module with no workspace and no `replace`. A new package is the answer to a new concern, as ADR 0001 decides for the skill types.
2. **Every production import is one the layer table allows.** The table below is declared once, in a test. Each layer names the layers it may import, every allowance runs to a lower layer, and an import the table does not allow fails the test. A test file may import anything, because Go compiles it into its test binary alone.
3. **The suite stays independent.** `ratingtest` imports the helpers and the contract alone, so it never depends on a mechanism or on an algorithm, and no production file imports it.
4. **Test support stays out of production.** `internal/architecture` and `internal/errcontract` are imported by `_test.go` files only, and they import the helpers alone.
5. **Every package declares its layer.** A directory with production Go files that the table does not name fails the test, and so does a listed package that no longer exists.
6. **The public surface is an oracle.** The test lists every exported declaration of every public package, one line per declaration with its signature, and compares the list with an oracle of 291 lines in three files. An added, removed or reordered line fails the test until the oracle changes in the same change.

### The layer table

| Layer           | Packages                                                                                                | May import            |
| --------------- | ------------------------------------------------------------------------------------------------------- | --------------------- |
| 0, helpers      | `internal/mathx`, `internal/errorcontext`                                                               | nothing of the module |
| 1, contract     | `rating`                                                                                                | layer 0               |
| 2, mechanisms   | `internal/duel`, `internal/fit`                                                                         | layers 0 and 1        |
| 3, algorithms   | `bradleyterry`, `davidson`, `elo`, `glicko`, `glicko2`, `openskill`, `plackettluce`, `trueskill`, `whr` | layers 0 to 2         |
| 4, suite        | `ratingtest`                                                                                            | layers 0 and 1        |
| 5, test support | `internal/architecture`, `internal/errcontract`                                                         | layer 0               |

No layer imports itself: the two helpers stay independent of each other, as the two mechanisms do, and no algorithm imports another. Nothing imports layer 4 or layer 5. The tree satisfies this table as it stands; the first draft of the table was looser, and `### Decided against` says where.

### What guards it

- `TestImportsRunDownward` and `TestEveryPackageDeclaresItsLayer` in `internal/architecture/layers_test.go` and `internal/architecture/imports_test.go`: the rule of the table, and the parity between the table and the tree.
- `TestTableRunsDownward` and `TestNothingImportsTheSuiteOrTheSupport` in `internal/architecture/layers_controls_test.go`: the two facts of the table that its reading relies on, that every allowance names a lower layer and that no layer is allowed the suite or the test support.
- `TestPublicSurfaceMatchesOracle` and `TestOracleListsEveryPublicPackage` in `internal/architecture/surface_test.go`, with the oracle in `surface_oracle_contract_test.go`, `surface_oracle_online_test.go` and `surface_oracle_batch_test.go` of the same package. Since 2026-12-25 the first walks the public packages of the layer table, so a public package that no oracle names fails with every line to paste.
- One control per rule, in `layers_controls_test.go`, `imports_test.go` and `surface_controls_test.go`: 29 planted imports, 12 the table allows and 17 it forbids, a planted tree for the scan, a planted source for the reader of declarations, and planted differences for the comparator. On a scratch copy of the tree, five plants each failed the guard by file and reason: an upward import, a helper importing a helper, an algorithm importing an algorithm, a mechanism importing the suite and an unlisted directory. A planted method and a planted function each failed the oracle.
- `TestPackageHoldsNoProductionCode` in `internal/architecture/package_test.go`, added on 2026-12-25: the package of the guards holds no production code, which its package comment claims. Its control plants a directory with one production file among six other entries.

### When the gates run again

The verdict holds until one of these lands in a committed artifact:

- A consumer composes one slice alone and needs its own release cadence or its own dependency policy: a program that imports `rating` without an algorithm, or one algorithm without the rest.
- The owner ratifies a size policy: a number of packages per module or of public symbols per package. None is committed today; the module pins files and functions, never packages.
- An algorithm needs a dependency that the others must not carry. That is the first policy payoff of an algorithm seam.
- After `v0.1.0`, one algorithm needs an incompatible change while the rest stays stable.

### Decided against

- Splitting `rating` into a contract, an adapter and a table package. The package exports 70 declarations in four clusters over one contract, `System[S]`; a consumer of the `Table` imports the contract in the same import block, and no policy pays for the cut. Its surface is pinned instead.
- A public package for the shared helpers, which a split would have needed: it would turn four `internal/` packages into API.
- A size policy written by the session that proposes the cut. A policy authored in the same breath is self-ratifying, so the question goes to the owner.
- Keeping the import guard where it was: an error-contract package should hold one concern.
- A layer that may import itself, and the suite among the mechanisms. The first table allowed both, helpers to import helpers and `ratingtest` to be imported by a mechanism or by an algorithm. The review asked what stops `internal/duel` from importing `ratingtest`, and the answer was nothing; the tree needed no allowance inside a layer, so the table states none.

## Consequences

What a caller must change: nothing. No import path moves and no exported declaration is added or removed.

What a session must change:

- A new package declares its layer in `layers` of `internal/architecture/layers_test.go`, in the same change. A new allowance between two layers is a line of the same table, and the tree needed none inside a layer, so a new one is a decision to record here.
- A new exported declaration, a removed one, a changed signature, a renamed parameter or a reordered constant fails `TestPublicSurfaceMatchesOracle`. The failure names the line and prints what to paste into the oracle; the oracle changes in the same change as the declaration, never later.
- Production code never imports `internal/architecture`, `internal/errcontract` or `ratingtest`.

Gained:

- The 42 imports between the packages are a rule, not a habit: an upward import, an import inside a layer, an algorithm importing an algorithm, or production code importing the suite or the test support fails a test.
- The whole public API of the library stands on three pages, so the review before `v0.1.0` reads a list instead of the tree.
- The next run of the five gates starts from this record instead of from the tree.

Costs:

- A change to the public surface is two edits, the declaration and its oracle line.
- Two tree walks with `go/parser` exist in test support, the error-call scan of `errcontract` and the import scan of `architecture`. Merging them would put production code into test support, so they stay apart.
- The oracle pins names and signatures, not behaviour: an alias can still drift semantically. The behavioural tests own behaviour.

Stays open:

- The size-policy question: whether the owner ratifies a limit for packages per module or public symbols per package, or accepts one module with a 70-declaration contract package on the record (`ROADMAP.md`, open questions).
  Decided 2026-12-26: one module, and no size policy is ratified now. The six files
  of the public-surface oracle also stay after the first release: the oracle is
  the one check that names every public declaration, and from the first release
  on an accidental change to the surface is a breaking change. Removing it
  stays the owner's call (`ROADMAP.md`, open questions).
- Whether `rating.InputRanks` and `rating.RankOrder` stay public; the oracle pins them until that is answered. Decided 2026-12-26: they moved to `internal/matchranks`, a package of the helpers layer, and the oracle no longer lists them.

Update 2026-12-26: since `internal/matchranks` joined the helpers layer, the module has eighteen packages by `go list ./...`: the sixteen counted above, `internal/architecture` since 2026-12-24 and `internal/matchranks`. Production code has 46 imports between its packages at commit `05a1ad4`, the 42 above and the four to `internal/matchranks`, from `rating`, `ratingtest`, `trueskill` and `openskill`; `rating` exports 68 declarations and the oracle has 289 lines. The statements of this record that carry the date of `39dd9f4` stand as written.
