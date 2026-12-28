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
| github/client/client.go@Client.GetBlob | yes | 9/10 |
| github/client/client.go@Client.GetBranches | yes | 22/26 |
| github/client/client.go@Client.GetCommit | yes | 25/27 |
| github/client/client.go@Client.GetCommitAuthors | yes | 12/13 |
| github/client/client.go@Client.GetCommits | yes | 19/26 |
| github/client/client.go@Client.GetCommitsWithFiles | yes | 7/9 |
| github/client/client.go@Client.GetContent | yes | 11/12 |
| github/client/client.go@Client.GetDiff | yes | 10/12 |
| github/client/client.go@Client.GetLastCommitOfPath | yes | 8/12 |
| github/client/client.go@Client.GetOrganizations | yes | 19/26 |
| github/client/client.go@Client.GetRepositories | yes | 26/30 |
| github/client/client.go@Client.GetServerInfo | yes | 18/21 |
| github/client/client.go@Client.GetTags | yes | 18/26 |
| github/client/client.go@Client.GetTree | yes | 10/12 |
| github/client/client.go@Client.buildAndExecRequest | yes | 4/4 |
| github/client/client.go@Client.execRequest | yes | 28/35 |
| github/client/client.go@Client.requestAccepting | yes | 8/8 |
| github/client/client.go@Client.requestWithHeader | yes | 1/1 |
| github/client/client.go@NewGithubClient | yes | 8/9 |
| github/client/client.go@repo | yes | 1/1 |
| github/client/definitions.go@GithubServerInfo.Versions | yes | 1/1 |
| github/github.go@GitHub.At | yes | 6/6 |
| github/github.go@GitHub.Content | yes | 5/6 |
| github/github.go@GitHub.Labels | yes | 10/12 |
| github/github.go@GitHub.Name | yes | 1/1 |
| github/github.go@GitHub.Revision | yes | 3/4 |
| github/github.go@GitHub.Walk | yes | 15/17 |
| github/github.go@New | yes | 11/12 |
| Total | 28/28 | 316/379 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
