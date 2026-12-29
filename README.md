# go-ocsf

<!-- ocsf-version:start -->
[![OCSF version](https://img.shields.io/badge/OCSF-1.9.0-blue)](https://github.com/ocsf/ocsf-schema/tree/1.9.0)
<!-- ocsf-version:end -->
[![Schema updates](https://github.com/govaguard/go-ocsf/actions/workflows/update-schemas.yml/badge.svg)](https://github.com/govaguard/go-ocsf/actions/workflows/update-schemas.yml)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

Generated Go structs for [OCSF](https://github.com/ocsf/ocsf-schema), mirroring
upstream's `events/`, `objects/`, and `profiles/` structure. Requires Go 1.27.
Extensions are not yet supported.

Checks for new stable OCSF versions nightly, regenerates models, and tags updates.

## License

[Apache 2.0](LICENSE). Upstream OCSF notices are retained in
[`third_party/ocsf-schema/`](third_party/ocsf-schema/).
