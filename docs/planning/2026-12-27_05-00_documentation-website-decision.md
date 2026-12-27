# A documentation website for go-rating (decision note)

Status: design note, a request for the owner's decision (not started).

A design note on a public documentation website for this library: what exists today, which three
options were weighed, what each algorithm's page would show as proof, and the one recommendation
with its preconditions. It settles what a site may claim (only what a test asserts), where a site
may live so the module guards stay green, and what stays out of the change.

Written 2026-12-27 after the v0.1.0 tag against README.md, FEATURES.md, AGENTS.md,
docs/DOMAIN_LANGUAGE.md, docs/adr/0006-one-module-and-policed-packages.md and the test files named
below. The fleet skill at /home/lars/.config/crush/skills/website-launch/SKILL.md was read in
whole; it lives outside this tree, so it is cited in prose as "the skill" with its section numbers.

## Context

### What exists today

The README states what the library is, why it exists and how to start (README.md:5-12), and its Go
snippets are not hand-written: every fenced go block must be one contiguous run of the lines of an
Example function, printed output included, and the test `rating/readme_test.go:25-29` fails on any
drift, with a negative control that plants a changed number at `rating/readme_test.go:44-54`
(AGENTS.md:72 states the rule). The algorithm table names, per package, where its expected values
come from (README.md:75-87), and the status paragraph says v0.1.0 is cut while the API may still
change before 1.0 (README.md:16).

FEATURES.md is the honest inventory by status word (FEATURES.md:3, the legend FEATURES.md:9-15),
and its verification snapshot gives coverage, conformance and the provenance of the expected
values per package (FEATURES.md:114-134). The verification material lives in the test files: a
golden value is an expectation taken from a published number or an executed reference
implementation, never from the code under test (docs/DOMAIN_LANGUAGE.md:127), and AGENTS.md:60
forbids expected values from the code under test and forbids committing reference material.
Benchmarks per system are inventoried too (FEATURES.md:86).

### What a pkg.go.dev reader gets, and what they cannot get

A pkg.go.dev reader gets the package comments (`elo/elo.go:1-4`, `whr/whr.go:1-11`), the exported
surface kept exact by the oracle (AGENTS.md:65), and the runnable examples of every algorithm
package but `whr`, rendered with their asserted output (docs/DOMAIN_LANGUAGE.md:132,
FEATURES.md:71).

Read from README.md and the package comments, that reader cannot get: the choosing table with its
provenance column as rendered prose (README.md:73-87); the status words and the coverage snapshot
(FEATURES.md:9-15, FEATURES.md:114-134); the domain glossary (docs/DOMAIN_LANGUAGE.md:3-5); and
the provenance of the printed numbers, which lives in test comments and tables such as
`glicko/golden_test.go:60-66` and `openskill/golden_test.go:30-31`, shown on pkg.go.dev at best
as raw source. A reader who asks why the number an example prints should be trusted has no
rendered answer today.

### Why a website is or is not wanted

The case for: the library's one differentiator is verification (README.md:11), and the fleet keeps
sites for sibling Go libraries; the skill names go-atomic-write, gogenfilter and go-output as the
sibling pattern and go-atomic-write, gogenfilter and go-error-family as library examples (the
skill, frontmatter and Phase 1). A generated site could present the verification story without a
single hand-written number.

The case against: every document has one job and every fact one home (AGENTS.md:119); a library's
readers arrive on pkg.go.dev; the API may still change before 1.0 (README.md:16), so every extra
surface multiplies rework; and a second surface re-creates the drift that the README check exists
to kill (`rating/readme_test.go:44-54`). The decision therefore turns on one question: can the
site's content be generated from material a test already asserts? The options are weighed on that.

## Options

Three options were considered.

| Option                        | Cost                                       | Benefit                                           | Needs per release                        | Drift risk                                |
| ----------------------------- | ------------------------------------------ | ------------------------------------------------- | ---------------------------------------- | ----------------------------------------- |
| A: no website                 | none beyond today's documents              | one home per fact (AGENTS.md:119)                 | nothing new                              | none by construction                      |
| B: the fleet website template | the skill's phases 0 to 7; no price stated | the sibling-library pattern; a home for the story | regenerate goldens, build, check, deploy | zero where generated, real wherever prose |
| C: Astro with Starlight       | a retired toolchain, against a fleet call  | mature docs theming                               | the same sync plus Node maintenance      | as B, without the Go-native goldens       |

### Option A: no website, pkg.go.dev and README only

