# Software requirements of connector-svn (r5)

What connector-svn has to do, each requirement one behaviour that a test can verify. A requirement
names as uplink a requirement of the architecture (r3) on connector-SYSTEM (ARC_6), over the system
access (ARC_14), the files towards extractor-trace (ARC_15) or the content towards
reporter-connector and extractor-trace (ARC_297). These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-svn.

It gives access to its system only: the configuration, the libraries and their releases, the
hand-over of the files to the packages and the end of a run are extractor-trace's
(specs-and-deploy-product#177).

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## WebDAV

connector-svn reads a repository over the HTTP protocol of SVN, WebDAV, not with a working copy. So
it holds no copy of the repository, and it fetches only the files it is asked for.

## Libraries

A revision of SVN holds the whole repository. A folder at a revision groups the files below it
(definitions.md of specs-and-deploy-process, section Baseline). A copy into `tags` or into a
separate folder can name such a group; an external delivery list can name it too. SVN itself does
not say which group is a library. So the run names each library as a folder at a revision.
connector-svn names that folder at that revision (SR_26) and lists its files (SR_8).

connector-svn does not look for a library by a pattern such as `tags/<name>`. Where a library lies
is the customer's choice and differs each time. A library the run names without a folder is the
folder of its name below the url, at the revision that last changed it (SR_27).

## Properties

SVN keeps properties on a file or folder, each a name and a value. The customer sets the names,
e.g. a status or a person responsible. connector-svn reads them as SVN holds them (SR_22); what a
name means is mapped later, by the configuration of the customer.

## Users

SVN keeps no members of a repository. The users connector-svn lists are the authors of its
revisions (SR_21).

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-07 | - | #15 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-11 | access only: the run is extractor-trace's | #24 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-11 | section Libraries: the run names a library, no pattern of names | #29 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
