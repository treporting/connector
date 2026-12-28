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
| jira/client/client.go@AnswerError.Error | yes | 1/1 |
| jira/client/client.go@Jira.GetChanges | yes | 6/8 |
| jira/client/client.go@Jira.GetComponents | yes | 3/4 |
| jira/client/client.go@Jira.GetIssue | yes | 1/1 |
| jira/client/client.go@Jira.GetIssues | yes | 1/1 |
| jira/client/client.go@Jira.GetIssuesByVersion | yes | 1/1 |
| jira/client/client.go@Jira.GetProject | yes | 5/6 |
| jira/client/client.go@Jira.GetProjects | yes | 6/6 |
| jira/client/client.go@Jira.GetServerInfo | yes | 16/18 |
| jira/client/client.go@Jira.GetVersion | yes | 11/12 |
| jira/client/client.go@Jira.GetVersions | yes | 9/9 |
| jira/client/client.go@Jira.api | yes | 1/1 |
| jira/client/client.go@Jira.buildAndExecRequest | yes | 35/36 |
| jira/client/client.go@Jira.get | yes | 5/6 |
| jira/client/client.go@Jira.mayWait | yes | 2/2 |
| jira/client/client.go@Jira.search | yes | 15/16 |
| jira/client/client.go@Jira.searchParallel | yes | 29/31 |
| jira/client/client.go@Jira.send | yes | 15/17 |
| jira/client/client.go@NewJiraClient | yes | 8/9 |
| jira/client/client.go@NotHeld | yes | 2/2 |
| jira/client/client.go@Open | yes | 8/8 |
| jira/client/client.go@answerError | yes | 4/4 |
| jira/client/client.go@askedWait | yes | 6/8 |
| jira/client/client.go@failed | yes | 2/2 |
| jira/client/client.go@isCloud | yes | 2/2 |
| jira/client/client.go@quote | yes | 1/1 |
| jira/client/client.go@values | yes | 13/14 |
| jira/client/definitions.go@JiraServerInfo.Versions | yes | 1/1 |
| jira/client/definitions.go@Time.UnmarshalJSON | yes | 8/11 |
| jira/jira.go@Jira.At | yes | 10/10 |
| jira/jira.go@Jira.Content | yes | 1/1 |
| jira/jira.go@Jira.Labels | yes | 6/7 |
| jira/jira.go@Jira.Name | yes | 1/1 |
| jira/jira.go@Jira.Revision | yes | 3/3 |
| jira/jira.go@Jira.Walk | yes | 10/12 |
| jira/jira.go@New | yes | 4/4 |
| jira/jira.go@labelOf | yes | 2/2 |
| Total | 37/37 | 254/278 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
