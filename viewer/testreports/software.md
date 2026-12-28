# Test report for subsystem test (SwVal)

What the tests of the subsystem test (SwVal) specify, implement and show in a run. It is
written by the tool testreport (TOOL_34) and not edited by hand.

## Test environment

- Label: P053.1
- Commit: e60ec75
- Date: 2026-12-28
- Operating system: linux/amd64
- Runner: GitHub Actions 1000021495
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
| SR_1@1.2.1 | TC_1@1.1.1 | a github system chosen and an organization it answers: the organization shown with its login | approved |
| SR_1@1.2.1 | TC_2@1.1.1 | a bitbucket system chosen and a project it answers: the project shown with its key and its name | approved |
| SR_1@1.2.1 | TC_3@1.1.1 | a confluence system chosen and a space it answers: the space shown with its key and its name | approved |
| SR_1@1.2.1 | TC_4@1.1.1 | a jira system chosen and a project it answers: the project shown with its key and its name | approved |
| SR_2@1.2.1 | TC_5@1.1.1 | an organization of a github system chosen and a repository answered: the repository shown with its name | approved |
| SR_2@1.2.1 | TC_6@1.1.1 | a project of a bitbucket system chosen and a repository answered: the repository shown with its slug and its name | approved |
| SR_2@1.2.1 | TC_7@1.1.1 | a jfrog system chosen and a repository answered: the repository shown with its key | approved |
| SR_3@1.2.1 | TC_8@1.1.1 | a repository of a github system chosen, a branch and a tag answered: the branch and the tag shown with their names | approved |
| SR_3@1.2.1 | TC_9@1.1.1 | a repository of a bitbucket system chosen, a branch and a tag answered: the branch and the tag shown with their names | approved |
| SR_3@1.2.1 | TC_10@1.1.1 | a project of a jira system chosen and a version answered: the version shown with its name | approved |
| SR_4@1.2.1 | TC_11@1.1.1 | a branch or tag of a github repository chosen and a file answered: the file shown with its path in the repository | approved |
| SR_4@1.2.1 | TC_12@1.1.1 | a folder of an svn system chosen and an entry answered: the entry shown with its path | approved |
| SR_4@1.2.1 | TC_13@1.1.1 | a repository of a jfrog system chosen and an item answered: the item shown with its path | approved |
| SR_4@1.2.1 | TC_14@1.1.1 | a space of a confluence system chosen and a page answered: the page shown with its path | approved |
| SR_6@2.1.1 | TC_15@1.1.1 | an svn revision answered with its author, its date, a file added and a file modified: the revision shown with its author, its date and both files, each with how it changed | approved |
| SR_6@2.1.1 | TC_16@1.1.1 | a bitbucket commit answered with its author and its date, and a file it changed: the commit shown with its author and its date, and the file shown with its path | approved |
| SR_9@1.2.1 | TC_17@1.1.1 | a system entered with its kind, its address, its access and the rest it is added with, then added: everything entered is sent sealed to be added, and that it was added is shown | approved |
| SR_10@1.2.1 | TC_18@1.1.1 | a message sealed with the passphrase: it holds a salt, an iv and a ciphertext, and opens with that passphrase as it was sealed | approved |
| SR_10@1.2.1 | TC_19@1.1.1 | a message sealed with the passphrase, opened with another: it does not open | approved |
| SR_10@1.2.1 | TC_20@1.1.1 | what reporter-connector sealed with the passphrase: it opens with that passphrase as the reporter sealed it | approved |
| SR_11@1.2.1 | TC_21@1.1.1 | a system shown, chosen to be removed: the reporter is asked to remove that system by its number, and the systems are read anew | approved |
| SR_12@1.2.1 | TC_22@1.1.1 | an address and an access entered that the system answers: they are sent sealed to be checked, that the system answered is shown, the next step is offered, and nothing is added | approved |
| SR_12@1.2.1 | TC_23@1.1.1 | an address and an access entered that the system does not answer: why it cannot be reached is shown, no next step is offered, and nothing is added | approved |
| SR_13@1.1.1 | TC_24@1.1.1 | as many commits shown as the limit of 30: that the newest 30 commits are shown and the branch may hold more | approved |
| SR_13@1.1.1 | TC_25@1.1.1 | one commit fewer shown than the limit of 30: nothing said of a limit | approved |
| SR_14@1.1.1 | TC_26@1.1.1 | a system shown, chosen to be changed: what it was added with is shown, its kind fixed and no password, and the change is checked and sent sealed for that system by its number, not added as a new one | approved |
| SR_14@1.1.1 | TC_27@1.1.1 | a system chosen to be changed, at its access: it is said that a password left empty keeps the one the system has | approved |

