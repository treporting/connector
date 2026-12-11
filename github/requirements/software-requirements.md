# Software requirements of connector-github (r5)

What connector-github has to do, each requirement one behaviour that a test can verify. A
requirement names as uplink a requirement of the architecture (r3) on connector-SYSTEM (ARC_6), over
the system access (ARC_14), the files towards extractor-trace (ARC_15) or the content towards
reporter-connector and extractor-trace (ARC_297). These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-github.

It gives access to its system only: the configuration, the libraries and their releases, the
hand-over of the files to the packages and the end of a run are extractor-trace's
(specs-and-deploy-product#177).

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## The REST API of GitHub

connector-github reads a repository over the REST API of GitHub, not with git itself: it asks for
the tags, the tree of a commit, and a file by its blob, one request each. So it holds no copy of the
repository, and it fetches only the files it is asked for.

It follows the [REST API of GitHub](https://docs.github.com/rest) in the version GitHub chooses
where a request names none, 2022-11-28 today. GitHub names that version in each answer, and a
GitHub Enterprise Server names its own version as well; connector-github gives both for a log
(SR_19).

That API gives no count of what a tree holds apart from the tree itself. connector-github therefore
has no count of its own and does not meet ARC_59; the data set it hands over is unverified (ARCD_2).

## Libraries

A library is mostly a tag (SR_5). The customer may keep it elsewhere, in a folder of the
repository or at a commit no tag names. Then the run names it as a folder at a commit, and
connector-github names that folder at that commit (SR_32). It does not look for the library by a
pattern of names: where a library lies is the customer's choice and differs each time. Which
library to read is the run's, not the connector's.

The revision of a file is the commit that last changed it (SR_34). So a file unchanged across
libraries keeps its revision.

## Users

The users of the whole system are too many - on github.com all of GitHub - and the access may not
list them. Which users connector-github sees depends on the rights of its access throughout. So
there are two lists side by side, the members of what is chosen, e.g. an organization or a
repository (SR_26), and the authors of the commits of a repository chosen (SR_27), each asked for on
its own; either may stay empty where the access may not see it.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-05 | - | #3 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-05 | the content towards reporter-connector; section Users | #7 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 3.1.1 | 2026-12-07 | the content towards extractor-trace too | #13 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 4.1.1 | 2026-12-11 | access only: the run is extractor-trace's | #24 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 5.1.1 | 2026-12-11 | section Libraries: a folder at a commit the run names, the revision of a file | #29 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
