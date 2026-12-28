# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P053.1
- Commit: e60ec75
- Date: 2026-12-28

## Go

| Function | Called by tests | Statements |
|---|---|---|
| reporter/cmd/encryptsystems/main.go@main | no | 0/19 |
| reporter/main.go@main | no | 0/50 |
| reporter/main.go@port | no | 0/4 |
| reporter/model/definitions.go@Decrypt | yes | 12/13 |
| reporter/model/definitions.go@Encrypt | yes | 9/14 |
| reporter/model/definitions.go@GetSystem | yes | 6/6 |
| reporter/model/definitions.go@LoadPgpPassword | yes | 5/5 |
| reporter/model/definitions.go@SystemsReadFromFile | no | 0/5 |
| reporter/model/definitions.go@SystemsReadFromFileDecrypt | yes | 8/12 |
| reporter/model/definitions.go@SystemsWriteToFileEncrypted | yes | 10/14 |
| reporter/model/definitions.go@lastUsedSystemID | yes | 3/3 |
| reporter/model/sealed.go@Open | yes | 16/19 |
| reporter/model/sealed.go@Seal | yes | 7/10 |
| reporter/model/sealed.go@sealCipher | yes | 5/7 |
| reporter/routers/bitbucket.go@GetBitbucketBranches | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketCommit | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketCommits | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketProjects | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketRepositories | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketTags | yes | 4/5 |
| reporter/routers/bitbucket.go@bitbucketOf | yes | 6/7 |
| reporter/routers/bitbucket.go@orEmpty | yes | 3/3 |
| reporter/routers/confluence.go@GetConfluencePages | yes | 13/15 |
| reporter/routers/confluence.go@GetConfluenceSpaces | yes | 4/5 |
| reporter/routers/confluence.go@confluenceOf | yes | 6/7 |
| reporter/routers/github.go@GetGithubBranches | yes | 16/17 |
| reporter/routers/github.go@GetGithubCommit | yes | 19/20 |
| reporter/routers/github.go@GetGithubCommits | yes | 19/20 |
| reporter/routers/github.go@GetGithubFiles | yes | 19/20 |
| reporter/routers/github.go@GetGithubOrganizations | yes | 10/11 |
| reporter/routers/github.go@GetGithubRepositories | yes | 13/14 |
| reporter/routers/github.go@GetGithubTags | yes | 16/17 |
| reporter/routers/health.go@HealthGET | yes | 1/1 |
| reporter/routers/index.go@NotFoundError | no | 0/1 |
| reporter/routers/jfrog.go@GetJfrogItems | yes | 11/12 |
| reporter/routers/jfrog.go@GetJfrogRepositories | yes | 5/6 |
| reporter/routers/jfrog.go@jfrogClientOf | yes | 3/3 |
| reporter/routers/jira.go@GetJiraComponents | yes | 4/5 |
| reporter/routers/jira.go@GetJiraIssues | yes | 4/5 |
| reporter/routers/jira.go@GetJiraProjects | yes | 4/5 |
| reporter/routers/jira.go@GetJiraVersions | yes | 4/5 |
| reporter/routers/jira.go@jiraOf | yes | 6/7 |
| reporter/routers/outbound.go@answerFromSystem | yes | 3/3 |
| reporter/routers/outbound.go@boundOutbound | yes | 4/5 |
| reporter/routers/outbound.go@deadlineTransport.Deadline | yes | 1/1 |
| reporter/routers/outbound.go@deadlineTransport.RoundTrip | yes | 2/3 |
| reporter/routers/svn.go@GetSvnEntries | yes | 18/21 |
| reporter/routers/svn.go@GetSvnRevisions | yes | 21/25 |
| reporter/routers/svn.go@setFolderUrl | yes | 1/1 |
| reporter/routers/svn.go@svnClientOf | yes | 3/3 |
| reporter/routers/svn.go@svnFolderOf | yes | 14/15 |
| reporter/routers/systems.go@AddSystem | yes | 18/19 |
| reporter/routers/systems.go@ChangeSystem | yes | 26/27 |
| reporter/routers/systems.go@DeleteSystem | yes | 12/13 |
| reporter/routers/systems.go@GetStatus | yes | 50/56 |
| reporter/routers/systems.go@GetSystem | yes | 5/5 |
| reporter/routers/systems.go@GetSystems | yes | 10/11 |
| reporter/routers/systems.go@unreachable | yes | 1/1 |
| reporter/routers/version.go@BuildLine | no | 0/1 |
| reporter/routers/version.go@GetVersion | yes | 1/1 |
| reporter/routers/version.go@stamped | yes | 3/3 |
| Total | 55/61 | 484/631 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