## Test implementation

| Requirement | Test case | Test procedure | File |
|---|---|---|---|
| SR_9@1.2.1 | TC_17@1.1.1 | sends the system with all that was entered, sealed, to be added | viewer/src/app-connector-settings.test.js |
| SR_12@1.2.1 | TC_22@1.1.1 | checks the address and the access entered, and shows that the system answered | viewer/src/app-connector-settings.test.js |
| SR_12@1.2.1 | TC_23@1.1.1 | checks the address and the access entered, and shows that the system answered | viewer/src/app-connector-settings.test.js |
| SR_11@1.2.1 | TC_21@1.1.1 | asks the reporter to remove the system chosen, and reads the list anew | viewer/src/app-connector-settings.test.js |
| SR_14@1.1.1 | TC_26@1.1.1 | shows what it was added with, its kind fixed and no password, and sends the change to the system | viewer/src/app-connector-settings.test.js |
| SR_14@1.1.1 | TC_27@1.1.1 | shows what it was added with, its kind fixed and no password, and sends the change to the system | viewer/src/app-connector-settings.test.js |
| SR_13@1.1.1 | TC_24@1.1.1 | says of a list as long as the limit that it ends there, with the limit | viewer/src/components/LimitNote.test.js |
| SR_13@1.1.1 | TC_25@1.1.1 | says of a list as long as the limit that it ends there, with the limit | viewer/src/components/LimitNote.test.js |
| SR_1@1.2.1 | TC_1@1.1.1 | of GITHUB: the organizations, with their login | viewer/src/components/lists.test.js |
| SR_1@1.2.1 | TC_2@1.1.1 | of GITHUB: the organizations, with their login | viewer/src/components/lists.test.js |
| SR_1@1.2.1 | TC_3@1.1.1 | of GITHUB: the organizations, with their login | viewer/src/components/lists.test.js |
| SR_1@1.2.1 | TC_4@1.1.1 | of GITHUB: the organizations, with their login | viewer/src/components/lists.test.js |
| SR_2@1.2.1 | TC_5@1.1.1 | of GITHUB: the repositories, with their name | viewer/src/components/lists.test.js |
| SR_2@1.2.1 | TC_6@1.1.1 | of GITHUB: the repositories, with their name | viewer/src/components/lists.test.js |
| SR_2@1.2.1 | TC_7@1.1.1 | of GITHUB: the repositories, with their name | viewer/src/components/lists.test.js |
| SR_3@1.2.1 | TC_8@1.1.1 | of GITHUB: a branch and a tag, with their name | viewer/src/components/lists.test.js |
| SR_3@1.2.1 | TC_9@1.1.1 | of GITHUB: a branch and a tag, with their name | viewer/src/components/lists.test.js |
| SR_3@1.2.1 | TC_10@1.1.1 | of GITHUB: a branch and a tag, with their name | viewer/src/components/lists.test.js |
| SR_4@1.2.1 | TC_11@1.1.1 | of GITHUB: a file with its path | viewer/src/components/lists.test.js |
| SR_4@1.2.1 | TC_12@1.1.1 | of GITHUB: a file with its path | viewer/src/components/lists.test.js |
| SR_4@1.2.1 | TC_13@1.1.1 | of GITHUB: a file with its path | viewer/src/components/lists.test.js |
| SR_4@1.2.1 | TC_14@1.1.1 | of GITHUB: a file with its path | viewer/src/components/lists.test.js |
| SR_6@2.1.1 | TC_15@1.1.1 | of SVN: a revision with its author, its date and the files it changed | viewer/src/components/lists.test.js |
| SR_6@2.1.1 | TC_16@1.1.1 | of SVN: a revision with its author, its date and the files it changed | viewer/src/components/lists.test.js |
| SR_10@1.2.1 | TC_18@1.1.1 | opens what it sealed with the same passphrase | viewer/src/sealed.test.js |
| SR_10@1.2.1 | TC_19@1.1.1 | opens what it sealed with the same passphrase | viewer/src/sealed.test.js |
| SR_10@1.2.1 | TC_20@1.1.1 | opens what it sealed with the same passphrase | viewer/src/sealed.test.js |

