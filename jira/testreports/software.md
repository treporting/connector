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
| SR_1@1.1.1 | TC_1@1.1.1 | the url of a site of Jira Cloud, https://motor.atlassian.net, also in capitals or with a closing slash: the REST API 3 is spoken, at the url without the closing slash | approved |
| SR_1@1.1.1 | TC_2@1.1.1 | the url of a Jira Data Center at a host of its own, also below a path, and one whose host only begins with atlassian.net: the REST API 2 is spoken, at the url without the closing slash | approved |
| SR_1@1.1.1 | TC_3@1.1.1 | an access with a user and a token: every request carries them as a basic login | approved |
| SR_1@1.1.1 | TC_4@1.1.1 | an access with a token and no user: every request carries the token as a bearer | approved |
| SR_1@1.1.1 | TC_5@1.1.1 | an access with neither a user nor a token: no request carries a login | approved |
| SR_2@1.1.1 | TC_6@1.1.1 | the projects read with each of the three kinds of access: every request the system receives is a GET | approved |
| SR_3@1.1.1 | TC_7@1.1.1 | a request the system answers with 403 and an answer of 250 characters, the first 150 of them of two bytes each: an error with the method, the url, the status and the first 200 characters of the answer, followed by two dots | approved |
| SR_3@1.1.1 | TC_8@1.1.1 | a system that cannot be reached: an error with its url and what the network said | approved |
| SR_4@2.1.1 | TC_9@1.1.1 | a request answered with 401 once and then with the answer: it is asked twice, one second apart, and the answer is handed | approved |
| SR_4@2.1.1 | TC_10@1.1.1 | a request answered with 503, then with 500, and then with the answer: it is asked three times, waiting one second and then two, and the answer is handed | approved |
| SR_4@2.1.1 | TC_11@1.1.1 | a request answered with 502 three times: it is asked three times in all, waiting one second and then two, and the 502 is said as an error | approved |
| SR_4@2.1.1 | TC_12@1.1.1 | a request answered with 403: it is asked once, without a wait, and the 403 is said as an error | approved |
| SR_6@1.1.1 | TC_13@1.1.1 | a system whose certificate is not trusted, and an access that does not ask to skip the check: an error, and no projects | approved |
| SR_6@1.1.1 | TC_14@1.1.1 | a system whose certificate is not trusted, and an access that asks to skip the check: its projects | approved |
| SR_7@1.1.1 | TC_15@1.1.1 | a Jira Data Center whose server info names the version 9.12.2, asked twice: both times server=9.12.2, rest-api=2 | approved |
| SR_7@1.1.1 | TC_16@1.1.1 | a site of Jira Cloud whose server info names the version 1001.0.0-SNAPSHOT, asked twice: both times server=1001.0.0-SNAPSHOT, rest-api=3 | approved |
| SR_7@1.1.1 | TC_17@1.1.1 | a Jira Data Center that answers no server info and whose manifest names the version 8.20.1, asked twice: both times server=8.20.1, rest-api=2 | approved |
| SR_7@1.1.1 | TC_18@1.1.1 | a server that answers neither a server info nor a manifest: an error, and no versions | approved |
| SR_8@1.1.1 | TC_19@1.1.1 | a project of four versions on two pages, two of them released with a release date, answered newest first, and two without one: all four, each with its id, its name, its release date and whether it is released, the two with a date oldest first and those without one after them | approved |
| SR_8@1.1.1 | TC_20@1.1.1 | a project of the versions 2.0 released on 2026-11-02 and 1.0 on 2026-10-01, answered in that order: the libraries 1.0 and then 2.0, each with the id and the release date of its version | approved |
| SR_9@1.1.1 | TC_21@1.1.1 | a run naming a version of the project by its name, 1.0: that version, with its id and its release date | approved |
| SR_9@1.1.1 | TC_22@1.1.1 | a run naming a version of the project by its id: that version, with its name and its release date | approved |
| SR_9@1.1.1 | TC_23@1.1.1 | a run naming a value that is the id of one version of the project and the name of another: the version of that id | approved |
| SR_10@1.1.1 | TC_24@1.1.1 | a run naming a version the project does not hold: an error with the project and the version named | approved |
| SR_10@1.1.1 | TC_25@1.1.1 | a run naming a version of a project Jira does not hold: an error with the project, said as not held | approved |
| SR_10@1.1.1 | TC_26@1.1.1 | a project Jira does not hold, asked for alone: an error with the project | approved |
| SR_10@1.1.1 | TC_27@1.1.1 | a project Jira holds, asked for alone: the project with its name, and no error | approved |
| SR_11@1.1.1 | TC_28@1.1.1 | a version whose name holds a space and quotes, Release 2 "final", with one issue fixed in it: that issue, with its key and the date of its last change | approved |
| SR_12@1.1.1 | TC_29@1.1.1 | a Jira Data Center answering the projects the access sees in one answer: every project, with its id and its key | approved |
| SR_12@1.1.1 | TC_30@1.1.1 | a site of Jira Cloud answering the projects the access sees on two pages: every project of both pages, with its id and its key | approved |
| SR_13@1.1.1 | TC_31@1.1.1 | a Jira Data Center answering the issues of a project on two pages, paged by their start: every issue, with its key, its type and its summary | approved |
| SR_13@1.1.1 | TC_32@1.1.1 | a site of Jira Cloud answering the issues of a project on two pages, paged by a token: every issue, with its key, its type and its summary | approved |
| SR_15@1.1.1 | TC_33@1.1.1 | an issue of a Jira Data Center with two changes, held with the issue: each change with its author, its date and the field it changed, from what to what | approved |
| SR_15@1.1.1 | TC_34@1.1.1 | an issue of Jira Cloud with two changes on two pages: each change of both pages with its author, its date and the field it changed, from what to what | approved |
| SR_18@1.1.1 | TC_35@1.1.1 | a project of a Jira Data Center with a component that has an assignee and an archived one without: each with its id, its name, its description, whether it is archived, and the assignee of the first | approved |
| SR_18@1.1.1 | TC_36@1.1.1 | a project of Jira Cloud, which names no archived, with a component that has an assignee and one without: each with its id, its name and its description, as not archived, and the assignee of the first | approved |
| SR_19@1.1.1 | TC_37@1.1.1 | a request answered twice with 429 asking to wait 3 seconds, and then with the answer: it is asked three times, waiting 3 seconds each time, and the answer is handed | approved |
| SR_19@1.1.1 | TC_38@1.1.1 | a request answered three times with 429 asking no time, and then with the answer: it is asked four times, waiting 1, 2 and 4 seconds, and the answer is handed | approved |
| SR_19@1.1.1 | TC_39@1.1.1 | a request answered with 429 asking to wait 3 seconds, then with 429 asking no time, and then with the answer: it waits 3 seconds and then 6, and the answer is handed | approved |
| SR_19@1.1.1 | TC_40@1.1.1 | a request answered five times with 429 asking no time: it is asked again four times, waiting 1, 2, 4 and 8 seconds, and the 429 is said as an error | approved |
| SR_19@1.1.1 | TC_41@1.1.1 | a wait of 10 seconds, a thousand times: each time the share at random lies between none and 2 seconds, and not every time is it none | approved |
| SR_19@1.1.1 | TC_42@1.1.1 | a request answered with 429 asking to wait 60 seconds, where the request must end within 10: it is not asked again and not waited for, and the 429 is said as an error at once | approved |
| SR_20@1.1.1 | TC_43@1.1.1 | an answer saying no request is left and asking to wait 7 seconds: the next request waits 7 seconds | approved |
| SR_20@1.1.1 | TC_44@1.1.1 | an answer saying no request is left until a reset in an hour: the next request waits until the reset, about an hour | approved |
| SR_20@1.1.1 | TC_45@1.1.1 | an answer saying no request is left and asking to wait no time: the next request does not wait | approved |
| SR_20@1.1.1 | TC_46@1.1.1 | an answer saying one request is left and asking to wait 7 seconds: the next request does not wait | approved |
| SR_21@1.2.1 | TC_47@1.1.1 | a search for the 650 issues of a project on a Jira Data Center, seven pages of 100: the first page is asked alone, the other six after it at most four at once, and every issue is handed in its order | approved |
| SR_21@1.2.1 | TC_48@1.1.1 | a search for the 650 issues of a version on a Jira Data Center, seven pages of 100: the first page is asked alone, the other six after it at most four at once, and every issue is handed in its order | approved |
| SR_22@1.1.1 | TC_49@1.1.1 | a run naming no version of a project of two issues: both issues, each with its key as its path and the date of its last change as its revision | approved |
| SR_22@1.1.1 | TC_50@1.1.1 | a run naming a version of a project of two issues, one of them fixed in it: only that issue, with its key as its path and the date of its last change as its revision | approved |
| SR_22@1.1.1 | TC_51@1.1.1 | an issue not handed as a file of the library: it has no revision, an error | approved |
| SR_22@1.1.1 | TC_52@1.1.1 | an issue of a Jira Data Center with a field the customer made: the issue byte for byte as Jira answers it with every field, that field among them, unmapped | approved |
| SR_22@1.1.1 | TC_53@1.1.1 | an issue of Jira Cloud with a field the customer made: the issue byte for byte as Jira answers it with every field, that field among them, unmapped | approved |
| SR_23@1.1.1 | TC_54@1.1.1 | a subtask with an outward and an inward issue link: the issue with each link, its type, its direction and the key of the issue it points to, and with the key of its parent | approved |
| SR_24@1.1.1 | TC_55@1.1.1 | the url https://example.atlassian.net/projects/MOT of a site of Jira Cloud: the site, the project MOT, and Jira Cloud | approved |
| SR_24@1.1.1 | TC_56@1.1.1 | the url https://issues.example.com/jira/projects/MOT/issues of a Jira Data Center below a path of its own: https://issues.example.com/jira, the project MOT, and a Data Center | approved |
| SR_24@1.1.1 | TC_57@1.1.1 | a url that names no project, without /projects/, with /projects/ and no key, or without a scheme: an error saying it names no project | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_1@1.1.1 | TC_1@1.1.1 | Test_TheUrlNamesTheAPI | jira/client/client_test.go |
| SR_1@1.1.1 | TC_2@1.1.1 | Test_TheUrlNamesTheAPI | jira/client/client_test.go |
| SR_1@1.1.1 | TC_3@1.1.1 | Test_GetWithTheLogin | jira/client/client_test.go |
| SR_1@1.1.1 | TC_4@1.1.1 | Test_GetWithTheLogin | jira/client/client_test.go |
| SR_1@1.1.1 | TC_5@1.1.1 | Test_GetWithTheLogin | jira/client/client_test.go |
| SR_2@1.1.1 | TC_6@1.1.1 | Test_GetWithTheLogin | jira/client/client_test.go |
| SR_6@1.1.1 | TC_13@1.1.1 | Test_TheCertificateIsChecked | jira/client/client_test.go |
| SR_6@1.1.1 | TC_14@1.1.1 | Test_TheCertificateIsChecked | jira/client/client_test.go |
| SR_7@1.1.1 | TC_15@1.1.1 | Test_GetServerInfo_TheVersions | jira/client/client_test.go |
| SR_7@1.1.1 | TC_16@1.1.1 | Test_GetServerInfo_TheVersions | jira/client/client_test.go |
| SR_7@1.1.1 | TC_17@1.1.1 | Test_GetServerInfo_TheVersions | jira/client/client_test.go |
| SR_7@1.1.1 | TC_18@1.1.1 | Test_GetServerInfo_TheVersions | jira/client/client_test.go |
| SR_12@1.1.1 | TC_29@1.1.1 | Test_TheProjects | jira/client/client_test.go |
| SR_12@1.1.1 | TC_30@1.1.1 | Test_TheProjects | jira/client/client_test.go |
| SR_8@1.1.1 | TC_19@1.1.1 | Test_TheVersionsOldestFirst | jira/client/client_test.go |
| SR_13@1.1.1 | TC_31@1.1.1 | Test_TheIssuesOfAProject | jira/client/client_test.go |
| SR_13@1.1.1 | TC_32@1.1.1 | Test_TheIssuesOfAProject | jira/client/client_test.go |
| SR_11@1.1.1 | TC_28@1.1.1 | Test_TheIssuesOfAVersion | jira/client/client_test.go |
| SR_15@1.1.1 | TC_33@1.1.1 | Test_TheChangesOfAnIssue | jira/client/client_test.go |
| SR_15@1.1.1 | TC_34@1.1.1 | Test_TheChangesOfAnIssue | jira/client/client_test.go |
| SR_21@1.2.1 | TC_47@1.1.1 | Test_TheIssuesInParallel | jira/client/client_test.go |
| SR_21@1.2.1 | TC_48@1.1.1 | Test_TheIssuesInParallel | jira/client/client_test.go |
| SR_3@1.1.1 | TC_7@1.1.1 | Test_AnErrorIsSaid | jira/client/client_test.go |
| SR_3@1.1.1 | TC_8@1.1.1 | Test_AnErrorIsSaid | jira/client/client_test.go |
| SR_4@2.1.1 | TC_9@1.1.1 | Test_A401Or5xxIsAskedAgain | jira/client/client_test.go |
| SR_4@2.1.1 | TC_10@1.1.1 | Test_A401Or5xxIsAskedAgain | jira/client/client_test.go |
| SR_4@2.1.1 | TC_11@1.1.1 | Test_A401Or5xxIsAskedAgain | jira/client/client_test.go |
| SR_4@2.1.1 | TC_12@1.1.1 | Test_A401Or5xxIsAskedAgain | jira/client/client_test.go |
| SR_19@1.1.1 | TC_37@1.1.1 | Test_A429IsAskedAgain | jira/client/client_test.go |
| SR_19@1.1.1 | TC_38@1.1.1 | Test_A429IsAskedAgain | jira/client/client_test.go |
| SR_19@1.1.1 | TC_39@1.1.1 | Test_A429IsAskedAgain | jira/client/client_test.go |
| SR_19@1.1.1 | TC_40@1.1.1 | Test_A429IsAskedAgain | jira/client/client_test.go |
| SR_19@1.1.1 | TC_41@1.1.1 | Test_AWaitUpToAFifthLonger | jira/client/client_test.go |
| SR_19@1.1.1 | TC_42@1.1.1 | Test_NoWaitPastTheDeadline | jira/client/client_test.go |
| SR_20@1.1.1 | TC_43@1.1.1 | Test_NoRequestLeft | jira/client/client_test.go |
| SR_20@1.1.1 | TC_44@1.1.1 | Test_NoRequestLeft | jira/client/client_test.go |
| SR_20@1.1.1 | TC_45@1.1.1 | Test_NoRequestLeft | jira/client/client_test.go |
| SR_20@1.1.1 | TC_46@1.1.1 | Test_NoRequestLeft | jira/client/client_test.go |
| SR_18@1.1.1 | TC_35@1.1.1 | Test_TheComponentsOfAProject | jira/client/client_test.go |
| SR_18@1.1.1 | TC_36@1.1.1 | Test_TheComponentsOfAProject | jira/client/client_test.go |
| SR_24@1.1.1 | TC_55@1.1.1 | Test_TheProjectFromTheUrl | jira/client/client_test.go |
| SR_24@1.1.1 | TC_56@1.1.1 | Test_TheProjectFromTheUrl | jira/client/client_test.go |
| SR_24@1.1.1 | TC_57@1.1.1 | Test_TheProjectFromTheUrl | jira/client/client_test.go |
| SR_9@1.1.1 | TC_21@1.1.1 | Test_TheVersionNamed | jira/client/client_test.go |
| SR_9@1.1.1 | TC_22@1.1.1 | Test_TheVersionNamed | jira/client/client_test.go |
| SR_9@1.1.1 | TC_23@1.1.1 | Test_TheVersionNamed | jira/client/client_test.go |
| SR_10@1.1.1 | TC_24@1.1.1 | Test_AVersionOrAProjectNotHeld | jira/client/client_test.go |
| SR_10@1.1.1 | TC_25@1.1.1 | Test_AVersionOrAProjectNotHeld | jira/client/client_test.go |
| SR_10@1.1.1 | TC_26@1.1.1 | Test_AVersionOrAProjectNotHeld | jira/client/client_test.go |
| SR_10@1.1.1 | TC_27@1.1.1 | Test_AVersionOrAProjectNotHeld | jira/client/client_test.go |
| SR_22@1.1.1 | TC_52@1.1.1 | Test_AnIssueWithEveryField | jira/client/client_test.go |
| SR_22@1.1.1 | TC_53@1.1.1 | Test_AnIssueWithEveryField | jira/client/client_test.go |
| SR_23@1.1.1 | TC_54@1.1.1 | Test_AnIssueWithEveryField | jira/client/client_test.go |
| SR_24@1.1.1 | TC_56@1.1.1 | Test_TheProjectOfTheUrl | jira/jira_test.go |
| SR_24@1.1.1 | TC_57@1.1.1 | Test_TheProjectOfTheUrl | jira/jira_test.go |
| SR_8@1.1.1 | TC_20@1.1.1 | Test_TheVersionsAreTheLabels | jira/jira_test.go |
| SR_9@1.1.1 | TC_21@1.1.1 | Test_TheLibraryNamed | jira/jira_test.go |
| SR_9@1.1.1 | TC_22@1.1.1 | Test_TheLibraryNamed | jira/jira_test.go |
| SR_10@1.1.1 | TC_24@1.1.1 | Test_TheLibraryNamed | jira/jira_test.go |
| SR_10@1.1.1 | TC_26@1.1.1 | Test_TheLibraryNamed | jira/jira_test.go |
| SR_22@1.1.1 | TC_49@1.1.1 | Test_TheIssuesAreTheFiles | jira/jira_test.go |
| SR_22@1.1.1 | TC_50@1.1.1 | Test_TheIssuesAreTheFiles | jira/jira_test.go |
| SR_22@1.1.1 | TC_51@1.1.1 | Test_TheIssuesAreTheFiles | jira/jira_test.go |
| SR_22@1.1.1 | TC_52@1.1.1 | Test_TheContentIsTheIssue | jira/jira_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_1@1.1.1 | TC_1@1.1.1 | Test_TheUrlNamesTheAPI | passed |
| SR_1@1.1.1 | TC_2@1.1.1 | Test_TheUrlNamesTheAPI | passed |
| SR_1@1.1.1 | TC_3@1.1.1 | Test_GetWithTheLogin | passed |
| SR_1@1.1.1 | TC_4@1.1.1 | Test_GetWithTheLogin | passed |
| SR_1@1.1.1 | TC_5@1.1.1 | Test_GetWithTheLogin | passed |
| SR_2@1.1.1 | TC_6@1.1.1 | Test_GetWithTheLogin | passed |
| SR_6@1.1.1 | TC_13@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_6@1.1.1 | TC_14@1.1.1 | Test_TheCertificateIsChecked | passed |
| SR_7@1.1.1 | TC_15@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_7@1.1.1 | TC_16@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_7@1.1.1 | TC_17@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_7@1.1.1 | TC_18@1.1.1 | Test_GetServerInfo_TheVersions | passed |
| SR_12@1.1.1 | TC_29@1.1.1 | Test_TheProjects | passed |
| SR_12@1.1.1 | TC_30@1.1.1 | Test_TheProjects | passed |
| SR_8@1.1.1 | TC_19@1.1.1 | Test_TheVersionsOldestFirst | passed |
| SR_13@1.1.1 | TC_31@1.1.1 | Test_TheIssuesOfAProject | passed |
| SR_13@1.1.1 | TC_32@1.1.1 | Test_TheIssuesOfAProject | passed |
| SR_11@1.1.1 | TC_28@1.1.1 | Test_TheIssuesOfAVersion | passed |
| SR_15@1.1.1 | TC_33@1.1.1 | Test_TheChangesOfAnIssue | passed |
| SR_15@1.1.1 | TC_34@1.1.1 | Test_TheChangesOfAnIssue | passed |
| SR_21@1.2.1 | TC_47@1.1.1 | Test_TheIssuesInParallel | passed |
| SR_21@1.2.1 | TC_48@1.1.1 | Test_TheIssuesInParallel | passed |
| SR_3@1.1.1 | TC_7@1.1.1 | Test_AnErrorIsSaid | passed |
| SR_3@1.1.1 | TC_8@1.1.1 | Test_AnErrorIsSaid | passed |
| SR_4@2.1.1 | TC_9@1.1.1 | Test_A401Or5xxIsAskedAgain | passed |
| SR_4@2.1.1 | TC_10@1.1.1 | Test_A401Or5xxIsAskedAgain | passed |
| SR_4@2.1.1 | TC_11@1.1.1 | Test_A401Or5xxIsAskedAgain | passed |
| SR_4@2.1.1 | TC_12@1.1.1 | Test_A401Or5xxIsAskedAgain | passed |
| SR_19@1.1.1 | TC_37@1.1.1 | Test_A429IsAskedAgain | passed |
| SR_19@1.1.1 | TC_38@1.1.1 | Test_A429IsAskedAgain | passed |
| SR_19@1.1.1 | TC_39@1.1.1 | Test_A429IsAskedAgain | passed |
| SR_19@1.1.1 | TC_40@1.1.1 | Test_A429IsAskedAgain | passed |
| SR_19@1.1.1 | TC_41@1.1.1 | Test_AWaitUpToAFifthLonger | passed |
| SR_19@1.1.1 | TC_42@1.1.1 | Test_NoWaitPastTheDeadline | passed |
| SR_20@1.1.1 | TC_43@1.1.1 | Test_NoRequestLeft | passed |
| SR_20@1.1.1 | TC_44@1.1.1 | Test_NoRequestLeft | passed |
| SR_20@1.1.1 | TC_45@1.1.1 | Test_NoRequestLeft | passed |
| SR_20@1.1.1 | TC_46@1.1.1 | Test_NoRequestLeft | passed |
| SR_18@1.1.1 | TC_35@1.1.1 | Test_TheComponentsOfAProject | passed |
| SR_18@1.1.1 | TC_36@1.1.1 | Test_TheComponentsOfAProject | passed |
| SR_24@1.1.1 | TC_55@1.1.1 | Test_TheProjectFromTheUrl | passed |
| SR_24@1.1.1 | TC_56@1.1.1 | Test_TheProjectFromTheUrl | passed |
| SR_24@1.1.1 | TC_57@1.1.1 | Test_TheProjectFromTheUrl | passed |
| SR_9@1.1.1 | TC_21@1.1.1 | Test_TheVersionNamed | passed |
| SR_9@1.1.1 | TC_22@1.1.1 | Test_TheVersionNamed | passed |
| SR_9@1.1.1 | TC_23@1.1.1 | Test_TheVersionNamed | passed |
| SR_10@1.1.1 | TC_24@1.1.1 | Test_AVersionOrAProjectNotHeld | passed |
| SR_10@1.1.1 | TC_25@1.1.1 | Test_AVersionOrAProjectNotHeld | passed |
| SR_10@1.1.1 | TC_26@1.1.1 | Test_AVersionOrAProjectNotHeld | passed |
| SR_10@1.1.1 | TC_27@1.1.1 | Test_AVersionOrAProjectNotHeld | passed |
| SR_22@1.1.1 | TC_52@1.1.1 | Test_AnIssueWithEveryField | passed |
| SR_22@1.1.1 | TC_53@1.1.1 | Test_AnIssueWithEveryField | passed |
| SR_23@1.1.1 | TC_54@1.1.1 | Test_AnIssueWithEveryField | passed |
| SR_24@1.1.1 | TC_56@1.1.1 | Test_TheProjectOfTheUrl | passed |
| SR_24@1.1.1 | TC_57@1.1.1 | Test_TheProjectOfTheUrl | passed |
| SR_8@1.1.1 | TC_20@1.1.1 | Test_TheVersionsAreTheLabels | passed |
| SR_9@1.1.1 | TC_21@1.1.1 | Test_TheLibraryNamed | passed |
| SR_9@1.1.1 | TC_22@1.1.1 | Test_TheLibraryNamed | passed |
| SR_10@1.1.1 | TC_24@1.1.1 | Test_TheLibraryNamed | passed |
| SR_10@1.1.1 | TC_26@1.1.1 | Test_TheLibraryNamed | passed |
| SR_22@1.1.1 | TC_49@1.1.1 | Test_TheIssuesAreTheFiles | passed |
| SR_22@1.1.1 | TC_50@1.1.1 | Test_TheIssuesAreTheFiles | passed |
| SR_22@1.1.1 | TC_51@1.1.1 | Test_TheIssuesAreTheFiles | passed |
| SR_22@1.1.1 | TC_52@1.1.1 | Test_TheContentIsTheIssue | passed |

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
