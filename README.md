# fruityvice

A command line for Fruityvice.

`fruityvice` is a single pure-Go binary. It reads public fruit data from
fruityvice.com over plain HTTPS, shapes it into clean records, and prints output
that pipes into the rest of your tools. No API key, nothing to run alongside it.

The same package is also a [resource-URI driver](#use-it-as-a-resource-uri-driver),
so a host program like [ant](https://github.com/tamnd/ant) can address
fruityvice as `fruityvice://` URIs.

## Install

```bash
go install github.com/tamnd/fruityvice-cli/cmd/fruityvice@latest
```

Or grab a prebuilt binary from the [releases](https://github.com/tamnd/fruityvice-cli/releases), or run
the container image:

```bash
docker run --rm ghcr.io/tamnd/fruityvice:latest --help
```

## Usage

```bash
fruityvice all                         # list all 49 fruits
fruityvice fruit apple                 # get one fruit by name
fruityvice fruit Banana -o json        # as JSON, ready for jq
fruityvice family Rosaceae             # fruits by plant family
fruityvice genus Malus                 # fruits by plant genus
fruityvice order Rosales               # fruits by plant order
fruityvice all --fields name,calories  # pick columns
fruityvice --help                      # the whole command tree
```

Every command shares one output contract: `-o table|json|jsonl|csv|tsv|url|raw`,
`--fields` to pick columns, `--template` for a custom line, and `-n` to limit.
The default adapts to where output goes (a table on a terminal, JSONL in a
pipe), so the same command reads well by hand and parses cleanly downstream.

## Serve it

The same operations are available over HTTP and as an MCP tool set for agents,
with no extra code:

```bash
fruityvice serve --addr :7777    # GET /v1/all  returns NDJSON
fruityvice mcp                   # speak MCP over stdio
```

## Use it as a resource-URI driver

`fruityvice` registers a `fruityvice` domain the way a program registers a
database driver with `database/sql`. A host enables it with one blank import:

```go
import _ "github.com/tamnd/fruityvice-cli/fruityvice"
```

Then [ant](https://github.com/tamnd/ant) (or any program that links the package)
dereferences `fruityvice://` URIs without knowing anything about the API:

```bash
ant get fruityvice://fruit/apple   # fetch the fruit record
ant url fruityvice://fruit/apple   # the live https URL
```

## Development

```
cmd/fruityvice/   thin main: hands cli.NewApp to kit.Run
cli/              assembles the kit App from the fruityvice domain
fruityvice/       the library: HTTP client, data models, and domain.go (the driver)
docs/             tago documentation site
```

```bash
make build      # ./bin/fruityvice
make test       # go test ./...
make vet        # go vet ./...
```

## Releasing

Push a version tag and GitHub Actions runs GoReleaser, which builds the
archives, Linux packages, the multi-arch GHCR image, checksums, SBOMs, and a
cosign signature:

```bash
git tag v0.1.0
git push --tags
```

The Homebrew and Scoop steps self-disable until their tokens exist, so the first
release works with no extra secrets.

## License

Apache-2.0. See [LICENSE](LICENSE).
