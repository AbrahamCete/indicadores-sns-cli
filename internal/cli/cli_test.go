package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasns"
	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasnstest"
)

type harness struct {
	app            *App
	srv            *inclasnstest.Server
	stdout, stderr bytes.Buffer
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{srv: inclasnstest.New(t)}
	h.app = &App{
		Version: "0.1.0",
		Client:  inclasns.NewClient(inclasns.WithBaseURL(h.srv.URL), inclasns.WithRetryDelay(0)),
		Stdin:   strings.NewReader(""),
		Stdout:  &h.stdout,
		Stderr:  &h.stderr,
	}
	return h
}

func (h *harness) run(args ...string) int {
	h.stdout.Reset()
	h.stderr.Reset()
	return h.app.Run(context.Background(), args)
}

var dataCommands = [][]string{
	{"waiting-lists", "--ccaa", "madrid,ES"},
	{"indicators", "--search", "espera"},
	{"indicator", "160", "--from", "2024"},
	{"compare", "160", "madrid", "Cataluña"},
	{"ranking", "8200"},
	{"sheet", "160"},
}

func TestDataCommandsJSONAndHuman(t *testing.T) {
	h := newHarness(t)
	for _, args := range dataCommands {
		t.Run(args[0], func(t *testing.T) {
			if code := h.run(args...); code != ExitOK || h.stderr.Len() != 0 {
				t.Fatalf("exit=%d stderr=%s", code, h.stderr.String())
			}
			var out struct {
				Warnings []inclasns.Warning `json:"warnings"`
				Source   inclasns.Source    `json:"source"`
			}
			if err := json.Unmarshal(h.stdout.Bytes(), &out); err != nil || out.Source.Provider != inclasns.AttributionText || out.Warnings == nil {
				t.Fatalf("output = %s, %v", h.stdout.String(), err)
			}
			if code := h.run(append(args, "--human")...); code != ExitOK {
				t.Fatalf("human exit=%d stderr=%s", code, h.stderr.String())
			}
			assertFooter(t, h.stdout.String())
		})
	}
}

func assertFooter(t *testing.T, human string) {
	t.Helper()
	for _, want := range []string{"Source: " + inclasns.AttributionText, inclasns.TermsURL, "Retrieved: ", "loopback override active"} {
		if !strings.Contains(human, want) {
			t.Fatalf("output lacks %q:\n%s", want, human)
		}
	}
}

func TestHumanOutput(t *testing.T) {
	h := newHarness(t)
	for args, want := range map[string][]string{
		"waiting-lists --ccaa ceuta,ES": {"160 (code 8200) | Tiempo medio de espera", "Ceuta (CE) | 2025 | N/A", "España (ES) | 2025 | 121.92", "Ceuta (CE) | N/A | N/A", "[specialty_breakdown_in_pdf]"},
		"indicators --search 160":       {"Matched: 1", "Sistema sanitario > Accesibilidad | sex: total_only | coverage: spain_and_regions"},
		"indicators --limit 1":          {"Next page: --offset 1", "1 (code 1000) | N/A"},
		"indicator 12":                  {"Sex: total", "  2024  49", "Note for 2024, all regions: Ruptura de serie"},
		"indicator 12 --ccaa AR":        {"no figures", "Note for 2023, Aragón: Dato de 2022"},
		"indicator 160 --sex men":       {"  2025  N/A", "[sex_breakdown_unavailable]"},
		"compare 160 MD CT":             {"Comunidad de Madrid (MD) | 2025 | 49.92", "Difference (first minus second): -92.08"},
		"compare 12 AR MD --year 2023":  {"Note for 2023, Aragón: Dato de 2022"},
		"ranking 12 --year 2023":        {"Note for 2023, Aragón: Dato de 2022"},
		"ranking 160":                   {"Year: 2025", "   1  Andalucía (AN) | 172.75", "España (ES) | 2025 | 121.92", "[rank_is_not_quality]"},
		"sheet 160":                     {"  a = Días de espera", "  Control <90 mm Hg", "Unit: N/A | number format: #", "Sheet: https://inclasns.sanidad.gob.es/indicator-sheet?id=160"},
		"sheet 12":                      {"Observations: N/A"},
	} {
		if code := h.run(append(strings.Fields(args), "--human")...); code != ExitOK {
			t.Fatalf("%s: exit=%d stderr=%s", args, code, h.stderr.String())
		}
		assertFooter(t, h.stdout.String())
		for _, w := range want {
			if !strings.Contains(h.stdout.String(), w) {
				t.Errorf("%s: output lacks %q:\n%s", args, w, h.stdout.String())
			}
		}
	}
}

