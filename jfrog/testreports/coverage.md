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
| jfrog/client/client.go@Client.GetArtifacts | yes | 8/8 |
| jfrog/client/client.go@Client.GetChildren | yes | 9/10 |
| jfrog/client/client.go@Client.GetFile | yes | 7/8 |
| jfrog/client/client.go@Client.GetProperties | yes | 4/4 |
| jfrog/client/client.go@Client.GetRepositories | yes | 3/3 |
| jfrog/client/client.go@Client.GetRepository | yes | 3/3 |
| jfrog/client/client.go@Client.GetServerInfo | yes | 14/16 |
| jfrog/client/client.go@Client.GetVersion | no | 0/1 |
| jfrog/client/client.go@Client.buildAndExecRequest | yes | 24/28 |
| jfrog/client/client.go@Client.get | yes | 6/8 |
| jfrog/client/client.go@NewClient | yes | 9/10 |
| jfrog/client/client.go@escapedPath | yes | 4/4 |
| jfrog/client/client.go@keptCookies | yes | 8/8 |
| jfrog/jfrog.go@JFrog.At | yes | 10/12 |
| jfrog/jfrog.go@JFrog.Content | yes | 1/1 |
| jfrog/jfrog.go@JFrog.Labels | yes | 13/15 |
| jfrog/jfrog.go@JFrog.Name | yes | 1/1 |
| jfrog/jfrog.go@JFrog.Revision | yes | 3/4 |
| jfrog/jfrog.go@JFrog.Walk | yes | 13/16 |
| jfrog/jfrog.go@JFrog.below | yes | 2/3 |
| jfrog/jfrog.go@New | yes | 8/9 |
| Total | 20/21 | 150/172 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
