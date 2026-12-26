# OpenSkill: a weight as absolute participation or the relative reading of the reference

Status: decision note, the request for its own plan (not started)

Plan of record: `docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md`, task T3, which carries the roadmap bullet "Absolute weights in OpenSkill" (ROADMAP.md, theme "OpenSkill completeness", lines 26 to 31).

## What the code does today

`rating.Match.Weights` holds one weight per `Member` of every side (`rating/rating.go:101`). Its doc comment says "per side, per member; finite and non-negative; nil = everyone fully", and `CheckMatch` enforces exactly that: counts per side and member, finiteness, non-negativity (`rating/rating.go:156-194`). Nothing checks a sum and nothing rejects a weight above 1 at the contract level.

OpenSkill reads such a weight in three steps:

1. **Normalization.** When `m.Weights` is not nil, `buildSides` rescales each `Team`'s weights onto the range 1 to 2 before the match is rated: a one-member team gets 2, a team whose weights are all equal gets 1 for every member whatever their values, and a zero range falls back to 0.0001 (`openskill/openskill.go:256-258` calling `normalizeWeights`, `openskill/common.go:93-118`, bounds at `openskill/common.go:83-91`).
2. **Team level.** The weights do not touch the team's collective rating, its omega or its delta: those sums run over the teams' ratings alone (`openskill/pair.go:56-65`, `openskill/pair.go:89-103`).
3. **Member level.** The team's update is split among its `Member` entries in proportion to each member's share of the team variance, scaled by the member's weight when omega is not negative and divided by it otherwise (`openskill/side.go:46-64`); nil weights count every member as 1 (`openskill/side.go:66-74`).

Consequences for the concrete inputs the note was asked about:

- **Weight 0.** It does not sit a member out. In `{1, 0}` the 0 is the minimum, so the playing member rescales to 2 and the benched one to 1: the benched member still takes a full floor share of the update. All-zero weights also land on 1 through the zero-range fallback. A weight of 0 is safe only because normalization keeps every weight in 1 to 2: the losing branch divides by the weight (`openskill/side.go:60-61`).
- **Weight 0.5.** Only the member's position between its team's minimum and maximum matters. In `{1, 0.5}` the 1 rescales to 2 and the 0.5 to 1, so a member who played half a match receives exactly half of what the full player receives, through the floor, not through the raw 0.5.
- **Weights that sum to 2 instead of 1.** Nothing changes. The normalization is invariant under positive affine changes, so `{1, 1}`, `{0.5, 0.5}` and `{1000, 1000}` give identical posteriors; this is pinned by `TestRateTeams_WeightsAreRelative` and its four subtests, including the affine check that multiplies the reference weights by 3 and shifts them by 7 (`openskill/weights_test.go:28-36`, `74-85`, `93-111`, `115-126`, `128-142`).
- **Nil versus explicit.** Nil counts 1; explicit all-ones rescale to 2 on a one-member team, so `Rate` with `Weights: {{1}, {1}}` differs from `Rate` with nil weights (`openskill/openskill.go:183-194`, pinned by `openskill/weights_test.go:93-111`).

The promise is split across the doc comments: the shared contract speaks the vocabulary of participation ("nil = everyone fully", `rating/rating.go:101`; "one slice per team member", `rating/system.go:35-36`), while the OpenSkill package doc states the relative reading and that a weight of 0 does not mean the member did not play (`openskill/openskill.go:196-204`, `openskill/common.go:93-96`, `openskill/side.go:46-50`). `docs/DOMAIN_LANGUAGE.md` (the `Weight` row) and the FEATURES row for OpenSkill say the same.

## What the reference does

The pinned reference is openskill.py at commit `65a675d`, the commit `openskill/golden_test.go:31` pins, and it reads a weight relatively:

- Its `_normalize` rescales one team's weights onto a target range the same way the Go code does, min-max onto the bounds, with the same one-member shortcut and the same 0.0001 zero-range fallback (`openskill/models/common.py:28-56` at `65a675d`).
- The default bounds are `(1.0, 2.0)`, a constructor parameter `weight_bounds` documented as "normalizing player weights within a team", settable to None to disable normalization (`openskill/models/weng_lin/plackett_luce.py:271` and `319-322` at `65a675d`).
- Its `rate` method applies `_normalize` to every team before computing ("# Normalize Weights", `plackett_luce.py:600-605`) and then splits the team update per member with the same multiply-when-winning, divide-when-losing arithmetic the Go `posterior` carries (`plackett_luce.py:869-894`).
- Its `rate` docstring calls the weights "the contribution of each player to the team's performance" (`plackett_luce.py:484-486`), and its manual tells users to pass raw metrics that always contribute to a win condition, such as kills or points (`docs/source/manual.rst`, section "Weights").