## Test execution

| Requirement | Test case | Test procedure | Verdict |
|---|---|---|---|
| SR_9@1.2.1 | TC_17@1.1.1 | sends the system with all that was entered, sealed, to be added | passed |
| SR_12@1.2.1 | TC_22@1.1.1 | checks the address and the access entered, and shows that the system answered | passed |
| SR_12@1.2.1 | TC_23@1.1.1 | checks the address and the access entered, and shows that the system answered | passed |
| SR_11@1.2.1 | TC_21@1.1.1 | asks the reporter to remove the system chosen, and reads the list anew | passed |
| SR_14@1.1.1 | TC_26@1.1.1 | shows what it was added with, its kind fixed and no password, and sends the change to the system | passed |
| SR_14@1.1.1 | TC_27@1.1.1 | shows what it was added with, its kind fixed and no password, and sends the change to the system | passed |
| SR_13@1.1.1 | TC_24@1.1.1 | says of a list as long as the limit that it ends there, with the limit | passed |
| SR_13@1.1.1 | TC_25@1.1.1 | says of a list as long as the limit that it ends there, with the limit | passed |
| SR_1@1.2.1 | TC_1@1.1.1 | of GITHUB: the organizations, with their login | passed |
| SR_1@1.2.1 | TC_2@1.1.1 | of GITHUB: the organizations, with their login | passed |
| SR_1@1.2.1 | TC_3@1.1.1 | of GITHUB: the organizations, with their login | passed |
| SR_1@1.2.1 | TC_4@1.1.1 | of GITHUB: the organizations, with their login | passed |
| SR_2@1.2.1 | TC_5@1.1.1 | of GITHUB: the repositories, with their name | passed |
| SR_2@1.2.1 | TC_6@1.1.1 | of GITHUB: the repositories, with their name | passed |
| SR_2@1.2.1 | TC_7@1.1.1 | of GITHUB: the repositories, with their name | passed |
| SR_3@1.2.1 | TC_8@1.1.1 | of GITHUB: a branch and a tag, with their name | passed |
| SR_3@1.2.1 | TC_9@1.1.1 | of GITHUB: a branch and a tag, with their name | passed |
| SR_3@1.2.1 | TC_10@1.1.1 | of GITHUB: a branch and a tag, with their name | passed |
| SR_4@1.2.1 | TC_11@1.1.1 | of GITHUB: a file with its path | passed |
| SR_4@1.2.1 | TC_12@1.1.1 | of GITHUB: a file with its path | passed |
| SR_4@1.2.1 | TC_13@1.1.1 | of GITHUB: a file with its path | passed |
| SR_4@1.2.1 | TC_14@1.1.1 | of GITHUB: a file with its path | passed |
| SR_6@2.1.1 | TC_15@1.1.1 | of SVN: a revision with its author, its date and the files it changed | passed |
| SR_6@2.1.1 | TC_16@1.1.1 | of SVN: a revision with its author, its date and the files it changed | passed |
| SR_10@1.2.1 | TC_18@1.1.1 | opens what it sealed with the same passphrase | passed |
| SR_10@1.2.1 | TC_19@1.1.1 | opens what it sealed with the same passphrase | passed |
| SR_10@1.2.1 | TC_20@1.1.1 | opens what it sealed with the same passphrase | passed |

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
