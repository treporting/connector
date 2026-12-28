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
| confluence/client/client.go@AnswerError.Error | yes | 1/1 |
| confluence/client/client.go@Confluence.FindPage | yes | 5/6 |
| confluence/client/client.go@Confluence.GetAttachment | yes | 5/6 |
| confluence/client/client.go@Confluence.GetAttachments | yes | 1/1 |
| confluence/client/client.go@Confluence.GetChildPages | yes | 1/1 |
| confluence/client/client.go@Confluence.GetContent | yes | 4/4 |
| confluence/client/client.go@Confluence.GetLabels | yes | 6/7 |
| confluence/client/client.go@Confluence.GetPage | yes | 3/4 |
| confluence/client/client.go@Confluence.GetPageForVersion | yes | 3/4 |
| confluence/client/client.go@Confluence.GetPageTree | yes | 3/4 |
| confluence/client/client.go@Confluence.GetPageVersions | yes | 4/4 |
| confluence/client/client.go@Confluence.GetPages | yes | 1/1 |
| confluence/client/client.go@Confluence.GetProperties | yes | 1/1 |
| confluence/client/client.go@Confluence.GetServerInfo | yes | 12/13 |
| confluence/client/client.go@Confluence.GetSpaces | yes | 1/1 |
| confluence/client/client.go@Confluence.api | yes | 1/1 |
| confluence/client/client.go@Confluence.buildAndExecRequest | yes | 35/36 |
| confluence/client/client.go@Confluence.get | yes | 5/6 |
| confluence/client/client.go@Confluence.keepCookies | yes | 8/8 |
| confluence/client/client.go@Confluence.mayWait | yes | 2/2 |
| confluence/client/client.go@Confluence.send | yes | 19/21 |
| confluence/client/client.go@NewConfluenceClient | yes | 4/5 |
| confluence/client/client.go@NotHeld | yes | 2/2 |
| confluence/client/client.go@Tree | yes | 15/15 |
| confluence/client/client.go@answerError | yes | 4/4 |
| confluence/client/client.go@askedWait | yes | 6/8 |
| confluence/client/client.go@failed | yes | 2/2 |
| confluence/client/client.go@isCloud | yes | 2/2 |
| confluence/client/client.go@list | yes | 14/14 |
| confluence/client/definitions.go@ConfluenceServerInfo.Versions | yes | 1/1 |
| confluence/confluence.go@Confluence.At | yes | 15/16 |
| confluence/confluence.go@Confluence.Content | yes | 7/9 |
| confluence/confluence.go@Confluence.Labels | yes | 1/1 |
| confluence/confluence.go@Confluence.Name | yes | 1/1 |
| confluence/confluence.go@Confluence.Revision | yes | 5/7 |
| confluence/confluence.go@Confluence.Walk | yes | 16/22 |
| confluence/confluence.go@New | yes | 4/4 |
| Total | 37/37 | 220/245 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