func TestEveryFlagReachesTheQuery(t *testing.T) {
	h := newHarness(t)
	for _, tt := range []struct {
		args string
		want string
	}{
		{"waiting-lists --year 2024 --ccaa MD", `"value": 48.09`},
		{"indicators --search espera --domain accesibilidad --limit 1 --offset 1", `"id": 160,`},
		{"indicator 160 --from 2018 --to 2018 --ccaa ES", `"value": 129.01301311709923`},
		{"indicator 12 --sex men", `"value": 74.28033300705627`},
		{"compare 160 MD ES --year 2024", `"requested_year": 2024,`},
		{"ranking 160 --year 2024", `"year": 2024,`},
		{"sheet 0010", `"id": 199,`},
	} {
		if tt.args == "sheet 0010" {
			h.srv.SetBody(inclasnstest.DataPath, "["+inclasnstest.Entry(199, "0010", "")+"]")
		}
		if code := h.run(strings.Fields(tt.args)...); code != ExitOK || !strings.Contains(h.stdout.String(), tt.want) {
			t.Errorf("%s: exit=%d, lacks %s:\n%s%s", tt.args, code, tt.want, h.stdout.String(), h.stderr.String())
		}
	}
}

func TestMissingValuesAreNull(t *testing.T) {
	h := newHarness(t)
	h.run("waiting-lists", "--ccaa", "ceuta")
	if out := h.stdout.String(); !strings.Contains(out, `"value": null`) || strings.Contains(out, "NaN") || strings.Contains(out, `"value": 0`) {
		t.Errorf("JSON output = %s", out)
	}
}