So the reference has no participation reading anywhere: the raw number only ever matters through its rank inside its team, and the golden weights scenario of this library (`{2, 0, 0}, {1, 2}, {0, 0, 1}, {0, 1}`, `openskill/golden_test.go:63-76`) runs against the reference at 17 significant digits under exactly that reading.

One concrete input where the two readings part, derived by hand from the formulas of `openskill/side.go` and `openskill/pair.go` (Bradley-Terry full pair model, two two-member teams of newcomers, mu 25, sigma 25/3, beta 25/6, `Tau(0)` for hand arithmetic, first team wins, both teams carrying weights `{1, 0.5}`):

| Member          | Relative reading (normalized to `{2, 1}`) | Absolute reading (0.5 means half a match) |
| --------------- | ----------------------------------------- | ----------------------------------------- |
| a, winner, full | mu 25 to 28.9284, sigma to 8.0187         | mu 25 to 26.9642, sigma to 8.1776         |
| b, winner, half | mu 25 to 26.9642, sigma to 8.1776         | mu 25 to 25.9821, sigma to 8.2558         |
| c, loser, full  | mu 25 to 24.0179, sigma to 8.2558         | mu 25 to 23.0358, sigma to 8.1776         |
| d, loser, half  | mu 25 to 23.0358, sigma to 8.1776         | mu 25 to 21.0716, sigma to 8.0187         |

The team omega is 25·sqrt(2)/9 and the team delta 2/27; every cell follows from `posterior` with share 0.5. The absolute column shows the two hazards: the half-playing loser d is punished twice as hard as the full loser (the losing branch divides by the weight), and a weight of 0 on a losing member would divide by zero. The relative reading removes both, which is presumably why the reference normalizes.

## The question

Is a `Weight` the share of the `Match` a `Member` played, an absolute quantity where 1 is `Full participation`, 0.5 is half and 0 is absent, or is it a relative weight among the members of its `Team`, whose only meaning is its rank between the team's minimum and maximum? The shared contract of `rating` speaks the first language, OpenSkill and the pinned reference implement the second, and both cannot be true of the same input at the same time.

## Who depends on it

- `rating.Pairwise` accepts only a weight of 1 and rejects everything else (`rating/pairwise.go:91-97`), so it is reading-neutral but speaks the participation vocabulary.
- `rating.Table` forwards the `Match` unchanged to its system (`rating/table_teams.go:37`), so a ledger that stores weights per member feeds them into whichever reading its system holds.
- The conformance suite uses weights only to validate rejection (`ratingtest/cases.go:168-171`), reading-neutral.
- TrueSkill reads weights as participation inside its factor graph and rejects anything above 1 (`trueskill/validate.go:100-108`, `trueskill/trueskill.go:172-174`). Keeping OpenSkill relative leaves the two systems reading one `Match` differently; unifying them is the only thing an absolute switch would buy, and it buys wording, not math, since the mechanisms differ.
- Callers of `RateSingles` on OpenSkill always rate one-member teams, so any explicit weights count 2 and nil counts 1 (`openskill/openskill.go:183-194`); `rating/bench_test.go:12` passes `{1}, {1}, {1}`, which is the weight-2 case, not nil.

## The options