Cost: none beyond today's documents. Benefit: every fact keeps its one home (AGENTS.md:119); the
README's blocks stay pinned (`rating/readme_test.go:25-29`); pkg.go.dev renders package comments
and examples that already exist and are asserted by `go test`. Needs per release: nothing. Drift
risk: none. The price is reach and narrative: the verification story stays scattered over
FEATURES.md and test comments that pkg.go.dev does not render, and no one page states it.

### Option B: the fleet website template

The skill is the fleet default for project websites. Generator and styling: the private template
github.com/LarsArtmann/website-template, a pure Go static-site generator, the cmd/site command
with templ templates and Tailwind CSS v4, decided 2026-10-27 per the skill; golden tests, CSP
hash-pinning and a link checker are built into the template; the accent colour is an @theme token
block in site.css with dark overrides, and the dark theme is on by default; the websitelaunch CLI
mechanises doctor, init and check (the skill, frontmatter, 3.1, 3.2 and 4).

Hosting: Firebase Hosting is the default, in the shared lars-software Firebase project through
hosting targets, with the DNS CNAME at {siteId}.web.app.; GitHub Pages is the named zero-infra
alternative (the skill, 0.1 and 0.6). The skill states no price: its comparison names only a GCP
project for Firebase and none for GitHub Pages, and it states no traffic limit anywhere. Domain:
https://{subdomain}.lars.software, the full repo slug when a collision with sibling projects is
possible, and the owner confirms both names before any commit because the Firebase site ID is
immutable (the skill, 0.3 and 0.4).

Cost: session work through the skill's phases 0 to 7, tailwindcss from nix for the build, and the
demo video the skill makes a default of every launch (the skill, 3.3). Benefit: the
sibling-library pattern already exists, and the site is the one place that can present the
verification story as pages generated from tests. Needs per release: regenerate the site's goldens
and CSP after content edits (the skill, 3.1), then bash build.sh and websitelaunch check (the
skill, 4), the erraudit gate (the skill, 4), and the deploy workflow on master pushes once opted
in (the skill, 7). Drift risk: bounded exactly where content is generated: the README blocks are
pinned by `rating/readme_test.go:25-29`, the error page must come from erraudit (the skill, 1 and
4), and the template's goldens pin rendered pages. Unbounded wherever prose restates FEATURES.md
or this note: no test reads a website page against the inventory, and the skill itself documents
the failure modes of surfaces that drift apart (the skill, 2) and of fabricated hero code (the
skill, pitfalls, item 12).

Integration cost in this repository, read from the tree: the skill's layout commits the site into
the project repo at website/ with its own go.mod (the skill, 0.0 and 3.1). That meets two standing
guards head-on. Decision 1 of the module ADR keeps the repository one module with no second go.mod
(docs/adr/0006-one-module-and-policed-packages.md:25), and the layer guard fails on any directory
with production Go code that no layer names (`internal/architecture/imports_test.go:37-54`); its
scan skips only hidden directories, vendor and testdata
(`internal/architecture/imports_test.go:204-206`), so website/ Go code would fail it. Option B
therefore needs the owner to amend the ADR, or the site to live in a repository of its own.

### Option C: Astro with Starlight, the legacy generator

Named from evidence in the skill directory, not from guesswork: the skill's frontmatter and its
legacy block name the 18 live Astro/Starlight sites, restrict them to maintenance audits and
forbid new Astro sites, because the Node and pnpm pitfall class, 8 of 22 documented pitfalls, died
with the 2026-10-27 decision; the content patterns reference discusses Starlight throughout
(/home/lars/.config/crush/skills/website-launch/references/content-patterns.md). Cost:
reintroducing a retired toolchain and a deploy path outside the template's checks. Benefit: mature
docs theming and content in mdx. Needs per release: the same content sync as Option B plus Node
toolchain maintenance. Drift risk: the same hand-written-prose drift as Option B, without the
template's Go-native goldens; and it contradicts a standing fleet decision, so choosing it is an
owner-level exception.

## The verification story per algorithm

The rule the site must keep: every number it shows is asserted by a test (AGENTS.md:60;
docs/DOMAIN_LANGUAGE.md:127), and each page names the test file its numbers come from. Worked
example and reference implementation are the glossary's own terms (docs/DOMAIN_LANGUAGE.md:128-129).
The table is the content contract for one page per package.

