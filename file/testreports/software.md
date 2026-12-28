# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P053.0
- Commit: 7646032
- Date: 2026-12-28
- Operating system: linux/amd64
- Runner: GitHub Actions 1000021261
- Go go1.25.0

## Original data

| File | Made by | Stored At |
|---|---|---|
| root-integration.xml | `gotestsum --junitfile root-integration.xml -- -race -timeout 90m -tags integration -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-integration.out ./...` | - |
| root-unit.xml | `gotestsum --junitfile root-unit.xml -- -race -timeout 90m -tags unit -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-unit.out ./...` | - |
| viewer-vitest.xml | `cd viewer && npm test -- --reporter=default --reporter=junit --outputFile.junit=viewer-vitest.xml --coverage --coverage.reporter=json --coverage.reportsDirectory=/home/runner/work/_temp/coverage/viewer` | - |

## Test specification

| Requirement | Test case | Text | Status |
|---|---|---|---|

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_11@1.1.1, SR_4@1.1.1, SR_6@1.1.1, SR_5@1.1.1 |  | Test_At_TheFolderNamed | file/file_test.go |
| SR_2@1.1.1, SR_3@1.1.1 |  | Test_At_AFolderNotHeldOrARevision | file/file_test.go |
| SR_1@1.1.1 |  | Test_Labels_TheFoldersBelowTheUrl | file/file_test.go |
| SR_12@1.1.1 |  | Test_RootOf_AFileUrl | file/file_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_11@1.1.1, SR_4@1.1.1, SR_6@1.1.1, SR_5@1.1.1 |  | Test_At_TheFolderNamed | passed |
| SR_2@1.1.1, SR_3@1.1.1 |  | Test_At_AFolderNotHeldOrARevision | passed |
| SR_1@1.1.1 |  | Test_Labels_TheFoldersBelowTheUrl | passed |
| SR_12@1.1.1 |  | Test_RootOf_AFileUrl | passed |

## Deviations

`<empty>`

## Open

`<empty>`

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | testreport c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | testreport c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | testreport c0f21d6 |
