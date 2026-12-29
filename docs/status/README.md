# Status Reports

One job: say which reports exist and which are live. A report is never rewritten; a resolved item is struck in place with `done at <hash>`. The archive ritual ends at the manifest: a report moves to `archived/` only with a `> **Live remainder:**` banner, a row in `archived/MANIFEST.md` and its removal from the live list below. `docs-gates cadence .` counts the live reports against 15 reports and 21 days for the oldest.

## Live reports (6)

| Report                                                                           | What it owns                                                                                                    |
| -------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `2026-12-22_15-26_data-model-and-code-quality-closeout-status.md`                | the closeout of the data-model and quality work                                                                 |
| `2026-12-24_04-50-manager-closeout-fuzz-gates-status.md`                         | the fuzz wave, the gates and the corrections of 12-23/24                                                        |
| `2026-12-24_15-35_closeout-doc-gates-health-and-lessons-status.md`               | the doc-gates closeout, the health audit and the lessons                                                        |
| `2026-12-27_08-53_first-release-cut-five-notes-written-status.md`                | the first release, the notes after it and the four that are blocked                                             |
| `2026-12-28_13-21_backlog-closed-to-the-owners-rulings-status.md`                | the backlog closed to the owner's rulings, three reports archived, the first push after the release             |
| `2026-12-29_15-56_every-dated-document-audited-eight-reports-archived-status.md` | the audit of every dated document, eight reports archived, the seventh decision record, the audit's own defects |

## Archived (19)

`archived/` holds the 19 closed snapshots, each with its live remainder, and `archived/MANIFEST.md` lists them. The corpus is judged by `docs-gates` (freshness, cadence, annotate); BuildFlow runs that battery.
