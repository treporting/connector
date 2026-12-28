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
| SR_1@1.2.1 | TC_1@1.1.1 | a column of the head naming the prefixes ARC, ARCR and ARCD, and another naming SR: each of the three stands in the first column, and SR in the second | approved |
| SR_1@1.2.1 | TC_2@1.1.1 | a prefix no column of the head names, an empty one, and one that is only the beginning of a prefix named: none of them stands in a column | approved |
| SR_1@1.2.1 | TC_3@1.1.1 | a column of the head named a second time with other prefixes: the configuration is refused | approved |
| SR_1@1.2.1 | TC_4@1.1.1 | a column whose prefix is neither one prefix nor a list of prefixes: the configuration is refused | approved |
| SR_1@1.2.1 | TC_5@1.1.1 | an lproject naming two files of its repository outside its folder: it has these two files, in the order named | approved |
| SR_1@1.2.1 | TC_6@1.1.1 | the rproject: it has no files | approved |
| SR_1@1.2.1 | TC_7@1.1.1 | an lproject naming no files: it has none | approved |
| SR_1@1.2.1 | TC_8@1.1.1 | an lproject naming an empty list of files: the configuration is refused | approved |
| SR_1@1.2.1 | TC_9@1.1.1 | an lproject naming a file with an empty name: the configuration is refused | approved |
| SR_1@1.2.1 | TC_10@1.1.1 | an lproject naming the same file twice: the configuration is refused | approved |
| SR_1@1.2.1 | TC_11@1.1.1 | a repository held by each system the schema of the configuration offers, GITHUB, SVN, JFROG, FILE, BITBUCKET, CONFLUENCE and JIRA: it is read, with that system | approved |
| SR_1@1.2.1 | TC_12@1.1.1 | a repository held by a system the schema does not offer, DOORS: the configuration is refused with an error naming that system | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_1@1.2.1 | TC_1@1.1.1 | Test_Parse_AColumnOfSeveralPrefixes | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_2@1.1.1 | Test_Parse_AColumnOfSeveralPrefixes | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_3@1.1.1 | Test_Parse_AColumnOfSeveralPrefixes | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_4@1.1.1 | Test_Parse_AColumnOfSeveralPrefixes | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_5@1.1.1 | Test_Parse_TheFilesOfAnLProject | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_6@1.1.1 | Test_Parse_TheFilesOfAnLProject | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_7@1.1.1 | Test_Parse_TheFilesOfAnLProject | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_8@1.1.1 | Test_Parse_TheFilesOfAnLProject | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_9@1.1.1 | Test_Parse_TheFilesOfAnLProject | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_10@1.1.1 | Test_Parse_TheFilesOfAnLProject | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_11@1.1.1 | Test_Parse_TheSystemsOfTheSchema | configuration/configuration_test.go |
| SR_1@1.2.1 | TC_12@1.1.1 | Test_Parse_TheSystemsOfTheSchema | configuration/configuration_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_1@1.2.1 | TC_1@1.1.1 | Test_Parse_AColumnOfSeveralPrefixes | passed |
| SR_1@1.2.1 | TC_2@1.1.1 | Test_Parse_AColumnOfSeveralPrefixes | passed |
| SR_1@1.2.1 | TC_3@1.1.1 | Test_Parse_AColumnOfSeveralPrefixes | passed |
| SR_1@1.2.1 | TC_4@1.1.1 | Test_Parse_AColumnOfSeveralPrefixes | passed |
| SR_1@1.2.1 | TC_5@1.1.1 | Test_Parse_TheFilesOfAnLProject | passed |
| SR_1@1.2.1 | TC_6@1.1.1 | Test_Parse_TheFilesOfAnLProject | passed |
| SR_1@1.2.1 | TC_7@1.1.1 | Test_Parse_TheFilesOfAnLProject | passed |
| SR_1@1.2.1 | TC_8@1.1.1 | Test_Parse_TheFilesOfAnLProject | passed |
| SR_1@1.2.1 | TC_9@1.1.1 | Test_Parse_TheFilesOfAnLProject | passed |
| SR_1@1.2.1 | TC_10@1.1.1 | Test_Parse_TheFilesOfAnLProject | passed |
| SR_1@1.2.1 | TC_11@1.1.1 | Test_Parse_TheSystemsOfTheSchema | passed |
| SR_1@1.2.1 | TC_12@1.1.1 | Test_Parse_TheSystemsOfTheSchema | passed |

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
