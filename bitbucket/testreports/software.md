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
| SR_1@1.1.1 |  | Test_New_TheUrlNamesTheRepository | bitbucket/bitbucket_test.go |
| SR_8@1.1.1 |  | Test_Labels_TheTagsOldestFirst | bitbucket/bitbucket_test.go |
| SR_9@1.1.1, SR_10@1.1.1 |  | Test_At_AFolderAtACommit | bitbucket/bitbucket_test.go |
| SR_11@1.1.1, SR_12@1.1.1 |  | Test_Walk_TheFilesBelowTheFolder | bitbucket/bitbucket_test.go |
| SR_14@1.1.1 |  | Test_Content_ByteForByte | bitbucket/bitbucket_test.go |
| SR_13@1.1.1 |  | Test_Revision_TheLastCommitOfTheFile | bitbucket/bitbucket_test.go |
| SR_1@1.1.1 |  | Test_Open_TheUrlNamesTheAPI | bitbucket/client/client_test.go |
| SR_15@1.1.1, SR_16@1.1.1, SR_17@1.1.1 |  | Test_EveryPage_DataCenter | bitbucket/client/client_test.go |
| SR_15@1.1.1, SR_16@1.1.1, SR_17@1.1.1 |  | Test_EveryPage_Cloud | bitbucket/client/client_test.go |
| SR_8@1.1.1, SR_17@1.1.1 |  | Test_Tags_OldestFirstWithTheDate | bitbucket/client/client_test.go |
| SR_1@1.1.1, SR_2@1.1.1, SR_5@1.1.1 |  | Test_GetWithTheLoginAndTheCookies | bitbucket/client/client_test.go |
| SR_6@1.1.1 |  | Test_TheCertificateIsChecked | bitbucket/client/client_test.go |
| SR_7@1.1.1 |  | Test_GetServerInfo_TheVersions | bitbucket/client/client_test.go |
| SR_20@1.1.1 |  | Test_TheCommitsOfABranch | bitbucket/client/client_test.go |
| SR_21@1.1.1 |  | Test_TheChangesBetweenTwoCommits | bitbucket/client/client_test.go |
| SR_1@1.1.1 |  | Test_NoAccessNoLogin | bitbucket/client/client_test.go |
| SR_3@1.1.1 |  | Test_AnErrorIsSaid | bitbucket/client/client_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_1@1.1.1 |  | Test_New_TheUrlNamesTheRepository | passed |
| SR_8@1.1.1 |  | Test_Labels_TheTagsOldestFirst | passed |
| SR_9@1.1.1, SR_10@1.1.1 |  | Test_At_AFolderAtACommit | passed |
| SR_11@1.1.1, SR_12@1.1.1 |  | Test_Walk_TheFilesBelowTheFolder | passed |
| SR_14@1.1.1 |  | Test_Content_ByteForByte | passed |
| SR_13@1.1.1 |  | Test_Revision_TheLastCommitOfTheFile | passed |
| SR_1@1.1.1 |  | Test_Open_TheUrlNamesTheAPI | passed |
| SR_15@1.1.1, SR_16@1.1.1, SR_17@1.1.1 |  | Test_EveryPage_DataCenter | passed |
| SR_15@1.1.1, SR_16@1.1.1, SR_17@1.1.1 |  | Test_EveryPage_Cloud | passed |
| SR_8@1.1.1, SR_17@1.1.1 |  | Test_Tags_OldestFirstWithTheDate | passed |
| SR_1@1.1.1, SR_2@1.1.1, SR_5@1.1.1 |  | Test_GetWithTheLoginAndTheCookies | passed |
| SR_6@1.1.1 |  | Test_TheCertificateIsChecked | passed |
| SR_7@1.1.1 |  | Test_GetServerInfo_TheVersions | passed |
| SR_20@1.1.1 |  | Test_TheCommitsOfABranch | passed |
| SR_21@1.1.1 |  | Test_TheChangesBetweenTwoCommits | passed |
| SR_1@1.1.1 |  | Test_NoAccessNoLogin | passed |
| SR_3@1.1.1 |  | Test_AnErrorIsSaid | passed |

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
