# Object code report

Each function of the source code of each build output of the subsystem: whether it is in
the output, the hash of its code there and its coverage by the tests. It is written by the tool
objectcode (TOOL_35) and not edited by hand.

## Build

- Label: P052.1
- Commit: 6880f43
- Date: 2026-12-23

## reporter

- Binary: reporter (reporter)
- Go go1.25.0, linux/amd64, commit 6880f43

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| bitbucket/client/client.go@AnswerError.Error | github.com/treporting/connector/bitbucket/client.(*AnswerError).Error | yes | 6e0fe31f | yes | 1/1 |
| bitbucket/client/client.go@Bitbucket.GetBranches | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetBranches | yes | 62a79a96 | yes | 8/9 |
| bitbucket/client/client.go@Bitbucket.GetChangesBetween | - | no | - | yes | 3/3 |
| bitbucket/client/client.go@Bitbucket.GetChangesOnCommit | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetChangesOnCommit | yes | d0a718a0 | yes | 3/3 |
| bitbucket/client/client.go@Bitbucket.GetCommit | - | no | - | yes | 10/11 |
| bitbucket/client/client.go@Bitbucket.GetCommits | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetCommits | yes | 18f0b739 | yes | 11/12 |
| bitbucket/client/client.go@Bitbucket.GetCommitsOnBranch | - | no | - | yes | 5/7 |
| bitbucket/client/client.go@Bitbucket.GetContent | - | no | - | yes | 3/3 |
| bitbucket/client/client.go@Bitbucket.GetFiles | - | no | - | yes | 26/27 |
| bitbucket/client/client.go@Bitbucket.GetLastCommitOfPath | - | no | - | yes | 17/19 |
| bitbucket/client/client.go@Bitbucket.GetProjects | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetProjects | yes | 001d44ac | yes | 11/12 |
| bitbucket/client/client.go@Bitbucket.GetRepositories | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetRepositories | yes | 4c0b12e3 | yes | 8/9 |
| bitbucket/client/client.go@Bitbucket.GetServerInfo | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetServerInfo | yes | b9c7f94f | yes | 15/16 |
| bitbucket/client/client.go@Bitbucket.GetTags | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetTags | yes | 8c2e8799 | yes | 15/18 |
| bitbucket/client/client.go@Bitbucket.api | - | no | - | yes | 1/1 |
| bitbucket/client/client.go@Bitbucket.buildAndExecRequest | github.com/treporting/connector/bitbucket/client.(*Bitbucket).buildAndExecRequest | yes | b73da456 | yes | 23/26 |
| bitbucket/client/client.go@Bitbucket.diffstat | github.com/treporting/connector/bitbucket/client.(*Bitbucket).diffstat | yes | 2012fb6f | yes | 14/16 |
| bitbucket/client/client.go@Bitbucket.get | github.com/treporting/connector/bitbucket/client.(*Bitbucket).get | yes | 806442d4 | yes | 5/6 |
| bitbucket/client/client.go@Bitbucket.keepCookies | - | no | - | yes | 8/8 |
| bitbucket/client/client.go@Bitbucket.repo | github.com/treporting/connector/bitbucket/client.(*Bitbucket).repo | yes | fff3b30c | yes | 3/3 |
| bitbucket/client/client.go@NewBitbucketClient | github.com/treporting/connector/bitbucket/client.NewBitbucketClient | yes | af0999a4 | yes | 4/5 |
| bitbucket/client/client.go@NotHeld | - | no | - | yes | 2/2 |
| bitbucket/client/client.go@Open | - | no | - | yes | 17/17 |
| bitbucket/client/client.go@all | github.com/treporting/connector/bitbucket/client.all | yes | 9424e6e4 | yes | 7/7 |
| bitbucket/client/client.go@commitOfCloud | github.com/treporting/connector/bitbucket/client.commitOfCloud | yes | ff567426 | yes | 9/10 |
| bitbucket/client/client.go@failed | github.com/treporting/connector/bitbucket/client.failed | yes | 112034d0 | yes | 2/2 |
| bitbucket/client/client.go@list | github.com/treporting/connector/bitbucket/client.list | yes | a3e219fd | yes | 31/32 |
| bitbucket/client/client.go@pathOf | - | no | - | yes | 4/4 |
| bitbucket/client/client.go@shortID | - | no | - | yes | 2/3 |
| bitbucket/client/definitions.go@BitbucketServerInfo.Versions | - | no | - | yes | 1/1 |
| confluence/client/client.go@AnswerError.Error | github.com/treporting/connector/confluence/client.(*AnswerError).Error | yes | 2dabe90c | yes | 1/1 |
| confluence/client/client.go@Confluence.FindPage | - | no | - | yes | 5/6 |
| confluence/client/client.go@Confluence.GetAttachment | - | no | - | yes | 5/6 |
| confluence/client/client.go@Confluence.GetAttachments | - | no | - | yes | 1/1 |
| confluence/client/client.go@Confluence.GetChildPages | - | no | - | yes | 1/1 |
| confluence/client/client.go@Confluence.GetContent | - | no | - | yes | 4/4 |
| confluence/client/client.go@Confluence.GetLabels | - | no | - | yes | 6/7 |
| confluence/client/client.go@Confluence.GetPage | - | no | - | yes | 3/4 |
| confluence/client/client.go@Confluence.GetPageForVersion | - | no | - | yes | 3/4 |
| confluence/client/client.go@Confluence.GetPageTree | github.com/treporting/connector/confluence/client.(*Confluence).GetPageTree | yes | abf617fd | yes | 3/4 |
| confluence/client/client.go@Confluence.GetPageVersions | - | no | - | yes | 4/4 |
| confluence/client/client.go@Confluence.GetPages | github.com/treporting/connector/confluence/client.(*Confluence).GetPages | yes | cf05ea00 | yes | 1/1 |
| confluence/client/client.go@Confluence.GetProperties | - | no | - | yes | 1/1 |
| confluence/client/client.go@Confluence.GetServerInfo | github.com/treporting/connector/confluence/client.(*Confluence).GetServerInfo | yes | 8ee221e7 | yes | 12/13 |
| confluence/client/client.go@Confluence.GetSpaces | github.com/treporting/connector/confluence/client.(*Confluence).GetSpaces | yes | c6fcb811 | yes | 1/1 |
| confluence/client/client.go@Confluence.api | - | no | - | yes | 1/1 |
| confluence/client/client.go@Confluence.buildAndExecRequest | github.com/treporting/connector/confluence/client.(*Confluence).buildAndExecRequest | yes | 39885023 | yes | 35/36 |
| confluence/client/client.go@Confluence.get | github.com/treporting/connector/confluence/client.(*Confluence).get | yes | b9e04104 | yes | 5/6 |
| confluence/client/client.go@Confluence.keepCookies | - | no | - | yes | 8/8 |
| confluence/client/client.go@Confluence.mayWait | github.com/treporting/connector/confluence/client.(*Confluence).mayWait | yes | 8b84c13b | yes | 2/2 |
| confluence/client/client.go@Confluence.send | github.com/treporting/connector/confluence/client.(*Confluence).send | yes | 19d390f3 | yes | 19/21 |
| confluence/client/client.go@NewConfluenceClient | github.com/treporting/connector/confluence/client.NewConfluenceClient | yes | 2ff7464c | yes | 4/5 |
| confluence/client/client.go@NotHeld | - | no | - | yes | 2/2 |
| confluence/client/client.go@Tree | github.com/treporting/connector/confluence/client.Tree | yes | c7a56db9 | yes | 15/15 |
| confluence/client/client.go@answerError | github.com/treporting/connector/confluence/client.answerError | yes | 15e4d4f2 | yes | 4/4 |
| confluence/client/client.go@askedWait | github.com/treporting/connector/confluence/client.askedWait | yes | 592e7b73 | yes | 6/8 |
| confluence/client/client.go@failed | github.com/treporting/connector/confluence/client.failed | yes | e4cdb425 | yes | 2/2 |
| confluence/client/client.go@isCloud | github.com/treporting/connector/confluence/client.isCloud | yes | 7aef398e | yes | 2/2 |
| confluence/client/client.go@list | github.com/treporting/connector/confluence/client.list | yes | 7a5097db | yes | 14/14 |
| confluence/client/definitions.go@ConfluenceServerInfo.Versions | - | no | - | yes | 1/1 |
| github/client/client.go@Client.GetBlob | - | no | - | yes | 9/10 |
| github/client/client.go@Client.GetBranches | github.com/treporting/connector/github/client.(*Client).GetBranches | yes | bc5956e3 | yes | 22/26 |
| github/client/client.go@Client.GetCommit | github.com/treporting/connector/github/client.(*Client).GetCommit | yes | 09532069 | yes | 25/27 |
| github/client/client.go@Client.GetCommitAuthors | - | no | - | yes | 12/13 |
| github/client/client.go@Client.GetCommits | github.com/treporting/connector/github/client.(*Client).GetCommits | yes | 1d07f186 | yes | 19/26 |
| github/client/client.go@Client.GetCommitsWithFiles | - | no | - | yes | 7/9 |
| github/client/client.go@Client.GetContent | - | no | - | yes | 11/12 |
| github/client/client.go@Client.GetDiff | - | no | - | yes | 8/10 |
| github/client/client.go@Client.GetLastCommitOfPath | - | no | - | yes | 8/12 |
| github/client/client.go@Client.GetOrganizations | github.com/treporting/connector/github/client.(*Client).GetOrganizations | yes | 1410a69b | yes | 18/26 |
| github/client/client.go@Client.GetRepositories | github.com/treporting/connector/github/client.(*Client).GetRepositories | yes | 54ba629a | yes | 21/30 |
| github/client/client.go@Client.GetServerInfo | github.com/treporting/connector/github/client.(*Client).GetServerInfo | yes | 91555965 | yes | 18/21 |
| github/client/client.go@Client.GetTags | github.com/treporting/connector/github/client.(*Client).GetTags | yes | 72ae90ed | yes | 18/26 |
| github/client/client.go@Client.GetTree | github.com/treporting/connector/github/client.(*Client).GetTree | yes | 02ffd918 | yes | 11/15 |
| github/client/client.go@Client.buildAndExecRequest | github.com/treporting/connector/github/client.(*Client).buildAndExecRequest | yes | d41fa07b | yes | 4/4 |
| github/client/client.go@Client.execRequest | github.com/treporting/connector/github/client.(*Client).execRequest | yes | 0dc7bc74 | yes | 28/52 |
| github/client/client.go@Client.requestAccepting | github.com/treporting/connector/github/client.(*Client).requestAccepting | yes | b331694d | yes | 8/8 |
| github/client/client.go@Client.requestWithHeader | - | no | - | yes | 1/1 |
| github/client/client.go@NewGithubClient | github.com/treporting/connector/github/client.NewGithubClient | yes | 18a9537a | yes | 8/9 |
| github/client/client.go@repo | github.com/treporting/connector/github/client.repo | yes | 05b50425 | yes | 1/1 |
| github/client/definitions.go@GithubServerInfo.Versions | - | no | - | yes | 1/1 |
| jfrog/client/client.go@Client.GetArtifacts | github.com/treporting/connector/jfrog/client.(*Client).GetArtifacts | yes | a6b130da | yes | 8/8 |
| jfrog/client/client.go@Client.GetChildren | github.com/treporting/connector/jfrog/client.(*Client).GetChildren | yes | e559ed59 | yes | 9/10 |
| jfrog/client/client.go@Client.GetFile | - | no | - | yes | 7/8 |
| jfrog/client/client.go@Client.GetProperties | - | no | - | yes | 4/4 |
| jfrog/client/client.go@Client.GetRepositories | - | no | - | yes | 3/3 |
| jfrog/client/client.go@Client.GetRepository | - | no | - | no | 0/3 |
| jfrog/client/client.go@Client.GetServerInfo | github.com/treporting/connector/jfrog/client.(*Client).GetServerInfo | yes | 9f3134c9 | yes | 14/16 |
| jfrog/client/client.go@Client.GetVersion | - | no | - | no | 0/1 |
| jfrog/client/client.go@Client.buildAndExecRequest | github.com/treporting/connector/jfrog/client.(*Client).buildAndExecRequest | yes | bd0a96df | yes | 25/45 |
| jfrog/client/client.go@Client.get | github.com/treporting/connector/jfrog/client.(*Client).get | yes | 82a08b80 | yes | 6/8 |
| jfrog/client/client.go@NewClient | github.com/treporting/connector/jfrog/client.NewClient | yes | 807f973e | yes | 9/10 |
| jfrog/client/client.go@escapedPath | github.com/treporting/connector/jfrog/client.escapedPath | yes | d5b48ede | yes | 4/4 |
| jfrog/client/client.go@keptCookies | - | no | - | yes | 6/8 |
| jira/client/client.go@AnswerError.Error | github.com/treporting/connector/jira/client.(*AnswerError).Error | yes | fd0951c3 | yes | 1/1 |
| jira/client/client.go@Jira.GetChanges | - | no | - | yes | 6/8 |
| jira/client/client.go@Jira.GetComponents | github.com/treporting/connector/jira/client.(*Jira).GetComponents | yes | 134dbfac | yes | 3/4 |
| jira/client/client.go@Jira.GetIssue | - | no | - | yes | 1/1 |
| jira/client/client.go@Jira.GetIssues | - | no | - | yes | 1/1 |
| jira/client/client.go@Jira.GetIssuesByVersion | github.com/treporting/connector/jira/client.(*Jira).GetIssuesByVersion | yes | f81795ed | yes | 1/1 |
| jira/client/client.go@Jira.GetProject | - | no | - | yes | 5/6 |
| jira/client/client.go@Jira.GetProjects | github.com/treporting/connector/jira/client.(*Jira).GetProjects | yes | 5d90997b | yes | 6/6 |
| jira/client/client.go@Jira.GetServerInfo | github.com/treporting/connector/jira/client.(*Jira).GetServerInfo | yes | ce849c4c | yes | 16/18 |
| jira/client/client.go@Jira.GetVersion | - | no | - | yes | 11/12 |
| jira/client/client.go@Jira.GetVersions | github.com/treporting/connector/jira/client.(*Jira).GetVersions | yes | 0dabd021 | yes | 9/9 |
| jira/client/client.go@Jira.api | - | no | - | yes | 1/1 |
| jira/client/client.go@Jira.buildAndExecRequest | github.com/treporting/connector/jira/client.(*Jira).buildAndExecRequest | yes | 427f71b6 | yes | 35/36 |
| jira/client/client.go@Jira.get | github.com/treporting/connector/jira/client.(*Jira).get | yes | 4278ac06 | yes | 5/6 |
| jira/client/client.go@Jira.mayWait | github.com/treporting/connector/jira/client.(*Jira).mayWait | yes | e19e3a82 | yes | 2/2 |
| jira/client/client.go@Jira.search | github.com/treporting/connector/jira/client.(*Jira).search | yes | 3ec5bbe2 | yes | 15/16 |
| jira/client/client.go@Jira.searchParallel | github.com/treporting/connector/jira/client.(*Jira).searchParallel | yes | 7d982c48 | yes | 29/31 |
| jira/client/client.go@Jira.send | github.com/treporting/connector/jira/client.(*Jira).send | yes | 5ff23cdc | yes | 15/17 |
| jira/client/client.go@NewJiraClient | github.com/treporting/connector/jira/client.NewJiraClient | yes | 71e90ff3 | yes | 8/9 |
| jira/client/client.go@NotHeld | - | no | - | yes | 2/2 |
| jira/client/client.go@Open | - | no | - | yes | 8/8 |
| jira/client/client.go@answerError | github.com/treporting/connector/jira/client.answerError | yes | fb1423fd | yes | 4/4 |
| jira/client/client.go@askedWait | github.com/treporting/connector/jira/client.askedWait | yes | 47fe1ec9 | yes | 6/8 |
| jira/client/client.go@failed | github.com/treporting/connector/jira/client.failed | yes | 674da531 | yes | 2/2 |
| jira/client/client.go@isCloud | github.com/treporting/connector/jira/client.isCloud | yes | ba623546 | yes | 2/2 |
| jira/client/client.go@quote | github.com/treporting/connector/jira/client.quote | yes | afe43f84 | yes | 1/1 |
| jira/client/client.go@values | github.com/treporting/connector/jira/client.values | yes | 7f776d89 | yes | 13/14 |
| jira/client/definitions.go@JiraServerInfo.Versions | - | no | - | yes | 1/1 |
| jira/client/definitions.go@Time.UnmarshalJSON | github.com/treporting/connector/jira/client.(*Time).UnmarshalJSON | yes | 9765fefb | yes | 8/11 |
| reporter/main.go@main | main.main | yes | 264fc39c | no | 0/50 |
| reporter/main.go@port | - | no | - | no | 0/4 |
| reporter/model/definitions.go@Decrypt | github.com/treporting/connector/reporter/model.Decrypt | yes | 50def300 | yes | 12/13 |
| reporter/model/definitions.go@Encrypt | github.com/treporting/connector/reporter/model.Encrypt | yes | c449db2a | yes | 9/14 |
| reporter/model/definitions.go@GetSystem | - | no | - | yes | 6/6 |
| reporter/model/definitions.go@LoadPgpPassword | github.com/treporting/connector/reporter/model.LoadPgpPassword | yes | 5291fc8c | yes | 5/5 |
| reporter/model/definitions.go@SystemsReadFromFile | - | no | - | no | 0/5 |
| reporter/model/definitions.go@SystemsReadFromFileDecrypt | github.com/treporting/connector/reporter/model.SystemsReadFromFileDecrypt | yes | 6c747073 | yes | 8/12 |
| reporter/model/definitions.go@SystemsWriteToFileEncrypted | github.com/treporting/connector/reporter/model.SystemsWriteToFileEncrypted | yes | 37020eb9 | yes | 10/14 |
| reporter/model/definitions.go@lastUsedSystemID | - | no | - | yes | 3/3 |
| reporter/model/sealed.go@Open | github.com/treporting/connector/reporter/model.Open | yes | db82de7a | yes | 16/19 |
| reporter/model/sealed.go@Seal | github.com/treporting/connector/reporter/model.Seal | yes | 7e3b0025 | yes | 7/10 |
| reporter/model/sealed.go@sealCipher | github.com/treporting/connector/reporter/model.sealCipher | yes | 2a9d0dd4 | yes | 5/7 |
| reporter/routers/bitbucket.go@GetBitbucketBranches | github.com/treporting/connector/reporter/routers.GetBitbucketBranches | yes | 291ff37c | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketCommit | github.com/treporting/connector/reporter/routers.GetBitbucketCommit | yes | c7584fba | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketCommits | github.com/treporting/connector/reporter/routers.GetBitbucketCommits | yes | 6a8ec3ed | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketProjects | github.com/treporting/connector/reporter/routers.GetBitbucketProjects | yes | d36c9002 | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketRepositories | github.com/treporting/connector/reporter/routers.GetBitbucketRepositories | yes | 32cba8c7 | yes | 4/5 |
| reporter/routers/bitbucket.go@GetBitbucketTags | github.com/treporting/connector/reporter/routers.GetBitbucketTags | yes | 5cddd461 | yes | 4/5 |
| reporter/routers/bitbucket.go@bitbucketOf | github.com/treporting/connector/reporter/routers.bitbucketOf | yes | a2881d80 | yes | 6/7 |
| reporter/routers/bitbucket.go@orEmpty | - | no | - | yes | 3/3 |
| reporter/routers/confluence.go@GetConfluencePages | github.com/treporting/connector/reporter/routers.GetConfluencePages | yes | c3f3b3bd | yes | 13/15 |
| reporter/routers/confluence.go@GetConfluenceSpaces | github.com/treporting/connector/reporter/routers.GetConfluenceSpaces | yes | e5e4d80b | yes | 4/5 |
| reporter/routers/confluence.go@confluenceOf | github.com/treporting/connector/reporter/routers.confluenceOf | yes | 6eed4f82 | yes | 6/7 |
| reporter/routers/github.go@GetGithubBranches | github.com/treporting/connector/reporter/routers.GetGithubBranches | yes | 219925f9 | yes | 16/17 |
| reporter/routers/github.go@GetGithubCommit | github.com/treporting/connector/reporter/routers.GetGithubCommit | yes | 9fb31225 | yes | 19/20 |
| reporter/routers/github.go@GetGithubCommits | github.com/treporting/connector/reporter/routers.GetGithubCommits | yes | 820af239 | yes | 19/20 |
| reporter/routers/github.go@GetGithubFiles | github.com/treporting/connector/reporter/routers.GetGithubFiles | yes | d7f5aa54 | yes | 19/20 |
| reporter/routers/github.go@GetGithubOrganizations | github.com/treporting/connector/reporter/routers.GetGithubOrganizations | yes | 0d52bd36 | yes | 10/11 |
| reporter/routers/github.go@GetGithubRepositories | github.com/treporting/connector/reporter/routers.GetGithubRepositories | yes | 4acee57f | yes | 13/14 |
| reporter/routers/github.go@GetGithubTags | github.com/treporting/connector/reporter/routers.GetGithubTags | yes | 5d33f1f0 | yes | 16/17 |
| reporter/routers/health.go@HealthGET | github.com/treporting/connector/reporter/routers.HealthGET | yes | 13aba215 | yes | 1/1 |
| reporter/routers/index.go@NotFoundError | github.com/treporting/connector/reporter/routers.NotFoundError | yes | b868312b | no | 0/1 |
| reporter/routers/jfrog.go@GetJfrogItems | github.com/treporting/connector/reporter/routers.GetJfrogItems | yes | 3a2ca285 | yes | 11/12 |
| reporter/routers/jfrog.go@GetJfrogRepositories | github.com/treporting/connector/reporter/routers.GetJfrogRepositories | yes | 02e54612 | yes | 5/6 |
| reporter/routers/jfrog.go@jfrogClientOf | github.com/treporting/connector/reporter/routers.jfrogClientOf | yes | edd9e945 | yes | 3/3 |
| reporter/routers/jira.go@GetJiraComponents | github.com/treporting/connector/reporter/routers.GetJiraComponents | yes | 00f32e0f | yes | 4/5 |
| reporter/routers/jira.go@GetJiraIssues | github.com/treporting/connector/reporter/routers.GetJiraIssues | yes | bd9748dd | yes | 4/5 |
| reporter/routers/jira.go@GetJiraProjects | github.com/treporting/connector/reporter/routers.GetJiraProjects | yes | cd5b3020 | yes | 4/5 |
| reporter/routers/jira.go@GetJiraVersions | github.com/treporting/connector/reporter/routers.GetJiraVersions | yes | d5b3a898 | yes | 4/5 |
| reporter/routers/jira.go@jiraOf | github.com/treporting/connector/reporter/routers.jiraOf | yes | 264839f1 | yes | 6/7 |
| reporter/routers/outbound.go@answerFromSystem | github.com/treporting/connector/reporter/routers.answerFromSystem | yes | d9ce9707 | yes | 3/3 |
| reporter/routers/outbound.go@boundOutbound | github.com/treporting/connector/reporter/routers.boundOutbound | yes | cbbca7c8 | yes | 4/5 |
| reporter/routers/outbound.go@deadlineTransport.Deadline | github.com/treporting/connector/reporter/routers.(*deadlineTransport).Deadline | yes | b1f61c2f | yes | 1/1 |
| reporter/routers/outbound.go@deadlineTransport.RoundTrip | github.com/treporting/connector/reporter/routers.(*deadlineTransport).RoundTrip | yes | 44c9059f | yes | 2/3 |
| reporter/routers/svn.go@GetSvnEntries | github.com/treporting/connector/reporter/routers.GetSvnEntries | yes | 6a885eab | yes | 18/21 |
| reporter/routers/svn.go@GetSvnRevisions | github.com/treporting/connector/reporter/routers.GetSvnRevisions | yes | e32e3006 | yes | 21/25 |
| reporter/routers/svn.go@setFolderUrl | github.com/treporting/connector/reporter/routers.setFolderUrl | yes | 4a33fdb0 | yes | 1/1 |
| reporter/routers/svn.go@svnClientOf | github.com/treporting/connector/reporter/routers.svnClientOf | yes | e5b4a57a | yes | 3/3 |
| reporter/routers/svn.go@svnFolderOf | github.com/treporting/connector/reporter/routers.svnFolderOf | yes | d5a337ef | yes | 14/15 |
| reporter/routers/systems.go@AddSystem | github.com/treporting/connector/reporter/routers.AddSystem | yes | a09d1eba | yes | 18/19 |
| reporter/routers/systems.go@ChangeSystem | github.com/treporting/connector/reporter/routers.ChangeSystem | yes | a5007671 | yes | 26/27 |
| reporter/routers/systems.go@DeleteSystem | github.com/treporting/connector/reporter/routers.DeleteSystem | yes | 85a9074f | yes | 12/13 |
| reporter/routers/systems.go@GetStatus | github.com/treporting/connector/reporter/routers.GetStatus | yes | 3445cfe7 | yes | 50/56 |
| reporter/routers/systems.go@GetSystem | github.com/treporting/connector/reporter/routers.GetSystem | yes | a9834a0c | yes | 5/5 |
| reporter/routers/systems.go@GetSystems | github.com/treporting/connector/reporter/routers.GetSystems | yes | 67e45ce0 | yes | 10/11 |
| reporter/routers/systems.go@unreachable | github.com/treporting/connector/reporter/routers.unreachable | yes | 7cc15ea3 | yes | 1/1 |
| reporter/routers/version.go@BuildLine | - | no | - | no | 0/1 |
| reporter/routers/version.go@GetVersion | github.com/treporting/connector/reporter/routers.GetVersion | yes | b32d123a | yes | 1/1 |
| reporter/routers/version.go@stamped | - | no | - | yes | 3/3 |
| svn/client/basicAuth.go@BasicAuth.Authorize | github.com/treporting/connector/svn/client.(*BasicAuth).Authorize | yes | 1c64fcc4 | yes | 2/2 |
| svn/client/basicAuth.go@BasicAuth.Pass | github.com/treporting/connector/svn/client.(*BasicAuth).Pass | yes | c9156780 | no | 0/1 |
| svn/client/basicAuth.go@BasicAuth.Type | github.com/treporting/connector/svn/client.(*BasicAuth).Type | yes | 97cd1bc2 | yes | 1/1 |
| svn/client/basicAuth.go@BasicAuth.User | github.com/treporting/connector/svn/client.(*BasicAuth).User | yes | d411b6fa | no | 0/1 |
| svn/client/client.go@NewSvnClient | github.com/treporting/connector/svn/client.NewSvnClient | yes | aaa10a30 | yes | 5/8 |
| svn/client/client.go@NoAuth.Authorize | github.com/treporting/connector/svn/client.(*NoAuth).Authorize | yes | e8e7140d | yes | 0/0 |
| svn/client/client.go@NoAuth.Pass | github.com/treporting/connector/svn/client.(*NoAuth).Pass | yes | c9156780 | yes | 1/1 |
| svn/client/client.go@NoAuth.Type | github.com/treporting/connector/svn/client.(*NoAuth).Type | yes | 9b4d408d | yes | 1/1 |
| svn/client/client.go@NoAuth.User | github.com/treporting/connector/svn/client.(*NoAuth).User | yes | d411b6fa | yes | 1/1 |
| svn/client/client.go@SvnClient.GetFileAsStream | - | no | - | yes | 8/9 |
| svn/client/client.go@SvnClient.GetInfo | - | no | - | no | 0/41 |
| svn/client/client.go@SvnClient.GetList | - | no | - | yes | 1/1 |
| svn/client/client.go@SvnClient.GetListOfDepth | github.com/treporting/connector/svn/client.(*SvnClient).GetListOfDepth | yes | 6780df41 | yes | 18/19 |
| svn/client/client.go@SvnClient.GetLogs | - | no | - | yes | 1/1 |
| svn/client/client.go@SvnClient.GetProperties | - | no | - | yes | 16/18 |
| svn/client/client.go@SvnClient.GetRevisions | github.com/treporting/connector/svn/client.(*SvnClient).GetRevisions | yes | 1f1dc5d0 | yes | 8/9 |
| svn/client/client.go@SvnClient.GetStatus | github.com/treporting/connector/svn/client.(*SvnClient).GetStatus | yes | 4100813b | yes | 48/51 |
| svn/client/client.go@SvnClient.GetYoungestRevision | github.com/treporting/connector/svn/client.(*SvnClient).GetYoungestRevision | yes | 49f7f2f8 | yes | 12/15 |
| svn/client/client.go@SvnClient.Options | github.com/treporting/connector/svn/client.(*SvnClient).Options | yes | 894678eb | yes | 6/7 |
| svn/client/client.go@SvnClient.SetHeader | - | no | - | no | 0/1 |
| svn/client/client.go@SvnClient.SetTimeout | - | no | - | yes | 1/1 |
| svn/client/client.go@SvnClient.SetTransport | - | no | - | no | 0/1 |
| svn/client/client.go@SvnClient.authenticator | github.com/treporting/connector/svn/client.(*SvnClient).authenticator | yes | ca4819fb | yes | 3/3 |
| svn/client/client.go@SvnClient.logReport | github.com/treporting/connector/svn/client.(*SvnClient).logReport | yes | 911607df | yes | 26/27 |
| svn/client/client.go@SvnClient.useAuthenticator | github.com/treporting/connector/svn/client.(*SvnClient).useAuthenticator | yes | daf9b4b7 | yes | 3/3 |
| svn/client/client.go@between | - | no | - | no | 0/10 |
| svn/client/client.go@newPathError | - | no | - | no | 0/1 |
| svn/client/client.go@newPathErrorErr | - | no | - | yes | 1/1 |
| svn/client/definitios.go@getProps | - | no | - | no | 0/4 |
| svn/client/digestAuth.go@DigestAuth.Authorize | github.com/treporting/connector/svn/client.(*DigestAuth).Authorize | yes | eabe6529 | yes | 9/9 |
| svn/client/digestAuth.go@DigestAuth.Pass | github.com/treporting/connector/svn/client.(*DigestAuth).Pass | yes | c9156780 | no | 0/1 |
| svn/client/digestAuth.go@DigestAuth.Type | github.com/treporting/connector/svn/client.(*DigestAuth).Type | yes | 5330a959 | yes | 1/1 |
| svn/client/digestAuth.go@DigestAuth.User | github.com/treporting/connector/svn/client.(*DigestAuth).User | yes | d411b6fa | no | 0/1 |
| svn/client/digestAuth.go@digestParts | github.com/treporting/connector/svn/client.digestParts | yes | 908ab275 | yes | 24/26 |
| svn/client/digestAuth.go@getCnonce | github.com/treporting/connector/svn/client.getCnonce | yes | f9fa9335 | yes | 3/3 |
| svn/client/digestAuth.go@getDigestAuthorization | github.com/treporting/connector/svn/client.getDigestAuthorization | yes | be9fc95f | yes | 13/18 |
| svn/client/digestAuth.go@getMD5 | github.com/treporting/connector/svn/client.getMD5 | yes | 4dbd3878 | yes | 3/3 |
| svn/client/ntlmAuth.go@NtlmAuth.Authorize | github.com/treporting/connector/svn/client.(*NtlmAuth).Authorize | yes | eb1c4114 | yes | 1/1 |
| svn/client/ntlmAuth.go@NtlmAuth.Pass | github.com/treporting/connector/svn/client.(*NtlmAuth).Pass | yes | c9156780 | no | 0/1 |
| svn/client/ntlmAuth.go@NtlmAuth.Type | github.com/treporting/connector/svn/client.(*NtlmAuth).Type | yes | 1c58eb67 | yes | 1/1 |
| svn/client/ntlmAuth.go@NtlmAuth.User | github.com/treporting/connector/svn/client.(*NtlmAuth).User | yes | dce8b26d | yes | 2/3 |
| svn/client/requests.go@SvnClient.command | github.com/treporting/connector/svn/client.(*SvnClient).command | yes | b2944adc | yes | 20/22 |
| svn/client/requests.go@SvnClient.execCmdGetResponseAsByte | - | no | - | yes | 15/18 |
| svn/client/requests.go@SvnClient.ntlmClient | - | no | - | yes | 3/4 |
| svn/client/requests.go@SvnClient.propfind | - | no | - | no | 0/19 |
| svn/client/requests.go@SvnClient.refused | github.com/treporting/connector/svn/client.(*SvnClient).refused | yes | 07da7735 | yes | 3/3 |
| svn/client/requests.go@SvnClient.req | github.com/treporting/connector/svn/client.(*SvnClient).req | yes | b5544e23 | yes | 49/57 |
| svn/client/requests.go@SvnClient.statusError | github.com/treporting/connector/svn/client.(*SvnClient).statusError | yes | 89f70ac3 | yes | 7/7 |
| svn/client/requests.go@SvnClient.urlOf | github.com/treporting/connector/svn/client.(*SvnClient).urlOf | yes | d1fd3fde | yes | 1/1 |
| svn/client/utilities.go@FixSlash | - | no | - | yes | 3/3 |
| svn/client/utilities.go@FixSlashes | - | no | - | yes | 3/3 |
| svn/client/utilities.go@Join | - | no | - | yes | 1/1 |
| svn/client/utilities.go@PathEscape | github.com/treporting/connector/svn/client.PathEscape | yes | 171dfbb8 | yes | 4/4 |
| svn/client/utilities.go@ToStringRequestFormatted | github.com/treporting/connector/svn/client.ToStringRequestFormatted | yes | 4c2beb2b | no | 0/20 |
| svn/client/utilities.go@ToStringResponseFormatted | github.com/treporting/connector/svn/client.ToStringResponseFormatted | yes | 72aa1007 | no | 0/18 |
| svn/client/utilities.go@parseInt64 | - | no | - | no | 0/3 |
| svn/client/utilities.go@parseModified | - | no | - | no | 0/3 |
| svn/client/utilities.go@parseUint | - | no | - | no | 0/3 |
| svn/client/utilities.go@parseXML | - | no | - | no | 0/8 |