func TestUpstreamTextIsMadeSafe(t *testing.T) {
	h := newHarness(t)
	h.srv.SetText("indicator.shortname.8200", "a\u0085\u202eb\tc")
	h.srv.SetText("indicator.description.8200", "\u001b]")
	h.srv.SetText("indicator.formula.8200", "\u001b]|SECOND")
	h.run("sheet", "160")
	if out := h.stdout.String(); strings.ContainsAny(out, "\u0085\u202e") || !strings.Contains(out, `\u202e`) {
		t.Errorf("JSON output = %q", out)
	}
	h.run("sheet", "160", "--human")
	out := h.stdout.String()
	if strings.ContainsAny(out, "\u0085\u202e\x1b") || !strings.Contains(out, "Short name: ab c\n") {
		t.Errorf("human output = %q", out)
	}
	// An unterminated escape hides only its own field.
	for _, want := range []string{"\n  SECOND\n", "Periodicity: Semestral", "Source: "} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestInvalidInputExitsTwoWithoutIO(t *testing.T) {
	h := newHarness(t)
	for name, args := range map[string][]string{
		"unknown command":      {"hospitals"},
		"unknown flag":         {"indicators", "--all"},
		"positional":           {"waiting-lists", "madrid"},
		"positional after --":  {"indicators", "--", "x"},
		"no indicator":         {"indicator"},
		"two indicators":       {"sheet", "160", "169"},
		"bad indicator":        {"sheet", "../160"},
		"long indicator":       {"sheet", "82000"},
		"compare one region":   {"compare", "160", "madrid"},
		"compare same region":  {"compare", "160", "madrid", "MD"},
		"unknown region":       {"compare", "160", "madrid", "Lisboa"},
		"region 33":            {"waiting-lists", "--ccaa", "33"},
		"empty region":         {"waiting-lists", "--ccaa", "madrid,,ES"},
		"BiDi region":          {"waiting-lists", "--ccaa", "a\u202eb"},
		"national indicator":   {"ranking", "105"},
		"empty search":         {"indicators", "--search", ""},
		"invisible search":     {"indicators", "--search", "\u200b"},
		"empty-folding search": {"indicators", "--search", "\u0301"},
		"control search":       {"indicators", "--search", "a\x07b"},
		"invalid UTF-8":        {"indicators", "--search", "a\xff"},
		"long search":          {"indicators", "--search", strings.Repeat("a", 101)},
		"unknown domain":       {"indicators", "--domain", "zzz"},
		"bad sex":              {"indicator", "160", "--sex", "hombres"},
		"inverted range":       {"indicator", "160", "--from", "2020", "--to", "2019"},
		"zero from":            {"indicator", "160", "--from", "0"},
		"zero to":              {"indicator", "160", "--to", "0"},
		"zero year":            {"ranking", "160", "--year", "0"},
		"early year":           {"ranking", "160", "--year", "1989"},
		"late year":            {"waiting-lists", "--year", "2026"},
		"repeated value flag":  {"ranking", "160", "--year", "2024", "--year", "2024"},
		"repeated alias":       {"ranking", "160", "--year", "2024", "-year=2024"},
		"repeated bool flag":   {"version", "--human", "--human=false"},
		"bad bool":             {"waiting-lists", "--human=maybe"},
		"flag without value":   {"waiting-lists", "--ccaa"},
		"flag eats flag":       {"waiting-lists", "--ccaa", "--human"},
		"zero limit":           {"indicators", "--limit", "0"},
		"large limit":          {"indicators", "--limit", "201"},
		"padded limit":         {"indicators", "--limit", "010"},
		"overflowing limit":    {"indicators", "--limit", "99999999999999999999"},
		"negative offset":      {"indicators", "--offset=-1"},
		"zero timeout":         {"waiting-lists", "--timeout", "0s"},
		"bad timeout":          {"waiting-lists", "--timeout", "soon"},
		"mcp arguments":        {"mcp", "--human"},
		"help topic":           {"help", "hospitals"},
		"help with two topics": {"help", "sheet", "ranking"},
		"version argument":     {"version", "x"},
		"subcommand --help":    {"sheet", "--help"},
	} {
		if code := h.run(args...); code != ExitUsage || h.stdout.Len() != 0 || !strings.Contains(h.stderr.String(), "rror") {
			t.Errorf("%s: exit=%d stdout=%q stderr=%q", name, code, h.stdout.String(), h.stderr.String())
		}
	}
	if n := h.srv.Hits.Load(); n != 0 {
		t.Fatalf("invalid input made %d requests", n)
	}
}

func TestExitCodes(t *testing.T) {
	tests := []struct {
		name   string
		status int
		header string
		exit   int
		code   string
	}{
		{"missing file", 404, "", ExitUpstream, "upstream_error"},
		{"rate limited", 429, "3", ExitUpstream, "rate_limited"},
		{"blocked", 403, "", ExitUpstream, "rate_limited"},
		{"server error", 500, "", ExitUpstream, "upstream_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			h.srv.Before = func(w http.ResponseWriter, _ *http.Request) bool {
				if tt.header != "" {
					w.Header().Set("Retry-After", tt.header)
				}
				w.WriteHeader(tt.status)
				return true
			}
			if code := h.run("waiting-lists"); code != tt.exit {
				t.Fatalf("exit = %d", code)
			}
			var env cliErrorEnvelope
			if err := json.Unmarshal(h.stderr.Bytes(), &env); err != nil || env.Error.Code != tt.code || env.Error.RetryAfter != tt.header {
				t.Fatalf("stderr = %s", h.stderr.String())
			}
			h.run("waiting-lists", "--human")
			if !strings.HasPrefix(h.stderr.String(), "Error: ") {
				t.Fatalf("human stderr = %s", h.stderr.String())
			}
		})
	}
}

func TestNotFoundExitsThree(t *testing.T) {
	h := newHarness(t)
	for _, args := range [][]string{{"sheet", "9999"}, {"indicator", "3"}, {"ranking", "010"}, {"compare", "9999", "MD", "CT"}} {
		if code := h.run(args...); code != ExitNotFound || !strings.Contains(h.stderr.String(), `"not_found"`) || h.stdout.Len() != 0 {
			t.Errorf("%v: exit=%d stderr=%s", args, code, h.stderr.String())
		}
	}
}

func TestTimeoutFlag(t *testing.T) {
	h := newHarness(t)
	h.srv.Before = func(_ http.ResponseWriter, r *http.Request) bool { <-r.Context().Done(); return true }
	if code := h.run("waiting-lists", "--timeout", "50ms"); code != ExitUpstream || !strings.Contains(h.stderr.String(), `"timeout"`) {
		t.Fatalf("exit=%d stderr=%s", code, h.stderr.String())
	}
}

