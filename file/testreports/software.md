# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P053.1
- Commit: e60ec75
- Date: 2026-12-28
- Operating system: linux/amd64
- Runner: GitHub Actions 1000021495
- Go go1.25.0

## Original data

| File | Made by | Stored At |
|---|---|---|
| root-integration.xml | `gotestsum --junitfile root-integration.xml -- -race -timeout 90m -tags integration -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-integration.out ./...` | - |
| root-unit.xml | `gotestsum --junitfile root-unit.xml -- -race -timeout 90m -tags unit -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-unit.out ./...` | - |
| viewer-vitest.xml | `cd viewer && npm test -- --reporter=default --reporter=junit --outputFile.junit=viewer-vitest.xml --coverage --coverage.reporter=json --coverage.reportsDirectory=/home/runner/work/_temp/coverage/viewer` | - |

## Test specification

| Requirement | Test case | Text | Status |
|---|---|---|---|
| SR_1@1.1.1 | TC_1@1.1.1 | below the url two folders, 1.2.3 changed last a day after 1.2.4, and a file beside them: the two folders, 1.2.4 before 1.2.3, and not the file | approved |
| SR_2@1.1.1 | TC_2@1.1.1 | a folder named that the file system does not hold below the url: an error naming its path | approved |
| SR_2@1.1.1 | TC_3@1.1.1 | a file named as the folder of a library: an error saying the url holds no folder of that name | approved |
| SR_2@1.1.1 | TC_4@1.1.1 | a folder named above the url, ../other: an error saying it is not below the url | approved |
| SR_3@1.1.1 | TC_5@1.1.1 | a folder held below the url, named with a revision: an error saying a file system keeps no revisions | approved |
| SR_4@1.1.1 | TC_6@1.1.1 | a library at the folder 1.2.3, holding a file and a folder with a file in it, beside a file and another folder below the url: the two files of 1.2.3, each with its path below 1.2.3, and no file outside it | approved |
| SR_5@1.1.1 | TC_7@1.1.1 | a file of a library last changed on 2026-12-01 at 08:00 UTC: its revision is 2026-12-01T08:00:00Z | approved |
| SR_6@1.1.1 | TC_8@1.1.1 | a file whose content ends with a carriage return and a line feed: its content byte for byte, the carriage return kept | approved |
| SR_7@1.1.1 | TC_9@1.1.1 | a folder of a library read in full, its folders listed, every file walked, its content and its revision read: every file and folder below the url unchanged afterwards, its content and the date of its last change the same, and none added | approved |
| SR_8@1.1.1 | TC_10@1.1.1 | an access with no user, no password and no token, and a folder the process may read: the folders and the files of the library are read | approved |
| SR_8@1.1.1 | TC_11@1.1.1 | an access with no user, no password and no token, and a file the process may not read: an error naming the file, and no access asked for | approved |
| SR_10@1.1.1 | TC_12@1.1.1 | a file named by its path below the folder of a library: its content | approved |
| SR_10@1.1.1 | TC_13@1.1.1 | a path below the folder of a library that names no file: an error naming the path | approved |
| SR_11@1.1.1 | TC_14@1.1.1 | a library named at the folder 1.2.3 below the url, last changed on 2026-12-05: the library names the folder 1.2.3 with the date 2026-12-05 | approved |
| SR_12@1.1.1 | TC_15@1.1.1 | the file url file:///data/motor/: the folder /data/motor | approved |
| SR_12@1.1.1 | TC_16@1.1.1 | the file url file://localhost/data/motor: the folder /data/motor | approved |
| SR_12@1.1.1 | TC_17@1.1.1 | the file url file:///C:/data/motor: the folder C:/data/motor | approved |
| SR_12@1.1.1 | TC_18@1.1.1 | the file url file://server/share/motor on Windows: the share \\server\share\motor | approved |
| SR_12@1.1.1 | TC_19@1.1.1 | the file url file://server/share/motor on a system other than Windows, which mounts a share at a folder: the url is refused | approved |
| SR_12@1.1.1 | TC_20@1.1.1 | an address that is no file url, https://example.com/data or /data/motor: the address is refused | approved |
| SR_12@1.1.1 | TC_21@1.1.1 | the file url file:/// that names no folder: the url is refused | approved |
| SR_12@1.1.1 | TC_22@1.1.1 | the file url of a folder that is not there: the url is refused | approved |
| SR_4@1.1.1 | TC_23@1.1.1 | a library whose folder holds a file and a link to a folder outside it with a file in it: the file of the library alone, and nothing below the link | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_4@1.1.1 | TC_6@1.1.1 | Test_At_TheFolderNamed | file/file_test.go |
| SR_5@1.1.1 | TC_7@1.1.1 | Test_At_TheFolderNamed | file/file_test.go |
| SR_6@1.1.1 | TC_8@1.1.1 | Test_At_TheFolderNamed | file/file_test.go |
| SR_11@1.1.1 | TC_14@1.1.1 | Test_At_TheFolderNamed | file/file_test.go |
| SR_2@1.1.1 | TC_2@1.1.1 | Test_At_AFolderNotHeldOrARevision | file/file_test.go |
| SR_2@1.1.1 | TC_3@1.1.1 | Test_At_AFolderNotHeldOrARevision | file/file_test.go |
| SR_2@1.1.1 | TC_4@1.1.1 | Test_At_AFolderNotHeldOrARevision | file/file_test.go |
| SR_3@1.1.1 | TC_5@1.1.1 | Test_At_AFolderNotHeldOrARevision | file/file_test.go |
| SR_1@1.1.1 | TC_1@1.1.1 | Test_Labels_TheFoldersBelowTheUrl | file/file_test.go |
| SR_12@1.1.1 | TC_15@1.1.1 | Test_RootOf_AFileUrl | file/file_test.go |
| SR_12@1.1.1 | TC_16@1.1.1 | Test_RootOf_AFileUrl | file/file_test.go |
| SR_12@1.1.1 | TC_17@1.1.1 | Test_RootOf_AFileUrl | file/file_test.go |
| SR_12@1.1.1 | TC_18@1.1.1 | Test_RootOf_AFileUrl | file/file_test.go |
| SR_12@1.1.1 | TC_19@1.1.1 | Test_RootOf_AFileUrl | file/file_test.go |
| SR_12@1.1.1 | TC_20@1.1.1 | Test_RootOf_AFileUrl | file/file_test.go |
| SR_12@1.1.1 | TC_21@1.1.1 | Test_RootOf_AFileUrl | file/file_test.go |
| SR_12@1.1.1 | TC_22@1.1.1 | Test_RootOf_AFileUrl | file/file_test.go |
| SR_7@1.1.1 | TC_9@1.1.1 | Test_Read_ChangesNothing | file/file_test.go |
| SR_8@1.1.1 | TC_10@1.1.1 | Test_NoAccess_ReadsWhatTheProcessMay | file/file_test.go |
| SR_8@1.1.1 | TC_11@1.1.1 | Test_NoAccess_AFileTheProcessMayNotRead | file/file_test.go |
| SR_10@1.1.1 | TC_12@1.1.1 | Test_Content_AFileByItsPath | file/file_test.go |
| SR_10@1.1.1 | TC_13@1.1.1 | Test_Content_AFileByItsPath | file/file_test.go |
| SR_4@1.1.1 | TC_23@1.1.1 | Test_Walk_FollowsNoLink | file/file_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_4@1.1.1 | TC_6@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_5@1.1.1 | TC_7@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_6@1.1.1 | TC_8@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_11@1.1.1 | TC_14@1.1.1 | Test_At_TheFolderNamed | passed |
| SR_2@1.1.1 | TC_2@1.1.1 | Test_At_AFolderNotHeldOrARevision | passed |
| SR_2@1.1.1 | TC_3@1.1.1 | Test_At_AFolderNotHeldOrARevision | passed |
| SR_2@1.1.1 | TC_4@1.1.1 | Test_At_AFolderNotHeldOrARevision | passed |
| SR_3@1.1.1 | TC_5@1.1.1 | Test_At_AFolderNotHeldOrARevision | passed |
| SR_1@1.1.1 | TC_1@1.1.1 | Test_Labels_TheFoldersBelowTheUrl | passed |
| SR_12@1.1.1 | TC_15@1.1.1 | Test_RootOf_AFileUrl | passed |
| SR_12@1.1.1 | TC_16@1.1.1 | Test_RootOf_AFileUrl | passed |
| SR_12@1.1.1 | TC_17@1.1.1 | Test_RootOf_AFileUrl | passed |
| SR_12@1.1.1 | TC_18@1.1.1 | Test_RootOf_AFileUrl | passed |
| SR_12@1.1.1 | TC_19@1.1.1 | Test_RootOf_AFileUrl | passed |
| SR_12@1.1.1 | TC_20@1.1.1 | Test_RootOf_AFileUrl | passed |
| SR_12@1.1.1 | TC_21@1.1.1 | Test_RootOf_AFileUrl | passed |
| SR_12@1.1.1 | TC_22@1.1.1 | Test_RootOf_AFileUrl | passed |
| SR_7@1.1.1 | TC_9@1.1.1 | Test_Read_ChangesNothing | passed |
| SR_8@1.1.1 | TC_10@1.1.1 | Test_NoAccess_ReadsWhatTheProcessMay | passed |
| SR_8@1.1.1 | TC_11@1.1.1 | Test_NoAccess_AFileTheProcessMayNotRead | passed |
| SR_10@1.1.1 | TC_12@1.1.1 | Test_Content_AFileByItsPath | passed |
| SR_10@1.1.1 | TC_13@1.1.1 | Test_Content_AFileByItsPath | passed |
| SR_4@1.1.1 | TC_23@1.1.1 | Test_Walk_FollowsNoLink | passed |

## Deviations

`<empty>`

## Open

`<empty>`

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | testreport c8e2941 |
| 2.1.1 | 2026-12-24 | P0521.0 | #137 | testreport c0f21d6 |
| 3.1.1 | 2026-12-28 | P053.0 | #152 | testreport c0f21d6 |
| 4.1.1 | 2026-12-28 | P053.1 | #167 | testreport c0f21d6 |