## encryptsystems

- Binary: encryptsystems (reporter/cmd/encryptsystems)
- Go go1.25.0, linux/amd64, commit 6880f43

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| reporter/cmd/encryptsystems/main.go@main | main.main | yes | bb70d7a5 | no | 0/19 |
| reporter/model/definitions.go@Decrypt | github.com/treporting/connector/reporter/model.Decrypt | yes | 50def300 | yes | 12/13 |
| reporter/model/definitions.go@Encrypt | github.com/treporting/connector/reporter/model.Encrypt | yes | c449db2a | yes | 9/14 |
| reporter/model/definitions.go@GetSystem | - | no | - | yes | 6/6 |
| reporter/model/definitions.go@LoadPgpPassword | github.com/treporting/connector/reporter/model.LoadPgpPassword | yes | 5291fc8c | yes | 5/5 |
| reporter/model/definitions.go@SystemsReadFromFile | github.com/treporting/connector/reporter/model.SystemsReadFromFile | yes | d95658f8 | no | 0/5 |
| reporter/model/definitions.go@SystemsReadFromFileDecrypt | github.com/treporting/connector/reporter/model.SystemsReadFromFileDecrypt | yes | 6c747073 | yes | 8/12 |
| reporter/model/definitions.go@SystemsWriteToFileEncrypted | github.com/treporting/connector/reporter/model.SystemsWriteToFileEncrypted | yes | 37020eb9 | yes | 10/14 |
| reporter/model/definitions.go@lastUsedSystemID | - | no | - | yes | 3/3 |
| reporter/model/sealed.go@Open | - | no | - | yes | 16/19 |
| reporter/model/sealed.go@Seal | - | no | - | yes | 7/10 |
| reporter/model/sealed.go@sealCipher | - | no | - | yes | 5/7 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
