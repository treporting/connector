# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P0521.0
- Commit: 54130e5
- Date: 2026-12-24

## JavaScript

| Function | Called by tests | Statements |
|---|---|---|
| viewer/src/components/FilteredGrid.js@FilterHeader | yes | 2/4 |
| viewer/src/components/FilteredGrid.js@FilteredGrid | yes | 14/14 |
| viewer/src/components/FilteredGrid.js@matchesFilters | yes | 5/5 |
| viewer/src/components/FilteredGrid.js@textOf | yes | 5/5 |
| viewer/src/components/LimitNote.js@LimitNote | yes | 3/3 |
| viewer/src/sealed.js@fromBase64 | yes | 2/2 |
| viewer/src/sealed.js@keyOf | yes | 2/2 |
| viewer/src/sealed.js@open | yes | 4/4 |
| viewer/src/sealed.js@seal | yes | 5/5 |
| viewer/src/sealed.js@toBase64 | yes | 4/4 |
| Total | 10/10 | 46/48 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
