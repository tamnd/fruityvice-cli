---
title: "Resource URIs"
description: "Use fruityvice as a database/sql-style driver so a host program can address fruits as fruityvice:// URIs."
weight: 20
---

`fruityvice` is a command line, but the `fruityvice` Go package is also a
small driver that makes fruit data addressable as a resource URI. A host
program registers it the way a program registers a database driver with
`database/sql`, then dereferences `fruityvice://` URIs without knowing
anything about how the API works.

The host that does this today is [ant](https://github.com/tamnd/ant), a single
binary that puts one URI namespace over a family of site tools. The examples
below use `ant`; any program that links the package gets the same behaviour.

## Mounting the driver

A host enables the driver with one blank import, exactly like `import _
"github.com/lib/pq"`:

```go
import _ "github.com/tamnd/fruityvice-cli/fruityvice"
```

The package's `init` registers a domain with the scheme `fruityvice` for the
host `fruityvice.com`. The standalone `fruityvice` binary does not change.

## Addressing records

A URI is `scheme://authority/id`. The `fruit` type is the one resolver:

| URI | What it is |
| -------------------------------- | --------------------------------------- |
| `fruityvice://fruit/apple` | the Apple fruit record, by name |
| `fruityvice://fruit/6` | the Apple fruit record, by numeric id |

```bash
ant get fruityvice://fruit/apple      # the fruit record
ant url fruityvice://fruit/apple      # the live https URL
ant resolve https://fruityvice.com/api/fruit/apple  # pasted link to URI
```

## Why this is the same code

The driver and the binary share one definition per operation. A resolver op
answers both `fruityvice fruit apple` on the command line and `ant get
fruityvice://fruit/apple` through a host, from the same handler and the same
client. There is no second implementation to keep in step.
