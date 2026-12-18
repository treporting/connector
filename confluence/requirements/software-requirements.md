# Software requirements of connector-confluence (r5)

What connector-confluence has to do, each requirement one behaviour that a test can verify. A
requirement names as uplink a requirement of the architecture (r3) on connector-SYSTEM (ARC_6), over
the system access (ARC_14), the files towards extractor-trace (ARC_15) or the content towards
reporter-connector and extractor-trace (ARC_297). These lie in
[specs-and-deploy-product](https://github.com/treporting/specs-and-deploy-product), in
`architecture/system-architecture.yaml`. The document is written for whoever builds and tests
connector-confluence.

It gives access to its system only: the configuration, the libraries and their releases, the
hand-over of the files to the packages and the end of a run are extractor-trace's
(specs-and-deploy-product#177).

The requirements themselves - ids `SR_n` - are in
[software-requirements.yaml](software-requirements.yaml), in the format of
[formats.md](https://github.com/treporting/specs-and-deploy-process/blob/main/formats.md); this file
holds what explains them.

## Two REST APIs, one connector

CONFLUENCE comes in two forms, each with a REST API of its own: Confluence Cloud, at
`<site>.atlassian.net/wiki`, and a Confluence Data Center run by the customer, at a host of its
own. They are one system, spaces of pages with their attachments, so there is one connector with
one client, and it speaks both APIs; which one, it takes from the url (SR_1), as connector-bitbucket
does.

A Data Center names its version; Confluence Cloud names none. connector-confluence gives what
there is for a log (SR_7).

## Pages as files

CONFLUENCE is a file-based system (specs-and-deploy-product#229): the content lies in the text of a
page and in its attachments, as in the files of a repository. A page is handed as its text, in the
storage format Confluence keeps it in, and an attachment as the file it is (SR_13). The path of
each is the titles of the pages from the page named down to it, and for an attachment its file name
after them (SR_11). A title is unique in its space, so the path names one page.

Confluence keeps a version of each page and of each attachment, numbered and dated. That is the
revision of each (SR_12), and a page or an attachment unchanged keeps its version.

What Confluence keeps beside the text are the attributes of a page: its labels and its content
properties, the page properties a customer sets among them. An attachment has labels and a media
type. Each goes with its page or attachment as Confluence holds it (SR_21).

## Libraries

Confluence has no tags or other baselines of its own. Where a library lies is the customer's choice
and differs each time, so the run names it, as a page with the pages below it, and
connector-confluence names that page (SR_8). It does not look for the library by a pattern of names.
A tree of pages has no revision of its own, only each page has one, so a revision named for a page
is an error (SR_10).

## Users

Which users connector-confluence sees depends on the rights of its access. So there are two lists
side by side, the users and groups with a permission in a space (SR_19), and the authors of the
versions of its pages (SR_20), each asked for on its own; either may stay empty where the access
may not see it.

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-18 | - | #65 | Claude Opus 5.5, author; Mathias Fischer, reviewer |
