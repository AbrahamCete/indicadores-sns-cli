# indicadores-sns-cli

Command line tool and read-only MCP server for the waiting lists and the 186 key indicators
of the Spanish National Health System, by region. The data comes from
[INCLASNS](https://inclasns.sanidad.gob.es/), published by the Ministry of Health.

It has no dependencies outside the Go standard library, needs no API key, and never writes
to disk.

## Install

```bash
CGO_ENABLED=0 go build -o indicadores-sns ./cmd/indicadores-sns   # Go 1.24 or later
```

Releases provide archives for Linux, macOS, and Windows (`amd64` and `arm64`) with
`checksums.txt`.

## Usage

```bash
# Waiting lists for surgery and for the first visit to a specialist
indicadores-sns waiting-lists --human
indicadores-sns waiting-lists --ccaa madrid,cataluña,ES --year 2024

# Find an indicator, and read its definition
indicadores-sns indicators --search "espera quirurgica"
indicadores-sns indicators --domain mortalidad
indicadores-sns sheet 160

# Its history, a comparison, and an ordered list of regions
indicadores-sns indicator 160 --ccaa ES,andalucia --from 2015
indicadores-sns indicator 12 --sex women
indicadores-sns compare 160 madrid "castilla y león"
indicadores-sns ranking 160 --year 2025
```

Output is JSON. Add `--human` for text. Run `indicadores-sns help <command>` for every flag.

| Argument | Meaning |
| --- | --- |
| indicator | An id (`160`), or a code of exactly four digits (`8200`). They are different keys: `10` and `0010` are two indicators. |
| region | A Spanish name or a code (`Madrid`, `MD`). `--ccaa` accepts a list separated by commas, or `all`. The default is Spain. |
| `--year`, `--from`, `--to` | Years from 1990 to 2025. The default is the latest published one. |
| `--sex` | `total`, `men`, or `women` |
| `--timeout` | Deadline for the whole command (default `60s`) |

| Exit code | Meaning |
| --- | --- |
| `0` | Success, including a selection without figures |
| `1` | Upstream, network, rate limit (`403`/`429`), malformed response, or output error |
| `2` | Invalid arguments or invalid `INDICADORES_SNS_BASE_URL` |
| `3` | INCLASNS has no such indicator |

## Read the data correctly

Every response has a `warnings` array with the caveats that apply to it:

- **Regions only.** INCLASNS has figures for Spain, the 17 autonomous communities, Ceuta, and
  Melilla. It has none for hospitals or provinces. Seven indicators cover Spain only.
- **`null` is not zero.** INCLASNS writes missing figures as `"NaN"`. They become `null`.
- **Sex.** 77 indicators have no figures by sex; asking for them gives `null` and a warning.
  Twelve more have them for Spain but not for its regions. Three are published for women
  only, and use `women` by default.
- **The latest waiting list year may be a June figure.** The ministry shows the situation of
  30 June until it publishes the one of 31 December. The data has only the year; the news
  panel of [INCLASNS](https://inclasns.sanidad.gob.es/main) gives the cut-off date.
- **Andalucía changed its count in December 2018.** This breaks the series of the mean waits
  and of the patients per 1,000 inhabitants, for Andalucía and for Spain.
- **Other breaks.** `indicator` warns with `series_break` when the ministry records a break in
  the observations of the indicator. `sheet` shows the text.
- **Notes.** `indicator`, `compare`, and `ranking` include the official notes on the figures
  that they show, such as a value of 2015 that is really the one of 2014.
- **No specialties.** Waiting lists by medical specialty are only in a
  [PDF of the ministry](https://www.sanidad.gob.es/estadEstudios/estadisticas/inforRecopilaciones/docs/LISTAS_PUBLICACION_jun2026.pdf),
  which this tool links and does not read.
- **A rank is not a grade.** `ranking` puts the highest value first, also when it is the worst.
- **Units are in the names.** INCLASNS leaves the unit field empty for every indicator.
- **Source addresses can be dead.** `data_source_url` is shown as published. The one of the
  waiting lists returned HTTP 404 in December 2026.

## How the catalogue is kept

INCLASNS documents a [REST API](https://inclasns.sanidad.gob.es/doc/api) that needs a key
given by its administrator. This tool does not use it: it reads the public export of the
site, which needs no key. That export is not documented. It expects internal ids for
indicators, regions, and years, and ignores the filters that it does not understand. This
tool embeds the ids seen on 25 December 2026, and rejects any response whose indicator code,
region, year, or breakdown is not the requested one. Names and definitions are always read
from the service. New indicators need a new version; a new year appears without one in the
queries for the latest year. The live test compares the embedded ids with the site.

## MCP server

`indicadores-sns mcp` serves newline-delimited JSON-RPC 2.0 over stdio.

```json
{ "mcpServers": { "indicadores-sns": { "command": "indicadores-sns", "args": ["mcp"] } } }
```

| Tool | Command |
| --- | --- |
| `sns_waiting_lists` | `waiting-lists` |
| `sns_search_indicators` | `indicators` |
| `sns_indicator_series` | `indicator` |
| `sns_compare_regions` | `compare` |
| `sns_indicator_sheet` | `sheet` |

All tools are read-only. Frames are limited to 2 MiB in both directions. Input also has to
fit in a 1 MiB queue, so the largest accepted request is slightly under 1 MiB.

## Network behaviour

- Only `GET` requests to one origin, over HTTP/1.1, with an honest `User-Agent`. A command
  makes at most two: the figures and the texts (0.5 MB). Redirects must keep the same
  origin, path, and query.
- One retry, only after HTTP `503`, and only if `Retry-After` is absent or at most five
  seconds. Nothing else is retried.
- Responses stay in the memory of the process: one hour for figures and six hours for texts
  (at most 64 responses and 16 MiB).
- JSON is limited while it is read: 4 MiB per response, 12 levels, 60,000 elements, and
  16 KiB per string (2 MiB for the texts, which arrive as one string).
- `INDICADORES_SNS_BASE_URL` replaces the origin for tests. It accepts only loopback
  addresses; blank or other values stop the program with exit code `2`.

## Development

```bash
gofmt -l .
go vet ./...
go test -race -cover -count=1 ./...
INDICADORES_SNS_LIVE=1 go test -v -count=1 -run TestLive ./internal/inclasns   # about 13 requests
```

## Licences

The code is under the [MIT licence](LICENSE).

Data source: Ministerio de Sanidad. S.G. Información Sanitaria. Indicadores Clave del Sistema
Nacional de Salud (INCLASNS). The [terms of use](https://inclasns.sanidad.gob.es/terms) allow
commercial and non-commercial reuse, with changes, if the source and the date of the last
update are cited and the meaning of the information is not distorted. The data
export has no update date, but INCLASNS lists its quarterly updates by source on
<https://inclasns.sanidad.gob.es/main>: that is the update date to cite. This is not an
official product of the ministry. See also the
[notice in Spanish](docs/reforma-digital-README.md).
