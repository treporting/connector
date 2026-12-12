# Software requirements of connector-process (r5)

What connector-process has to do, each requirement one behaviour that a test can verify. A
requirement names as uplink a requirement of the architecture (r3) on connector/process (ARC_327),
in [specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-process, or a package that it starts.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## A package as a program of its own

extractor-trace reads the files of a file-based system and hands each to a package for its kind of
content. A package is a program of its own, not linked into extractor-trace: it is added or
replaced without building extractor-trace again, and it may lie in a repo of its own. connector-process
is the part that starts it and speaks with it; it lies in this repo, so that such a package imports
it without trace (specs-and-deploy-product#187). Which package gets which file, and when a run
ends, stays extractor-trace's.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-12 | - | #38 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
