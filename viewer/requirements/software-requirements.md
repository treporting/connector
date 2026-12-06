# Software requirements of viewer-connector (r5)

What viewer-connector has to do, each requirement one behaviour that a test can verify. A
requirement names as uplink a requirement of the architecture (r3) on viewer-connector (ARC_294).
These lie in [specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
viewer-connector.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## Through reporter-connector

viewer-connector shows only what reporter-connector answers over the REST API reporter-connector -
viewer-connector (ARC_296). It speaks neither to a source system nor to a connector itself; what it
can show is what the access of the connector behind reporter-connector may see.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-06 | - | #11 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
