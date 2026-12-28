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
| SR_5@1.3.1 | TC_1@1.1.1 | two tags, the newer one listed first by the system, each naming a commit with its date: both tags, each with the commit it names and the date of that commit, the older first | approved |
| SR_7@1.2.1 | TC_2@1.1.1 | a tag the repository does not hold: an error naming the owner and the repository, and the status 404 | approved |
| SR_9@2.1.1 | TC_3@1.1.1 | a folder of the tree of a commit that holds a file, a folder and a submodule, beside a file outside the folder: the file in the folder alone, with its path below the folder | approved |
| SR_9@2.1.1, SR_23@1.3.1 | TC_4@1.1.1 | a tree the system answers as truncated: an error saying it is truncated, and no list of files | approved |
| SR_12@1.3.1 | TC_5@1.1.1 | a blob the system answers in base64: its content decoded, byte for byte | approved |
| SR_12@1.3.1 | TC_6@1.1.1 | a blob the system answers in an encoding other than base64: an error | approved |
| SR_14@1.3.1 | TC_7@1.1.1 | listing the organizations, the repositories, the branches, the tags and the commits, and fetching a tree, a blob and the content of a file: every request the system receives is a GET | approved |
| SR_15@1.2.1 | TC_8@1.1.1 | a request the system answers with an error status and an answer of 300 characters of two bytes each: an error with the first 200 characters of the answer and " ..", not the 201st, and no character split | approved |
| SR_16@1.2.1 | TC_9@1.1.1 | a request the system answers with 503 twice and then with 200: the answer of the third request, the second asked one second and the third two seconds after the answer before | approved |
| SR_16@1.2.1 | TC_10@1.1.1 | a request the system answers with 401 three times: an error with the status 401, after three requests in all | approved |
| SR_16@1.2.1 | TC_11@1.1.1 | a request the system answers with 404: an error with the status 404, after one request, not asked again | approved |
| SR_19@1.1.1 | TC_12@1.1.1 | a server that answers the request for the user of the access with 403: an error, and a status that is not ok | approved |
| SR_19@1.1.1 | TC_13@1.1.1 | github.com, whose answer names the REST API version 2022-11-28 and no version of the server: server=, rest-api=2022-11-28 | approved |
| SR_19@1.1.1 | TC_14@1.1.1 | an enterprise server whose answer names the version 3.12.0 and the REST API version 2022-11-28: server=3.12.0, rest-api=2022-11-28 | approved |
| SR_19@1.1.1 | TC_15@1.1.1 | a server that answers the request for the user with a page of HTML: an error naming the media type text/html and the address of the API of github.com, and a status that is not ok | approved |
| SR_20@1.3.1 | TC_16@1.1.1 | an access that sees one organization: that organization, asked by one request for the organizations of the user of the access | approved |
| SR_21@1.3.1 | TC_17@1.1.1 | an organization whose repositories the system answers on two pages: the repositories of both pages, each once | approved |
| SR_22@1.3.1 | TC_18@1.1.1 | a repository with the branches main and dev, answered on two pages: both branches, each once | approved |
| SR_22@1.3.1 | TC_19@1.1.1 | a repository with two tags: both tags, each with its name | approved |
| SR_24@1.2.1, SR_12@1.3.1 | TC_20@1.1.1 | a file named by its path at a tag, its path holding a space and its content bytes that are no UTF-8 and a zero byte: that content byte for byte, asked in the raw media type | approved |
| SR_24@1.2.1 | TC_21@1.1.1 | a path that names a folder at a tag: an error saying it is a folder, and no content | approved |
| SR_24@1.2.1 | TC_22@1.1.1 | a path the tag does not hold: an error with the status 404 | approved |
| SR_25@1.2.1 | TC_23@1.1.1 | a commit whose files the system answers on two pages, three on the first and one on the second: the four files, each once | approved |
| SR_25@1.2.1 | TC_24@1.1.1 | a branch with two commits, of two authors: both commits, each with its SHA, its author, its date and the files it changed, the files asked once for each commit | approved |
| SR_27@1.2.1 | TC_25@1.1.1 | three commits, two of the same author and one of another: the two authors, each once | approved |
| SR_28@1.1.1 | TC_26@1.1.1 | two commits that changed 299 files, one fewer than the system lists for a comparison at most: the 299 files | approved |
| SR_28@1.1.1 | TC_27@1.1.1 | two commits the system answers with 300 files, as many as it lists for a comparison at most: an error naming the 300 files | approved |
| SR_28@1.1.1 | TC_28@1.1.1 | a comparison of two commits the system answers with 403: an error with the status 403 | approved |
| SR_29@1.1.1 | TC_29@1.1.1 | a user with two repositories: both repositories, asked for the repositories of the user and not of an organization | approved |
| SR_30@1.1.1 | TC_30@1.1.1 | an answer that sets a cookie: the next request sends that cookie | approved |
| SR_30@1.1.1 | TC_31@1.1.1 | an answer with 503 after a cookie was set: the request asked again sends no cookie | approved |
| SR_31@1.1.1 | TC_32@1.1.1 | a server whose certificate no trusted authority signed, and an access that asks for no skip of the check: an error of the certificate, and no answer used | approved |
| SR_31@1.1.1 | TC_33@1.1.1 | a server whose certificate no trusted authority signed, and an access that asks to skip the check: the answer of the server | approved |
| SR_32@1.1.1 | TC_34@1.1.1 | a folder named with a slash before and after it, at a commit named by its tag: the folder without the slashes, with the SHA and the date of that commit | approved |
| SR_32@1.1.1 | TC_35@1.1.1 | a folder named at no commit: an error | approved |
| SR_33@1.1.1 | TC_36@1.1.1 | a folder the tree of the commit named does not hold: an error naming the folder and the commit | approved |
| SR_34@1.1.1 | TC_37@1.1.1 | a file at a commit, last changed by an earlier commit: that earlier commit | approved |
| SR_35@1.1.1 | TC_38@1.1.1 | the url api.github.com/repos/<owner>/<repository>: the connector of that repository, named GITHUB/<owner>/<repository> | approved |
| SR_35@1.1.1 | TC_39@1.1.1 | the url /api/v3/repos/<owner>/<repository>/ of a GitHub Enterprise Server, with a slash at its end: the connector of that repository, named GITHUB/<owner>/<repository> | approved |
| SR_35@1.1.1 | TC_40@2.1.1 | a url without /repos: an error | approved |
| SR_9@2.1.1 | TC_41@1.1.1 | a commit and no folder named, its tree holding a file at the top and one in a folder: both files, each with its path in the tree | approved |
| SR_35@1.1.1 | TC_42@1.1.1 | a url with an owner and no repository: an error | approved |
| SR_35@1.1.1 | TC_43@1.1.1 | a url with an empty owner: an error | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_9@2.1.1, SR_23@1.3.1 | TC_4@1.1.1 | Test_GetTree_ATruncatedTreeIsAnError | github/client/client_test.go |
| SR_25@1.2.1 | TC_23@1.1.1 | Test_GetCommit_TheFilesOfEveryPage | github/client/client_test.go |
| SR_15@1.2.1 | TC_8@1.1.1 | Test_AnError_TheFirst200Characters | github/client/client_test.go |
| SR_19@1.1.1 | TC_12@1.1.1 | Test_GetServerInfoAndGetDiff_GiveTheirError | github/client/client_test.go |
| SR_28@1.1.1 | TC_28@1.1.1 | Test_GetServerInfoAndGetDiff_GiveTheirError | github/client/client_test.go |
| SR_28@1.1.1 | TC_26@1.1.1 | Test_GetDiff_AtTheMostFilesGithubListsIsAnError | github/client/client_test.go |
| SR_28@1.1.1 | TC_27@1.1.1 | Test_GetDiff_AtTheMostFilesGithubListsIsAnError | github/client/client_test.go |
| SR_19@1.1.1 | TC_13@1.1.1 | Test_GetServerInfo_TheVersions | github/client/client_test.go |
| SR_19@1.1.1 | TC_14@1.1.1 | Test_GetServerInfo_TheVersions | github/client/client_test.go |
| SR_19@1.1.1 | TC_15@1.1.1 | Test_GetServerInfo_OnlyAnAnswerOfTheAPI | github/client/client_test.go |
| SR_20@1.3.1 | TC_16@1.1.1 | Test_GetOrganizations_TheOnesTheAccessSees | github/client/client_test.go |
| SR_24@1.2.1, SR_12@1.3.1 | TC_20@1.1.1 | Test_GetContent_AFileByItsPath | github/client/client_test.go |
| SR_24@1.2.1 | TC_21@1.1.1 | Test_GetContent_AFileByItsPath | github/client/client_test.go |
| SR_24@1.2.1 | TC_22@1.1.1 | Test_GetContent_AFileByItsPath | github/client/client_test.go |
| SR_25@1.2.1 | TC_24@1.1.1 | Test_GetCommitsWithFiles | github/client/client_test.go |
| SR_27@1.2.1 | TC_25@1.1.1 | Test_GetCommitAuthors_EachOnce | github/client/client_test.go |
| SR_14@1.3.1 | TC_7@1.1.1 | Test_EveryRequestIsAGet | github/client/client_test.go |
| SR_16@1.2.1 | TC_9@1.1.1 | Test_A503IsAskedAgain | github/client/client_test.go |
| SR_16@1.2.1 | TC_10@1.1.1 | Test_A401ThreeTimesIsAnError | github/client/client_test.go |
| SR_16@1.2.1 | TC_11@1.1.1 | Test_A404IsNotAskedAgain | github/client/client_test.go |
| SR_30@1.1.1 | TC_30@1.1.1 | Test_TheCookiesSetGoWithTheNextRequestOnly | github/client/client_test.go |
| SR_30@1.1.1 | TC_31@1.1.1 | Test_TheCookiesSetGoWithTheNextRequestOnly | github/client/client_test.go |
| SR_21@1.3.1 | TC_17@1.1.1 | Test_GetRepositories_OfEveryPage | github/client/client_test.go |
| SR_29@1.1.1 | TC_29@1.1.1 | Test_GetRepositories_OfAUser | github/client/client_test.go |
| SR_22@1.3.1 | TC_18@1.1.1 | Test_GetBranches_OfEveryPage | github/client/client_test.go |
| SR_22@1.3.1 | TC_19@1.1.1 | Test_GetTags_EachWithItsName | github/client/client_test.go |
| SR_31@1.1.1 | TC_32@1.1.1 | Test_TheCertificateIsChecked | github/client/client_test.go |
| SR_31@1.1.1 | TC_33@1.1.1 | Test_TheCertificateIsChecked | github/client/client_test.go |
| SR_35@1.1.1 | TC_38@1.1.1 | Test_New_TheRepositoryOfTheUrl | github/github_test.go |
| SR_35@1.1.1 | TC_39@1.1.1 | Test_New_TheRepositoryOfTheUrl | github/github_test.go |
| SR_35@1.1.1 | TC_40@2.1.1 | Test_New_TheRepositoryOfTheUrl | github/github_test.go |
| SR_35@1.1.1 | TC_42@1.1.1 | Test_New_TheRepositoryOfTheUrl | github/github_test.go |
| SR_35@1.1.1 | TC_43@1.1.1 | Test_New_TheRepositoryOfTheUrl | github/github_test.go |
| SR_5@1.3.1 | TC_1@1.1.1 | Test_Labels_TheTagsOldestFirst | github/github_test.go |
| SR_7@1.2.1 | TC_2@1.1.1 | Test_At_AFolderAtACommit | github/github_test.go |
| SR_32@1.1.1 | TC_34@1.1.1 | Test_At_AFolderAtACommit | github/github_test.go |
| SR_32@1.1.1 | TC_35@1.1.1 | Test_At_AFolderAtACommit | github/github_test.go |
| SR_9@2.1.1 | TC_3@1.1.1 | Test_Walk_TheFilesBelowTheFolder | github/github_test.go |
| SR_33@1.1.1 | TC_36@1.1.1 | Test_Walk_TheFilesBelowTheFolder | github/github_test.go |
| SR_12@1.3.1 | TC_5@1.1.1 | Test_Content_TheBlobDecoded | github/github_test.go |
| SR_12@1.3.1 | TC_6@1.1.1 | Test_Content_TheBlobDecoded | github/github_test.go |
| SR_34@1.1.1 | TC_37@1.1.1 | Test_Revision_TheLastCommitOfTheFile | github/github_test.go |
| SR_9@2.1.1 | TC_41@1.1.1 | Test_Walk_EveryFileWhereNoFolderIsNamed | github/github_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_9@2.1.1, SR_23@1.3.1 | TC_4@1.1.1 | Test_GetTree_ATruncatedTreeIsAnError | passed |
| SR_25@1.2.1 | TC_23@1.1.1 | Test_GetCommit_TheFilesOfEveryPage | passed |
| SR_15@1.2.1 | TC_8@1.1.1 | Test_AnError_TheFirst200Characters | passed |
| SR_19@1.1.1 | TC_12@1.1.1 | Test_GetServerInfoAndGetDiff_GiveTheirError | passed |
| SR_28@1.1.1 | TC_28@1.1.1 | Test_GetServerInfoAndGetDiff_GiveTheirError | passed |
| SR_28@1.1.1 | TC_26@1.1.1 | Test_GetDiff_AtTheMostFilesGithubListsIsAnError | passed |
| SR_28@1.1.1 | TC_27@1.1.1 | Test_GetDiff_AtTheMostFilesGithubListsIsAnError | passed |
| SR_19@1.1.1 | TC_13@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_19@1.1.1 | TC_14@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_19@1.1.1 | TC_15@1.1.1 | Test_GetServerInfo_OnlyAnAnswerOfTheAPI | passed |
| SR_20@1.3.1 | TC_16@1.1.1 | Test_GetOrganizations_TheOnesTheAccessSees | passed |
| SR_24@1.2.1, SR_12@1.3.1 | TC_20@1.1.1 | Test_GetContent_AFileByItsPath | passed |
| SR_24@1.2.1 | TC_21@1.1.1 | Test_GetContent_AFileByItsPath | passed |
| SR_24@1.2.1 | TC_22@1.1.1 | Test_GetContent_AFileByItsPath | passed |
| SR_25@1.2.1 | TC_24@1.1.1 | Test_GetCommitsWithFiles | passed |
| SR_27@1.2.1 | TC_25@1.1.1 | Test_GetCommitAuthors_EachOnce | passed |
| SR_14@1.3.1 | TC_7@1.1.1 | Test_EveryRequestIsAGet | passed |
| SR_16@1.2.1 | TC_9@1.1.1 | Test_A503IsAskedAgain | passed |
| SR_16@1.2.1 | TC_10@1.1.1 | Test_A401ThreeTimesIsAnError | passed |
| SR_16@1.2.1 | TC_11@1.1.1 | Test_A404IsNotAskedAgain | passed |
| SR_30@1.1.1 | TC_30@1.1.1 | Test_TheCookiesSetGoWithTheNextRequestOnly | passed |
| SR_30@1.1.1 | TC_31@1.1.1 | Test_TheCookiesSetGoWithTheNextRequestOnly | passed |
| SR_21@1.3.1 | TC_17@1.1.1 | Test_GetRepositories_OfEveryPage | passed |
| SR_29@1.1.1 | TC_29@1.1.1 | Test_GetRepositories_OfAUser | passed |
| SR_22@1.3.1 | TC_18@1.1.1 | Test_GetBranches_OfEveryPage | passed |
| SR_22@1.3.1 | TC_19@1.1.1 | Test_GetTags_EachWithItsName | passed |
| SR_31@1.1.1 | TC_32@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_31@1.1.1 | TC_33@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_35@1.1.1 | TC_38@1.1.1 | Test_New_TheRepositoryOfTheUrl | passed |
| SR_35@1.1.1 | TC_39@1.1.1 | Test_New_TheRepositoryOfTheUrl | passed |
| SR_35@1.1.1 | TC_40@2.1.1 | Test_New_TheRepositoryOfTheUrl | passed |
| SR_35@1.1.1 | TC_42@1.1.1 | Test_New_TheRepositoryOfTheUrl | passed |
| SR_35@1.1.1 | TC_43@1.1.1 | Test_New_TheRepositoryOfTheUrl | passed |
| SR_5@1.3.1 | TC_1@1.1.1 | Test_Labels_TheTagsOldestFirst | passed |
| SR_7@1.2.1 | TC_2@1.1.1 | Test_At_AFolderAtACommit | passed |
| SR_32@1.1.1 | TC_34@1.1.1 | Test_At_AFolderAtACommit | passed |
| SR_32@1.1.1 | TC_35@1.1.1 | Test_At_AFolderAtACommit | passed |
| SR_9@2.1.1 | TC_3@1.1.1 | Test_Walk_TheFilesBelowTheFolder | passed |
| SR_33@1.1.1 | TC_36@1.1.1 | Test_Walk_TheFilesBelowTheFolder | passed |
| SR_12@1.3.1 | TC_5@1.1.1 | Test_Content_TheBlobDecoded | passed |
| SR_12@1.3.1 | TC_6@1.1.1 | Test_Content_TheBlobDecoded | passed |
| SR_34@1.1.1 | TC_37@1.1.1 | Test_Revision_TheLastCommitOfTheFile | passed |
| SR_9@2.1.1 | TC_41@1.1.1 | Test_Walk_EveryFileWhereNoFolderIsNamed | passed |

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
