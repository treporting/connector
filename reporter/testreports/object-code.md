# Object code report

Each function of the source code of each build output of the subsystem: whether it is in
the output and the hash of its code there. The columns of the coverage hold -, as no coverage
is measured on the object code; that of the source code is in coverage.md. It is written by
the tool objectcode (TOOL_35) and not edited by hand.

## Build

- Label: P053.0
- Commit: 7646032
- Date: 2026-12-28

## reporter

- Binary: reporter (reporter)
- Go go1.25.0, linux/amd64, commit 7646032

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| bitbucket/client/client.go@AnswerError.Error | github.com/treporting/connector/bitbucket/client.(*AnswerError).Error | yes | 6e0fe31f | - | - |
| bitbucket/client/client.go@Bitbucket.GetBranches | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetBranches | yes | 62a79a96 | - | - |
| bitbucket/client/client.go@Bitbucket.GetChangesBetween | - | no | - | - | - |
| bitbucket/client/client.go@Bitbucket.GetChangesOnCommit | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetChangesOnCommit | yes | d0a718a0 | - | - |
| bitbucket/client/client.go@Bitbucket.GetCommit | - | no | - | - | - |
| bitbucket/client/client.go@Bitbucket.GetCommits | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetCommits | yes | 18f0b739 | - | - |
| bitbucket/client/client.go@Bitbucket.GetCommitsOnBranch | - | no | - | - | - |
| bitbucket/client/client.go@Bitbucket.GetContent | - | no | - | - | - |
| bitbucket/client/client.go@Bitbucket.GetFiles | - | no | - | - | - |
| bitbucket/client/client.go@Bitbucket.GetLastCommitOfPath | - | no | - | - | - |
| bitbucket/client/client.go@Bitbucket.GetProjects | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetProjects | yes | 001d44ac | - | - |
| bitbucket/client/client.go@Bitbucket.GetRepositories | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetRepositories | yes | 4c0b12e3 | - | - |
| bitbucket/client/client.go@Bitbucket.GetServerInfo | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetServerInfo | yes | b9c7f94f | - | - |
| bitbucket/client/client.go@Bitbucket.GetTags | github.com/treporting/connector/bitbucket/client.(*Bitbucket).GetTags | yes | 8c2e8799 | - | - |
| bitbucket/client/client.go@Bitbucket.api | - | no | - | - | - |
| bitbucket/client/client.go@Bitbucket.buildAndExecRequest | github.com/treporting/connector/bitbucket/client.(*Bitbucket).buildAndExecRequest | yes | b73da456 | - | - |
| bitbucket/client/client.go@Bitbucket.diffstat | github.com/treporting/connector/bitbucket/client.(*Bitbucket).diffstat | yes | 2012fb6f | - | - |
| bitbucket/client/client.go@Bitbucket.get | github.com/treporting/connector/bitbucket/client.(*Bitbucket).get | yes | 806442d4 | - | - |
| bitbucket/client/client.go@Bitbucket.keepCookies | - | no | - | - | - |
| bitbucket/client/client.go@Bitbucket.repo | github.com/treporting/connector/bitbucket/client.(*Bitbucket).repo | yes | fff3b30c | - | - |
| bitbucket/client/client.go@NewBitbucketClient | github.com/treporting/connector/bitbucket/client.NewBitbucketClient | yes | af0999a4 | - | - |
| bitbucket/client/client.go@NotHeld | - | no | - | - | - |
| bitbucket/client/client.go@Open | - | no | - | - | - |
| bitbucket/client/client.go@all | github.com/treporting/connector/bitbucket/client.all | yes | 9424e6e4 | - | - |
| bitbucket/client/client.go@commitOfCloud | github.com/treporting/connector/bitbucket/client.commitOfCloud | yes | ff567426 | - | - |
| bitbucket/client/client.go@failed | github.com/treporting/connector/bitbucket/client.failed | yes | 112034d0 | - | - |
| bitbucket/client/client.go@list | github.com/treporting/connector/bitbucket/client.list | yes | a3e219fd | - | - |
| bitbucket/client/client.go@pathOf | - | no | - | - | - |
| bitbucket/client/client.go@shortID | - | no | - | - | - |
| bitbucket/client/definitions.go@BitbucketServerInfo.Versions | - | no | - | - | - |
| confluence/client/client.go@AnswerError.Error | github.com/treporting/connector/confluence/client.(*AnswerError).Error | yes | 2dabe90c | - | - |
| confluence/client/client.go@Confluence.FindPage | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetAttachment | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetAttachments | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetChildPages | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetContent | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetLabels | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetPage | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetPageForVersion | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetPageTree | github.com/treporting/connector/confluence/client.(*Confluence).GetPageTree | yes | abf617fd | - | - |
| confluence/client/client.go@Confluence.GetPageVersions | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetPages | github.com/treporting/connector/confluence/client.(*Confluence).GetPages | yes | cf05ea00 | - | - |
| confluence/client/client.go@Confluence.GetProperties | - | no | - | - | - |
| confluence/client/client.go@Confluence.GetServerInfo | github.com/treporting/connector/confluence/client.(*Confluence).GetServerInfo | yes | 8ee221e7 | - | - |
| confluence/client/client.go@Confluence.GetSpaces | github.com/treporting/connector/confluence/client.(*Confluence).GetSpaces | yes | c6fcb811 | - | - |
| confluence/client/client.go@Confluence.api | - | no | - | - | - |
| confluence/client/client.go@Confluence.buildAndExecRequest | github.com/treporting/connector/confluence/client.(*Confluence).buildAndExecRequest | yes | 39885023 | - | - |
| confluence/client/client.go@Confluence.get | github.com/treporting/connector/confluence/client.(*Confluence).get | yes | b9e04104 | - | - |
| confluence/client/client.go@Confluence.keepCookies | - | no | - | - | - |
| confluence/client/client.go@Confluence.mayWait | github.com/treporting/connector/confluence/client.(*Confluence).mayWait | yes | 8b84c13b | - | - |
| confluence/client/client.go@Confluence.send | github.com/treporting/connector/confluence/client.(*Confluence).send | yes | 19d390f3 | - | - |
| confluence/client/client.go@NewConfluenceClient | github.com/treporting/connector/confluence/client.NewConfluenceClient | yes | 2ff7464c | - | - |
| confluence/client/client.go@NotHeld | - | no | - | - | - |
| confluence/client/client.go@Tree | github.com/treporting/connector/confluence/client.Tree | yes | c7a56db9 | - | - |
| confluence/client/client.go@answerError | github.com/treporting/connector/confluence/client.answerError | yes | 15e4d4f2 | - | - |
| confluence/client/client.go@askedWait | github.com/treporting/connector/confluence/client.askedWait | yes | 592e7b73 | - | - |
| confluence/client/client.go@failed | github.com/treporting/connector/confluence/client.failed | yes | e4cdb425 | - | - |
| confluence/client/client.go@isCloud | github.com/treporting/connector/confluence/client.isCloud | yes | 7aef398e | - | - |
| confluence/client/client.go@list | github.com/treporting/connector/confluence/client.list | yes | 7a5097db | - | - |
| confluence/client/definitions.go@ConfluenceServerInfo.Versions | - | no | - | - | - |
| github/client/client.go@Client.GetBlob | - | no | - | - | - |
| github/client/client.go@Client.GetBranches | github.com/treporting/connector/github/client.(*Client).GetBranches | yes | bc5956e3 | - | - |
| github/client/client.go@Client.GetCommit | github.com/treporting/connector/github/client.(*Client).GetCommit | yes | 09532069 | - | - |
| github/client/client.go@Client.GetCommitAuthors | - | no | - | - | - |
| github/client/client.go@Client.GetCommits | github.com/treporting/connector/github/client.(*Client).GetCommits | yes | 1d07f186 | - | - |
| github/client/client.go@Client.GetCommitsWithFiles | - | no | - | - | - |
| github/client/client.go@Client.GetContent | - | no | - | - | - |
| github/client/client.go@Client.GetDiff | - | no | - | - | - |
| github/client/client.go@Client.GetLastCommitOfPath | - | no | - | - | - |
| github/client/client.go@Client.GetOrganizations | github.com/treporting/connector/github/client.(*Client).GetOrganizations | yes | 1410a69b | - | - |
| github/client/client.go@Client.GetRepositories | github.com/treporting/connector/github/client.(*Client).GetRepositories | yes | 54ba629a | - | - |
| github/client/client.go@Client.GetServerInfo | github.com/treporting/connector/github/client.(*Client).GetServerInfo | yes | 91555965 | - | - |
| github/client/client.go@Client.GetTags | github.com/treporting/connector/github/client.(*Client).GetTags | yes | 72ae90ed | - | - |
| github/client/client.go@Client.GetTree | github.com/treporting/connector/github/client.(*Client).GetTree | yes | 02ffd918 | - | - |
| github/client/client.go@Client.buildAndExecRequest | github.com/treporting/connector/github/client.(*Client).buildAndExecRequest | yes | d41fa07b | - | - |
| github/client/client.go@Client.execRequest | github.com/treporting/connector/github/client.(*Client).execRequest | yes | 0dc7bc74 | - | - |
| github/client/client.go@Client.requestAccepting | github.com/treporting/connector/github/client.(*Client).requestAccepting | yes | b331694d | - | - |
| github/client/client.go@Client.requestWithHeader | - | no | - | - | - |
| github/client/client.go@NewGithubClient | github.com/treporting/connector/github/client.NewGithubClient | yes | 18a9537a | - | - |
| github/client/client.go@repo | github.com/treporting/connector/github/client.repo | yes | 05b50425 | - | - |
| github/client/definitions.go@GithubServerInfo.Versions | - | no | - | - | - |
| jfrog/client/client.go@Client.GetArtifacts | github.com/treporting/connector/jfrog/client.(*Client).GetArtifacts | yes | a6b130da | - | - |
| jfrog/client/client.go@Client.GetChildren | github.com/treporting/connector/jfrog/client.(*Client).GetChildren | yes | e559ed59 | - | - |
| jfrog/client/client.go@Client.GetFile | - | no | - | - | - |
| jfrog/client/client.go@Client.GetProperties | - | no | - | - | - |
| jfrog/client/client.go@Client.GetRepositories | - | no | - | - | - |
| jfrog/client/client.go@Client.GetRepository | - | no | - | - | - |
| jfrog/client/client.go@Client.GetServerInfo | github.com/treporting/connector/jfrog/client.(*Client).GetServerInfo | yes | 9f3134c9 | - | - |
| jfrog/client/client.go@Client.GetVersion | - | no | - | - | - |
| jfrog/client/client.go@Client.buildAndExecRequest | github.com/treporting/connector/jfrog/client.(*Client).buildAndExecRequest | yes | bd0a96df | - | - |
| jfrog/client/client.go@Client.get | github.com/treporting/connector/jfrog/client.(*Client).get | yes | 82a08b80 | - | - |
| jfrog/client/client.go@NewClient | github.com/treporting/connector/jfrog/client.NewClient | yes | 807f973e | - | - |
| jfrog/client/client.go@escapedPath | github.com/treporting/connector/jfrog/client.escapedPath | yes | d5b48ede | - | - |
| jfrog/client/client.go@keptCookies | - | no | - | - | - |
| jira/client/client.go@AnswerError.Error | github.com/treporting/connector/jira/client.(*AnswerError).Error | yes | fd0951c3 | - | - |
| jira/client/client.go@Jira.GetChanges | - | no | - | - | - |
| jira/client/client.go@Jira.GetComponents | github.com/treporting/connector/jira/client.(*Jira).GetComponents | yes | 134dbfac | - | - |
| jira/client/client.go@Jira.GetIssue | - | no | - | - | - |
| jira/client/client.go@Jira.GetIssues | - | no | - | - | - |
| jira/client/client.go@Jira.GetIssuesByVersion | github.com/treporting/connector/jira/client.(*Jira).GetIssuesByVersion | yes | f81795ed | - | - |
| jira/client/client.go@Jira.GetProject | - | no | - | - | - |
| jira/client/client.go@Jira.GetProjects | github.com/treporting/connector/jira/client.(*Jira).GetProjects | yes | 5d90997b | - | - |
| jira/client/client.go@Jira.GetServerInfo | github.com/treporting/connector/jira/client.(*Jira).GetServerInfo | yes | ce849c4c | - | - |
| jira/client/client.go@Jira.GetVersion | - | no | - | - | - |
| jira/client/client.go@Jira.GetVersions | github.com/treporting/connector/jira/client.(*Jira).GetVersions | yes | 0dabd021 | - | - |
| jira/client/client.go@Jira.api | - | no | - | - | - |
| jira/client/client.go@Jira.buildAndExecRequest | github.com/treporting/connector/jira/client.(*Jira).buildAndExecRequest | yes | 427f71b6 | - | - |
| jira/client/client.go@Jira.get | github.com/treporting/connector/jira/client.(*Jira).get | yes | 4278ac06 | - | - |
| jira/client/client.go@Jira.mayWait | github.com/treporting/connector/jira/client.(*Jira).mayWait | yes | e19e3a82 | - | - |
| jira/client/client.go@Jira.search | github.com/treporting/connector/jira/client.(*Jira).search | yes | 3ec5bbe2 | - | - |
| jira/client/client.go@Jira.searchParallel | github.com/treporting/connector/jira/client.(*Jira).searchParallel | yes | 7d982c48 | - | - |
| jira/client/client.go@Jira.send | github.com/treporting/connector/jira/client.(*Jira).send | yes | 5ff23cdc | - | - |
| jira/client/client.go@NewJiraClient | github.com/treporting/connector/jira/client.NewJiraClient | yes | 71e90ff3 | - | - |
| jira/client/client.go@NotHeld | - | no | - | - | - |
| jira/client/client.go@Open | - | no | - | - | - |
| jira/client/client.go@answerError | github.com/treporting/connector/jira/client.answerError | yes | fb1423fd | - | - |
| jira/client/client.go@askedWait | github.com/treporting/connector/jira/client.askedWait | yes | 47fe1ec9 | - | - |
| jira/client/client.go@failed | github.com/treporting/connector/jira/client.failed | yes | 674da531 | - | - |
| jira/client/client.go@isCloud | github.com/treporting/connector/jira/client.isCloud | yes | ba623546 | - | - |
| jira/client/client.go@quote | github.com/treporting/connector/jira/client.quote | yes | afe43f84 | - | - |
| jira/client/client.go@values | github.com/treporting/connector/jira/client.values | yes | 7f776d89 | - | - |
| jira/client/definitions.go@JiraServerInfo.Versions | - | no | - | - | - |
| jira/client/definitions.go@Time.UnmarshalJSON | github.com/treporting/connector/jira/client.(*Time).UnmarshalJSON | yes | 9765fefb | - | - |
| reporter/main.go@main | main.main | yes | 264fc39c | - | - |
| reporter/main.go@port | - | no | - | - | - |
| reporter/model/definitions.go@Decrypt | github.com/treporting/connector/reporter/model.Decrypt | yes | 50def300 | - | - |
| reporter/model/definitions.go@Encrypt | github.com/treporting/connector/reporter/model.Encrypt | yes | c449db2a | - | - |
| reporter/model/definitions.go@GetSystem | - | no | - | - | - |
| reporter/model/definitions.go@LoadPgpPassword | github.com/treporting/connector/reporter/model.LoadPgpPassword | yes | 5291fc8c | - | - |
| reporter/model/definitions.go@SystemsReadFromFile | - | no | - | - | - |
| reporter/model/definitions.go@SystemsReadFromFileDecrypt | github.com/treporting/connector/reporter/model.SystemsReadFromFileDecrypt | yes | 6c747073 | - | - |
| reporter/model/definitions.go@SystemsWriteToFileEncrypted | github.com/treporting/connector/reporter/model.SystemsWriteToFileEncrypted | yes | 37020eb9 | - | - |
| reporter/model/definitions.go@lastUsedSystemID | - | no | - | - | - |
| reporter/model/sealed.go@Open | github.com/treporting/connector/reporter/model.Open | yes | db82de7a | - | - |
| reporter/model/sealed.go@Seal | github.com/treporting/connector/reporter/model.Seal | yes | 7e3b0025 | - | - |
| reporter/model/sealed.go@sealCipher | github.com/treporting/connector/reporter/model.sealCipher | yes | 2a9d0dd4 | - | - |
| reporter/routers/bitbucket.go@GetBitbucketBranches | github.com/treporting/connector/reporter/routers.GetBitbucketBranches | yes | 291ff37c | - | - |
| reporter/routers/bitbucket.go@GetBitbucketCommit | github.com/treporting/connector/reporter/routers.GetBitbucketCommit | yes | c7584fba | - | - |
| reporter/routers/bitbucket.go@GetBitbucketCommits | github.com/treporting/connector/reporter/routers.GetBitbucketCommits | yes | 6a8ec3ed | - | - |
| reporter/routers/bitbucket.go@GetBitbucketProjects | github.com/treporting/connector/reporter/routers.GetBitbucketProjects | yes | d36c9002 | - | - |
| reporter/routers/bitbucket.go@GetBitbucketRepositories | github.com/treporting/connector/reporter/routers.GetBitbucketRepositories | yes | 32cba8c7 | - | - |
| reporter/routers/bitbucket.go@GetBitbucketTags | github.com/treporting/connector/reporter/routers.GetBitbucketTags | yes | 5cddd461 | - | - |
| reporter/routers/bitbucket.go@bitbucketOf | github.com/treporting/connector/reporter/routers.bitbucketOf | yes | a2881d80 | - | - |
| reporter/routers/bitbucket.go@orEmpty | - | no | - | - | - |
| reporter/routers/confluence.go@GetConfluencePages | github.com/treporting/connector/reporter/routers.GetConfluencePages | yes | c3f3b3bd | - | - |
| reporter/routers/confluence.go@GetConfluenceSpaces | github.com/treporting/connector/reporter/routers.GetConfluenceSpaces | yes | e5e4d80b | - | - |
| reporter/routers/confluence.go@confluenceOf | github.com/treporting/connector/reporter/routers.confluenceOf | yes | 6eed4f82 | - | - |
| reporter/routers/github.go@GetGithubBranches | github.com/treporting/connector/reporter/routers.GetGithubBranches | yes | 219925f9 | - | - |
| reporter/routers/github.go@GetGithubCommit | github.com/treporting/connector/reporter/routers.GetGithubCommit | yes | 9fb31225 | - | - |
| reporter/routers/github.go@GetGithubCommits | github.com/treporting/connector/reporter/routers.GetGithubCommits | yes | 820af239 | - | - |
| reporter/routers/github.go@GetGithubFiles | github.com/treporting/connector/reporter/routers.GetGithubFiles | yes | d7f5aa54 | - | - |
| reporter/routers/github.go@GetGithubOrganizations | github.com/treporting/connector/reporter/routers.GetGithubOrganizations | yes | 0d52bd36 | - | - |
| reporter/routers/github.go@GetGithubRepositories | github.com/treporting/connector/reporter/routers.GetGithubRepositories | yes | 4acee57f | - | - |
| reporter/routers/github.go@GetGithubTags | github.com/treporting/connector/reporter/routers.GetGithubTags | yes | 5d33f1f0 | - | - |
| reporter/routers/health.go@HealthGET | github.com/treporting/connector/reporter/routers.HealthGET | yes | 13aba215 | - | - |
| reporter/routers/index.go@NotFoundError | github.com/treporting/connector/reporter/routers.NotFoundError | yes | b868312b | - | - |
| reporter/routers/jfrog.go@GetJfrogItems | github.com/treporting/connector/reporter/routers.GetJfrogItems | yes | 3a2ca285 | - | - |
| reporter/routers/jfrog.go@GetJfrogRepositories | github.com/treporting/connector/reporter/routers.GetJfrogRepositories | yes | 02e54612 | - | - |
| reporter/routers/jfrog.go@jfrogClientOf | github.com/treporting/connector/reporter/routers.jfrogClientOf | yes | edd9e945 | - | - |
| reporter/routers/jira.go@GetJiraComponents | github.com/treporting/connector/reporter/routers.GetJiraComponents | yes | 00f32e0f | - | - |
| reporter/routers/jira.go@GetJiraIssues | github.com/treporting/connector/reporter/routers.GetJiraIssues | yes | bd9748dd | - | - |
| reporter/routers/jira.go@GetJiraProjects | github.com/treporting/connector/reporter/routers.GetJiraProjects | yes | cd5b3020 | - | - |
| reporter/routers/jira.go@GetJiraVersions | github.com/treporting/connector/reporter/routers.GetJiraVersions | yes | d5b3a898 | - | - |
| reporter/routers/jira.go@jiraOf | github.com/treporting/connector/reporter/routers.jiraOf | yes | 264839f1 | - | - |
| reporter/routers/outbound.go@answerFromSystem | github.com/treporting/connector/reporter/routers.answerFromSystem | yes | d9ce9707 | - | - |
| reporter/routers/outbound.go@boundOutbound | github.com/treporting/connector/reporter/routers.boundOutbound | yes | cbbca7c8 | - | - |
| reporter/routers/outbound.go@deadlineTransport.Deadline | github.com/treporting/connector/reporter/routers.(*deadlineTransport).Deadline | yes | b1f61c2f | - | - |
| reporter/routers/outbound.go@deadlineTransport.RoundTrip | github.com/treporting/connector/reporter/routers.(*deadlineTransport).RoundTrip | yes | 44c9059f | - | - |
| reporter/routers/svn.go@GetSvnEntries | github.com/treporting/connector/reporter/routers.GetSvnEntries | yes | 6a885eab | - | - |
| reporter/routers/svn.go@GetSvnRevisions | github.com/treporting/connector/reporter/routers.GetSvnRevisions | yes | e32e3006 | - | - |
| reporter/routers/svn.go@setFolderUrl | github.com/treporting/connector/reporter/routers.setFolderUrl | yes | 4a33fdb0 | - | - |
| reporter/routers/svn.go@svnClientOf | github.com/treporting/connector/reporter/routers.svnClientOf | yes | e5b4a57a | - | - |
| reporter/routers/svn.go@svnFolderOf | github.com/treporting/connector/reporter/routers.svnFolderOf | yes | d5a337ef | - | - |
| reporter/routers/systems.go@AddSystem | github.com/treporting/connector/reporter/routers.AddSystem | yes | a09d1eba | - | - |
| reporter/routers/systems.go@ChangeSystem | github.com/treporting/connector/reporter/routers.ChangeSystem | yes | a5007671 | - | - |
| reporter/routers/systems.go@DeleteSystem | github.com/treporting/connector/reporter/routers.DeleteSystem | yes | 85a9074f | - | - |
| reporter/routers/systems.go@GetStatus | github.com/treporting/connector/reporter/routers.GetStatus | yes | 3445cfe7 | - | - |
| reporter/routers/systems.go@GetSystem | github.com/treporting/connector/reporter/routers.GetSystem | yes | a9834a0c | - | - |
| reporter/routers/systems.go@GetSystems | github.com/treporting/connector/reporter/routers.GetSystems | yes | 67e45ce0 | - | - |
| reporter/routers/systems.go@unreachable | github.com/treporting/connector/reporter/routers.unreachable | yes | 7cc15ea3 | - | - |
| reporter/routers/version.go@BuildLine | - | no | - | - | - |
| reporter/routers/version.go@GetVersion | github.com/treporting/connector/reporter/routers.GetVersion | yes | b32d123a | - | - |
| reporter/routers/version.go@stamped | - | no | - | - | - |
| svn/client/basicAuth.go@BasicAuth.Authorize | github.com/treporting/connector/svn/client.(*BasicAuth).Authorize | yes | 1c64fcc4 | - | - |
| svn/client/basicAuth.go@BasicAuth.Pass | github.com/treporting/connector/svn/client.(*BasicAuth).Pass | yes | c9156780 | - | - |
| svn/client/basicAuth.go@BasicAuth.Type | github.com/treporting/connector/svn/client.(*BasicAuth).Type | yes | 97cd1bc2 | - | - |
| svn/client/basicAuth.go@BasicAuth.User | github.com/treporting/connector/svn/client.(*BasicAuth).User | yes | d411b6fa | - | - |
| svn/client/client.go@NewSvnClient | github.com/treporting/connector/svn/client.NewSvnClient | yes | aaa10a30 | - | - |
| svn/client/client.go@NoAuth.Authorize | github.com/treporting/connector/svn/client.(*NoAuth).Authorize | yes | e8e7140d | - | - |
| svn/client/client.go@NoAuth.Pass | github.com/treporting/connector/svn/client.(*NoAuth).Pass | yes | c9156780 | - | - |
| svn/client/client.go@NoAuth.Type | github.com/treporting/connector/svn/client.(*NoAuth).Type | yes | 9b4d408d | - | - |
| svn/client/client.go@NoAuth.User | github.com/treporting/connector/svn/client.(*NoAuth).User | yes | d411b6fa | - | - |
| svn/client/client.go@SvnClient.GetFileAsStream | - | no | - | - | - |
| svn/client/client.go@SvnClient.GetInfo | - | no | - | - | - |
| svn/client/client.go@SvnClient.GetList | - | no | - | - | - |
| svn/client/client.go@SvnClient.GetListOfDepth | github.com/treporting/connector/svn/client.(*SvnClient).GetListOfDepth | yes | 6780df41 | - | - |
| svn/client/client.go@SvnClient.GetLogs | - | no | - | - | - |
| svn/client/client.go@SvnClient.GetProperties | - | no | - | - | - |
| svn/client/client.go@SvnClient.GetRevisions | github.com/treporting/connector/svn/client.(*SvnClient).GetRevisions | yes | 1f1dc5d0 | - | - |
| svn/client/client.go@SvnClient.GetStatus | github.com/treporting/connector/svn/client.(*SvnClient).GetStatus | yes | 4100813b | - | - |
| svn/client/client.go@SvnClient.GetYoungestRevision | github.com/treporting/connector/svn/client.(*SvnClient).GetYoungestRevision | yes | 49f7f2f8 | - | - |
| svn/client/client.go@SvnClient.Options | github.com/treporting/connector/svn/client.(*SvnClient).Options | yes | 894678eb | - | - |
| svn/client/client.go@SvnClient.SetHeader | - | no | - | - | - |
| svn/client/client.go@SvnClient.SetTimeout | - | no | - | - | - |
| svn/client/client.go@SvnClient.SetTransport | - | no | - | - | - |
| svn/client/client.go@SvnClient.authenticator | github.com/treporting/connector/svn/client.(*SvnClient).authenticator | yes | ca4819fb | - | - |
| svn/client/client.go@SvnClient.logReport | github.com/treporting/connector/svn/client.(*SvnClient).logReport | yes | 911607df | - | - |
| svn/client/client.go@SvnClient.useAuthenticator | github.com/treporting/connector/svn/client.(*SvnClient).useAuthenticator | yes | daf9b4b7 | - | - |
| svn/client/client.go@between | - | no | - | - | - |
| svn/client/client.go@newPathError | - | no | - | - | - |
| svn/client/client.go@newPathErrorErr | - | no | - | - | - |
| svn/client/definitios.go@getProps | - | no | - | - | - |
| svn/client/digestAuth.go@DigestAuth.Authorize | github.com/treporting/connector/svn/client.(*DigestAuth).Authorize | yes | eabe6529 | - | - |
| svn/client/digestAuth.go@DigestAuth.Pass | github.com/treporting/connector/svn/client.(*DigestAuth).Pass | yes | c9156780 | - | - |
| svn/client/digestAuth.go@DigestAuth.Type | github.com/treporting/connector/svn/client.(*DigestAuth).Type | yes | 5330a959 | - | - |
| svn/client/digestAuth.go@DigestAuth.User | github.com/treporting/connector/svn/client.(*DigestAuth).User | yes | d411b6fa | - | - |
| svn/client/digestAuth.go@digestParts | github.com/treporting/connector/svn/client.digestParts | yes | 908ab275 | - | - |
| svn/client/digestAuth.go@getCnonce | github.com/treporting/connector/svn/client.getCnonce | yes | f9fa9335 | - | - |
| svn/client/digestAuth.go@getDigestAuthorization | github.com/treporting/connector/svn/client.getDigestAuthorization | yes | be9fc95f | - | - |
| svn/client/digestAuth.go@getMD5 | github.com/treporting/connector/svn/client.getMD5 | yes | 4dbd3878 | - | - |
| svn/client/ntlmAuth.go@NtlmAuth.Authorize | github.com/treporting/connector/svn/client.(*NtlmAuth).Authorize | yes | eb1c4114 | - | - |
| svn/client/ntlmAuth.go@NtlmAuth.Pass | github.com/treporting/connector/svn/client.(*NtlmAuth).Pass | yes | c9156780 | - | - |
| svn/client/ntlmAuth.go@NtlmAuth.Type | github.com/treporting/connector/svn/client.(*NtlmAuth).Type | yes | 1c58eb67 | - | - |
| svn/client/ntlmAuth.go@NtlmAuth.User | github.com/treporting/connector/svn/client.(*NtlmAuth).User | yes | dce8b26d | - | - |
| svn/client/requests.go@SvnClient.command | github.com/treporting/connector/svn/client.(*SvnClient).command | yes | b2944adc | - | - |
| svn/client/requests.go@SvnClient.execCmdGetResponseAsByte | - | no | - | - | - |
| svn/client/requests.go@SvnClient.ntlmClient | - | no | - | - | - |
| svn/client/requests.go@SvnClient.propfind | - | no | - | - | - |
| svn/client/requests.go@SvnClient.refused | github.com/treporting/connector/svn/client.(*SvnClient).refused | yes | 07da7735 | - | - |
| svn/client/requests.go@SvnClient.req | github.com/treporting/connector/svn/client.(*SvnClient).req | yes | b5544e23 | - | - |
| svn/client/requests.go@SvnClient.statusError | github.com/treporting/connector/svn/client.(*SvnClient).statusError | yes | 89f70ac3 | - | - |
| svn/client/requests.go@SvnClient.urlOf | github.com/treporting/connector/svn/client.(*SvnClient).urlOf | yes | d1fd3fde | - | - |
| svn/client/utilities.go@FixSlash | - | no | - | - | - |
| svn/client/utilities.go@FixSlashes | - | no | - | - | - |
| svn/client/utilities.go@Join | - | no | - | - | - |
| svn/client/utilities.go@PathEscape | github.com/treporting/connector/svn/client.PathEscape | yes | 171dfbb8 | - | - |
| svn/client/utilities.go@ToStringRequestFormatted | github.com/treporting/connector/svn/client.ToStringRequestFormatted | yes | 4c2beb2b | - | - |
| svn/client/utilities.go@ToStringResponseFormatted | github.com/treporting/connector/svn/client.ToStringResponseFormatted | yes | 72aa1007 | - | - |
| svn/client/utilities.go@parseInt64 | - | no | - | - | - |
| svn/client/utilities.go@parseModified | - | no | - | - | - |
| svn/client/utilities.go@parseUint | - | no | - | - | - |
| svn/client/utilities.go@parseXML | - | no | - | - | - |

