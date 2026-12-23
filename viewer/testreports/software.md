# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P052.1
- Commit: 6880f43
- Date: 2026-12-23
- Operating system: linux/amd64
- Runner: GitHub Actions 1000018937
- Node v24.24.0
- Vitest 5.0.3

## Original data

| File | Made by | Stored At |
|---|---|---|
| root-integration.xml | `gotestsum --junitfile root-integration.xml -- -race -timeout 90m -tags integration -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-integration.out ./...` | - |
| root-unit.xml | `gotestsum --junitfile root-unit.xml -- -race -timeout 90m -tags unit -coverpkg=./... -coverprofile=/home/runner/work/_temp/coverage/root-unit.out ./...` | - |
| viewer-vitest.xml | `cd viewer && npm test -- --reporter=default --reporter=junit --outputFile.junit=viewer-vitest.xml --coverage --coverage.reporter=json --coverage.reportsDirectory=/home/runner/work/_temp/coverage/viewer` | - |

## Test specification

| Requirement | Test case | Text | Status |
|---|---|---|---|

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_13@1.1.1 |  | says of a list as long as the limit that it ends there, with the limit | viewer/src/components/LimitNote.test.js |
| SR_10@1.2.1 |  | opens what it sealed with the same passphrase | viewer/src/sealed.test.js |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_13@1.1.1 |  | says of a list as long as the limit that it ends there, with the limit | passed |
| SR_10@1.2.1 |  | opens what it sealed with the same passphrase | passed |

## Deviations

`<empty>`

## Open

`<empty>`

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-23 | P052.1 | #134 | testreport c8e2941 |
