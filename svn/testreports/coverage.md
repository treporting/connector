# Coverage report

Each function of the source code of the subsystem, per language: whether the tests call it and
how many of its statements they run, and the total. It is written by the tool objectcode
(TOOL_26) and not edited by hand.

## Build

- Label: P053.0
- Commit: 7646032
- Date: 2026-12-28

## Go

| Function | Called by tests | Statements |
|---|---|---|
| svn/client/basicAuth.go@BasicAuth.Authorize | yes | 2/2 |
| svn/client/basicAuth.go@BasicAuth.Pass | no | 0/1 |
| svn/client/basicAuth.go@BasicAuth.Type | yes | 1/1 |
| svn/client/basicAuth.go@BasicAuth.User | no | 0/1 |
| svn/client/client.go@NewSvnClient | yes | 5/8 |
| svn/client/client.go@NoAuth.Authorize | yes | 0/0 |
| svn/client/client.go@NoAuth.Pass | yes | 1/1 |
| svn/client/client.go@NoAuth.Type | yes | 1/1 |
| svn/client/client.go@NoAuth.User | yes | 1/1 |
| svn/client/client.go@SvnClient.GetFileAsStream | yes | 8/9 |
| svn/client/client.go@SvnClient.GetInfo | no | 0/41 |
| svn/client/client.go@SvnClient.GetList | yes | 1/1 |
| svn/client/client.go@SvnClient.GetListOfDepth | yes | 18/19 |
| svn/client/client.go@SvnClient.GetLogs | yes | 1/1 |
| svn/client/client.go@SvnClient.GetProperties | yes | 16/18 |
| svn/client/client.go@SvnClient.GetRevisions | yes | 8/9 |
| svn/client/client.go@SvnClient.GetStatus | yes | 48/51 |
| svn/client/client.go@SvnClient.GetYoungestRevision | yes | 12/15 |
| svn/client/client.go@SvnClient.Options | yes | 6/7 |
| svn/client/client.go@SvnClient.SetHeader | no | 0/1 |
| svn/client/client.go@SvnClient.SetTimeout | yes | 1/1 |
| svn/client/client.go@SvnClient.SetTransport | no | 0/1 |
| svn/client/client.go@SvnClient.authenticator | yes | 3/3 |
| svn/client/client.go@SvnClient.logReport | yes | 26/27 |
| svn/client/client.go@SvnClient.useAuthenticator | yes | 3/3 |
| svn/client/client.go@between | no | 0/10 |
| svn/client/client.go@newPathError | no | 0/1 |
| svn/client/client.go@newPathErrorErr | yes | 1/1 |
| svn/client/definitios.go@getProps | no | 0/4 |
| svn/client/digestAuth.go@DigestAuth.Authorize | yes | 9/9 |
| svn/client/digestAuth.go@DigestAuth.Pass | no | 0/1 |
| svn/client/digestAuth.go@DigestAuth.Type | yes | 1/1 |
| svn/client/digestAuth.go@DigestAuth.User | no | 0/1 |
| svn/client/digestAuth.go@digestParts | yes | 24/26 |
| svn/client/digestAuth.go@getCnonce | yes | 3/3 |
| svn/client/digestAuth.go@getDigestAuthorization | yes | 13/18 |
| svn/client/digestAuth.go@getMD5 | yes | 3/3 |
| svn/client/ntlmAuth.go@NtlmAuth.Authorize | yes | 1/1 |
| svn/client/ntlmAuth.go@NtlmAuth.Pass | no | 0/1 |
| svn/client/ntlmAuth.go@NtlmAuth.Type | yes | 1/1 |
| svn/client/ntlmAuth.go@NtlmAuth.User | yes | 2/3 |
| svn/client/requests.go@SvnClient.command | yes | 20/22 |
| svn/client/requests.go@SvnClient.execCmdGetResponseAsByte | yes | 15/18 |
| svn/client/requests.go@SvnClient.ntlmClient | yes | 3/4 |
| svn/client/requests.go@SvnClient.propfind | no | 0/19 |
| svn/client/requests.go@SvnClient.refused | yes | 3/3 |
| svn/client/requests.go@SvnClient.req | yes | 49/57 |
| svn/client/requests.go@SvnClient.statusError | yes | 7/7 |
| svn/client/requests.go@SvnClient.urlOf | yes | 1/1 |
| svn/client/utilities.go@FixSlash | yes | 3/3 |
| svn/client/utilities.go@FixSlashes | yes | 3/3 |
| svn/client/utilities.go@Join | yes | 1/1 |
| svn/client/utilities.go@PathEscape | yes | 4/4 |
| svn/client/utilities.go@ToStringRequestFormatted | no | 0/20 |
| svn/client/utilities.go@ToStringResponseFormatted | no | 0/18 |
| svn/client/utilities.go@parseInt64 | no | 0/3 |
| svn/client/utilities.go@parseModified | no | 0/3 |
| svn/client/utilities.go@parseUint | no | 0/3 |
| svn/client/utilities.go@parseXML | no | 0/8 |
| svn/svn.go@New | yes | 5/6 |
| svn/svn.go@SVN.At | yes | 13/17 |
| svn/svn.go@SVN.Content | yes | 3/4 |
| svn/svn.go@SVN.Labels | yes | 15/18 |
| svn/svn.go@SVN.Name | yes | 1/1 |
| svn/svn.go@SVN.Revision | yes | 1/1 |
| svn/svn.go@SVN.Walk | yes | 12/15 |
| svn/svn.go@SVN.repository | yes | 16/18 |
| svn/svn.go@at | yes | 1/1 |
| svn/svn.go@belowURL | yes | 5/6 |
| Total | 51/69 | 401/591 |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | objectcode c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | objectcode c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | objectcode c0f21d6 |