## encryptsystems

- Binary: encryptsystems (reporter/cmd/encryptsystems)
- Go go1.25.0, linux/amd64, commit 7646032

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| reporter/cmd/encryptsystems/main.go@main | main.main | yes | bb70d7a5 | - | - |
| reporter/model/definitions.go@Decrypt | github.com/treporting/connector/reporter/model.Decrypt | yes | 50def300 | - | - |
| reporter/model/definitions.go@Encrypt | github.com/treporting/connector/reporter/model.Encrypt | yes | c449db2a | - | - |
| reporter/model/definitions.go@GetSystem | - | no | - | - | - |
| reporter/model/definitions.go@LoadPgpPassword | github.com/treporting/connector/reporter/model.LoadPgpPassword | yes | 5291fc8c | - | - |
| reporter/model/definitions.go@SystemsReadFromFile | github.com/treporting/connector/reporter/model.SystemsReadFromFile | yes | d95658f8 | - | - |
| reporter/model/definitions.go@SystemsReadFromFileDecrypt | github.com/treporting/connector/reporter/model.SystemsReadFromFileDecrypt | yes | 6c747073 | - | - |
| reporter/model/definitions.go@SystemsWriteToFileEncrypted | github.com/treporting/connector/reporter/model.SystemsWriteToFileEncrypted | yes | 37020eb9 | - | - |
| reporter/model/definitions.go@lastUsedSystemID | - | no | - | - | - |
| reporter/model/sealed.go@Open | - | no | - | - | - |
| reporter/model/sealed.go@Seal | - | no | - | - | - |
| reporter/model/sealed.go@sealCipher | - | no | - | - | - |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
