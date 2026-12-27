# Status Reports

One job: say which reports exist and which are live. A report is never rewritten; a resolved item is struck in place with `done at <hash>`. The archive ritual ends at the manifest: a report moves to `archived/` only with a `> **Live remainder:**` banner, a row in `archived/MANIFEST.md` and its removal from the live list below. `docs-gates cadence .` counts the live reports against 15 reports and 21 days for the oldest.

## Live reports (16)

| Report                                                                   | What it owns                                                        |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------- |
| `2026-12-08_13-58_go-rating-planning-status.md`                          | the planning of the first release                                   |
| `2026-12-09_02-54_data-model-review-and-standings-fix-status.md`         | the data-model review and the standings fix                         |
| `2026-12-09_12-37_coded-errors-message-rework-status.md`                 | the first message-table wave of the error rework                    |
| `2026-12-09_15-56_coded-errors-rework-manager-run-status.md`             | the manager run of the error rework                                 |
| `2026-12-09_16-14_data-model-second-run-status.md`                       | the second data-model run                                           |
| `2026-12-09_23-04_data-model-second-run-evening-status.md`               | the evening continuation of that run                                |
| `2026-12-11_01-15_coded-errors-message-tables-and-guards-status.md`      | the message tables, the guards and the known-weak texts             |
| `2026-12-11_04-31_data-model-third-run-status.md`                        | the third data-model run                                            |
| `2026-12-15_07-45_manager-resume-and-parallel-wave-status.md`            | the resumed manager run beside the parallel session's wave          |
| `2026-12-15_08-28_data-model-manager-run-status.md`                      | the data-model work of the same day                                 |
| `2026-12-22_15-26_data-model-and-code-quality-closeout-status.md`        | the closeout of the data-model and quality work                     |
| `2026-12-24_04-50-manager-closeout-fuzz-gates-status.md`                 | the fuzz wave, the gates and the corrections of 12-23/24            |
| `2026-12-24_15-35_closeout-doc-gates-health-and-lessons-status.md`       | the doc-gates closeout, the health audit and the lessons            |
| `2026-12-25_10-10_module-boundary-work-reviewed-and-harvested-status.md` | the module-boundary work, its self-review and the harvest           |
| `2026-12-25_15-53_deduplication-audit-judged-zero-harmful-status.md`     | the deduplication audit and its verdicts on the clone groups        |
| `2026-12-27_08-53_first-release-cut-five-notes-written-status.md`        | the first release, the notes after it and the four that are blocked |

## Archived (8)

`archived/` holds the closed snapshots, each with its live remainder, and `archived/MANIFEST.md` lists them. The corpus is judged by `docs-gates` (freshness, cadence, annotate); BuildFlow runs that battery.
