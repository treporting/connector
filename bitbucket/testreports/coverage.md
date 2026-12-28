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
| bitbucket/bitbucket.go@Bitbucket.At | yes | 7/8 |
| bitbucket/bitbucket.go@Bitbucket.Content | yes | 1/1 |
| bitbucket/bitbucket.go@Bitbucket.Labels | yes | 6/7 |
| bitbucket/bitbucket.go@Bitbucket.Name | yes | 1/1 |
| bitbucket/bitbucket.go@Bitbucket.Revision | yes | 1/1 |
| bitbucket/bitbucket.go@Bitbucket.Walk | yes | 11/13 |
| bitbucket/bitbucket.go@New | yes | 4/4 |
| bitbucket/client/client.go@AnswerError.Error | yes | 1/1 |
| bitbucket/client/client.go@Bitbucket.GetBranches | yes | 8/9 |
| bitbucket/client/client.go@Bitbucket.GetChangesBetween | yes | 3/3 |
| bitbucket/client/client.go@Bitbucket.GetChangesOnCommit | yes | 3/3 |
| bitbucket/client/client.go@Bitbucket.GetCommit | yes | 10/11 |
| bitbucket/client/client.go@Bitbucket.GetCommits | yes | 11/12 |
| bitbucket/client/client.go@Bitbucket.GetCommitsOnBranch | yes | 5/7 |
| bitbucket/client/client.go@Bitbucket.GetContent | yes | 3/3 |
| bitbucket/client/client.go@Bitbucket.GetFiles | yes | 26/27 |
| bitbucket/client/client.go@Bitbucket.GetLastCommitOfPath | yes | 17/19 |
| bitbucket/client/client.go@Bitbucket.GetProjects | yes | 11/12 |
| bitbucket/client/client.go@Bitbucket.GetRepositories | yes | 8/9 |
| bitbucket/client/client.go@Bitbucket.GetServerInfo | yes | 15/16 |
| bitbucket/client/client.go@Bitbucket.GetTags | yes | 15/18 |
| bitbucket/client/client.go@Bitbucket.api | yes | 1/1 |
| bitbucket/client/client.go@Bitbucket.buildAndExecRequest | yes | 23/26 |
| bitbucket/client/client.go@Bitbucket.diffstat | yes | 14/16 |
| bitbucket/client/client.go@Bitbucket.get | yes | 5/6 |
| bitbucket/client/client.go@Bitbucket.keepCookies | yes | 8/8 |
| bitbucket/client/client.go@Bitbucket.repo | yes | 3/3 |
| bitbucket/client/client.go@NewBitbucketClient | yes | 4/5 |
| bitbucket/client/client.go@NotHeld | yes | 2/2 |
| bitbucket/client/client.go@Open | yes | 17/17 |
| bitbucket/client/client.go@all | yes | 7/7 |
| bitbucket/client/client.go@commitOfCloud | yes | 9/10 |
| bitbucket/client/client.go@failed | yes | 2/2 |
| bitbucket/client/client.go@list | yes | 31/32 |
| bitbucket/client/client.go@pathOf | yes | 4/4 |
| bitbucket/client/client.go@shortID | yes | 2/3 |
| bitbucket/client/definitions.go@BitbucketServerInfo.Versions | yes | 1/1 |
| Total | 37/37 | 300/328 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
