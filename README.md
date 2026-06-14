# kvant-mccme

Browse the [Kvant](http://kvant.mccme.ru/) journal archive (kvant.mccme.ru) from the command line. Kvant is a Russian math and physics journal for high school students published since 1970.

`kvant-mccme` is a single pure-Go binary. No API key required.

## Install

```bash
go install github.com/tamnd/kvant-mccme-cli/cmd/kvant-mccme@latest
```

Or grab a prebuilt binary from the [releases](https://github.com/tamnd/kvant-mccme-cli/releases), or run the container image:

```bash
docker run --rm ghcr.io/tamnd/kvant-mccme:latest --help
```

## Usage

```bash
# List all issues in the archive
kvant-mccme issues

# List issues from a specific year
kvant-mccme issues --year 1985

# List articles in the first issue of 1970
kvant-mccme articles --year 1970 --issue 1

# List articles in JSON
kvant-mccme articles --year 2001 --issue 6 -o json

# Export as CSV
kvant-mccme articles --year 1985 --issue 3 -o csv

# Table output
kvant-mccme articles --year 1970 --issue 1 -o table
```

## Commands

| Command | Description |
|---------|-------------|
| `issues` | List all issues in the Kvant journal archive |
| `articles` | List articles from a Kvant journal issue |
| `version` | Show version information |

## Issues flags

```
-y, --year int    filter to a specific year (e.g. 1985)
```

## Articles flags

```
-y, --year int    4-digit year (e.g. 1970) (required)
-i, --issue int   issue number 1-12 (required)
```

Available years: 1970-1980, 1982-1990, 1992-2003.

## Global flags

```
-o, --output string    output format: table|json|jsonl|csv|tsv|url|raw (default "auto")
-n, --limit int        limit number of records (0 = all)
    --fields strings   comma-separated columns to include
    --no-header        omit header row
    --template string  Go text/template per record
    --timeout duration per-request timeout (default 30s)
    --delay duration   minimum spacing between requests
    --retries int      retry attempts on 429/5xx (default 3)
```

## License

Apache-2.0. See [LICENSE](LICENSE).
