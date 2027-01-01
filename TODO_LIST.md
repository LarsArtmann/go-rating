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

| ID | Task | Status | Impact | Effort | Evidence |
| -- | ---- | ------ | ------ | ------ | -------- |

## Low impact

| ID   | Task                                                                                                                                                                                                                                                                                                                                                                                                                                              | Status    | Impact | Effort | Evidence                                                                                                                              |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------- | ------ | ------ | ------------------------------------------------------------------------------------------------------------------------------------- |
| T183 | Scaffold the documentation website from the fleet template in a repository of its own, `go-rating.lars.software`, and generate its first pages from `Example` output and the golden tables, with no hand-written number                                                                                                                                                                                                                           | `TODO`    | Low    | L      | ADR-0008, the decision on T151; `docs/planning/2026-12-27_05-00_documentation-website-decision.md`, lines 163 to 180                  |
| T191 | Go-live of the documentation website: the owner names a Firebase site ID, because the ruled `go-rating` is reserved by a project outside the 26 Firebase projects of the owner (the API refused it on 2027-01-01); then create the site in `lars-software`, deploy, add the custom domain `go-rating.lars.software`, stage its CNAME and ACME records in `~/projects/domains/lars.software.tf`, and link the site from the README once it answers | `BLOCKED` | Low    | M      | The go-live runbook of the website-launch skill; `docs/planning/2026-12-27_05-00_documentation-website-decision.md`, lines 163 to 180 |