| Package        | The proof the site would show                                           | The numbers' source, test file cited                                                                                                                                                                               |
| -------------- | ----------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `elo`          | closed-form duel values such as 1516.00 and 1484.00                     | no published vector: tolerance 1e-9 at `elo/elo_test.go:13`, the Example at `elo/elo_test.go:281`, README output at README.md:99                                                                                   |
| `glicko`       | Glickman's 1999 worked example: rating 1464.106, deviation 151.399      | the recomputed constants at `glicko/golden_test.go:33-49`, the test at `glicko/golden_test.go:60-66`                                                                                                               |
| `glicko2`      | Glickman's 2012 worked example under tau 0.5                            | the example at `glicko2/golden_test.go:20-32`, its tolerances at `glicko2/golden_test.go:12-18`                                                                                                                    |
| `trueskill`    | the published cases of the sublee/trueskill suite                       | case shape and tolerance at `trueskill/golden_test.go:12-23`, singles at `trueskill/golden_rate_test.go:10-12`, teams at `trueskill/golden_teams_test.go:14-81`, quality values at `trueskill/quality_test.go:1-3` |
| `openskill`    | the pinned openskill.py run at 17 significant digits, commit 65a675d    | the pin at `openskill/golden_test.go:30-31`, the four pairwise models at `openskill/golden_pairwise_test.go:1-7`                                                                                                   |
| `bradleyterry` | closed form plus an independent optimizer                               | `bradleyterry/maximum_test.go:1`, the runnable example at `bradleyterry/example_test.go:11`                                                                                                                        |
| `plackettluce` | the same three checks                                                   | `plackettluce/maximum_test.go:1`                                                                                                                                                                                   |
| `davidson`     | the same plus the tie parameter                                         | `davidson/maximum_test.go:1`                                                                                                                                                                                       |
| `whr`          | the author's implementation executed on four players over fourteen days | `whr/golden_test.go:1`, the history at `whr/golden_test.go:39-41`, its tolerances at `whr/golden_test.go:12-17`                                                                                                    |
| `rating`       | the contract's own examples, six of them                                | `rating/example_test.go:16-116`, every README block pinned by `rating/readme_test.go:25-29`                                                                                                                        |

Two library-level claims are generated text, not per-page numbers: every online system passes
Assert and Recovery (FEATURES.md:43; the wanted correlation 0.8 lives at
`ratingtest/systems_test.go:19-20`), so the site states that once with FEATURES.md:126-130 as its
provenance. The generation loop that keeps the site honest mirrors the README's: the site's
generator extracts the README blocks and the Example output by the same contiguous-run rule as
`rating/readme_test.go:25-29`, the error reference page is generated with erraudit (the skill, 1
and 4), and the template's goldens fail the build when a rendered page stops matching its source
(the skill, 3.1). A number can then appear on the site only when a test asserts it.

## Recommendation

Ship Option B, the fleet website template, and start it only after three preconditions hold.
First, the owner has confirmed the subdomain and the site ID, which the skill requires before any
commit and which are immutable afterwards (the skill, 0.4). Second, the owner has decided where
the site module lives: website/ inside this repository after an amendment of
docs/adr/0006-one-module-and-policed-packages.md:25, or a repository of its own; until then the
layer guard rejects the template's layout (`internal/architecture/imports_test.go:37-54`). Third,
the content contract of this note is the spec: pages generated from Example output and the golden
tables, the landing comparison generated from README.md:75-85, the error reference generated by
erraudit, and no hand-written number anywhere.

The reason: Option B is the fleet's standing answer for sibling Go libraries and the only option
that can present the library's one differentiator, verification, without writing a single
unverified number. Option A leaves that story scattered over documents pkg.go.dev does not render,
and Option C revives a stack the fleet retired deliberately. The preconditions hold the drift risk
at the same zero the README already meets through `rating/readme_test.go:44-54`, and they keep
this note from scaffolding anything the owner has not named.

## Out of scope

- Any edit by this note to FEATURES.md, TODO_LIST.md, ROADMAP.md, CHANGELOG.md, AGENTS.md or
  docs/adr/: one job per document (AGENTS.md:119), and the ADR amendment of the Recommendation is
  the owner's own change.
- Choosing the subdomain, the site ID or the Firebase project shape, shared or standalone (the
  skill, 0.1, 0.3 and 0.4).
- The HyperFrames demo video the skill defaults to (the skill, 3.3): a library has no running
  product to record; its own decision if the owner wants one.
- Rewriting README.md into the fleet template's section order (the skill's README template
  reference): the README is released and test-pinned (`rating/readme_test.go:25-29`), so a
  restructure is its own change with its own green run.
- Any change to package comments or the public surface: pkg.go.dev content is code, and every
  exported declaration change costs an oracle line in the same change (AGENTS.md:65).
- Hand-written guides, tutorials or a blog on the site: until a drift story exists for prose, the
  site renders only generated material.
- Changes to the modularization records and the review reports: dated snapshots, never rewritten
  (AGENTS.md:131).

## Steps

Each item is verifiable by a named command or test, and the batch follows the green-tree rule
(AGENTS.md:113).

