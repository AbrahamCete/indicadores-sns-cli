package cli

import "github.com/AbrahamCete/indicadores-sns-cli/internal/inclasns"

const usageText = `indicadores-sns - waiting lists and key indicators of the Spanish National Health System: CLI and read-only stdio MCP server

Usage:
  indicadores-sns <command> [flags]

Commands:
  waiting-lists                     Waiting lists for surgery and specialists by region
  indicators                        Search the 186 indicators
  indicator <indicator>             Yearly values of one indicator
  compare <indicator> <ccaa> <ccaa> Compare two regions
  ranking <indicator>               Order the regions by value
  sheet <indicator>                 Definition, formula, and source of one indicator
  mcp                               Run the read-only JSON-RPC 2.0 MCP server over stdio
  version                           Print the CLI version
  help [command]                    Show general or per-command help

<indicator> is an id such as 160, or a code of exactly four digits such as 8200.
<ccaa> is a Spanish name or a code, such as Madrid or MD.

Common flags:
  --human              Terminal-safe text with a Source footer (default: JSON)
  --timeout <dur>      Deadline for the whole command (default: 60s)

Environment:
  INDICADORES_SNS_BASE_URL  Loopback-only override for testing (http://localhost:<port>,
                            127.0.0.1, or [::1]); blank or other values fail with exit code 2.

Source:
  ` + inclasns.AttributionText + `
  ` + inclasns.TermsURL + `

Exit codes:
  0  Success, including a selection without figures
  1  Upstream, network, rate-limit (403/429), malformed response, or output error
  2  Invalid arguments or invalid INDICADORES_SNS_BASE_URL
  3  INCLASNS has no such indicator
`

const commonHelp = "  --human                Text output instead of JSON\n" +
	"  --timeout <dur>        Deadline for the whole command (default 60s)\n"

const regionsHelp = "  --ccaa <list>          Regions separated by commas, as names or codes (Madrid,CT), or all.\n" +
	"                         Default: Spain.\n"

const yearHelp = "  --year <yyyy>          Year of the figures, 1990..2025. Default: the latest one.\n"

var commandHelp = map[string]string{
	"waiting-lists": "Usage: indicadores-sns waiting-lists [--ccaa <list>] [--year <yyyy>]\n" +
		"Show the mean wait, the percentage of patients over the reference time, and the patients\n" +
		"per 1,000 inhabitants, for non-urgent surgery and for the first visit to a specialist.\n" +
		"Indicators 354, 355, and 356 have the waits for three single procedures.\n\n" +
		regionsHelp + yearHelp + commonHelp,
	"indicators": "Usage: indicadores-sns indicators [--search <text>] [--domain <text>]\n" +
		"List the indicators, which have Spanish names.\n\n" +
		"  --search <text>        Every word must start a word of the name, description, domain, or\n" +
		"                         group. Case and accents are ignored.\n" +
		"  --domain <text>        Words of a heading, such as mortalidad, accesibilidad, or gasto\n" +
		"  --limit <n>            Rows per page, 1..200 (default 50)\n" +
		"  --offset <n>           Matching rows to skip (default 0)\n" + commonHelp,
	"indicator": "Usage: indicadores-sns indicator <indicator> [filters]\n" +
		"Show the yearly values of one indicator. Exit code 3 means that it does not exist.\n\n" +
		regionsHelp +
		"  --from <yyyy>          First year, 1990..2025. Default: the first one published.\n" +
		"  --to <yyyy>            Last year, 1990..2025. Default: the latest one published.\n" +
		"  --sex <sex>            total, men, or women. Default: total, or women for the three\n" +
		"                         indicators published for women only.\n" + commonHelp,
	"compare": "Usage: indicadores-sns compare <indicator> <ccaa> <ccaa> [--year <yyyy>]\n" +
		"Compare two regions, with Spain as a reference. Quote names with spaces.\n\n" + yearHelp + commonHelp,
	"ranking": "Usage: indicadores-sns ranking <indicator> [--year <yyyy>]\n" +
		"Order the regions from the highest value to the lowest. The highest value is not always\n" +
		"the best one.\n\n" + yearHelp + commonHelp,
	"sheet": "Usage: indicadores-sns sheet <indicator>\n" +
		"Show the technical sheet: definition, formula, observations, periodicity, and source.\n\n" + commonHelp,
	"mcp":     "Usage: indicadores-sns mcp\nRun the read-only JSON-RPC 2.0 MCP server over stdin/stdout (one JSON message per line).\n",
	"version": "Usage: indicadores-sns version [--human]\nPrint the CLI version.\n",
	"help":    "Usage: indicadores-sns help [command]\nShow general help or the help of one command.\n",
}
