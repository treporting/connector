# Software requirements of connector-jfrog (r5)

What connector-jfrog has to do, each requirement one behaviour that a test can verify. A requirement
names as uplink a requirement of the architecture (r3) on connector-SYSTEM (ARC_6), over the system
access (ARC_14), the files towards extractor-trace (ARC_15) or the content towards
reporter-connector and extractor-trace (ARC_297). These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-jfrog.

It gives access to its system only: the configuration, the libraries and their releases, the
hand-over of the files to the packages and the end of a run are extractor-trace's
(specs-and-deploy-product#177).

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## REST

connector-jfrog reads over the REST API of JFROG. JFROG counts every download of a file. A read of
treporting must not count as one, since a read leaves no trace in the system (ARC_60, SR_14).

## Libraries

JFROG keeps no revisions. A folder groups the files below it, e.g. `libs-release/library/1.2.3`.
So the run names each library as a folder below the url. connector-jfrog names that folder (SR_28)
and lists its files (SR_8). A revision named with it is an error (SR_29): taken silently, it would
promise a state JFROG cannot give.

connector-jfrog does not look for a library by a pattern of names. Where a library lies is the
customer's choice and differs each time. A library the run names without a folder is the folder
of its name below the url (SR_27). The identity of a file is the date of its last change (SR_21).

## Properties

JFROG keeps properties on a file or folder, each a name and its values. The customer sets the
names, e.g. a status or a person responsible. connector-jfrog reads them as JFROG holds them
(SR_23); what a name means is mapped later, by the configuration of the customer.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-07 | - | #19 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-11 | access only: the run is extractor-trace's | #24 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-11 | section Libraries: the run names a library, no revision, no pattern of names | #29 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
