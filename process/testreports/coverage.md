# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P053.1
- Commit: e60ec75
- Date: 2026-12-28

## Go

| Function | Called by tests | Statements |
|---|---|---|
| process/process.go@Extractor.Check | no | 0/7 |
| process/process.go@Extractor.Close | yes | 2/3 |
| process/process.go@Extractor.GetName | yes | 1/1 |
| process/process.go@Extractor.MarkWithTag | no | 0/2 |
| process/process.go@Extractor.MarkWithTagInto | no | 0/2 |
| process/process.go@Extractor.ReadContent | no | 0/8 |
| process/process.go@Extractor.ReadContentOfKind | no | 0/8 |
| process/process.go@Extractor.Wants | no | 0/4 |
| process/process.go@Extractor.call | yes | 9/14 |
| process/process.go@Extractor.hello | yes | 5/6 |
| process/process.go@New | yes | 11/15 |
| Total | 5/11 | 28/70 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
