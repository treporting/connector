# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P053.1
- Commit: e60ec75
- Date: 2026-12-28

## JavaScript

| Function | Called by tests | Statements |
|---|---|---|
| viewer/src/app-connector-settings.js@App.componentDidMount | yes | 0/0 |
| viewer/src/app-connector-settings.js@App.constructor | yes | 17/17 |
| viewer/src/app-connector-settings.js@App.handleSelectNavItem | yes | 8/8 |
| viewer/src/app-connector-settings.js@App.onBackConnect | no | 0/2 |
| viewer/src/app-connector-settings.js@App.onBackCredentials | no | 0/3 |
| viewer/src/app-connector-settings.js@App.onBackDetails | no | 0/1 |
| viewer/src/app-connector-settings.js@App.onContextMenuChange | yes | 5/6 |
| viewer/src/app-connector-settings.js@App.onContextMenuDelete | yes | 1/1 |
| viewer/src/app-connector-settings.js@App.onDoneConnect | yes | 1/1 |
| viewer/src/app-connector-settings.js@App.onFinishConnect | no | 0/2 |
| viewer/src/app-connector-settings.js@App.onNextCredentials | yes | 4/4 |
| viewer/src/app-connector-settings.js@App.onNextDetails | yes | 3/3 |
| viewer/src/app-connector-settings.js@App.onNextSystem | yes | 3/3 |
| viewer/src/app-connector-settings.js@App.render | yes | 5/5 |
| viewer/src/app-connector-settings.js@fetchSystems | yes | 4/4 |
| viewer/src/app-connector-settings.js@onUnlock | yes | 7/9 |
| viewer/src/app-connector-settings.js@sendAddSystem | yes | 10/10 |
| viewer/src/app-connector-settings.js@sendConnect | yes | 10/11 |
| viewer/src/app-connector-settings.js@sendDeleteSystem | yes | 8/9 |
| viewer/src/app-connector-settings.js@sendGetSystems | yes | 5/6 |
| viewer/src/components/BuildMark.js@BuildMark | yes | 10/11 |
| viewer/src/components/BuildMark.js@TraceGlyph | yes | 1/1 |
| viewer/src/components/CardConnectCredentials.js@CardConnectCredentials.componentWillMount | yes | 1/1 |
| viewer/src/components/CardConnectCredentials.js@CardConnectCredentials.constructor | yes | 7/7 |
| viewer/src/components/CardConnectCredentials.js@CardConnectCredentials.onBackCredentials | no | 0/1 |
| viewer/src/components/CardConnectCredentials.js@CardConnectCredentials.onChangeEmail | yes | 4/4 |
| viewer/src/components/CardConnectCredentials.js@CardConnectCredentials.onChangePassword | yes | 4/4 |
| viewer/src/components/CardConnectCredentials.js@CardConnectCredentials.onChangeUsername | yes | 4/4 |
| viewer/src/components/CardConnectCredentials.js@CardConnectCredentials.onNextCredentials | yes | 1/1 |
| viewer/src/components/CardConnectCredentials.js@CardConnectCredentials.render | yes | 1/1 |
| viewer/src/components/CardConnectDetails.js@CardConnectDetails | yes | 6/8 |
| viewer/src/components/CardConnectStatus.js@CardConnectStatus.componentWillMount | yes | 1/1 |
| viewer/src/components/CardConnectStatus.js@CardConnectStatus.constructor | yes | 4/4 |
| viewer/src/components/CardConnectStatus.js@CardConnectStatus.onBackConnect | no | 0/2 |
| viewer/src/components/CardConnectStatus.js@CardConnectStatus.onDoneConnect | yes | 2/2 |
| viewer/src/components/CardConnectStatus.js@CardConnectStatus.render | yes | 1/1 |
| viewer/src/components/CardConnectSystem.js@CardConnectSystem.componentWillMount | yes | 1/1 |
| viewer/src/components/CardConnectSystem.js@CardConnectSystem.constructor | yes | 6/6 |
| viewer/src/components/CardConnectSystem.js@CardConnectSystem.onChangeSystem | yes | 5/5 |
| viewer/src/components/CardConnectSystem.js@CardConnectSystem.onChangeUrlBase | yes | 4/4 |
| viewer/src/components/CardConnectSystem.js@CardConnectSystem.onChangeUrlRoot | yes | 4/4 |
| viewer/src/components/CardConnectSystem.js@CardConnectSystem.onNextSystem | yes | 1/1 |
| viewer/src/components/CardConnectSystem.js@CardConnectSystem.render | yes | 1/1 |
| viewer/src/components/FilteredGrid.js@FilterHeader | yes | 2/4 |
| viewer/src/components/FilteredGrid.js@FilteredGrid | yes | 14/14 |
| viewer/src/components/FilteredGrid.js@matchesFilters | yes | 5/5 |
| viewer/src/components/FilteredGrid.js@textOf | yes | 5/5 |
| viewer/src/components/Frame.js@Frame | yes | 43/62 |
| viewer/src/components/LimitNote.js@LimitNote | yes | 3/3 |
| viewer/src/components/Rail.js@Rail | yes | 3/3 |
| viewer/src/components/StatusBar.js@Entry | no | 0/2 |
| viewer/src/components/StatusBar.js@Process | no | 0/5 |
| viewer/src/components/StatusBar.js@StatusBar | yes | 3/5 |
| viewer/src/components/TableBitbucketBranches.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableBitbucketBranches.js@TableBitbucketBranches | yes | 2/2 |
| viewer/src/components/TableBitbucketBranches.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableBitbucketChanges.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableBitbucketChanges.js@TableBitbucketChanges | yes | 2/2 |
| viewer/src/components/TableBitbucketChanges.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableBitbucketCommits.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableBitbucketCommits.js@TableBitbucketCommits | yes | 2/2 |
| viewer/src/components/TableBitbucketCommits.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableBitbucketProjects.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableBitbucketProjects.js@TableBitbucketProjects | yes | 2/2 |
| viewer/src/components/TableBitbucketProjects.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableBitbucketRepositories.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableBitbucketRepositories.js@TableBitbucketRepositories | yes | 2/2 |
| viewer/src/components/TableBitbucketRepositories.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableBitbucketTags.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableBitbucketTags.js@TableBitbucketTags | yes | 2/2 |
| viewer/src/components/TableBitbucketTags.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableConfluencePages.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableConfluencePages.js@TableConfluencePages | yes | 2/2 |
| viewer/src/components/TableConfluencePages.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableConfluenceSpaces.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableConfluenceSpaces.js@TableConfluenceSpaces | yes | 2/2 |
| viewer/src/components/TableConfluenceSpaces.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableGithubBranches.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableGithubBranches.js@TableGithubBranches | yes | 2/2 |
| viewer/src/components/TableGithubBranches.js@renderCell | yes | 1/1 |
| viewer/src/components/TableGithubBranches.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableGithubFiles.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableGithubFiles.js@TableGithubFiles | yes | 2/2 |
| viewer/src/components/TableGithubFiles.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableGithubOrganizations.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableGithubOrganizations.js@TableGithubOrganizations | yes | 2/2 |
| viewer/src/components/TableGithubOrganizations.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableGithubRepositories.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableGithubRepositories.js@TableGithubRepositories | yes | 2/2 |
| viewer/src/components/TableGithubRepositories.js@renderCell | yes | 1/1 |
| viewer/src/components/TableGithubRepositories.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableGithubTags.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableGithubTags.js@TableGithubTags | yes | 2/2 |
| viewer/src/components/TableGithubTags.js@renderCell | yes | 1/1 |
| viewer/src/components/TableGithubTags.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableJfrogItems.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableJfrogItems.js@TableJfrogItems | yes | 2/2 |
| viewer/src/components/TableJfrogItems.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableJfrogRepositories.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableJfrogRepositories.js@TableJfrogRepositories | yes | 2/2 |
| viewer/src/components/TableJfrogRepositories.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableJiraProjects.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableJiraProjects.js@TableJiraProjects | yes | 2/2 |
| viewer/src/components/TableJiraProjects.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableJiraVersions.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableJiraVersions.js@TableJiraVersions | yes | 2/2 |
| viewer/src/components/TableJiraVersions.js@rowKeyGetter | yes | 1/1 |
| viewer/src/components/TableSvnEntries.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableSvnEntries.js@TableSvnEntries | yes | 2/2 |
| viewer/src/components/TableSvnRevisions.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableSvnRevisions.js@TableSvnRevisions | yes | 4/4 |
| viewer/src/components/TableSvnRevisions.js@changedPaths | yes | 4/4 |
| viewer/src/components/TableSystems.js@EmptyRowsRenderer | no | 0/1 |
| viewer/src/components/TableSystems.js@TableSystems | yes | 12/30 |
| viewer/src/components/TableSystems.js@handleContextMenu | yes | 1/1 |
| viewer/src/components/TableSystems.js@rowKeyGetter | yes | 1/1 |
| viewer/src/sealed.js@fromBase64 | yes | 2/2 |
| viewer/src/sealed.js@keyOf | yes | 2/2 |
| viewer/src/sealed.js@open | yes | 4/4 |
| viewer/src/sealed.js@seal | yes | 5/5 |
| viewer/src/sealed.js@toBase64 | yes | 4/4 |
| viewer/src/urls.js@apiBase | yes | 2/3 |
| viewer/src/urls.js@systemUrl | no | 0/1 |
| viewer/src/urls.js@versionUrl | yes | 1/1 |
| viewer/src/version.js@versionOf | yes | 2/2 |
| Total | 96/125 | 338/428 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | objectcode c0f21d6 |
