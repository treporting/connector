# Software Bill of Materials (SBOM)

The packages connector delivers, its own and third-party, each with its version, its
licence and its PURL. It is written by the tool sbom (TOOL_21) and not edited by hand.

## Original data

**Table original data** - every file sbom.md is written from

| File | Made by | Stored At |
|---|---|---|
| golist-root.txt | `go list -deps -f '{{with .Module}}{{if not .Main}}{{with .Replace}}{{.Path}}{{"\t"}}{{.Version}}{{"\t"}}{{.Dir}}{{else}}{{.Path}}{{"\t"}}{{.Version}}{{"\t"}}{{.Dir}}{{end}}{{end}}{{end}}' $(go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' ./...)` | - |
| viewer-package-lock.json | `cd viewer && npm install` | - |

## Made with

**Table made with** - the baselines sbom.md is made with

| Baseline of | Tag |
|---|---|
| tools | T052.2 |
| the repo above | T052 |

## Packages

**Table packages** - every package connector delivers

| PURL | Name | Version | Licence |
|---|---|---|---|
| pkg:github/treporting/connector@P0521.0 | connector | P0521.0 | Apache-2.0 |
| pkg:golang/github.com/Azure/go-ntlmssp@v0.0.0-20221128193559-754e69321358 | github.com/Azure/go-ntlmssp | v0.0.0-20221128193559-754e69321358 | MIT |
| pkg:golang/github.com/ProtonMail/go-crypto@v1.4.1 | github.com/ProtonMail/go-crypto | v1.4.1 | BSD-3-Clause |
| pkg:golang/github.com/andybalholm/brotli@v1.1.0 | github.com/andybalholm/brotli | v1.1.0 | MIT |
| pkg:golang/github.com/cloudflare/circl@v1.6.2 | github.com/cloudflare/circl | v1.6.2 | BSD-3-Clause |
| pkg:golang/github.com/gofiber/fiber/v2@v2.52.15 | github.com/gofiber/fiber/v2 | v2.52.15 | MIT |
| pkg:golang/github.com/google/uuid@v1.6.0 | github.com/google/uuid | v1.6.0 | BSD-3-Clause |
| pkg:golang/github.com/klauspost/compress@v1.17.9 | github.com/klauspost/compress | v1.17.9 | Apache-2.0 AND MIT AND BSD-3-Clause |
| pkg:golang/github.com/mattn/go-colorable@v0.1.13 | github.com/mattn/go-colorable | v0.1.13 | MIT |
| pkg:golang/github.com/mattn/go-isatty@v0.0.20 | github.com/mattn/go-isatty | v0.0.20 | MIT |
| pkg:golang/github.com/mattn/go-runewidth@v0.0.16 | github.com/mattn/go-runewidth | v0.0.16 | MIT |
| pkg:golang/github.com/rivo/uniseg@v0.2.0 | github.com/rivo/uniseg | v0.2.0 | MIT |
| pkg:golang/github.com/sirupsen/logrus@v1.9.3 | github.com/sirupsen/logrus | v1.9.3 | MIT |
| pkg:golang/github.com/valyala/bytebufferpool@v1.0.0 | github.com/valyala/bytebufferpool | v1.0.0 | MIT |
| pkg:golang/github.com/valyala/fasthttp@v1.51.0 | github.com/valyala/fasthttp | v1.51.0 | MIT |
| pkg:golang/github.com/valyala/tcplisten@v1.0.0 | github.com/valyala/tcplisten | v1.0.0 | MIT |
| pkg:golang/golang.org/x/crypto@v0.55.0 | golang.org/x/crypto | v0.55.0 | BSD-3-Clause |
| pkg:golang/golang.org/x/sys@v0.47.0 | golang.org/x/sys | v0.47.0 | BSD-3-Clause |
| pkg:golang/stdlib@go1.25.0 | stdlib | go1.25.0 | BSD-3-Clause |
| pkg:npm/%40babel/runtime@7.22.15 | @babel/runtime | 7.22.15 | MIT |
| pkg:npm/%40popperjs/core@2.11.8 | @popperjs/core | 2.11.8 | MIT |
| pkg:npm/%40react-aria/ssr@3.8.0 | @react-aria/ssr | 3.8.0 | Apache-2.0 |
| pkg:npm/%40restart/hooks@0.4.11 | @restart/hooks | 0.4.11 | MIT |
| pkg:npm/%40restart/ui@1.6.6 | @restart/ui | 1.6.6 | MIT |
| pkg:npm/%40swc/helpers@0.5.2 | @swc/helpers | 0.5.2 | Apache-2.0 |
| pkg:npm/%40tanstack/query-core@5.108.9 | @tanstack/query-core | 5.108.9 | MIT |
| pkg:npm/%40tanstack/react-query@5.108.9 | @tanstack/react-query | 5.108.9 | MIT |
| pkg:npm/%40types/prop-types@15.7.5 | @types/prop-types | 15.7.5 | MIT |
| pkg:npm/%40types/react-transition-group@4.4.6 | @types/react-transition-group | 4.4.6 | MIT |
| pkg:npm/%40types/react@18.2.21 | @types/react | 18.2.21 | MIT |
| pkg:npm/%40types/scheduler@0.16.3 | @types/scheduler | 0.16.3 | MIT |
| pkg:npm/%40types/warning@3.0.0 | @types/warning | 3.0.0 | MIT |
| pkg:npm/bootstrap-switch-button-react@1.2.0 | bootstrap-switch-button-react | 1.2.0 | MIT |
| pkg:npm/bootstrap@5.3.1 | bootstrap | 5.3.1 | MIT |
| pkg:npm/classnames@2.3.2 | classnames | 2.3.2 | MIT |
| pkg:npm/clsx@1.2.1 | clsx | 1.2.1 | MIT |
| pkg:npm/clsx@2.0.0 | clsx | 2.0.0 | MIT |
| pkg:npm/csstype@3.1.2 | csstype | 3.1.2 | MIT |
| pkg:npm/dequal@2.0.3 | dequal | 2.0.3 | MIT |
| pkg:npm/dom-helpers@5.2.1 | dom-helpers | 5.2.1 | MIT |
| pkg:npm/invariant@2.2.4 | invariant | 2.2.4 | MIT |
| pkg:npm/js-tokens@4.0.0 | js-tokens | 4.0.0 | MIT |
| pkg:npm/loose-envify@1.4.0 | loose-envify | 1.4.0 | MIT |
| pkg:npm/multiselect-react-dropdown@2.0.25 | multiselect-react-dropdown | 2.0.25 | MIT |
| pkg:npm/object-assign@4.1.1 | object-assign | 4.1.1 | MIT |
| pkg:npm/prop-types-extra@1.1.1 | prop-types-extra | 1.1.1 | MIT |
| pkg:npm/prop-types@15.8.1 | prop-types | 15.8.1 | MIT |
| pkg:npm/react-bootstrap@2.8.0 | react-bootstrap | 2.8.0 | MIT |
| pkg:npm/react-card-flip@1.2.0 | react-card-flip | 1.2.0 | MIT |
| pkg:npm/react-contexify@6.0.0 | react-contexify | 6.0.0 | MIT |
| pkg:npm/react-data-grid@7.0.0-beta.47 | react-data-grid | 7.0.0-beta.47 | MIT |
| pkg:npm/react-dom@18.2.0 | react-dom | 18.2.0 | MIT |
| pkg:npm/react-icons@4.11.0 | react-icons | 4.11.0 | MIT |
| pkg:npm/react-is@16.13.1 | react-is | 16.13.1 | MIT |
| pkg:npm/react-lifecycles-compat@3.0.4 | react-lifecycles-compat | 3.0.4 | MIT |
| pkg:npm/react-sidebar@3.0.2 | react-sidebar | 3.0.2 | MIT |
| pkg:npm/react-transition-group@4.4.5 | react-transition-group | 4.4.5 | BSD-3-Clause |
| pkg:npm/react@16.14.0 | react | 16.14.0 | MIT |
| pkg:npm/react@18.2.0 | react | 18.2.0 | MIT |
| pkg:npm/regenerator-runtime@0.14.0 | regenerator-runtime | 0.14.0 | MIT |
| pkg:npm/scheduler@0.23.0 | scheduler | 0.23.0 | MIT |
| pkg:npm/tslib@2.6.2 | tslib | 2.6.2 | 0BSD |
| pkg:npm/uncontrollable@7.2.1 | uncontrollable | 7.2.1 | MIT |
| pkg:npm/uncontrollable@8.0.4 | uncontrollable | 8.0.4 | MIT |
| pkg:npm/warning@4.0.3 | warning | 4.0.3 | MIT |

## Open

`<empty>`

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-12-15 | P051.0 | #45 | sbom afac05c |
| 2.1.1 | 2026-12-21 | P052.0 | #121 | sbom f7d0f1c |
| 3.1.1 | 2026-12-23 | P052.1 | #134 | sbom c8e2941 |
| 4.1.1 | 2026-12-24 | P0521.0 | #137 | sbom c0f21d6 |
