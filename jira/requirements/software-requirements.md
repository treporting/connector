# Software requirements of connector-jira (r5)

What connector-jira has to do, each requirement one behaviour that a test can verify. A requirement
names as uplink a requirement of the architecture (r3) on connector-SYSTEM (ARC_6), over the system
access (ARC_14), the content towards reporter-connector and extractor-trace (ARC_297) or the
items towards converter-trace (ARC_19). These lie
in [specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-jira.

It gives access to its system only: the configuration, the libraries and their releases, and the
mapping of the attributes of an issue to the model are not the connector's. JIRA is an
attribute-based system (specs-and-deploy-product#229): its items go to converter-trace, which maps
them by the configuration of the customer.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## Two REST APIs, one connector

JIRA comes in two forms: Jira Cloud, at `<site>.atlassian.net`, with the REST API 3, and a Jira
Data Center run by the customer, at a host of its own, with the REST API 2. They are one system,
projects of issues, so there is one connector with one client, and it speaks both APIs; which one,
it takes from the url (SR_1), as connector-bitbucket and connector-confluence do. Both forms limit
how often they may be asked and say how long to wait; connector-jira waits that long before it asks
a refused request again (SR_19), and before the next request where no request is left (SR_20).
Both forms name their version, and connector-jira gives it for a log (SR_7).

## Libraries

A repository of JIRA is a project. The configuration names it by the url a browser shows for it,
so that it is copied from there (SR_24); the url of Jira alone stays what the client connects to
(SR_1).

Jira keeps no state of a project as it was at a time: an issue is only as it is now, with its
changes. So a library of Jira is a project as it is read at the time of the import. Where a release
is to hold less, it is a version of the project instead, the issues fixed in it: a project of Jira
keeps versions of its own, each with a name and a release date (SR_8). Which one to read is the
run's, not the connector's: the run names a version, and connector-jira names it (SR_9) and lists
its issues (SR_11).

## Issues and fields

An issue is an item: its attributes are fields, and a customer makes fields of their own beside
those Jira has. connector-jira lists the fields with their types (SR_14), so that a configuration of
the converter can name them, and the changes of an issue field by field (SR_15). Jira keeps no state
of an issue as it was in a version, only the issue as it is and its changes.

An issue is the file of a library: its key is its path, and the date of its last change its
revision, as Jira counts no versions of an issue. connector-jira hands it with every field, unmapped
(SR_22), as mapping them is the converter's, and with its links to other issues (SR_23), as they
make the trace.

## Users

Which users connector-jira sees depends on the rights of its access. So there are two lists side by
side, the users with a role in a project (SR_16), and the authors of the changes of its issues
(SR_17), each asked for on its own; either may stay empty where the access may not see it.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-18 | - | #66 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-19 | The rate limit of both forms: SR_19 and SR_20, no longer SR_4 | #98 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-20 | A library is a project at the time of the import, or a version of it; an issue is a file, handed with its fields unmapped and its links: SR_22 and SR_23 | #90 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 4.1.1 | 2026-12-20 | A repository is a project, named by its url: SR_24 | #90 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
