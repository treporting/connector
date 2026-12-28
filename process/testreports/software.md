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
| SR_1@1.1.1 | TC_1@1.1.1 | two kinds of content, yaml and tests, and a configuration: a package for each, each named by its kind, each running in a process of its own apart from the other and from the one that started it, and each handed that configuration | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_1@1.1.1 | TC_1@1.1.1 | Test_New_APackagePerKindAsAProgramOfItsOwn | process/process_test.go |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_1@1.1.1 | TC_1@1.1.1 | Test_New_APackagePerKindAsAProgramOfItsOwn | passed |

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
