# Software requirements of connector-bitbucket (r5)

What connector-bitbucket has to do, each requirement one behaviour that a test can verify. A
requirement names as uplink a requirement of the architecture (r3) on connector-SYSTEM (ARC_6), over
the system access (ARC_14), the files towards extractor-trace (ARC_15) or the content towards
reporter-connector and extractor-trace (ARC_297). These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-bitbucket.

It gives access to its system only: the configuration, the libraries and their releases, the
hand-over of the files to the packages and the end of a run are extractor-trace's
(specs-and-deploy-product#177).

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## Two REST APIs, one connector

BITBUCKET comes in two forms, and each has a REST API of its own:

- **Bitbucket Cloud**, at `api.bitbucket.org`: the [REST API 2.0](https://developer.atlassian.com/cloud/bitbucket/rest/);
  a repository lies in a workspace, `<api>/2.0/repositories/<workspace>/<repository>`
- **Bitbucket Data Center**, run by the customer: the [REST API 1.0](https://developer.atlassian.com/server/bitbucket/rest/);
  a repository lies in a project, `<host>/rest/api/1.0/projects/<project>/repos/<repository>`

The two differ in their paths, in how they page a long answer and in what lies above a repository,
a workspace or a project. They are still one system: the same git repositories, the same tags,
commits and files. So there is one connector with one client, and it speaks both APIs. Which one
it speaks, it takes from the url of the repository (SR_1); nothing else in the configuration says
which form a customer runs. The requirements are written once for both, and where the two name a
thing differently they name both, e.g. the workspace or the project (SR_9, SR_15, SR_16).

connector-bitbucket reads a repository over that API, not with git itself: it asks for the tags,
the files of a commit and a file by its path, one request each. So it holds no copy of the
repository, and it fetches only the files it is asked for.

A Data Center names its version; Bitbucket Cloud names none. connector-bitbucket gives what there
is for a log (SR_7).

Neither API gives a count of what a tree holds apart from the tree itself. connector-bitbucket
therefore has no count of its own and does not meet ARC_59; the data set it hands over is
unverified (ARCD_2).

## Libraries

A library is mostly a tag (SR_8). The customer may keep it elsewhere, in a folder of the
repository or at a commit no tag names. Then the run names it as a folder at a commit, and
connector-bitbucket names that folder at that commit (SR_10). It does not look for the library by
a pattern of names: where a library lies is the customer's choice and differs each time. Which
library to read is the run's, not the connector's.

The revision of a file is the commit that last changed it (SR_13). So a file unchanged across
libraries keeps its revision.

## Users

Which users connector-bitbucket sees depends on the rights of its access throughout. So there are
two lists side by side, the members of what is chosen, e.g. a workspace, a project or a repository
(SR_22), and the authors of the commits of a repository chosen (SR_23), each asked for on its own;
either may stay empty where the access may not see it.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-18 | - | #64 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
