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
| SR_1@1.1.1 |  | Test_TheUrlNamesTheAPI | jira/client/client_test.go |
| SR_1@1.1.1, SR_2@1.1.1 |  | Test_GetWithTheLogin | jira/client/client_test.go |
| SR_6@1.1.1 |  | Test_TheCertificateIsChecked | jira/client/client_test.go |
| SR_7@1.1.1 |  | Test_GetServerInfo_TheVersions | jira/client/client_test.go |
| SR_12@1.1.1 |  | Test_TheProjects | jira/client/client_test.go |
| SR_8@1.1.1 |  | Test_TheVersionsOldestFirst | jira/client/client_test.go |
| SR_13@1.1.1 |  | Test_TheIssuesOfAProject | jira/client/client_test.go |
| SR_11@1.1.1 |  | Test_TheIssuesOfAVersion | jira/client/client_test.go |
| SR_15@1.1.1 |  | Test_TheChangesOfAnIssue | jira/client/client_test.go |
| SR_21@1.1.1 |  | Test_TheIssuesInParallel | jira/client/client_test.go |
| SR_3@1.1.1 |  | Test_AnErrorIsSaid | jira/client/client_test.go |
| SR_4@2.1.1 |  | Test_A401Or5xxIsAskedAgain | jira/client/client_test.go |
| SR_19@1.1.1 |  | Test_A429IsAskedAgain | jira/client/client_test.go |
| SR_19@1.1.1 |  | Test_AWaitUpToAFifthLonger | jira/client/client_test.go |
| SR_19@1.1.1 |  | Test_NoWaitPastTheDeadline | jira/client/client_test.go |
| SR_20@1.1.1 |  | Test_NoRequestLeft | jira/client/client_test.go |
| SR_18@1.1.1 |  | Test_TheComponentsOfAProject | jira/client/client_test.go |
| SR_24@1.1.1 |  | Test_TheProjectFromTheUrl | jira/client/client_test.go |
| SR_9@1.1.1 |  | Test_TheVersionNamed | jira/client/client_test.go |
| SR_10@1.1.1 |  | Test_AVersionOrAProjectNotHeld | jira/client/client_test.go |
| SR_22@1.1.1, SR_23@1.1.1 |  | Test_AnIssueWithEveryField | jira/client/client_test.go |
| SR_24@1.1.1 |  | Test_TheProjectOfTheUrl | jira/jira_test.go |
| SR_8@1.1.1 |  | Test_TheVersionsAreTheLabels | jira/jira_test.go |
| SR_9@1.1.1, SR_10@1.1.1 |  | Test_TheLibraryNamed | jira/jira_test.go |
| SR_11@1.1.1, SR_13@1.1.1, SR_22@1.1.1 |  | Test_TheIssuesAreTheFiles | jira/jira_test.go |
| SR_22@1.1.1, SR_23@1.1.1 |  | Test_TheContentIsTheIssue | jira/jira_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_1@1.1.1 |  | Test_TheUrlNamesTheAPI | passed |
| SR_1@1.1.1, SR_2@1.1.1 |  | Test_GetWithTheLogin | passed |
| SR_6@1.1.1 |  | Test_TheCertificateIsChecked | passed |
| SR_7@1.1.1 |  | Test_GetServerInfo_TheVersions | passed |
| SR_12@1.1.1 |  | Test_TheProjects | passed |
| SR_8@1.1.1 |  | Test_TheVersionsOldestFirst | passed |
| SR_13@1.1.1 |  | Test_TheIssuesOfAProject | passed |
| SR_11@1.1.1 |  | Test_TheIssuesOfAVersion | passed |
| SR_15@1.1.1 |  | Test_TheChangesOfAnIssue | passed |
| SR_21@1.1.1 |  | Test_TheIssuesInParallel | passed |
| SR_3@1.1.1 |  | Test_AnErrorIsSaid | passed |
| SR_4@2.1.1 |  | Test_A401Or5xxIsAskedAgain | passed |
| SR_19@1.1.1 |  | Test_A429IsAskedAgain | passed |
| SR_19@1.1.1 |  | Test_AWaitUpToAFifthLonger | passed |
| SR_19@1.1.1 |  | Test_NoWaitPastTheDeadline | passed |
| SR_20@1.1.1 |  | Test_NoRequestLeft | passed |
| SR_18@1.1.1 |  | Test_TheComponentsOfAProject | passed |
| SR_24@1.1.1 |  | Test_TheProjectFromTheUrl | passed |
| SR_9@1.1.1 |  | Test_TheVersionNamed | passed |
| SR_10@1.1.1 |  | Test_AVersionOrAProjectNotHeld | passed |
| SR_22@1.1.1, SR_23@1.1.1 |  | Test_AnIssueWithEveryField | passed |
| SR_24@1.1.1 |  | Test_TheProjectOfTheUrl | passed |
| SR_8@1.1.1 |  | Test_TheVersionsAreTheLabels | passed |
| SR_9@1.1.1, SR_10@1.1.1 |  | Test_TheLibraryNamed | passed |
| SR_11@1.1.1, SR_13@1.1.1, SR_22@1.1.1 |  | Test_TheIssuesAreTheFiles | passed |
| SR_22@1.1.1, SR_23@1.1.1 |  | Test_TheContentIsTheIssue | passed |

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
