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
| SR_6@1.1.1, SR_11@1.1.1, SR_15@1.1.1 |  | Test_AnErrorAnswerIsAnError | jfrog/client/client_test.go |
| SR_21@1.1.1 |  | Test_GetArtifacts_ThePathOfEachChild | jfrog/client/client_test.go |
| SR_18@2.1.1 |  | Test_GetServerInfo_ItsVersion | jfrog/client/client_test.go |
| SR_21@1.1.1 |  | Test_GetChildren_TheDateAndWhoChangedEach | jfrog/client/client_test.go |
| SR_28@1.1.1, SR_8@1.1.1, SR_11@1.1.1, SR_13@1.1.1, SR_14@1.1.1, SR_21@1.1.1 |  | Test_At_TheFolderNamed | jfrog/jfrog_test.go |
| SR_6@1.1.1, SR_29@1.1.1 |  | Test_At_AFolderNotHeldOrARevision | jfrog/jfrog_test.go |
| SR_27@1.1.1 |  | Test_Labels_TheFoldersBelowTheUrl | jfrog/jfrog_test.go |
| SR_30@1.1.1 |  | Test_New_AUrlOfNoRepository | jfrog/jfrog_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_6@1.1.1, SR_11@1.1.1, SR_15@1.1.1 |  | Test_AnErrorAnswerIsAnError | passed |
| SR_21@1.1.1 |  | Test_GetArtifacts_ThePathOfEachChild | passed |
| SR_18@2.1.1 |  | Test_GetServerInfo_ItsVersion | passed |
| SR_21@1.1.1 |  | Test_GetChildren_TheDateAndWhoChangedEach | passed |
| SR_28@1.1.1, SR_8@1.1.1, SR_11@1.1.1, SR_13@1.1.1, SR_14@1.1.1, SR_21@1.1.1 |  | Test_At_TheFolderNamed | passed |
| SR_6@1.1.1, SR_29@1.1.1 |  | Test_At_AFolderNotHeldOrARevision | passed |
| SR_27@1.1.1 |  | Test_Labels_TheFoldersBelowTheUrl | passed |
| SR_30@1.1.1 |  | Test_New_AUrlOfNoRepository | passed |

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
