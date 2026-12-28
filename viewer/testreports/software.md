# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P053.0
- Commit: 7646032
- Date: 2026-12-28
- Operating system: linux/amd64
- Runner: GitHub Actions 1000021261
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
| SR_9@1.2.1 |  | sends the system with all that was entered, sealed, to be added | viewer/src/app-connector-settings.test.js |
| SR_12@1.2.1 |  | checks the address and the access entered, and shows that the system answered | viewer/src/app-connector-settings.test.js |
| SR_11@1.2.1 |  | asks the reporter to remove the system chosen, and reads the list anew | viewer/src/app-connector-settings.test.js |
| SR_14@1.1.1 |  | shows what it was added with, its kind fixed and no password, and sends the change to the system | viewer/src/app-connector-settings.test.js |
| SR_13@1.1.1 |  | says of a list as long as the limit that it ends there, with the limit | viewer/src/components/LimitNote.test.js |
| SR_1@1.2.1 |  | of GITHUB: the organizations, with their login | viewer/src/components/lists.test.js |
| SR_2@1.2.1 |  | of GITHUB: the repositories, with their name | viewer/src/components/lists.test.js |
| SR_3@1.2.1 |  | of GITHUB: a branch and a tag, with their name | viewer/src/components/lists.test.js |
| SR_4@1.2.1 |  | of GITHUB: a file with its path | viewer/src/components/lists.test.js |
| SR_6@2.1.1 |  | of SVN: a revision with its author, its date and the files it changed | viewer/src/components/lists.test.js |
| SR_10@1.2.1 |  | opens what it sealed with the same passphrase | viewer/src/sealed.test.js |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_9@1.2.1 |  | sends the system with all that was entered, sealed, to be added | passed |
| SR_12@1.2.1 |  | checks the address and the access entered, and shows that the system answered | passed |
| SR_11@1.2.1 |  | asks the reporter to remove the system chosen, and reads the list anew | passed |
| SR_14@1.1.1 |  | shows what it was added with, its kind fixed and no password, and sends the change to the system | passed |
| SR_13@1.1.1 |  | says of a list as long as the limit that it ends there, with the limit | passed |
| SR_1@1.2.1 |  | of GITHUB: the organizations, with their login | passed |
| SR_2@1.2.1 |  | of GITHUB: the repositories, with their name | passed |
| SR_3@1.2.1 |  | of GITHUB: a branch and a tag, with their name | passed |
| SR_4@1.2.1 |  | of GITHUB: a file with its path | passed |
| SR_6@2.1.1 |  | of SVN: a revision with its author, its date and the files it changed | passed |
| SR_10@1.2.1 |  | opens what it sealed with the same passphrase | passed |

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
