# Software requirements of reporter-connector (r5)

What reporter-connector has to do, each requirement one behaviour that a test can verify. A
requirement names as uplink a requirement of the architecture (r3) on reporter-connector (ARC_295),
over the REST API reporter-connector - viewer-connector (ARC_296). These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
reporter-connector.

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## Through the connector

reporter-connector does not speak to a source system itself. It asks the connector-SYSTEM of that
system, e.g. connector-github, over the content connector-SYSTEM - reporter-connector,
extractor-trace (ARC_297), and answers what the connector hands it. So only the connector speaks to the system, and what
reporter-connector can answer is what the access of that connector may see.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-06 | - | #9 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
| 2.1.1 | 2026-12-07 | the name of the interface ARC_297 | #13 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
