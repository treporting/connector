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
| SR_6@1.1.1 | TC_13@1.1.1 | a library at a folder the repository does not hold at the revision named: an error with the url of the folder at that revision and the status the system answered | approved |
| SR_6@1.1.1 | TC_14@1.1.1 | a library at a revision that is no number, e.g. HEAD: an error, and the system is not asked | approved |
| SR_8@1.1.1 | TC_15@1.1.1 | the folder of a library at its revision, holding a file directly in it and one in a folder below it: both files, each with its path below that folder | approved |
| SR_8@1.1.1 | TC_16@1.1.1 | a folder that holds no file: no files, and no error | approved |
| SR_11@1.1.1 | TC_17@1.1.1 | a file whose content ends with a carriage return and a line feed: its content byte for byte, the carriage return kept | approved |
| SR_11@1.1.1, SR_19@1.1.1 | TC_18@1.1.1 | a file, a list, a log or the options the system answers with an error page: an error, and the page is not handed back as content | approved |
| SR_13@1.2.1 | TC_19@1.1.1 | every kind of request the client makes - the options, a log, a list, the properties and the content of a file - to a server that records the method of each: each method is OPTIONS, PROPFIND, REPORT or GET | approved |
| SR_14@1.1.1 | TC_20@1.1.1 | a file, a list, a log or the options the system answers 404 with a page of 300 characters: an error with the url, the status and the first 200 characters of the page, and not the 201st | approved |
| SR_14@1.1.1 | TC_21@1.1.1 | a login the server refuses with 401, asking for basic or for Negotiate, with a page of 300 characters: an error with the url asked, the status and the first 200 characters of the page | approved |
| SR_17@1.2.1 | TC_22@1.1.1 | a server that asks for basic, and 20 requests at the same time: each carries the login of the user, and each reads its file | approved |
| SR_17@1.2.1 | TC_23@1.1.1 | a server that asks for basic and for digest, digest with qop auth and auth-int, and two requests: each carries a digest login over the uri it asks, with qop auth and the nonce count 00000001, then 00000002, and both read the file | approved |
| SR_17@1.2.1 | TC_24@1.1.1 | a server that asks for NTLM, an access with a domain and a user: the negotiation names the domain, the answer to the challenge names the user, and the file is read | approved |
| SR_18@1.1.1 | TC_25@1.1.1 | a folder at a revision holding a folder and two files, by two authors: each folder and file with its path, its kind, the revision that last changed it and its author | approved |
| SR_18@1.1.1 | TC_26@1.1.1 | a file of a library at revision 1234 that was last changed at revision 1200: its revision is 1200 | approved |
| SR_22@1.1.1 | TC_27@1.1.1 | a file with two properties of the user, one of SVN and one of WebDAV: the two of the user by their names and the one of SVN with svn: in front, each with its value, and none of WebDAV | approved |
| SR_22@1.1.1 | TC_28@1.1.1 | the properties of a file the server does not hold: an error | approved |
| SR_24@1.1.1 | TC_29@1.1.1 | an access that names a proxy: a request reaches the system through that proxy | approved |
| SR_24@1.1.1 | TC_30@1.1.1 | an access that names no proxy: a request reaches the system directly | approved |
| SR_25@1.1.1 | TC_31@1.1.1 | a server whose certificate no authority the client trusts has signed, and an access that does not ask to skip the check: an error, and no content | approved |
| SR_25@1.1.1 | TC_32@1.1.1 | a server whose certificate no authority the client trusts has signed, and an access that asks to skip the check: the content is read | approved |
| SR_26@1.1.1 | TC_33@1.1.1 | a library named at the folder trunk and revision 1234, trunk gone at the newest revision: the library is trunk at revision 1234, with the date of revision 1234 | approved |
| SR_27@1.1.1 | TC_34@1.1.1 | two folders directly below the url, last changed at revisions 1236 and 1240: both, each at the revision that last changed it and with the date of that revision, the older first | approved |
| SR_19@1.1.1 | TC_35@1.1.1 | a file whose content differs between two revisions, read at the older: its content at that revision, byte for byte | approved |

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
| SR_11@1.1.1, SR_19@1.1.1 | TC_18@1.1.1 | Test_AnErrorPageIsAnError | svn/client/client_test.go |
| SR_14@1.1.1 | TC_20@1.1.1 | Test_AnErrorPageIsAnError | svn/client/client_test.go |
| SR_20@2.1.1 | TC_10@1.1.1 | Test_AnEmptyLogOrList | svn/client/client_test.go |
| SR_8@1.1.1 | TC_16@1.1.1 | Test_AnEmptyLogOrList | svn/client/client_test.go |
| SR_20@2.1.1 | TC_11@1.1.1 | Test_AnAnswerOrARevisionItCannotRead | svn/client/client_test.go |
| SR_20@2.1.1 | TC_1@1.1.1 | Test_GetRevisions_ThePathAndTheLimit | svn/client/client_test.go |
| SR_29@1.1.1 | TC_8@1.1.1 | Test_GetStatus_ThePathFromTheRoot | svn/client/client_test.go |
| SR_29@1.1.1 | TC_9@1.1.1 | Test_GetStatus_ThePathFromTheRoot | svn/client/client_test.go |
| SR_23@1.1.1 | TC_4@1.1.1 | Test_GetYoungestRevision_TheHeaderOfOptions | svn/client/client_test.go |
| SR_17@1.2.1 | TC_23@1.1.1 | Test_Digest_AsTheServerAsks | svn/client/client_test.go |
| SR_17@1.2.1 | TC_22@1.1.1 | Test_RequestsAtTheSameTime | svn/client/client_test.go |
| SR_22@1.1.1 | TC_27@1.1.1 | Test_GetProperties_EveryOneAsTheSystemHoldsIt | svn/client/client_test.go |
| SR_22@1.1.1 | TC_28@1.1.1 | Test_GetProperties_EveryOneAsTheSystemHoldsIt | svn/client/client_test.go |
| SR_14@1.1.1 | TC_21@1.1.1 | Test_ARefusedLoginNamesTheUrlAndTheAnswer | svn/client/client_test.go |
| SR_17@1.2.1 | TC_24@1.1.1 | Test_NTLM_TheHandshake | svn/client/client_test.go |
| SR_18@1.1.1 | TC_25@1.1.1 | Test_GetList_TheAuthorOfEachItem | svn/client/client_test.go |
| SR_13@1.2.1 | TC_19@1.1.1 | Test_EveryRequestOnlyReads | svn/client/client_test.go |
| SR_24@1.1.1 | TC_29@1.1.1 | Test_AProxyNamedIsAsked | svn/client/client_test.go |
| SR_24@1.1.1 | TC_30@1.1.1 | Test_NoProxyNamedTheSystemIsAskedDirectly | svn/client/client_test.go |
| SR_25@1.1.1 | TC_31@1.1.1 | Test_TheCertificateIsChecked | svn/client/client_test.go |
| SR_25@1.1.1 | TC_32@1.1.1 | Test_TheCertificateIsChecked | svn/client/client_test.go |
| SR_19@1.1.1 | TC_35@1.1.1 | Test_GetFileAsStream_TheContentAtTheRevision | svn/client/client_test.go |
| SR_8@1.1.1 | TC_15@1.1.1 | Test_At_TheFolderAtTheRevisionNamed | svn/svn_test.go |
| SR_11@1.1.1 | TC_17@1.1.1 | Test_At_TheFolderAtTheRevisionNamed | svn/svn_test.go |
| SR_18@1.1.1 | TC_26@1.1.1 | Test_At_TheFolderAtTheRevisionNamed | svn/svn_test.go |
| SR_26@1.1.1 | TC_33@1.1.1 | Test_At_TheFolderAtTheRevisionNamed | svn/svn_test.go |
| SR_6@1.1.1 | TC_13@1.1.1 | Test_At_AFolderNotHeld | svn/svn_test.go |
| SR_6@1.1.1 | TC_14@1.1.1 | Test_At_AFolderNotHeld | svn/svn_test.go |
| SR_27@1.1.1 | TC_34@1.1.1 | Test_Labels_TheFoldersBelowTheUrl | svn/svn_test.go |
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
| SR_11@1.1.1, SR_19@1.1.1 | TC_18@1.1.1 | Test_AnErrorPageIsAnError | passed |
| SR_14@1.1.1 | TC_20@1.1.1 | Test_AnErrorPageIsAnError | passed |
| SR_20@2.1.1 | TC_10@1.1.1 | Test_AnEmptyLogOrList | passed |
| SR_8@1.1.1 | TC_16@1.1.1 | Test_AnEmptyLogOrList | passed |
| SR_20@2.1.1 | TC_11@1.1.1 | Test_AnAnswerOrARevisionItCannotRead | passed |
| SR_20@2.1.1 | TC_1@1.1.1 | Test_GetRevisions_ThePathAndTheLimit | passed |
| SR_29@1.1.1 | TC_8@1.1.1 | Test_GetStatus_ThePathFromTheRoot | passed |
| SR_29@1.1.1 | TC_9@1.1.1 | Test_GetStatus_ThePathFromTheRoot | passed |
| SR_23@1.1.1 | TC_4@1.1.1 | Test_GetYoungestRevision_TheHeaderOfOptions | passed |
| SR_17@1.2.1 | TC_23@1.1.1 | Test_Digest_AsTheServerAsks | passed |
| SR_17@1.2.1 | TC_22@1.1.1 | Test_RequestsAtTheSameTime | passed |
| SR_22@1.1.1 | TC_27@1.1.1 | Test_GetProperties_EveryOneAsTheSystemHoldsIt | passed |
| SR_22@1.1.1 | TC_28@1.1.1 | Test_GetProperties_EveryOneAsTheSystemHoldsIt | passed |
| SR_14@1.1.1 | TC_21@1.1.1 | Test_ARefusedLoginNamesTheUrlAndTheAnswer | passed |
| SR_17@1.2.1 | TC_24@1.1.1 | Test_NTLM_TheHandshake | passed |
| SR_18@1.1.1 | TC_25@1.1.1 | Test_GetList_TheAuthorOfEachItem | passed |
| SR_13@1.2.1 | TC_19@1.1.1 | Test_EveryRequestOnlyReads | passed |
| SR_24@1.1.1 | TC_29@1.1.1 | Test_AProxyNamedIsAsked | passed |
| SR_24@1.1.1 | TC_30@1.1.1 | Test_NoProxyNamedTheSystemIsAskedDirectly | passed |
| SR_25@1.1.1 | TC_31@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_25@1.1.1 | TC_32@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_19@1.1.1 | TC_35@1.1.1 | Test_GetFileAsStream_TheContentAtTheRevision | passed |
| SR_8@1.1.1 | TC_15@1.1.1 | Test_At_TheFolderAtTheRevisionNamed | passed |
| SR_11@1.1.1 | TC_17@1.1.1 | Test_At_TheFolderAtTheRevisionNamed | passed |
| SR_18@1.1.1 | TC_26@1.1.1 | Test_At_TheFolderAtTheRevisionNamed | passed |
| SR_26@1.1.1 | TC_33@1.1.1 | Test_At_TheFolderAtTheRevisionNamed | passed |
| SR_6@1.1.1 | TC_13@1.1.1 | Test_At_AFolderNotHeld | passed |
| SR_6@1.1.1 | TC_14@1.1.1 | Test_At_AFolderNotHeld | passed |
| SR_27@1.1.1 | TC_34@1.1.1 | Test_Labels_TheFoldersBelowTheUrl | passed |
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
| 5.1.1 | 2026-12-28 | P053.1 | #167 | testreport c0f21d6 |
