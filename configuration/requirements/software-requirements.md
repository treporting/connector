# Software requirements of connector-configuration (r5)

What connector-configuration has to do, each requirement one behaviour that a test can verify. A
requirement names as uplink a requirement of the architecture (r3) on connector/configuration
(ARC_326), or the interface of the configuration (ARC_20), in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-configuration, or a package that reads the configuration.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## The configuration from its file

The operator gathers in one file per rproject what the repositories do not say: which repository
holds which project, the levels each holds, the system and the address of each repository, and the
libraries each release delivers. Its format is the contract of ARC_20,
`architecture/schemas/configuration.schema.json` of specs-and-deploy-product. connector-configuration
reads that file for extractor-trace and for every package; it lies in this repo, so that a package
in a repo of its own reads the configuration without trace (specs-and-deploy-product#187). The
command line and the environment variables stay extractor-trace's.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-12 | - | #38 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
