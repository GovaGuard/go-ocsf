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

## Usage

`ocsf.Unmarshal` decodes an event of any class, choosing the Go type from
`class_uid`. `ocsf.Marshal` fills in `category_uid`, `class_uid` and `type_uid`
when they are zero:

```go
data, err := ocsf.Marshal(application.APIActivityEvent{ActivityID: 1, Time: now})
// {"activity_id":1,"category_uid":6,"class_uid":6003,"type_uid":600301,...}

event, err := ocsf.Unmarshal(data)
switch e := event.(type) {
case *application.APIActivityEvent:
	// use e
}
```

`ocsf.New(classUID)` returns a zero event for a class. Every concrete event type
implements `ocsf.Event`. For a known type, plain `encoding/json` also works.

## License

[Apache 2.0](LICENSE). Upstream OCSF notices are retained in
[`third_party/ocsf-schema/`](third_party/ocsf-schema/).
