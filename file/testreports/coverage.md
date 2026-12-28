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
| file/file.go@File.At | yes | 12/12 |
| file/file.go@File.Content | yes | 1/1 |
| file/file.go@File.Labels | yes | 12/14 |
| file/file.go@File.Name | yes | 1/1 |
| file/file.go@File.Revision | yes | 4/6 |
| file/file.go@File.Walk | yes | 9/11 |
| file/file.go@File.path | yes | 1/1 |
| file/file.go@New | yes | 7/9 |
| file/file.go@rootOf | yes | 9/11 |
| Total | 9/9 | 56/66 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
