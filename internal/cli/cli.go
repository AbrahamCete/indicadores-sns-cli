// Package cli implements the indicadores-sns command line.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasns"
	"github.com/AbrahamCete/indicadores-sns-cli/internal/safe"
)

// App encapsulates CLI dependencies for testable execution.
type App struct {
	Version string
	Client  *inclasns.Client
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
	RunMCP  func(ctx context.Context, client *inclasns.Client, in io.Reader, out io.Writer) error
}

// Run executes the CLI command and returns a stable exit code (0/1/2/3).
func (a *App) Run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		return a.writeText(ctx, false, usageText)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "-h", "--help":
		if len(rest) > 0 {
			return a.usageError(ctx, EffectiveHumanFlag(rest), "unexpected argument for "+cmd)
		}
		return a.writeText(ctx, false, usageText)
	case "help":
		return a.runHelp(ctx, rest)
	case "version", "--version":
		return a.runVersion(ctx, rest)
	case "mcp":
		return a.runMCP(ctx, rest)
	case "waiting-lists":
		return a.runWaitingLists(ctx, rest)
	case "indicators":
		return a.runIndicators(ctx, rest)
	case "indicator":
		return a.runIndicator(ctx, rest)
	case "compare":
		return a.runCompare(ctx, rest)
	case "ranking":
		return a.runRanking(ctx, rest)
	case "sheet":
		return a.runSheet(ctx, rest)
	}
	return a.usageError(ctx, EffectiveHumanFlag(args), fmt.Sprintf("unknown command %s (run 'indicadores-sns help' for usage)", safe.QuoteInput(cmd)))
}

func (a *App) usageError(ctx context.Context, human bool, msg string) int {
	return writeError(ctx, a.Stderr, human, &inclasns.ValidationError{Message: msg})
}

func (a *App) writeText(ctx context.Context, human bool, text string) int {
	if err := writeBytesContext(ctx, a.Stdout, []byte(text)); err != nil {
		return writeError(ctx, a.Stderr, human, err)
	}
	return ExitOK
}

func (a *App) runHelp(ctx context.Context, args []string) int {
	switch {
	case len(args) == 0:
		return a.writeText(ctx, false, usageText)
	case len(args) > 1:
		return a.usageError(ctx, EffectiveHumanFlag(args), "help accepts at most one command name")
	}
	text, ok := commandHelp[args[0]]
	if !ok {
		return a.usageError(ctx, EffectiveHumanFlag(args), "unknown help topic "+safe.QuoteInput(args[0]))
	}
	return a.writeText(ctx, false, text)
}

func (a *App) runVersion(ctx context.Context, args []string) int {
	c := newCommand("version", args)
	if err := c.parse(args); err != nil {
		return writeError(ctx, a.Stderr, c.human, err)
	}
	if c.human {
		return a.writeText(ctx, true, "indicadores-sns-cli "+safe.SanitizeText(a.Version)+"\n")
	}
	if err := writeJSON(ctx, a.Stdout, map[string]string{"name": "indicadores-sns-cli", "version": a.Version}); err != nil {
		return writeError(ctx, a.Stderr, false, err)
	}
	return ExitOK
}

func (a *App) runMCP(ctx context.Context, args []string) int {
	if len(args) > 0 {
		return a.usageError(ctx, EffectiveHumanFlag(args), "mcp does not accept arguments")
	}
	if a.RunMCP == nil {
		return writeError(ctx, a.Stderr, false, errors.New("MCP server runner is not configured"))
	}
	if err := a.RunMCP(ctx, a.Client, a.Stdin, a.Stdout); err != nil {
		return writeError(ctx, a.Stderr, false, err)
	}
	return ExitOK
}

// command declares the flags of one subcommand once and parses them strictly.
type command struct {
	fs        *flag.FlagSet
	boolFlags map[string]bool
	valFlags  map[string]bool
	ints      []intFlag
	human     bool
	timeout   time.Duration
	operands  []string // names of the required positional arguments
	arguments []string
}

type intFlag struct {
	name string
	raw  string
	dst  *int
}

// newCommand registers --human. The flag starts at its effective value so that parse
// errors already use the requested output mode.
func newCommand(name string, args []string) *command {
	c := &command{fs: flag.NewFlagSet(name, flag.ContinueOnError), boolFlags: map[string]bool{}, valFlags: map[string]bool{}}
	c.fs.SetOutput(io.Discard)
	c.boolean(&c.human, "human")
	c.human = EffectiveHumanFlag(args)
	return c
}

// newQuery is newCommand for commands that use the network, which have --timeout.
func newQuery(name string, args []string) *command {
	c := newCommand(name, args)
	c.fs.DurationVar(&c.timeout, "timeout", inclasns.DefaultTimeout, "")
	c.allow("timeout")
	return c
}

func (c *command) allow(name string) {
	c.valFlags["--"+name], c.valFlags["-"+name] = true, true
}

func (c *command) boolean(dst *bool, name string) {
	c.fs.BoolVar(dst, name, false, "")
	c.boolFlags["--"+name], c.boolFlags["-"+name] = true, true
}

func (c *command) text(dst *string, name string) {
	c.fs.StringVar(dst, name, "", "")
	c.allow(name)
}

// integer registers a strict base-10 integer. dst keeps its value if the flag is absent.
func (c *command) integer(dst *int, name string) {
	c.ints = append(c.ints, intFlag{name: name, dst: dst})
	c.fs.Func(name, "", func(raw string) error {
		for i := range c.ints {
			if c.ints[i].name == name {
				c.ints[i].raw = raw
			}
		}
		return nil
	})
	c.allow(name)
}