1. **Keep the relative reading and document it (status quo ratified).** Code: none; the reading is implemented (`openskill/common.go:97-118`), stated (`openskill/openskill.go:196-204`) and pinned (`openskill/weights_test.go:36`). Optional rider: sharpen the shared contract sentences at `rating/rating.go:101` and `rating/system.go:35-36` to say a system defines how it reads `Weights` and that nil means the system's own default. Tests: none new. Breaks: nothing.
2. **Switch to the absolute participation reading.** Code: delete `normalizeWeights` and its call, feed raw weights into `posterior` (`openskill/side.go:40`), and invent a rule for weight 0 in the losing branch: reject it or define it as no update, since `CheckMatch` today accepts 0 (`rating/rating.go:181-190`). Tests: the golden weights scenario can no longer be compared to the reference, and new expectations would come from our own formulas, which the verification rule forbids ("Expected values in tests come from published vectors or an executed reference implementation, never from the code under test", AGENTS.md); all four property subtests break, since the absolute reading is neither affine-invariant nor scale-blind. Breaks: every user who calibrated weights to openskill.py or to today's docs, and any tag cut on the relative reading before the switch.
3. **Reject weights that do not sum to 1.** Code: a sum check in `CheckMatch` or in `buildSides`, with a message or sentinel that the error contract tests must list. Tests: the pinned golden scenario breaks immediately (its team sums are 2, 3, 1, 1, `openskill/golden_test.go:75`), as do the `{1000, 1000}` cases of `openskill/weights_test.go:79`. Breaks: relative users whose natural inputs do not sum to 1. Fixes nothing: a sum of 1 does not choose a reading, and the reference validates only types, lengths and counts (`plackett_luce.py:548-580`), so the check parts from the reference for no gain in meaning.

## Recommendation (for the owner to rule on)

Keep the relative reading, option 1, with the documentation rider if the owner wants the shared contract to say it. Reasons: the relative reading is the only one with external ground truth, since the Weng-Lin paper of 2011 models team strength as the unweighted sum of the members' skills and defines no weights at all, while the reference pins the relative one; the golden run at `65a675d` verifies it at 17 significant digits and an absolute switch would discard that verification; the normalization also removes the weight-0 division hazard the raw reading carries; and a v0.1.0 tagged on the reference's reading keeps openskill.py users portable. If the owner ever wants absolute participation, the plan should weigh a second system or an `Option` over changing `Default()`, leaving every existing program bit-identical.

If the owner rules for a change, the follow-up plan owns: the wording of the contract sentence, the new validation or option, the replacement of the golden weights scenario and the migration note in CHANGELOG.md.

## Open questions for the owner

- May the shared contract sentence at `rating/rating.go:101` change to name per-system readings, or does the shared contract stay silent?
- Does any current caller pass weights that assume 0 means "sat out", which only the absolute reading would honor?
- If absolute participation is ever wanted, should it be a second system or an `Option`, with `Default()` unchanged?
- Should the hand-derived example above be pinned as a numeric table test in `openskill` before v0.1.0, alongside the property test?
- Should the golden weights scenario gain an all-equal and a single-member team, so both normalization corners carry reference numbers?

## Sources

- AGENTS.md of this repository (verification rule, error contract, documentation table), read 2026-12-26.
- docs/DOMAIN_LANGUAGE.md, the `Weight`, `Member`, `Team` and `Full participation` rows, read 2026-12-26.
- ROADMAP.md, theme "OpenSkill completeness", read 2026-12-26.
- docs/planning/2026-12-25_16-31_from-a-green-tree-to-a-tagged-v0.1.0.md, task T3, read 2026-12-26.
- rating/rating.go, rating/system.go, rating/pairwise.go, rating/rate_singles.go, rating/table_teams.go, rating/bench_test.go, ratingtest/cases.go, read 2026-12-26.
- openskill/openskill.go, openskill/common.go, openskill/side.go, openskill/pair.go, openskill/weights_test.go, openskill/golden_test.go, read 2026-12-26.
- trueskill/validate.go, trueskill/trueskill.go, read 2026-12-26.
- openskill.py at commit `65a675d`, fetched 2026-12-26: <https://github.com/vivekjoshy/openskill.py/tree/65a675d21d9a0d5405731385e83be9aa781537ec>; files read: `openskill/models/common.py` (holds `_normalize`), `openskill/models/weng_lin/plackett_luce.py`, `openskill/models/weng_lin/common.py` (contains no weight code at this commit), `docs/source/manual.rst`. There is no `openskill/rate.py` at this commit; `rate` is a method of each model class.
- Weng, R. C. and Lin, C.-J., "A Bayesian Approximation Method for Online Ranking with New Applications", JMLR 12 (2011), <https://www.jmlr.org/papers/v12/weng11a.html>, fetched 2026-12-26: the paper covers team matches, models team strength as the unweighted sum of member skills, splits the team update among members by their variance shares and defines no per-player weights; the v, w, vt and wt functions of `openskill/common.go` are the only pieces this library takes from it.
