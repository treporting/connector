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
| SR_9@2.1.1, SR_23@1.3.1 |  | Test_GetTree_ATruncatedTreeIsAnError | github/client/client_test.go |
| SR_25@1.2.1 |  | Test_GetCommit_TheFilesOfEveryPage | github/client/client_test.go |
| SR_15@1.2.1 |  | Test_AnError_TheFirst200Characters | github/client/client_test.go |
| SR_19@1.1.1 |  | Test_GetServerInfoAndGetDiff_GiveTheirError | github/client/client_test.go |
| SR_19@1.1.1 |  | Test_GetServerInfo_TheVersions | github/client/client_test.go |
| SR_19@1.1.1 |  | Test_GetServerInfo_OnlyAnAnswerOfTheAPI | github/client/client_test.go |
| SR_20@1.3.1 |  | Test_GetOrganizations_TheOnesTheAccessSees | github/client/client_test.go |
| SR_24@1.2.1, SR_12@1.3.1 |  | Test_GetContent_AFileByItsPath | github/client/client_test.go |
| SR_25@1.2.1 |  | Test_GetCommitsWithFiles | github/client/client_test.go |
| SR_27@1.2.1 |  | Test_GetCommitAuthors_EachOnce | github/client/client_test.go |
| SR_35@1.1.1 |  | Test_New_TheRepositoryOfTheUrl | github/github_test.go |
| SR_5@1.3.1 |  | Test_Labels_TheTagsOldestFirst | github/github_test.go |
| SR_32@1.1.1, SR_7@1.2.1 |  | Test_At_AFolderAtACommit | github/github_test.go |
| SR_9@2.1.1, SR_33@1.1.1 |  | Test_Walk_TheFilesBelowTheFolder | github/github_test.go |
| SR_12@1.3.1 |  | Test_Content_TheBlobDecoded | github/github_test.go |
| SR_34@1.1.1 |  | Test_Revision_TheLastCommitOfTheFile | github/github_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_9@2.1.1, SR_23@1.3.1 |  | Test_GetTree_ATruncatedTreeIsAnError | passed |
| SR_25@1.2.1 |  | Test_GetCommit_TheFilesOfEveryPage | passed |
| SR_15@1.2.1 |  | Test_AnError_TheFirst200Characters | passed |
| SR_19@1.1.1 |  | Test_GetServerInfoAndGetDiff_GiveTheirError | passed |
| SR_19@1.1.1 |  | Test_GetServerInfo_TheVersions | passed |
| SR_19@1.1.1 |  | Test_GetServerInfo_OnlyAnAnswerOfTheAPI | passed |
| SR_20@1.3.1 |  | Test_GetOrganizations_TheOnesTheAccessSees | passed |
| SR_24@1.2.1, SR_12@1.3.1 |  | Test_GetContent_AFileByItsPath | passed |
| SR_25@1.2.1 |  | Test_GetCommitsWithFiles | passed |
| SR_27@1.2.1 |  | Test_GetCommitAuthors_EachOnce | passed |
| SR_35@1.1.1 |  | Test_New_TheRepositoryOfTheUrl | passed |
| SR_5@1.3.1 |  | Test_Labels_TheTagsOldestFirst | passed |
| SR_32@1.1.1, SR_7@1.2.1 |  | Test_At_AFolderAtACommit | passed |
| SR_9@2.1.1, SR_33@1.1.1 |  | Test_Walk_TheFilesBelowTheFolder | passed |
| SR_12@1.3.1 |  | Test_Content_TheBlobDecoded | passed |
| SR_34@1.1.1 |  | Test_Revision_TheLastCommitOfTheFile | passed |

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
