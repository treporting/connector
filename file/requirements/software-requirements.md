# Software requirements of connector-file (r5)

What connector-file has to do, each requirement one behaviour that a test can verify. A requirement
names as uplink a requirement of the architecture (r3) on connector-SYSTEM (ARC_6), over the system
access (ARC_14), the files towards extractor-trace (ARC_15) or the content towards
reporter-connector and extractor-trace (ARC_297). These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-file.

It gives access to its system only: the configuration, the libraries and their releases, the
hand-over of the files to the packages and the end of a run are extractor-trace's
(specs-and-deploy-product#177).

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## A file system

FILE is a folder of a file system, a disk or a share, named by a file url, e.g. `file:///data/motor`
(specs-and-deploy-product#185). connector-file reads it as it lies, with the access the process
already has: a file system asks for no login of its own, and the operator grants the process what it
may read.

## Libraries

A file system keeps no revisions. A folder groups the files below it, e.g. `motor/1.2.3`, so a
library is a folder, and the identity of a file is the date of its last change. A revision named for
a library has nothing to name and is an error. A link is not followed: it may lead out of the
folder, or in a circle.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-11 | - | #31 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