- [ ] Step 1: record the owner's answers to the open questions below in this file before anything
      scaffolds. Verify: the answers stand in this note and `git status --short` shows no website/
      directory.
- [ ] Step 2: pre-flight from a website-template clone: run websitelaunch doctor with this repo's
      module path (the skill, 0). Verify: the command exits 0 or its findings are read and
      answered before init runs.
- [ ] Step 3: content before chrome: the generator that extracts every README go block and its
      asserted output by the same contiguous-run rule as `rating/readme_test.go:25-29`, plus one
      golden number per algorithm with its test file from the table above. Verify: `go test
      ./rating -run TestReadmeSnippetsMatchExamples -count=1` passes, and a diff of the
      generator's extraction against README.md prints nothing.
- [ ] Step 4: scaffold at the confirmed URL with websitelaunch init (the skill, 3.1), then the two
      mandatory regenerations, the pages goldens with -update and the site build with
      --update-csp, each under GOWORK=off and GOEXPERIMENT=jsonv2 (the skill, 3.1). Verify: both
      exit 0.
- [ ] Step 5: the error reference page generated, never hand-written: erraudit tree in markdown
      feeds it, and the readiness gate is the erraudit run whose exit code is 0 or 2, never hidden
      (the skill, 1 and 4). Verify: the exit code, then three spot checks against a fresh run.
- [ ] Step 6: build and check: bash build.sh, then websitelaunch check from the site directory
      (the skill, 4). Verify: check passes on vet, tests, goldens, leftovers and dist.
- [ ] Step 7: the library's own gate in the same batch: `go test ./... -race -count=1 -cover`
      (AGENTS.md:25), `go mod tidy -diff` (AGENTS.md:28), `dprint check` (AGENTS.md:32),
      `gitleaks git . --redact` (AGENTS.md:33). Verify: all four exit 0; if the site lives in
      website/, the ADR amendment and the guard's exception land in the same batch and `go test
      ./internal/architecture -count=1` passes.
- [ ] Step 8: go-live per the skill's runbook (the skill, 5), then opt-in CI: the deploy variable
      set true plus the FIREBASE_SERVICE_ACCOUNT secret (the skill, 7). Verify: HTTP 200 on the
      web.app URL and the custom domain, and `gh run list --limit 3` shows the deploy job green
      (AGENTS.md:34).
- [ ] Step 9: metadata: gh repo edit with the confirmed homepage URL (the skill, 6). Verify: `gh
      repo view LarsArtmann/go-rating --json homepage` prints the confirmed URL.
- [ ] Step 10: nothing written twice, checked forever: the site's golden test fails when a
      rendered block stops matching an Example, the way the README check fails a drifted block
      today (`rating/readme_test.go:44-54`). Verify: `go test ./internal/pages/ -count=1` in the
      site module after every content change.

## Open questions for the owner

- Subdomain and site ID: gorating or go-rating under lars.software; the skill's collision rule
  prefers the full slug when a sibling could collide (the skill, 0.3), and both names are
  immutable once created (the skill, 0.4).
- Site home: website/ in this repository, which needs an amendment of
  docs/adr/0006-one-module-and-policed-packages.md:25 and a name the layer guard accepts, or a
  repository of its own?
- Hosting: Firebase Hosting in the shared lars-software project, the default, or GitHub Pages (the
  skill, 0.6)? The skill states no price for either.
- The demo video (the skill, 3.3): wanted for a library at all?
- Scope: only the generated pages of this note, or hand-written guides later, which would need
  their own drift story first?

## Sources

- Read 2026-12-27 in the tree: AGENTS.md, README.md, FEATURES.md, docs/DOMAIN_LANGUAGE.md,
  docs/adr/0006-one-module-and-policed-packages.md, rating/readme_test.go, rating/example_test.go,
  elo/elo_test.go, glicko/golden_test.go, glicko2/golden_test.go, trueskill/golden_test.go,
  trueskill/golden_rate_test.go, trueskill/golden_teams_test.go, trueskill/quality_test.go,
  openskill/golden_test.go, openskill/golden_pairwise_test.go, bradleyterry/maximum_test.go,
  bradleyterry/example_test.go, plackettluce/maximum_test.go, davidson/maximum_test.go,
  whr/golden_test.go, ratingtest/systems_test.go, internal/architecture/imports_test.go.
- Read 2026-12-27 outside the tree: /home/lars/.config/crush/skills/website-launch/SKILL.md in
  whole, plus /home/lars/.config/crush/skills/website-launch/references/content-patterns.md and
  /home/lars/.config/crush/skills/website-launch/references/readme-template.md. What the skill
  does not state is written as not stated: it names no price, no traffic limit and no launch date.