// paging registers --limit and --offset.
func (c *command) paging(limit, offset *int) {
	*limit = inclasns.DefaultLimit
	c.integer(limit, "limit")
	c.integer(offset, "offset")
}

func (c *command) parse(args []string) error {
	pos, err := parseFlags(c.fs, args, c.boolFlags, c.valFlags)
	if err != nil {
		return err
	}
	switch {
	case len(c.operands) == 0 && len(pos) > 0:
		return &inclasns.ValidationError{Message: fmt.Sprintf("%s does not accept positional arguments (run 'indicadores-sns help %s')", c.fs.Name(), c.fs.Name())}
	case len(pos) != len(c.operands):
		return &inclasns.ValidationError{Message: fmt.Sprintf("%s requires exactly: %s (run 'indicadores-sns help %s')", c.fs.Name(), strings.Join(c.operands, ", "), c.fs.Name())}
	}
	for i, name := range c.operands {
		if err := validateFlagValue(name, pos[i]); err != nil {
			return err
		}
	}
	c.arguments = pos
	if c.valFlags["--timeout"] && c.timeout <= 0 {
		return &inclasns.ValidationError{Message: "--timeout must be greater than 0"}
	}
	for _, f := range c.ints {
		if f.raw == "" {
			continue
		}
		if *f.dst, err = parseStrictBase10Int(f.raw, f.name); err != nil {
			return err
		}
		if *f.dst == 0 && (f.name == "year" || f.name == "from" || f.name == "to") {
			return &inclasns.ValidationError{Message: fmt.Sprintf("--%s must be a year such as 2024", f.name)}
		}
	}
	return nil
}

// runQuery fetches a result within the command timeout and writes it as JSON or text.
func runQuery[T any](ctx context.Context, a *App, c *command, fetch func(context.Context) (T, error), render func(*humanWriter, T)) int {
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := fetch(reqCtx)
	if err == nil {
		if c.human {
			var h humanWriter
			render(&h, res)
			err = writeBytesContext(reqCtx, a.Stdout, h.buf.Bytes())
		} else {
			err = writeJSON(reqCtx, a.Stdout, res)
		}
	}
	if err != nil {
		return writeError(ctx, a.Stderr, c.human, err)
	}
	return ExitOK
}

const indicatorOperand = "indicator id or code"

func (a *App) runWaitingLists(ctx context.Context, args []string) int {
	var q inclasns.WaitingListsQuery
	c := newQuery("waiting-lists", args)
	c.text(&q.Regions, "ccaa")
	c.integer(&q.Year, "year")
	if err := c.parse(args); err != nil {
		return writeError(ctx, a.Stderr, c.human, err)
	}
	return runQuery(ctx, a, c, func(ctx context.Context) (*inclasns.WaitingListsResult, error) { return a.Client.WaitingLists(ctx, q) }, renderWaitingLists)
}

func (a *App) runIndicators(ctx context.Context, args []string) int {
	var q inclasns.IndicatorsQuery
	c := newQuery("indicators", args)
	c.text(&q.Search, "search")
	c.text(&q.Domain, "domain")
	c.paging(&q.Limit, &q.Offset)
	if err := c.parse(args); err != nil {
		return writeError(ctx, a.Stderr, c.human, err)
	}
	return runQuery(ctx, a, c, func(ctx context.Context) (*inclasns.IndicatorsResult, error) { return a.Client.Indicators(ctx, q) }, renderIndicators)
}

func (a *App) runIndicator(ctx context.Context, args []string) int {
	var q inclasns.SeriesQuery
	c := newQuery("indicator", args)
	c.operands = []string{indicatorOperand}
	c.text(&q.Regions, "ccaa")
	c.integer(&q.From, "from")
	c.integer(&q.To, "to")
	c.text(&q.Sex, "sex")
	if err := c.parse(args); err != nil {
		return writeError(ctx, a.Stderr, c.human, err)
	}
	q.Indicator = c.arguments[0]
	return runQuery(ctx, a, c, func(ctx context.Context) (*inclasns.SeriesResult, error) { return a.Client.Series(ctx, q) }, renderSeries)
}

func (a *App) runCompare(ctx context.Context, args []string) int {
	var q inclasns.CompareQuery
	c := newQuery("compare", args)
	c.operands = []string{indicatorOperand, "first region", "second region"}
	c.integer(&q.Year, "year")
	if err := c.parse(args); err != nil {
		return writeError(ctx, a.Stderr, c.human, err)
	}
	q.Indicator, q.First, q.Second = c.arguments[0], c.arguments[1], c.arguments[2]
	return runQuery(ctx, a, c, func(ctx context.Context) (*inclasns.CompareResult, error) { return a.Client.Compare(ctx, q) }, renderCompare)
}

func (a *App) runRanking(ctx context.Context, args []string) int {
	var q inclasns.RankingQuery
	c := newQuery("ranking", args)
	c.operands = []string{indicatorOperand}
	c.integer(&q.Year, "year")
	if err := c.parse(args); err != nil {
		return writeError(ctx, a.Stderr, c.human, err)
	}
	q.Indicator = c.arguments[0]
	return runQuery(ctx, a, c, func(ctx context.Context) (*inclasns.RankingResult, error) { return a.Client.Ranking(ctx, q) }, renderRanking)
}

func (a *App) runSheet(ctx context.Context, args []string) int {
	c := newQuery("sheet", args)
	c.operands = []string{indicatorOperand}
	if err := c.parse(args); err != nil {
		return writeError(ctx, a.Stderr, c.human, err)
	}
	return runQuery(ctx, a, c, func(ctx context.Context) (*inclasns.SheetResult, error) { return a.Client.Sheet(ctx, c.arguments[0]) }, renderSheet)
}
