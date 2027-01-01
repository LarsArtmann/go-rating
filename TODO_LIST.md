# TODO List

> Short-term, actionable, bounded work items, verified against the actual code.
> For long-term vision and unrefined ideas, see `ROADMAP.md`. A finished item is
> removed from this list and logged in `CHANGELOG.md`; it is never kept here.

## Status legend

| Status        | Meaning                                                                     |
| ------------- | --------------------------------------------------------------------------- |
| `TODO`        | Not started. Needs doing.                                                   |
| `IN_PROGRESS` | Being worked on.                                                            |
| `BLOCKED`     | Cannot proceed until an external dependency or an owner decision clears it. |

The evidence of T01 to T19 was verified on 2026-12-07, that of T30 to T53 on
2026-12-08, and that of T55 to T67 on 2026-12-08 at 13:45, that of T68 to T71 on 2026-12-09 at 14:40 and that of T74 to T90 on
2026-12-09 at 16:30, that of T73, T76, T80, T86, T88, T91 and T92 on 2026-12-11 at 04:31, and that of T93 to T95 on
2026-12-15 at 08:30, and T61 and T96 on 2026-12-15 at 15:50, and T97 to T102 on 2026-12-19 at 17:40, and T103 to T109 on 2026-12-20 and 2026-12-21, and that of T128 to T131 on 2026-12-25 at 10:00. Counts are a snapshot:
re-run the named command before working on a row.

## High impact

| ID | Task | Status | Impact | Effort | Evidence |
| -- | ---- | ------ | ------ | ------ | -------- |

## Medium impact

| ID   | Task                                                                                                                                                                                                                                                                                                                                                                           | Status | Impact | Effort | Evidence                                                                                                                                                 |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ | ------ | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T185 | Run the two references outside the tree: TrueSkill 2 from a reference with a licence, with the anchor, the vectors and a second reading, and Elo-MMR from the authors' reference at a pinned commit on hand-written rounds, with a probe through `ratingtest.Assert` and `ratingtest.Recovery`; the packages wait, TrueSkill 2 for a consumer and Elo-MMR for agreeing vectors | `TODO` | Medium | M      | ADR-0008, the decisions on T153 and T154; `docs/planning/2026-12-27_19-15_trueskill-2-research.md`; `docs/planning/2026-12-27_19-51_elo-mmr-research.md` |

## Low impact

| ID   | Task                                                                                                                                                                                                                                                                                                                                                                                                                       | Status | Impact | Effort | Evidence                                                                                                                                                |
| ---- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T166 | File the note to the SKILLS repository that its status-report skill names `scripts/docs-index-check.sh`, a script that is not in its checkout, so step 4 of its process cannot run; check at its head first; two findings of 2026-12-29 join the note: the health report of its docs-health skill prints a grouped score without the raw count of its findings, and its annotation brief has no template beside the writer | `TODO` | Low    | S      | `ls` of `/home/lars/projects/SKILLS/status-report/` at `f2d76cb` on 2026-12-28: `assets`, `references`, `SKILL.md`, no `scripts`; line 88 of `SKILL.md` |
| T183 | Scaffold the documentation website from the fleet template in a repository of its own, `go-rating.lars.software`, and generate its first pages from `Example` output and the golden tables, with no hand-written number                                                                                                                                                                                                    | `TODO` | Low    | L      | ADR-0008, the decision on T151; `docs/planning/2026-12-27_05-00_documentation-website-decision.md`, lines 163 to 180                                    |
| T184 | Pin the arithmetic of OpenSkill with two tests and no change to it: the invariant test for a weight of zero on all five models, and one `Kappa` row from an executed reference run                                                                                                                                                                                                                                         | `TODO` | Low    | S      | ADR-0008, the decision on T152; `docs/planning/2026-12-27_04-40_openskill-scores-and-balance.md`, lines 89 to 91                                        |
