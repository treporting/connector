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
| SR_13@1.1.1 |  | Test_Decrypt_WrongPassphraseFails | reporter/model/definitions_test.go |
| SR_13@1.1.1 |  | Test_TheSystemsAreKeptEncrypted | reporter/model/definitions_test.go |
| SR_10@1.1.1 |  | Test_Seal_Open | reporter/model/sealed_test.go |
| SR_9@1.1.1 |  | Test_Open_WhatTheBrowserSealed | reporter/model/sealed_test.go |
| SR_12@1.1.1 |  | Test_Open_NoSealedMessage | reporter/model/sealed_test.go |
| SR_1@1.2.1 |  | Test_BitbucketProjects | reporter/routers/bitbucket_test.go |
| SR_2@1.2.1 |  | Test_BitbucketRepositories | reporter/routers/bitbucket_test.go |
| SR_3@1.2.1 |  | Test_BitbucketBranchesAndTags | reporter/routers/bitbucket_test.go |
| SR_6@2.1.1 |  | Test_BitbucketCommits | reporter/routers/bitbucket_test.go |
| SR_1@1.2.1 |  | Test_ConfluenceSpaces | reporter/routers/confluence_test.go |
| SR_4@1.2.1 |  | Test_ConfluencePagesWithTheirPath | reporter/routers/confluence_test.go |
| SR_12@1.1.1 |  | Test_Connect_AGithubSystemAnswersOk | reporter/routers/connect_test.go |
| SR_12@1.1.1 |  | Test_Connect_AnUnknownSystemIsNamedBySystem | reporter/routers/connect_test.go |
| SR_12@1.1.1 |  | Test_Connect_WhyASystemCannotBeReached | reporter/routers/connect_test.go |
| SR_12@1.1.1 |  | Test_Connect_ARequestItCannotRead | reporter/routers/connect_test.go |
| SR_12@1.1.1 |  | Test_Connect_BitbucketConfluenceJiraAnswerOk | reporter/routers/connect_test.go |
| SR_3@1.2.1 |  | Test_GithubBranches_AreThoseOfEveryPage | reporter/routers/github_test.go |
| SR_1@1.2.1 |  | Test_GithubOrganizations | reporter/routers/github_test.go |
| SR_2@1.2.1 |  | Test_GithubRepositories | reporter/routers/github_test.go |
| SR_3@1.2.1 |  | Test_GithubTags | reporter/routers/github_test.go |
| SR_4@1.2.1 |  | Test_GithubFiles | reporter/routers/github_test.go |
| SR_6@2.1.1 |  | Test_GithubCommits | reporter/routers/github_test.go |
| SR_2@1.2.1 |  | Test_JfrogRepositories | reporter/routers/jfrog_test.go |
| SR_4@1.2.1 |  | Test_JfrogItems_OneFolderAtATime | reporter/routers/jfrog_test.go |
| SR_1@1.2.1 |  | Test_JiraProjects | reporter/routers/jira_test.go |
| SR_3@1.2.1 |  | Test_JiraVersions | reporter/routers/jira_test.go |
| SR_4@1.2.1 |  | Test_SvnEntries_AreThoseOfTheRootOfTheSystem | reporter/routers/svn_test.go |
| SR_4@1.2.1 |  | Test_SvnEntries_OfATagAsTheEntriesNameIt | reporter/routers/svn_test.go |
| SR_4@1.2.1 |  | Test_SvnEntries_OfAPathFromTheUrlRoot | reporter/routers/svn_test.go |
| SR_4@1.2.1 |  | Test_SvnEntries_RefuseAPathNotBelowTheUrlBase | reporter/routers/svn_test.go |
| SR_6@2.1.1 |  | Test_SvnRevisions_OfNoPathAreTheNewestOfTheSystem | reporter/routers/svn_test.go |
| SR_6@2.1.1 |  | Test_SvnRevisions_OfATag | reporter/routers/svn_test.go |
| SR_10@1.1.1 |  | Test_System_IsItsTypeAndItsUrlsOnly | reporter/routers/systems_test.go |
| SR_10@1.1.1 |  | Test_System_UnknownIsNotFound | reporter/routers/systems_test.go |
| SR_9@1.1.1, SR_10@1.1.1, SR_11@1.1.1 |  | Test_Systems_AddedAnsweredRemoved | reporter/routers/systems_test.go |
| SR_14@1.1.1 |  | Test_Systems_Changed | reporter/routers/systems_test.go |
| SR_14@1.1.1 |  | Test_Connect_ThePasswordKept | reporter/routers/systems_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_13@1.1.1 |  | Test_Decrypt_WrongPassphraseFails | passed |
| SR_13@1.1.1 |  | Test_TheSystemsAreKeptEncrypted | passed |
| SR_10@1.1.1 |  | Test_Seal_Open | passed |
| SR_9@1.1.1 |  | Test_Open_WhatTheBrowserSealed | passed |
| SR_12@1.1.1 |  | Test_Open_NoSealedMessage | passed |
| SR_1@1.2.1 |  | Test_BitbucketProjects | passed |
| SR_2@1.2.1 |  | Test_BitbucketRepositories | passed |
| SR_3@1.2.1 |  | Test_BitbucketBranchesAndTags | passed |
| SR_6@2.1.1 |  | Test_BitbucketCommits | passed |
| SR_1@1.2.1 |  | Test_ConfluenceSpaces | passed |
| SR_4@1.2.1 |  | Test_ConfluencePagesWithTheirPath | passed |
| SR_12@1.1.1 |  | Test_Connect_AGithubSystemAnswersOk | passed |
| SR_12@1.1.1 |  | Test_Connect_AnUnknownSystemIsNamedBySystem | passed |
| SR_12@1.1.1 |  | Test_Connect_WhyASystemCannotBeReached | passed |
| SR_12@1.1.1 |  | Test_Connect_ARequestItCannotRead | passed |
| SR_12@1.1.1 |  | Test_Connect_BitbucketConfluenceJiraAnswerOk | passed |
| SR_3@1.2.1 |  | Test_GithubBranches_AreThoseOfEveryPage | passed |
| SR_1@1.2.1 |  | Test_GithubOrganizations | passed |
| SR_2@1.2.1 |  | Test_GithubRepositories | passed |
| SR_3@1.2.1 |  | Test_GithubTags | passed |
| SR_4@1.2.1 |  | Test_GithubFiles | passed |
| SR_6@2.1.1 |  | Test_GithubCommits | passed |
| SR_2@1.2.1 |  | Test_JfrogRepositories | passed |
| SR_4@1.2.1 |  | Test_JfrogItems_OneFolderAtATime | passed |
| SR_1@1.2.1 |  | Test_JiraProjects | passed |
| SR_3@1.2.1 |  | Test_JiraVersions | passed |
| SR_4@1.2.1 |  | Test_SvnEntries_AreThoseOfTheRootOfTheSystem | passed |
| SR_4@1.2.1 |  | Test_SvnEntries_OfATagAsTheEntriesNameIt | passed |
| SR_4@1.2.1 |  | Test_SvnEntries_OfAPathFromTheUrlRoot | passed |
| SR_4@1.2.1 |  | Test_SvnEntries_RefuseAPathNotBelowTheUrlBase | passed |
| SR_6@2.1.1 |  | Test_SvnRevisions_OfNoPathAreTheNewestOfTheSystem | passed |
| SR_6@2.1.1 |  | Test_SvnRevisions_OfATag | passed |
| SR_10@1.1.1 |  | Test_System_IsItsTypeAndItsUrlsOnly | passed |
| SR_10@1.1.1 |  | Test_System_UnknownIsNotFound | passed |
| SR_9@1.1.1, SR_10@1.1.1, SR_11@1.1.1 |  | Test_Systems_AddedAnsweredRemoved | passed |
| SR_14@1.1.1 |  | Test_Systems_Changed | passed |
| SR_14@1.1.1 |  | Test_Connect_ThePasswordKept | passed |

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
