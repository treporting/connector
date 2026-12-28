# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P053.1
- Commit: e60ec75
- Date: 2026-12-28
- Operating system: linux/amd64
- Runner: GitHub Actions 1000021495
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
| SR_6@1.1.1 | TC_1@1.1.1 | a folder below the url the system does not hold: an error with the url asked and the status 404 | approved |
| SR_6@1.1.1 | TC_2@1.1.1 | the children of a folder the system does not hold: an error | approved |
| SR_8@1.1.1 | TC_3@1.1.1 | the folder of a library holding a folder with a file in it and a file: both files, each with its path below the folder of the library | approved |
| SR_11@1.1.1, SR_6@1.1.1 | TC_4@1.1.1 | a file the system answers with 404: an error, and no content | approved |
| SR_11@1.1.1 | TC_5@1.1.1 | a file whose content ends in a carriage return and a line feed: that content byte for byte | approved |
| SR_13@1.1.1 | TC_6@1.1.1 | naming a library, listing its files, fetching the content and the revision of a file: every request the system receives is a GET | approved |
| SR_14@1.1.1 | TC_7@1.1.1 | fetching the content of a file: the request asks the system to leave its download statistics unchanged | approved |
| SR_15@1.1.1, SR_6@1.1.1 | TC_8@1.1.1 | the children of a folder, a file, and the properties of a file, each answered with 404 and an answer of more than 200 characters: an error with the url, the status and the first 200 characters of the answer and " ..", not the 201st | approved |
| SR_15@1.1.1 | TC_9@1.1.1 | a request for the repositories the system answers with an empty list: an empty list and no error | approved |
| SR_18@2.1.1 | TC_10@1.1.1 | a server that answers the ping with OK and names the version 7.77.3: the status ok and the version 7.77.3 | approved |
| SR_18@2.1.1 | TC_11@1.1.1 | a server that answers the ping with 404: an error, and a status that is not ok | approved |
| SR_19@1.2.1 | TC_12@1.1.1 | an access with a user and a password: every request sends a basic authorization of that user | approved |
| SR_20@1.1.1 | TC_13@1.1.1 | a system with two repositories of different kinds and package types: both, each with its key, its kind and its package type | approved |
| SR_21@1.1.1 | TC_14@1.1.1 | a folder holding a file and a folder: both children, each with its path, the repository first | approved |
| SR_21@1.1.1 | TC_15@1.1.1 | a folder holding a folder and a file, each last changed on another date by another user: both, each with its path, whether it is a folder, the date of its last change and who made it, asked once for the folder and once for each child | approved |
| SR_21@1.1.1 | TC_16@1.1.1 | a file whose last change the system dates: its revision is the date of that last change | approved |
| SR_22@1.1.1 | TC_17@1.1.1 | a file named by its path, its content bytes that are no UTF-8: that content byte for byte | approved |
| SR_23@1.1.1 | TC_18@1.1.1 | a file with two properties, one of them with two values: both properties, each with its name and its values as the system holds them | approved |
| SR_24@1.1.1 | TC_19@1.1.1 | a server whose certificate no trusted authority signed, and an access that asks for no skip of the check: an error of the certificate, and no answer used | approved |
| SR_24@1.1.1 | TC_20@1.1.1 | a server whose certificate no trusted authority signed, and an access that asks to skip the check: the answer of the server | approved |
| SR_25@1.1.1 | TC_21@1.1.1 | a first answer that sets a cookie, and two answers after it that set none: the first request sends no cookie, the second and the third the one set | approved |
| SR_25@1.1.1 | TC_22@1.1.1 | an answer that sets a cookie of a name already sent, with another value: the next request sends that cookie once, with the new value | approved |
| SR_26@1.1.1 | TC_23@1.1.1 | a repository named by its key: that repository, with its key, its kind and its package type | approved |
| SR_27@1.1.1 | TC_24@1.1.1 | two folders directly below the url, the one created later listed first, and a file beside them: both folders, each with the date it was created, the older first, and not the file | approved |
| SR_28@1.1.1 | TC_25@1.1.1 | a folder named below the url: the folder, with the date it was created | approved |
| SR_29@1.1.1 | TC_26@1.1.1 | a revision named for a folder: an error saying the system keeps no revisions | approved |
| SR_30@1.1.1 | TC_27@1.1.1 | a url of a folder below /artifactory/<repository>: the connector, named JFROG/ and the host and the path of the url | approved |
| SR_30@1.1.1 | TC_28@1.1.1 | a url without /artifactory: an error | approved |
| SR_30@1.1.1 | TC_29@1.1.1 | a url of /artifactory/ with no repository: an error | approved |
| SR_30@1.1.1 | TC_30@1.1.1 | a url over a scheme other than http or https: an error | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_11@1.1.1, SR_6@1.1.1 | TC_4@1.1.1 | Test_AnErrorAnswerIsAnError | jfrog/client/client_test.go |
| SR_15@1.1.1, SR_6@1.1.1 | TC_8@1.1.1 | Test_AnErrorAnswerIsAnError | jfrog/client/client_test.go |
| SR_15@1.1.1 | TC_9@1.1.1 | Test_AnErrorAnswerIsAnError | jfrog/client/client_test.go |
| SR_21@1.1.1 | TC_14@1.1.1 | Test_GetArtifacts_ThePathOfEachChild | jfrog/client/client_test.go |
| SR_18@2.1.1 | TC_10@1.1.1 | Test_GetServerInfo_ItsVersion | jfrog/client/client_test.go |
| SR_18@2.1.1 | TC_11@1.1.1 | Test_GetServerInfo_ItsVersion | jfrog/client/client_test.go |
| SR_19@1.2.1 | TC_12@1.1.1 | Test_CookiesKeptAndTheLogin | jfrog/client/client_test.go |
| SR_25@1.1.1 | TC_21@1.1.1 | Test_CookiesKeptAndTheLogin | jfrog/client/client_test.go |
| SR_6@1.1.1 | TC_2@1.1.1 | Test_GetChildren_TheDateAndWhoChangedEach | jfrog/client/client_test.go |
| SR_21@1.1.1 | TC_15@1.1.1 | Test_GetChildren_TheDateAndWhoChangedEach | jfrog/client/client_test.go |
| SR_20@1.1.1 | TC_13@1.1.1 | Test_GetRepositories_EachWithItsKeyKindAndPackageType | jfrog/client/client_test.go |
| SR_26@1.1.1 | TC_23@1.1.1 | Test_GetRepository_ByItsKey | jfrog/client/client_test.go |
| SR_22@1.1.1 | TC_17@1.1.1 | Test_GetFile_ByteForByte | jfrog/client/client_test.go |
| SR_23@1.1.1 | TC_18@1.1.1 | Test_GetProperties_AsTheSystemHoldsThem | jfrog/client/client_test.go |
| SR_25@1.1.1 | TC_22@1.1.1 | Test_ACookieSetAnewReplacesTheOneOfItsName | jfrog/client/client_test.go |
| SR_24@1.1.1 | TC_19@1.1.1 | Test_TheCertificateIsChecked | jfrog/client/client_test.go |
| SR_24@1.1.1 | TC_20@1.1.1 | Test_TheCertificateIsChecked | jfrog/client/client_test.go |
| SR_8@1.1.1 | TC_3@1.1.1 | Test_At_TheFolderNamed | jfrog/jfrog_test.go |
| SR_11@1.1.1 | TC_5@1.1.1 | Test_At_TheFolderNamed | jfrog/jfrog_test.go |
| SR_13@1.1.1 | TC_6@1.1.1 | Test_At_TheFolderNamed | jfrog/jfrog_test.go |
| SR_14@1.1.1 | TC_7@1.1.1 | Test_At_TheFolderNamed | jfrog/jfrog_test.go |
| SR_21@1.1.1 | TC_16@1.1.1 | Test_At_TheFolderNamed | jfrog/jfrog_test.go |
| SR_28@1.1.1 | TC_25@1.1.1 | Test_At_TheFolderNamed | jfrog/jfrog_test.go |
| SR_30@1.1.1 | TC_27@1.1.1 | Test_At_TheFolderNamed | jfrog/jfrog_test.go |
| SR_6@1.1.1 | TC_1@1.1.1 | Test_At_AFolderNotHeldOrARevision | jfrog/jfrog_test.go |
| SR_29@1.1.1 | TC_26@1.1.1 | Test_At_AFolderNotHeldOrARevision | jfrog/jfrog_test.go |
| SR_27@1.1.1 | TC_24@1.1.1 | Test_Labels_TheFoldersBelowTheUrl | jfrog/jfrog_test.go |
| SR_30@1.1.1 | TC_28@1.1.1 | Test_New_AUrlOfNoRepository | jfrog/jfrog_test.go |
| SR_30@1.1.1 | TC_29@1.1.1 | Test_New_AUrlOfNoRepository | jfrog/jfrog_test.go |
| SR_30@1.1.1 | TC_30@1.1.1 | Test_New_AUrlOfNoRepository | jfrog/jfrog_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_11@1.1.1, SR_6@1.1.1 | TC_4@1.1.1 | Test_AnErrorAnswerIsAnError | passed |
| SR_15@1.1.1, SR_6@1.1.1 | TC_8@1.1.1 | Test_AnErrorAnswerIsAnError | passed |
| SR_15@1.1.1 | TC_9@1.1.1 | Test_AnErrorAnswerIsAnError | passed |
| SR_21@1.1.1 | TC_14@1.1.1 | Test_GetArtifacts_ThePathOfEachChild | passed |
| SR_18@2.1.1 | TC_10@1.1.1 | Test_GetServerInfo_ItsVersion | passed |
| SR_18@2.1.1 | TC_11@1.1.1 | Test_GetServerInfo_ItsVersion | passed |
| SR_19@1.2.1 | TC_12@1.1.1 | Test_CookiesKeptAndTheLogin | passed |
| SR_25@1.1.1 | TC_21@1.1.1 | Test_CookiesKeptAndTheLogin | passed |
| SR_6@1.1.1 | TC_2@1.1.1 | Test_GetChildren_TheDateAndWhoChangedEach | passed |
| SR_21@1.1.1 | TC_15@1.1.1 | Test_GetChildren_TheDateAndWhoChangedEach | passed |
| SR_20@1.1.1 | TC_13@1.1.1 | Test_GetRepositories_EachWithItsKeyKindAndPackageType | passed |
| SR_26@1.1.1 | TC_23@1.1.1 | Test_GetRepository_ByItsKey | passed |
| SR_22@1.1.1 | TC_17@1.1.1 | Test_GetFile_ByteForByte | passed |
| SR_23@1.1.1 | TC_18@1.1.1 | Test_GetProperties_AsTheSystemHoldsThem | passed |
| SR_25@1.1.1 | TC_22@1.1.1 | Test_ACookieSetAnewReplacesTheOneOfItsName | passed |
| SR_24@1.1.1 | TC_19@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_24@1.1.1 | TC_20@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_8@1.1.1 | TC_3@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_11@1.1.1 | TC_5@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_13@1.1.1 | TC_6@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_14@1.1.1 | TC_7@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_21@1.1.1 | TC_16@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_28@1.1.1 | TC_25@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_30@1.1.1 | TC_27@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_6@1.1.1 | TC_1@1.1.1 | Test_At_AFolderNotHeldOrARevision | passed |
| SR_29@1.1.1 | TC_26@1.1.1 | Test_At_AFolderNotHeldOrARevision | passed |
| SR_27@1.1.1 | TC_24@1.1.1 | Test_Labels_TheFoldersBelowTheUrl | passed |
| SR_30@1.1.1 | TC_28@1.1.1 | Test_New_AUrlOfNoRepository | passed |
| SR_30@1.1.1 | TC_29@1.1.1 | Test_New_AUrlOfNoRepository | passed |
| SR_30@1.1.1 | TC_30@1.1.1 | Test_New_AUrlOfNoRepository | passed |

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
| 4.1.1 | 2026-12-28 | P053.1 | #167 | testreport c0f21d6 |