func TestSecretsInArgumentsAreNotEchoed(t *testing.T) {
	h := newHarness(t)
	const secret = "Bear\u202eer secret123"
	for _, args := range [][]string{{secret}, {"help", secret}, {"sheet", "--" + secret}, {"sheet", "--" + secret + "=x"}, {"sheet", "160", "--timeout", "Bearer secret123"}, {"sheet", secret}, {"compare", "160", secret, "MD"}, {"waiting-lists", "--ccaa", secret}, {"indicators", "--search", secret}, {"indicator", "160", "--sex", "Bearer secret123"}} {
		if code := h.run(args...); code != ExitUsage || strings.Contains(h.stderr.String(), "secret123") {
			t.Errorf("%q: exit=%d stderr=%s", args, code, h.stderr.String())
		}
	}
}

func TestHelpCoversEveryCommand(t *testing.T) {
	h := newHarness(t)
	if h.run() != ExitOK || h.run("--help") != ExitOK {
		t.Fatal("general help failed")
	}
	usage := h.stdout.String()
	for _, cmd := range []string{"waiting-lists", "indicators", "indicator", "compare", "ranking", "sheet", "mcp", "version", "help"} {
		if !strings.Contains(usage, "\n  "+cmd) {
			t.Errorf("usage does not list %s", cmd)
		}
		if code := h.run("help", cmd); code != ExitOK || !strings.HasPrefix(h.stdout.String(), "Usage: indicadores-sns "+cmd) {
			t.Errorf("help %s: exit=%d %s", cmd, code, h.stdout.String())
		}
	}
	if !strings.Contains(usage, inclasns.TermsURL) || !strings.Contains(usage, inclasns.AttributionText) {
		t.Error("usage lacks the source")
	}
}

func TestVersion(t *testing.T) {
	h := newHarness(t)
	h.run("version")
	var v map[string]string
	if err := json.Unmarshal(h.stdout.Bytes(), &v); err != nil || v["version"] != "0.1.0" || v["name"] != "indicadores-sns-cli" {
		t.Fatalf("version = %s", h.stdout.String())
	}
	if h.run("--version", "--human"); h.stdout.String() != "indicadores-sns-cli 0.1.0\n" {
		t.Fatalf("version = %q", h.stdout.String())
	}
}

func TestMCPWiring(t *testing.T) {
	h := newHarness(t)
	if code := h.run("mcp"); code != ExitUpstream {
		t.Fatalf("missing runner: exit=%d", code)
	}
	for _, tt := range []struct {
		err  error
		code int
	}{{nil, ExitOK}, {io.ErrClosedPipe, ExitUpstream}} {
		h.app.RunMCP = func(_ context.Context, c *inclasns.Client, _ io.Reader, _ io.Writer) error {
			if c != h.app.Client {
				t.Error("wrong client")
			}
			return tt.err
		}
		if code := h.run("mcp"); code != tt.code {
			t.Errorf("runner error %v: exit=%d", tt.err, code)
		}
	}
}

func TestEffectiveHumanFlag(t *testing.T) {
	for args, want := range map[string]bool{"": false, "--human": true, "-human": true, "--human=false": false, "--human=1": true, "-- --human": false} {
		if got := EffectiveHumanFlag(strings.Fields(args)); got != want {
			t.Errorf("%q = %v", args, got)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestOutputFailureExitsOne(t *testing.T) {
	h := newHarness(t)
	h.app.Stdout = failingWriter{}
	for _, args := range append(dataCommands, []string{"version"}, []string{"help"}) {
		if code := h.run(args...); code != ExitUpstream || h.stderr.Len() == 0 {
			t.Errorf("%v: exit=%d", args, code)
		}
	}
}

func TestBlockedWritersRespectContext(t *testing.T) {
	r, w := io.Pipe() // nobody reads
	defer r.Close()
	h := newHarness(t)
	h.app.Stdout, h.app.Stderr = w, w
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(30*time.Millisecond, cancel)
	done := make(chan int, 1)
	go func() { done <- h.app.Run(ctx, []string{"help"}) }()
	select {
	case code := <-done:
		if code != ExitUpstream {
			t.Fatalf("exit = %d", code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("blocked output ignores cancellation")
	}
}
