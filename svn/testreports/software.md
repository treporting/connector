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
| SR_20@2.1.1 | TC_1@1.1.1 | a folder below the root of the repository and a limit of 5: at most 5 revisions, the newest first, each with its number, its author, its date and the paths it changed, and each changed a path in the folder | approved |
| SR_20@2.1.1 | TC_2@1.1.1 | a folder and a limit of 1: one revision, the revision of the folder | approved |
| SR_20@2.1.1 | TC_3@1.1.1 | the root of the repository and a limit of 100: 100 revisions, the newest first, the first of them the newest revision of the repository | approved |
| SR_23@1.1.1 | TC_4@1.1.1 | a tag below the root of the repository: the newest revision of the repository asked at the tag is the one asked at the root | approved |
| SR_23@1.1.1 | TC_5@1.1.1 | a tag below the root of the repository: its revision lies before the newest revision of the repository, and it has a date and an author | approved |
| SR_28@2.1.1 | TC_6@1.1.1 | the url of the root of the repository with the access of a user: it connects | approved |
| SR_28@2.1.1 | TC_7@1.1.1 | the url of a folder below the root of the repository with the access of a user: it connects | approved |
| SR_29@1.1.1 | TC_8@1.1.1 | the url of a folder below the root, https://svn.apache.org/repos/asf/subversion: its path from the root is subversion | approved |
| SR_29@1.1.1 | TC_9@1.1.1 | the url of the root of the repository: its path from the root is empty | approved |
| SR_20@2.1.1 | TC_10@1.1.1 | a folder with no revision in the span asked: no revisions, and no error | approved |
| SR_20@2.1.1 | TC_11@1.1.1 | a server that answers the revisions with what is no XML, or an end of the span that is no number: an error, and no revisions | approved |
| SR_28@2.1.1 | TC_12@1.1.1 | an address that is no http or https url of a repository, e.g. one without a scheme, a file url or https:// alone: it does not connect, and says so | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_28@2.1.1 | TC_6@1.1.1 | Test_Apache_TheRoot | svn/apache_test.go |
| SR_28@2.1.1 | TC_7@1.1.1 | Test_Apache_AFolderBelowTheRoot | svn/apache_test.go |
| SR_20@2.1.1 | TC_1@1.1.1 | Test_Apache_TheRevisionsOfAFolder | svn/client/apache_test.go |
| SR_20@2.1.1 | TC_2@1.1.1 | Test_Apache_TheNewestRevisionOfAFolder | svn/client/apache_test.go |
| SR_20@2.1.1 | TC_3@1.1.1 | Test_Apache_TheRevisionsOfTheRoot | svn/client/apache_test.go |
| SR_23@1.1.1 | TC_4@1.1.1 | Test_Apache_TheNewestRevisionAtATag | svn/client/apache_test.go |
| SR_23@1.1.1 | TC_5@1.1.1 | Test_Apache_TheRevisionOfATag | svn/client/apache_test.go |
| SR_29@1.1.1 | TC_8@1.1.1 | Test_Apache_ThePathFromTheRoot | svn/client/apache_test.go |
| SR_29@1.1.1 | TC_9@1.1.1 | Test_Apache_ThePathFromTheRoot | svn/client/apache_test.go |
| SR_11@1.1.1, SR_14@1.1.1, SR_19@1.1.1 |  | Test_AnErrorPageIsAnError | svn/client/client_test.go |
| SR_20@2.1.1 | TC_10@1.1.1 | Test_AnEmptyLogOrList | svn/client/client_test.go |
| SR_20@2.1.1 | TC_11@1.1.1 | Test_AnAnswerOrARevisionItCannotRead | svn/client/client_test.go |
| SR_20@2.1.1 | TC_1@1.1.1 | Test_GetRevisions_ThePathAndTheLimit | svn/client/client_test.go |
| SR_29@1.1.1 | TC_8@1.1.1 | Test_GetStatus_ThePathFromTheRoot | svn/client/client_test.go |
| SR_29@1.1.1 | TC_9@1.1.1 | Test_GetStatus_ThePathFromTheRoot | svn/client/client_test.go |
| SR_23@1.1.1 | TC_4@1.1.1 | Test_GetYoungestRevision_TheHeaderOfOptions | svn/client/client_test.go |
| SR_17@1.2.1 |  | Test_Digest_AsTheServerAsks | svn/client/client_test.go |
| SR_17@1.2.1 |  | Test_RequestsAtTheSameTime | svn/client/client_test.go |
| SR_22@1.1.1 |  | Test_GetProperties_EveryOneAsTheSystemHoldsIt | svn/client/client_test.go |
| SR_14@1.1.1 |  | Test_ARefusedLoginNamesTheUrlAndTheAnswer | svn/client/client_test.go |
| SR_17@1.2.1 |  | Test_NTLM_TheHandshake | svn/client/client_test.go |
| SR_18@1.1.1 |  | Test_GetList_TheAuthorOfEachItem | svn/client/client_test.go |
| SR_26@1.1.1, SR_8@1.1.1, SR_11@1.1.1, SR_18@1.1.1 |  | Test_At_TheFolderAtTheRevisionNamed | svn/svn_test.go |
| SR_6@1.1.1 |  | Test_At_AFolderNotHeld | svn/svn_test.go |
| SR_27@1.1.1 |  | Test_Labels_TheFoldersBelowTheUrl | svn/svn_test.go |
| SR_28@2.1.1 | TC_12@1.1.1 | Test_New_AUrlOfNoRepository | svn/svn_test.go |
| SR_28@2.1.1 | TC_7@1.1.1 | Test_AUrlBelowTheRoot | svn/svn_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_28@2.1.1 | TC_6@1.1.1 | Test_Apache_TheRoot | passed |
| SR_28@2.1.1 | TC_7@1.1.1 | Test_Apache_AFolderBelowTheRoot | passed |
| SR_20@2.1.1 | TC_1@1.1.1 | Test_Apache_TheRevisionsOfAFolder | passed |
| SR_20@2.1.1 | TC_2@1.1.1 | Test_Apache_TheNewestRevisionOfAFolder | passed |
| SR_20@2.1.1 | TC_3@1.1.1 | Test_Apache_TheRevisionsOfTheRoot | passed |
| SR_23@1.1.1 | TC_4@1.1.1 | Test_Apache_TheNewestRevisionAtATag | passed |
| SR_23@1.1.1 | TC_5@1.1.1 | Test_Apache_TheRevisionOfATag | passed |
| SR_29@1.1.1 | TC_8@1.1.1 | Test_Apache_ThePathFromTheRoot | passed |
| SR_29@1.1.1 | TC_9@1.1.1 | Test_Apache_ThePathFromTheRoot | passed |
| SR_11@1.1.1, SR_14@1.1.1, SR_19@1.1.1 |  | Test_AnErrorPageIsAnError | passed |
| SR_20@2.1.1 | TC_10@1.1.1 | Test_AnEmptyLogOrList | passed |
| SR_20@2.1.1 | TC_11@1.1.1 | Test_AnAnswerOrARevisionItCannotRead | passed |
| SR_20@2.1.1 | TC_1@1.1.1 | Test_GetRevisions_ThePathAndTheLimit | passed |
| SR_29@1.1.1 | TC_8@1.1.1 | Test_GetStatus_ThePathFromTheRoot | passed |
| SR_29@1.1.1 | TC_9@1.1.1 | Test_GetStatus_ThePathFromTheRoot | passed |
| SR_23@1.1.1 | TC_4@1.1.1 | Test_GetYoungestRevision_TheHeaderOfOptions | passed |
| SR_17@1.2.1 |  | Test_Digest_AsTheServerAsks | passed |
| SR_17@1.2.1 |  | Test_RequestsAtTheSameTime | passed |
| SR_22@1.1.1 |  | Test_GetProperties_EveryOneAsTheSystemHoldsIt | passed |
| SR_14@1.1.1 |  | Test_ARefusedLoginNamesTheUrlAndTheAnswer | passed |
| SR_17@1.2.1 |  | Test_NTLM_TheHandshake | passed |
| SR_18@1.1.1 |  | Test_GetList_TheAuthorOfEachItem | passed |
| SR_26@1.1.1, SR_8@1.1.1, SR_11@1.1.1, SR_18@1.1.1 |  | Test_At_TheFolderAtTheRevisionNamed | passed |
| SR_6@1.1.1 |  | Test_At_AFolderNotHeld | passed |
| SR_27@1.1.1 |  | Test_Labels_TheFoldersBelowTheUrl | passed |
| SR_28@2.1.1 | TC_12@1.1.1 | Test_New_AUrlOfNoRepository | passed |
| SR_28@2.1.1 | TC_7@1.1.1 | Test_AUrlBelowTheRoot | passed |

## Deviations

`<empty>`

## Open

`<empty>`

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-21 | P052.0 | #121 | testreport f7d0f1c |
| 2.1.1 | 2026-12-23 | P052.1 | #134 | testreport c8e2941 |
| 3.1.1 | 2026-12-24 | P0521.0 | #137 | testreport c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.0 | #152 | testreport c0f21d6 |
