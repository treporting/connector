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
| SR_1@1.2.1 | TC_1@1.1.1 | a github system holding an organization: the organizations of that system, the organization among them | approved |
| SR_1@1.2.1 | TC_2@1.1.1 | a bitbucket system holding a project: the projects of that system, that project among them | approved |
| SR_1@1.2.1 | TC_3@1.1.1 | a confluence system holding a space: the spaces of that system, that space among them | approved |
| SR_1@1.2.1 | TC_4@1.1.1 | a jira system holding a project: the projects of that system, that project among them | approved |
| SR_2@1.2.1 | TC_5@1.1.1 | an organization of a github system holding a repository: the repositories of that organization, the repository among them | approved |
| SR_2@1.2.1 | TC_6@1.1.1 | a project of a bitbucket system holding a repository: the repositories of that project, the repository among them | approved |
| SR_2@1.2.1 | TC_7@1.1.1 | a jfrog system holding a repository: its repositories, each with its key, its kind and its package type | approved |
| SR_3@1.2.1 | TC_8@1.1.1 | a repository of a github system whose branches github answers on two pages: the branches of both pages, the one of the second page last | approved |
| SR_3@1.2.1 | TC_9@1.1.1 | a repository of a github system holding a tag: the tags of that repository, the tag among them | approved |
| SR_3@1.2.1 | TC_10@1.1.1 | a repository of a bitbucket system holding a branch and a tag: the branch, and the tag with its date | approved |
| SR_3@1.2.1 | TC_11@1.1.1 | a project of a jira system holding two versions: both versions, the older first | approved |
| SR_4@1.2.1 | TC_12@1.1.1 | a tag of a repository of a github system holding a file: the files of that tag, the file among them with its path in the repository | approved |
| SR_4@1.2.1 | TC_13@1.1.1 | a space of a confluence system holding a page with a child that has a child: each page with its path of page titles from the top of the space, its version and its author, in the order of the tree | approved |
| SR_4@1.2.1 | TC_14@1.1.1 | a repository of a jfrog system holding a folder and a file directly below it: both, each with its path from the repository on and who changed it last | approved |
| SR_4@1.2.1 | TC_15@1.1.1 | a folder of a repository of a jfrog system holding a folder: that folder with its path, asked of that folder alone and with GET only | approved |
| SR_4@1.2.1 | TC_16@1.1.1 | an svn system and no path: the entries of the root the system names, at the newest revision, and that revision named in the header of the answer | approved |
| SR_4@1.2.1 | TC_17@1.1.1 | an svn system and a path from the root of the repository, e.g. of a tag: the entries of that path, asked of the path below the url-base of the system | approved |
| SR_4@1.2.1 | TC_18@1.1.1 | an svn system and a path without a slash in front: the entries of that path below the root the system names, read at the url of the three put together | approved |
| SR_4@1.2.1 | TC_19@1.1.1 | an svn system and a path not below its url-base: the request refused with 400, and why | approved |
| SR_6@2.1.1 | TC_20@1.1.1 | a branch of a repository of a github system with a commit: the commits of that branch, each with its author and its date | approved |
| SR_6@2.1.1 | TC_21@1.1.1 | a commit of a repository of a github system: the commit with the files it changed | approved |
| SR_6@2.1.1 | TC_22@1.1.1 | a branch of a repository of a bitbucket system with a commit: the commits of that branch, each with its author and its date | approved |
| SR_6@2.1.1 | TC_23@1.1.1 | a commit of a repository of a bitbucket system: the files it changed, each with how it changed | approved |
| SR_6@2.1.1 | TC_24@1.1.1 | an svn system and no path: at most the newest 100 revisions of the system, the newest first, each with its author, its date and the paths it changed, and the newest revision named in the header | approved |
| SR_6@2.1.1 | TC_25@1.1.1 | an svn system and the path of a tag: the revisions that changed the tag, asked of the tag | approved |
| SR_9@1.1.1 | TC_26@1.1.1 | a system sent sealed with its kind, its address and its access: it is added, and the answer says so | approved |
| SR_9@1.1.1 | TC_27@1.1.1 | the same system sent a second time: it is not added again, and the answer says it exists | approved |
| SR_9@1.1.1 | TC_28@1.1.1 | a system sealed by the Web Crypto API of the browser with the passphrase: it is opened as it was sent | approved |
| SR_10@1.1.1 | TC_29@1.1.1 | the systems asked after one was added with a password: that system with its number, its kind, its address and its user, and its password empty | approved |
| SR_10@1.1.1 | TC_30@1.1.1 | one system asked by its number: its number, its kind and its urls, and nothing else | approved |
| SR_10@1.1.1 | TC_31@1.1.1 | one system asked by a number no system has: not found, and the number named | approved |
| SR_10@1.1.1 | TC_32@1.1.1 | an answer sealed with the passphrase: it holds a salt, an iv and a ciphertext, it opens with that passphrase as sent, and not with another | approved |
| SR_11@1.1.1 | TC_33@1.1.1 | the one system kept, named by its number to be removed: no system is left | approved |
| SR_12@1.1.1 | TC_34@1.1.1 | a github system that answers the address and the access asked: ok | approved |
| SR_12@1.1.1 | TC_35@1.1.1 | a bitbucket, a confluence and a jira system that answer the address and the access asked: ok, with the version each answers | approved |
| SR_12@1.1.1 | TC_36@1.1.1 | a system of every kind whose server refuses the access with 401: a connection error, and why, with the status | approved |
| SR_12@1.1.1 | TC_37@1.1.1 | a system of every kind whose server is not there: a connection error, and why, with what the network said | approved |
| SR_12@1.1.1 | TC_38@1.1.1 | a system of a kind it does not connect to: that it is not implemented, named by its kind and not by the name it was given | approved |
| SR_12@1.1.1 | TC_39@1.1.1 | a request that is no system sealed with the passphrase: an error of the request, and why | approved |
| SR_12@1.1.1 | TC_40@1.1.1 | what is no sealed message - plain text, a salt, an iv and a ciphertext that are none, or an empty object: an error | approved |
| SR_13@1.1.1 | TC_41@1.1.1 | systems kept with a user and a password: the file they are kept in holds neither in plain and is a PGP message, and the same passphrase reads them back with their access | approved |
| SR_13@1.1.1 | TC_42@1.1.1 | access kept encrypted with a passphrase: another passphrase and an empty one do not read it | approved |
| SR_14@1.1.1 | TC_43@1.1.1 | a system changed by its number with a new address and the password left empty: the new address, and the password kept | approved |
| SR_14@1.1.1 | TC_44@1.1.1 | a system changed by its number with a password: the new password | approved |
| SR_14@1.1.1 | TC_45@1.1.1 | a system changed by its number to another kind: refused with 400, and its kind kept | approved |
| SR_14@1.1.1 | TC_46@1.1.1 | a change of a number no system has: not found | approved |
| SR_14@1.1.1 | TC_47@1.1.1 | the check of a system being changed, the password left empty: the system is asked with the password kept | approved |
| SR_14@1.1.1 | TC_48@1.1.1 | the check of a system being changed, a password entered: the system is asked with the password entered | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_13@1.1.1 | TC_42@1.1.1 | Test_Decrypt_WrongPassphraseFails | reporter/model/definitions_test.go |
| SR_13@1.1.1 | TC_41@1.1.1 | Test_TheSystemsAreKeptEncrypted | reporter/model/definitions_test.go |
| SR_10@1.1.1 | TC_32@1.1.1 | Test_Seal_Open | reporter/model/sealed_test.go |
| SR_9@1.1.1 | TC_28@1.1.1 | Test_Open_WhatTheBrowserSealed | reporter/model/sealed_test.go |
| SR_12@1.1.1 | TC_40@1.1.1 | Test_Open_NoSealedMessage | reporter/model/sealed_test.go |
| SR_1@1.2.1 | TC_2@1.1.1 | Test_BitbucketProjects | reporter/routers/bitbucket_test.go |
| SR_2@1.2.1 | TC_6@1.1.1 | Test_BitbucketRepositories | reporter/routers/bitbucket_test.go |
| SR_3@1.2.1 | TC_10@1.1.1 | Test_BitbucketBranchesAndTags | reporter/routers/bitbucket_test.go |
| SR_6@2.1.1 | TC_22@1.1.1 | Test_BitbucketCommits | reporter/routers/bitbucket_test.go |
| SR_6@2.1.1 | TC_23@1.1.1 | Test_BitbucketCommits | reporter/routers/bitbucket_test.go |
| SR_1@1.2.1 | TC_3@1.1.1 | Test_ConfluenceSpaces | reporter/routers/confluence_test.go |
| SR_4@1.2.1 | TC_13@1.1.1 | Test_ConfluencePagesWithTheirPath | reporter/routers/confluence_test.go |
| SR_12@1.1.1 | TC_34@1.1.1 | Test_Connect_AGithubSystemAnswersOk | reporter/routers/connect_test.go |
| SR_12@1.1.1 | TC_38@1.1.1 | Test_Connect_AnUnknownSystemIsNamedBySystem | reporter/routers/connect_test.go |
| SR_12@1.1.1 | TC_36@1.1.1 | Test_Connect_WhyASystemCannotBeReached | reporter/routers/connect_test.go |
| SR_12@1.1.1 | TC_37@1.1.1 | Test_Connect_WhyASystemCannotBeReached | reporter/routers/connect_test.go |
| SR_12@1.1.1 | TC_39@1.1.1 | Test_Connect_ARequestItCannotRead | reporter/routers/connect_test.go |
| SR_12@1.1.1 | TC_35@1.1.1 | Test_Connect_BitbucketConfluenceJiraAnswerOk | reporter/routers/connect_test.go |
| SR_3@1.2.1 | TC_8@1.1.1 | Test_GithubBranches_AreThoseOfEveryPage | reporter/routers/github_test.go |
| SR_1@1.2.1 | TC_1@1.1.1 | Test_GithubOrganizations | reporter/routers/github_test.go |
| SR_2@1.2.1 | TC_5@1.1.1 | Test_GithubRepositories | reporter/routers/github_test.go |
| SR_3@1.2.1 | TC_9@1.1.1 | Test_GithubTags | reporter/routers/github_test.go |
| SR_4@1.2.1 | TC_12@1.1.1 | Test_GithubFiles | reporter/routers/github_test.go |
| SR_6@2.1.1 | TC_20@1.1.1 | Test_GithubCommits | reporter/routers/github_test.go |
| SR_6@2.1.1 | TC_21@1.1.1 | Test_GithubCommits | reporter/routers/github_test.go |
| SR_2@1.2.1 | TC_7@1.1.1 | Test_JfrogRepositories | reporter/routers/jfrog_test.go |
| SR_4@1.2.1 | TC_14@1.1.1 | Test_JfrogItems_OneFolderAtATime | reporter/routers/jfrog_test.go |
| SR_4@1.2.1 | TC_15@1.1.1 | Test_JfrogItems_OneFolderAtATime | reporter/routers/jfrog_test.go |
| SR_1@1.2.1 | TC_4@1.1.1 | Test_JiraProjects | reporter/routers/jira_test.go |
| SR_3@1.2.1 | TC_11@1.1.1 | Test_JiraVersions | reporter/routers/jira_test.go |
| SR_4@1.2.1 | TC_16@1.1.1 | Test_SvnEntries_AreThoseOfTheRootOfTheSystem | reporter/routers/svn_test.go |
| SR_4@1.2.1 | TC_17@1.1.1 | Test_SvnEntries_OfATagAsTheEntriesNameIt | reporter/routers/svn_test.go |
| SR_4@1.2.1 | TC_18@1.1.1 | Test_SvnEntries_OfAPathFromTheUrlRoot | reporter/routers/svn_test.go |
| SR_4@1.2.1 | TC_19@1.1.1 | Test_SvnEntries_RefuseAPathNotBelowTheUrlBase | reporter/routers/svn_test.go |
| SR_6@2.1.1 | TC_24@1.1.1 | Test_SvnRevisions_OfNoPathAreTheNewestOfTheSystem | reporter/routers/svn_test.go |
| SR_6@2.1.1 | TC_25@1.1.1 | Test_SvnRevisions_OfATag | reporter/routers/svn_test.go |
| SR_10@1.1.1 | TC_30@1.1.1 | Test_System_IsItsTypeAndItsUrlsOnly | reporter/routers/systems_test.go |
| SR_10@1.1.1 | TC_31@1.1.1 | Test_System_UnknownIsNotFound | reporter/routers/systems_test.go |
| SR_9@1.1.1 | TC_26@1.1.1 | Test_Systems_AddedAnsweredRemoved | reporter/routers/systems_test.go |
| SR_9@1.1.1 | TC_27@1.1.1 | Test_Systems_AddedAnsweredRemoved | reporter/routers/systems_test.go |
| SR_10@1.1.1 | TC_29@1.1.1 | Test_Systems_AddedAnsweredRemoved | reporter/routers/systems_test.go |
| SR_11@1.1.1 | TC_33@1.1.1 | Test_Systems_AddedAnsweredRemoved | reporter/routers/systems_test.go |
| SR_14@1.1.1 | TC_43@1.1.1 | Test_Systems_Changed | reporter/routers/systems_test.go |
| SR_14@1.1.1 | TC_44@1.1.1 | Test_Systems_Changed | reporter/routers/systems_test.go |
| SR_14@1.1.1 | TC_45@1.1.1 | Test_Systems_Changed | reporter/routers/systems_test.go |
| SR_14@1.1.1 | TC_46@1.1.1 | Test_Systems_Changed | reporter/routers/systems_test.go |
| SR_14@1.1.1 | TC_47@1.1.1 | Test_Connect_ThePasswordKept | reporter/routers/systems_test.go |
| SR_14@1.1.1 | TC_48@1.1.1 | Test_Connect_ThePasswordKept | reporter/routers/systems_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_13@1.1.1 | TC_42@1.1.1 | Test_Decrypt_WrongPassphraseFails | passed |
| SR_13@1.1.1 | TC_41@1.1.1 | Test_TheSystemsAreKeptEncrypted | passed |
| SR_10@1.1.1 | TC_32@1.1.1 | Test_Seal_Open | passed |
| SR_9@1.1.1 | TC_28@1.1.1 | Test_Open_WhatTheBrowserSealed | passed |
| SR_12@1.1.1 | TC_40@1.1.1 | Test_Open_NoSealedMessage | passed |
| SR_1@1.2.1 | TC_2@1.1.1 | Test_BitbucketProjects | passed |
| SR_2@1.2.1 | TC_6@1.1.1 | Test_BitbucketRepositories | passed |
| SR_3@1.2.1 | TC_10@1.1.1 | Test_BitbucketBranchesAndTags | passed |
| SR_6@2.1.1 | TC_22@1.1.1 | Test_BitbucketCommits | passed |
| SR_6@2.1.1 | TC_23@1.1.1 | Test_BitbucketCommits | passed |
| SR_1@1.2.1 | TC_3@1.1.1 | Test_ConfluenceSpaces | passed |
| SR_4@1.2.1 | TC_13@1.1.1 | Test_ConfluencePagesWithTheirPath | passed |
| SR_12@1.1.1 | TC_34@1.1.1 | Test_Connect_AGithubSystemAnswersOk | passed |
| SR_12@1.1.1 | TC_38@1.1.1 | Test_Connect_AnUnknownSystemIsNamedBySystem | passed |
| SR_12@1.1.1 | TC_36@1.1.1 | Test_Connect_WhyASystemCannotBeReached | passed |
| SR_12@1.1.1 | TC_37@1.1.1 | Test_Connect_WhyASystemCannotBeReached | passed |
| SR_12@1.1.1 | TC_39@1.1.1 | Test_Connect_ARequestItCannotRead | passed |
| SR_12@1.1.1 | TC_35@1.1.1 | Test_Connect_BitbucketConfluenceJiraAnswerOk | passed |
| SR_3@1.2.1 | TC_8@1.1.1 | Test_GithubBranches_AreThoseOfEveryPage | passed |
| SR_1@1.2.1 | TC_1@1.1.1 | Test_GithubOrganizations | passed |
| SR_2@1.2.1 | TC_5@1.1.1 | Test_GithubRepositories | passed |
| SR_3@1.2.1 | TC_9@1.1.1 | Test_GithubTags | passed |
| SR_4@1.2.1 | TC_12@1.1.1 | Test_GithubFiles | passed |
| SR_6@2.1.1 | TC_20@1.1.1 | Test_GithubCommits | passed |
| SR_6@2.1.1 | TC_21@1.1.1 | Test_GithubCommits | passed |
| SR_2@1.2.1 | TC_7@1.1.1 | Test_JfrogRepositories | passed |
| SR_4@1.2.1 | TC_14@1.1.1 | Test_JfrogItems_OneFolderAtATime | passed |
| SR_4@1.2.1 | TC_15@1.1.1 | Test_JfrogItems_OneFolderAtATime | passed |
| SR_1@1.2.1 | TC_4@1.1.1 | Test_JiraProjects | passed |
| SR_3@1.2.1 | TC_11@1.1.1 | Test_JiraVersions | passed |
| SR_4@1.2.1 | TC_16@1.1.1 | Test_SvnEntries_AreThoseOfTheRootOfTheSystem | passed |
| SR_4@1.2.1 | TC_17@1.1.1 | Test_SvnEntries_OfATagAsTheEntriesNameIt | passed |
| SR_4@1.2.1 | TC_18@1.1.1 | Test_SvnEntries_OfAPathFromTheUrlRoot | passed |
| SR_4@1.2.1 | TC_19@1.1.1 | Test_SvnEntries_RefuseAPathNotBelowTheUrlBase | passed |
| SR_6@2.1.1 | TC_24@1.1.1 | Test_SvnRevisions_OfNoPathAreTheNewestOfTheSystem | passed |
| SR_6@2.1.1 | TC_25@1.1.1 | Test_SvnRevisions_OfATag | passed |
| SR_10@1.1.1 | TC_30@1.1.1 | Test_System_IsItsTypeAndItsUrlsOnly | passed |
| SR_10@1.1.1 | TC_31@1.1.1 | Test_System_UnknownIsNotFound | passed |
| SR_9@1.1.1 | TC_26@1.1.1 | Test_Systems_AddedAnsweredRemoved | passed |
| SR_9@1.1.1 | TC_27@1.1.1 | Test_Systems_AddedAnsweredRemoved | passed |
| SR_10@1.1.1 | TC_29@1.1.1 | Test_Systems_AddedAnsweredRemoved | passed |
| SR_11@1.1.1 | TC_33@1.1.1 | Test_Systems_AddedAnsweredRemoved | passed |
| SR_14@1.1.1 | TC_43@1.1.1 | Test_Systems_Changed | passed |
| SR_14@1.1.1 | TC_44@1.1.1 | Test_Systems_Changed | passed |
| SR_14@1.1.1 | TC_45@1.1.1 | Test_Systems_Changed | passed |
| SR_14@1.1.1 | TC_46@1.1.1 | Test_Systems_Changed | passed |
| SR_14@1.1.1 | TC_47@1.1.1 | Test_Connect_ThePasswordKept | passed |
| SR_14@1.1.1 | TC_48@1.1.1 | Test_Connect_ThePasswordKept | passed |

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
