# go-ocsf

<!-- ocsf-version:start -->
[![OCSF version](https://img.shields.io/badge/OCSF-1.9.0-blue)](https://github.com/ocsf/ocsf-schema/tree/1.9.0)

Generated Go models for [OCSF](https://github.com/ocsf/ocsf-schema), currently
version **1.9.0**. Requires **Go 1.27**.
<!-- ocsf-version:end -->

[![Schema updates](https://github.com/govaguard/go-ocsf/actions/workflows/update-schemas.yml/badge.svg)](https://github.com/govaguard/go-ocsf/actions/workflows/update-schemas.yml)

## Layout

Each generated model follows its upstream schema file's path, replacing `.json`
with `.go`. Directories are Go packages:

```text
ocsf-schema                               go-ocsf
objects/process.json                   -> objects/process.go
objects/user.json                      -> objects/user.go
events/base_event.json                 -> events/base_event.go
events/system/process_activity.json    -> events/system/process_activity.go
profiles/cloud.json                    -> profiles/cloud.go
```

All core objects, events (including category base events), and profiles are
included. Event type names have an `Event` suffix. Object and profile names use
Go-style exported names. Shared object types live in the `objects` package;
inheritance is flattened, avoiding cross-category imports.

```go
import (
    "encoding/json"

    "github.com/govaguard/go-ocsf/events/system"
    "github.com/govaguard/go-ocsf/objects"
)

func decode(data []byte) (*system.ProcessActivityEvent, error) {
    var event system.ProcessActivityEvent
    if err := json.Unmarshal(data, &event); err != nil {
        return nil, err
    }
    event.Process = &objects.Process{}
    return &event, nil
}
```

## Regenerate

Use a local upstream checkout. For reproducible output, use the commit recorded
in `schema-version.json` (the checkout command below uses `jq`):

```sh
git clone https://github.com/ocsf/ocsf-schema.git /tmp/ocsf-schema
git -C /tmp/ocsf-schema checkout "$(jq -r .commit schema-version.json)"
go run ./cmd/ocsfgen -schema /tmp/ocsf-schema -out .
go test ./...
```

`-out` is a directory, not a filename. Generated output is deterministic and is
committed so consumers do not need the generator or the upstream checkout.
The generator overwrites matching files but does not delete obsolete files when
switching schema versions; remove obsolete generated files when upgrading manually.

## Nightly schema updates

`.github/workflows/update-schemas.yml` checks upstream **stable tags** every night
at **03:17 UTC** and can also be started with **Run workflow**. Prerelease tags
are ignored. The updater is implemented in Go, not a separate scripting language:

```sh
go run ./cmd/ocsfupdate
```

Run it from the repository root with Go and Git installed. It selects the newest
stable version, checks out its exact commit, generates models, removes obsolete
generator-owned files, refreshes upstream licensing notices, and updates
`schema-version.json` and the OCSF badge above. It never downgrades the schema or
overwrites handwritten Go files. Local runs do not commit, tag, or push.

In Actions, tests and vet must pass before the bot commits the update to the
default branch and creates an annotated **`ocsf-vX.Y.Z`** snapshot tag. The first
successful run also tags the current version if its tag is missing. These tags
identify OCSF snapshots; they are not semantic-versioned Go module releases.

The workflow requires `GITHUB_TOKEN` contents-write permission and repository
rules that allow the bot to push commits and tags. Protected branches may require
a PR-based process instead. Pushes made with `GITHUB_TOKEN` do not trigger other
push-based workflows; tests run inside this workflow before publication.

## Model semantics and current scope

- JSON field names match upstream attribute names.
- Optional scalar values are pointers, preserving explicit zero/false values.
- Objects use pointers; arrays use slices. Generic objects preserve arbitrary
  members using `map[string]json.RawMessage`.
- Timestamps remain epoch-millisecond integers; datetime values remain strings.
- Included profile fields appear on the corresponding objects/events and are
  optional unless explicitly made unconditional by the schema.
- Enum fields remain their underlying types; enum constants and runtime schema
  validation are not generated yet. Required tags do not enforce validation.
- Extensions are not yet generated. This library currently covers the core
  `objects/`, `events/`, and `profiles/` trees, not extension-specific schemas.
- Non-model source files (dictionary, categories, metaschemas, and templates)
  are generator inputs or schema metadata, not standalone event/object structs.

OCSF source licensing and notices are retained in `third_party/ocsf-schema/`.
