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
| SR_1@1.1.1 | TC_1@1.1.1 | a url <api>/2.0/repositories/<workspace>/<repository>: the client speaks the REST API of Bitbucket Cloud at <api>, for the workspace and the repository the url names, with the user and the token given | approved |
| SR_1@1.1.1 | TC_2@1.1.1 | a url <host>/rest/api/1.0/projects/<project>/repos/<repository>, with or without a path before rest and a slash at its end: the client speaks the REST API of a Data Center at that host and path, for the project and the repository the url names, with the user and the token given | approved |
| SR_1@1.1.1 | TC_3@1.1.1 | a url without a scheme, one without the REST API, and one that names a project or a workspace but no repository: an error for each, and no client | approved |
| SR_1@1.1.1 | TC_4@1.1.1 | a repository on a Data Center and one on Bitbucket Cloud: the connector of each is named BITBUCKET/<project or workspace>/<repository> | approved |
| SR_1@1.1.1 | TC_5@1.1.1 | an access with neither a user nor a token, on a system where reading is open to anyone: the repositories, asked with no login sent | approved |
| SR_1@1.1.1, SR_2@1.1.1 | TC_6@1.1.1 | an access with a user and a token, and four lists asked: each request is a GET, with the user and the token as basic login | approved |
| SR_3@1.1.1 | TC_7@1.1.1 | a request the system answers with 403 and 250 characters, the first 150 of them of two bytes each: an error naming the method, the url, the status and the first 200 characters of the answer, not 200 bytes | approved |
| SR_3@1.1.1 | TC_8@1.1.1 | a system that cannot be reached: an error naming its url and what the network said | approved |
| SR_5@1.1.1 | TC_9@1.1.1 | four requests, the first answered with a cookie session=s1, the second with route=r1, the third with session=s2: the first carries no cookie, the second session=s1, the third session=s1 and route=r1, the fourth session=s2 and route=r1 | approved |
| SR_6@1.1.1 | TC_10@1.1.1 | a system whose certificate is not trusted, and an access that does not ask to skip the check: an error, and no projects | approved |
| SR_6@1.1.1 | TC_11@1.1.1 | a system whose certificate is not trusted, and an access that asks to skip the check: the projects it answers | approved |
| SR_7@1.1.1 | TC_12@1.1.1 | a Data Center that answers the version 8.19.1, asked twice: ok and server=8.19.1, rest-api=1.0 each time, the system asked each time | approved |
| SR_7@1.1.1 | TC_13@1.1.1 | Bitbucket Cloud, asked twice: ok and server=, rest-api=2.0 each time, the system asked each time | approved |
| SR_7@1.1.1 | TC_14@1.1.1 | a system that does not answer the REST API asked: an error, and a status other than ok | approved |
| SR_8@1.1.1, SR_17@1.1.1 | TC_15@1.1.1 | a repository on a Data Center and one on Bitbucket Cloud, each with the tag L050.1 on the commit c2 and the tag L050.0 on the older commit c1, answered newest first: L050.0 with c1 and the date of c1, then L050.1 with c2 and the date of c2 | approved |
| SR_8@1.1.1 | TC_16@1.1.1 | the connector of a repository on a Data Center and of one on Bitbucket Cloud, each with the tag v2 on the commit c2 and the tag v1 on the older commit c1: the libraries v1 at c1 with its date, then v2 at c2 with its date | approved |
| SR_9@1.1.1 | TC_17@1.1.1 | a tag v9 the repository does not hold: an error naming the repository, with its project or workspace, and the tag | approved |
| SR_10@1.1.1 | TC_18@1.1.1 | the folder /requirements/ at the tag v1, which names the commit c1 of 2026-12-01: the library at c1, of 2026-12-01, in the folder requirements | approved |
| SR_10@1.1.1 | TC_19@1.1.1 | a folder with no commit, tag or branch named: an error | approved |
| SR_11@1.1.1 | TC_20@1.1.1 | a folder gone, which the tree of the commit c1 does not hold: an error naming the folder and the commit | approved |
| SR_12@1.1.1 | TC_21@1.1.1 | a tree with the files README.md and requirements/sr.yaml, and no folder named: both files, each with its path in the tree | approved |
| SR_12@1.1.1 | TC_22@1.1.1 | a tree with the files README.md and requirements/sr.yaml, and the folder requirements named: only sr.yaml, with its path below the folder | approved |
| SR_13@1.1.1 | TC_23@1.1.1 | a file last changed by the commit c0, asked up to the later commit c1: the commit c0 | approved |
| SR_14@1.1.1 | TC_24@1.1.1 | a file whose content holds a zero byte and the byte 0xff, which no text carries: the content byte for byte | approved |
| SR_15@1.1.1 | TC_25@1.1.1 | a Data Center that answers its projects on two pages: the projects of both pages, in their order | approved |
| SR_15@1.1.1 | TC_26@1.1.1 | Bitbucket Cloud, which answers the workspaces of the access on two pages, the second by the url of the next: the workspaces of both pages, each with its slug and its name | approved |
| SR_16@1.1.1 | TC_27@1.1.1 | a Data Center that answers the repositories of a project on two pages: the repositories of both pages, in their order | approved |
| SR_16@1.1.1 | TC_28@1.1.1 | Bitbucket Cloud, which answers the repositories of a workspace on two pages, the second by the url of the next: the repositories of both pages, in their order | approved |
| SR_17@1.1.1 | TC_29@1.1.1 | a Data Center that answers the branches of a repository on two pages: the branches of both pages, each with its latest commit | approved |
| SR_17@1.1.1 | TC_30@1.1.1 | Bitbucket Cloud, which answers the branches of a repository on two pages, the second by the url of the next: the branches of both pages, each with its latest commit | approved |
| SR_18@1.1.1 | TC_31@1.1.1 | a tag whose tree holds the files README.md and requirements/sr.yaml: both files, each with its path in the repository | approved |
| SR_18@1.1.1 | TC_32@1.1.1 | a branch whose tree holds the files README.md and requirements/sr.yaml: both files, each with its path in the repository | approved |
| SR_19@1.1.1 | TC_33@1.1.1 | the path requirements/sr.yaml at a tag that holds it: the content of the file at that tag | approved |
| SR_19@1.1.1 | TC_34@1.1.1 | the path requirements/sr.yaml at a branch that holds it: the content of the file at that branch | approved |
| SR_20@1.1.1 | TC_35@1.1.1 | a branch feature/x on a Data Center and on Bitbucket Cloud with the commit c3 of ben, which changed src/a.c, after the commit c2 of anna, which added src/b.c: c3 and then c2, each with its id, the name and the address of its author, its date, and each file it changed with its path and how | approved |
| SR_20@1.1.1 | TC_36@1.1.1 | the same branch with a limit of 1: only the newest commit, c3 | approved |
| SR_21@1.1.1 | TC_37@1.1.1 | two commits of a repository on a Data Center and on Bitbucket Cloud, between which src/a.c was changed and src/old.c removed: both files, each with its path and how it changed, modified and deleted | approved |
| SR_5@1.1.1 | TC_38@1.1.2 | a request answered with a cookie, then a request the system answers with 503 and that is asked again: the request asked again carries no cookie | obsolete |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_1@1.1.1 | TC_4@1.1.1 | Test_New_TheUrlNamesTheRepository | bitbucket/bitbucket_test.go |
| SR_8@1.1.1 | TC_16@1.1.1 | Test_Labels_TheTagsOldestFirst | bitbucket/bitbucket_test.go |
| SR_9@1.1.1 | TC_17@1.1.1 | Test_At_AFolderAtACommit | bitbucket/bitbucket_test.go |
| SR_10@1.1.1 | TC_18@1.1.1 | Test_At_AFolderAtACommit | bitbucket/bitbucket_test.go |
| SR_10@1.1.1 | TC_19@1.1.1 | Test_At_AFolderAtACommit | bitbucket/bitbucket_test.go |
| SR_11@1.1.1 | TC_20@1.1.1 | Test_Walk_TheFilesBelowTheFolder | bitbucket/bitbucket_test.go |
| SR_12@1.1.1 | TC_21@1.1.1 | Test_Walk_TheFilesBelowTheFolder | bitbucket/bitbucket_test.go |
| SR_12@1.1.1 | TC_22@1.1.1 | Test_Walk_TheFilesBelowTheFolder | bitbucket/bitbucket_test.go |
| SR_14@1.1.1 | TC_24@1.1.1 | Test_Content_ByteForByte | bitbucket/bitbucket_test.go |
| SR_13@1.1.1 | TC_23@1.1.1 | Test_Revision_TheLastCommitOfTheFile | bitbucket/bitbucket_test.go |
| SR_1@1.1.1 | TC_1@1.1.1 | Test_Open_TheUrlNamesTheAPI | bitbucket/client/client_test.go |
| SR_1@1.1.1 | TC_2@1.1.1 | Test_Open_TheUrlNamesTheAPI | bitbucket/client/client_test.go |
| SR_1@1.1.1 | TC_3@1.1.1 | Test_Open_TheUrlNamesTheAPI | bitbucket/client/client_test.go |
| SR_15@1.1.1 | TC_25@1.1.1 | Test_EveryPage_DataCenter | bitbucket/client/client_test.go |
| SR_16@1.1.1 | TC_27@1.1.1 | Test_EveryPage_DataCenter | bitbucket/client/client_test.go |
| SR_17@1.1.1 | TC_29@1.1.1 | Test_EveryPage_DataCenter | bitbucket/client/client_test.go |
| SR_15@1.1.1 | TC_26@1.1.1 | Test_EveryPage_Cloud | bitbucket/client/client_test.go |
| SR_16@1.1.1 | TC_28@1.1.1 | Test_EveryPage_Cloud | bitbucket/client/client_test.go |
| SR_17@1.1.1 | TC_30@1.1.1 | Test_EveryPage_Cloud | bitbucket/client/client_test.go |
| SR_8@1.1.1, SR_17@1.1.1 | TC_15@1.1.1 | Test_Tags_OldestFirstWithTheDate | bitbucket/client/client_test.go |
| SR_1@1.1.1, SR_2@1.1.1 | TC_6@1.1.1 | Test_GetWithTheLoginAndTheCookies | bitbucket/client/client_test.go |
| SR_5@1.1.1 | TC_9@1.1.1 | Test_GetWithTheLoginAndTheCookies | bitbucket/client/client_test.go |
| SR_6@1.1.1 | TC_10@1.1.1 | Test_TheCertificateIsChecked | bitbucket/client/client_test.go |
| SR_6@1.1.1 | TC_11@1.1.1 | Test_TheCertificateIsChecked | bitbucket/client/client_test.go |
| SR_7@1.1.1 | TC_12@1.1.1 | Test_GetServerInfo_TheVersions | bitbucket/client/client_test.go |
| SR_7@1.1.1 | TC_13@1.1.1 | Test_GetServerInfo_TheVersions | bitbucket/client/client_test.go |
| SR_7@1.1.1 | TC_14@1.1.1 | Test_GetServerInfo_TheVersions | bitbucket/client/client_test.go |
| SR_20@1.1.1 | TC_35@1.1.1 | Test_TheCommitsOfABranch | bitbucket/client/client_test.go |
| SR_20@1.1.1 | TC_36@1.1.1 | Test_TheCommitsOfABranch | bitbucket/client/client_test.go |
| SR_21@1.1.1 | TC_37@1.1.1 | Test_TheChangesBetweenTwoCommits | bitbucket/client/client_test.go |
| SR_1@1.1.1 | TC_5@1.1.1 | Test_NoAccessNoLogin | bitbucket/client/client_test.go |
| SR_3@1.1.1 | TC_7@1.1.1 | Test_AnErrorIsSaid | bitbucket/client/client_test.go |
| SR_3@1.1.1 | TC_8@1.1.1 | Test_AnErrorIsSaid | bitbucket/client/client_test.go |
| SR_18@1.1.1 | TC_31@1.1.1 | Test_GetFiles_OfATagAndOfABranch | bitbucket/client/client_test.go |
| SR_18@1.1.1 | TC_32@1.1.1 | Test_GetFiles_OfATagAndOfABranch | bitbucket/client/client_test.go |
| SR_19@1.1.1 | TC_33@1.1.1 | Test_GetContent_AtATagAndAtABranch | bitbucket/client/client_test.go |
| SR_19@1.1.1 | TC_34@1.1.1 | Test_GetContent_AtATagAndAtABranch | bitbucket/client/client_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_1@1.1.1 | TC_4@1.1.1 | Test_New_TheUrlNamesTheRepository | passed |
| SR_8@1.1.1 | TC_16@1.1.1 | Test_Labels_TheTagsOldestFirst | passed |
| SR_9@1.1.1 | TC_17@1.1.1 | Test_At_AFolderAtACommit | passed |
| SR_10@1.1.1 | TC_18@1.1.1 | Test_At_AFolderAtACommit | passed |
| SR_10@1.1.1 | TC_19@1.1.1 | Test_At_AFolderAtACommit | passed |
| SR_11@1.1.1 | TC_20@1.1.1 | Test_Walk_TheFilesBelowTheFolder | passed |
| SR_12@1.1.1 | TC_21@1.1.1 | Test_Walk_TheFilesBelowTheFolder | passed |
| SR_12@1.1.1 | TC_22@1.1.1 | Test_Walk_TheFilesBelowTheFolder | passed |
| SR_14@1.1.1 | TC_24@1.1.1 | Test_Content_ByteForByte | passed |
| SR_13@1.1.1 | TC_23@1.1.1 | Test_Revision_TheLastCommitOfTheFile | passed |
| SR_1@1.1.1 | TC_1@1.1.1 | Test_Open_TheUrlNamesTheAPI | passed |
| SR_1@1.1.1 | TC_2@1.1.1 | Test_Open_TheUrlNamesTheAPI | passed |
| SR_1@1.1.1 | TC_3@1.1.1 | Test_Open_TheUrlNamesTheAPI | passed |
| SR_15@1.1.1 | TC_25@1.1.1 | Test_EveryPage_DataCenter | passed |
| SR_16@1.1.1 | TC_27@1.1.1 | Test_EveryPage_DataCenter | passed |
| SR_17@1.1.1 | TC_29@1.1.1 | Test_EveryPage_DataCenter | passed |
| SR_15@1.1.1 | TC_26@1.1.1 | Test_EveryPage_Cloud | passed |
| SR_16@1.1.1 | TC_28@1.1.1 | Test_EveryPage_Cloud | passed |
| SR_17@1.1.1 | TC_30@1.1.1 | Test_EveryPage_Cloud | passed |
| SR_8@1.1.1, SR_17@1.1.1 | TC_15@1.1.1 | Test_Tags_OldestFirstWithTheDate | passed |
| SR_1@1.1.1, SR_2@1.1.1 | TC_6@1.1.1 | Test_GetWithTheLoginAndTheCookies | passed |
| SR_5@1.1.1 | TC_9@1.1.1 | Test_GetWithTheLoginAndTheCookies | passed |
| SR_6@1.1.1 | TC_10@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_6@1.1.1 | TC_11@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_7@1.1.1 | TC_12@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_7@1.1.1 | TC_13@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_7@1.1.1 | TC_14@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_20@1.1.1 | TC_35@1.1.1 | Test_TheCommitsOfABranch | passed |
| SR_20@1.1.1 | TC_36@1.1.1 | Test_TheCommitsOfABranch | passed |
| SR_21@1.1.1 | TC_37@1.1.1 | Test_TheChangesBetweenTwoCommits | passed |
| SR_1@1.1.1 | TC_5@1.1.1 | Test_NoAccessNoLogin | passed |
| SR_3@1.1.1 | TC_7@1.1.1 | Test_AnErrorIsSaid | passed |
| SR_3@1.1.1 | TC_8@1.1.1 | Test_AnErrorIsSaid | passed |
| SR_18@1.1.1 | TC_31@1.1.1 | Test_GetFiles_OfATagAndOfABranch | passed |
| SR_18@1.1.1 | TC_32@1.1.1 | Test_GetFiles_OfATagAndOfABranch | passed |
| SR_19@1.1.1 | TC_33@1.1.1 | Test_GetContent_AtATagAndAtABranch | passed |
| SR_19@1.1.1 | TC_34@1.1.1 | Test_GetContent_AtATagAndAtABranch | passed |

## Deviations

`<empty>`

## Open

**Table open** - every test case and test procedure without a test result

| Requirement | Test case | Test case status | Test procedure | Test procedure status |
|---|---|---|---|---|
| SR_5@1.1.1 | TC_38@1.1.2 | obsolete | - | - |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | testreport c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | testreport c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | testreport c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | testreport c0f21d6 |
