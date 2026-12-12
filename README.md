# connector

The connectors of treporting, the product: one per system, each a folder of this repo, such as
`github` for connector-github, with its software requirements, its tests and its code. A connector
lists and fetches what its system holds and counts it by a query of its own (ARC_6). Beside them,
`reporter` holds reporter-connector (ARC_295), which answers what a source system holds through its
connector, and `viewer` viewer-connector (ARC_294), which shows it. `configuration` holds
connector-configuration (ARC_326), which reads the configuration of the customer from its file, and
`process` connector-process (ARC_327), which starts a package as a program of its own and speaks
with it; extractor-trace and every package import both. It is written for whoever specifies, reviews or builds a connector, and for the auditor who looks for the
evidence.

| File | What |
|---|---|
| [reviews/](reviews/) | the criteria of the documents, and the result of every review made in this repo |
| [documents.yaml](documents.yaml) | every Markdown file, with its version and status |
| [kinds.yaml](kinds.yaml) | the kinds of files: code, read for annotations, and no code |

Two repos lie above. [specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product)
holds the system requirements and the architecture that the software requirements of a connector
name as uplinks. [specs-and-deploy-process](https://github.com/treporting/specs-and-deploy-process)
holds the rules of the work, the formats and the schemas. The tools that check this repo lie in
[tools](https://github.com/treporting/tools); its CI runs them against both.
