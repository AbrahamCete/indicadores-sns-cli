package inclasns

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasnstest"
)

func TestParseDecimal(t *testing.T) {
	for in, want := range map[string]float64{"0": 0, "121.92": 121.92, "-0.5": -0.5, "2.95E1": 29.5, "1e-5": 1e-5} {
		if got, err := parseDecimal(in); err != nil || got != want {
			t.Errorf("%s = %v, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "0x1p4", "1_000", "Inf", "-Inf", "NaN", "+1", ".5", "1.", "1,5", " 1", "1e999", "1e9999", strings.Repeat("1", 65)} {
		if got, err := parseDecimal(in); err == nil {
			t.Errorf("%q accepted as %v", in, got)
		}
	}
}

func TestCell(t *testing.T) {
	for in, want := range map[string]any{`1.5`: 1.5, `"NaN"`: nil, `null`: nil} {
		var row struct {
			Value cell `json:"value"`
		}
		if err := json.Unmarshal([]byte(`{"value":`+in+`}`), &row); err != nil || !row.Value.present {
			t.Fatalf("%s: %+v, %v", in, row, err)
		}
		if want == nil && row.Value.value != nil || want != nil && (row.Value.value == nil || *row.Value.value != want) {
			t.Errorf("%s = %v", in, row.Value.value)
		}
	}
	for _, in := range []string{`"1.5"`, `"nan"`, `""`, `"Infinity"`, `true`, `{}`, `[1]`} {
		var c cell
		if err := json.Unmarshal([]byte(in), &c); err == nil {
			t.Errorf("%s accepted", in)
		}
	}
}

func TestDataMustAnswerTheRequest(t *testing.T) {
	q := dataRequest{indicators: []int{160}, areas: []int{43, 50}, years: []int{94}, sex: sexTotalID}
	row := inclasnstest.Row(50, 2025, 51, "121.92")
	wrap := func(rows ...string) string { return "[" + inclasnstest.Entry(160, "8200", "", rows...) + "]" }
	if d, size, err := q.parse(strings.NewReader(wrap(row, row))); err != nil || size < valueBytes || *d[160].values[cellKey{50, 2025}] != 121.92 {
		t.Fatalf("valid response: %+v, %d, %v", d, size, err)
	}
	deep := strings.Repeat("[", 13) + strings.Repeat("]", 13)
	for name, body := range map[string]string{
		"empty":                  "",
		"empty list":             "[]",
		"HTML":                   "<html>",
		"object":                 "{}",
		"truncated":              wrap(row)[:200],
		"trailing data":          wrap(row) + "[]",
		"other indicator":        "[" + inclasnstest.Entry(169, "8290", "", row) + "]",
		"renumbered indicator":   "[" + inclasnstest.Entry(160, "8290", "", row) + "]",
		"repeated indicator":     "[" + inclasnstest.Entry(160, "8200", "") + "," + inclasnstest.Entry(160, "8200", "") + "]",
		"other region":           wrap(inclasnstest.Row(39, 2025, 51, "1")),
		"renamed region":         wrap(strings.Replace(row, "espana", "madrid", 1)),
		"unknown region":         wrap(strings.Replace(row, `"id":50`, `"id":33`, 1)),
		"other year":             wrap(inclasnstest.Row(50, 2024, 51, "1")),
		"renumbered year":        wrap(strings.Replace(row, "year2025", "year2024", 1)),
		"strange year":           wrap(strings.Replace(row, "year2025", "year-1", 1)),
		"value of another sex":   wrap(inclasnstest.Row(50, 2025, 2, "1")),
		"value of another nse":   wrap(strings.Replace(row, `"id":71`, `"id":72`, 1)),
		"value of another nsc":   wrap(strings.Replace(row, `"id":79`, `"id":80`, 1)),
		"value of another nsi":   wrap(strings.Replace(row, `"id":84`, `"id":85`, 1)),
		"text value":             wrap(inclasnstest.Row(50, 2025, 51, `"121.92"`)),
		"no value":               wrap(strings.Replace(row, `"value"`, `"other"`, 1)),
		"contradictory values":   wrap(row, inclasnstest.Row(50, 2025, 51, "1")),
		"value and NaN":          wrap(row, inclasnstest.Row(50, 2025, 51, `"NaN"`)),
		"too deep":               deep,
		"too many elements":      "[" + strings.Repeat("{},", maxJSONElements/2+1) + "{}]",
		"long string":            `["` + strings.Repeat("a", maxDataString+1) + `"]`,
		"unknown region in note": "[" + inclasnstest.Entry(160, "8200", `{"date":[2020],"noteES":"x y","areaCode":{"id":33}}`, row) + "]",
	} {
		_, _, err := q.parse(strings.NewReader(body))
		var bad *formatError
		if !errors.As(err, &bad) && !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestMissingBreakdownIsNull(t *testing.T) {
	q := dataRequest{indicators: []int{160}, areas: []int{50}, years: []int{94}, sex: sexMenID}
	d, _, err := q.parse(strings.NewReader("[" + inclasnstest.Entry(160, "8200", "", inclasnstest.Row(50, 2025, 51, `"NaN"`)) + "]"))
	if err != nil || !d[160].allMissing() || len(d[160].values) != 1 {
		t.Fatalf("data = %+v, %v", d, err)
	}
}

func TestYearsAfterTheSnapshot(t *testing.T) {
	row := strings.Replace(inclasnstest.Row(50, 2025, 51, "1"), `"id":94,"name":"year2025"`, `"id":95,"name":"year2026"`, 1)
	body := "[" + inclasnstest.Entry(160, "8200", "", row) + "]"
	q := dataRequest{indicators: []int{160}, areas: []int{50}, years: []int{latestYearID}, sex: sexTotalID}
	d, _, err := q.parse(strings.NewReader(body))
	if err != nil || d[160].newestYear() != 2026 {
		t.Fatalf("data = %+v, %v", d, err)
	}
	q.years = []int{94}
	if _, _, err := q.parse(strings.NewReader(body)); err == nil {
		t.Error("an unrequested year was accepted")
	}
}

func messagesBody(lines ...string) string {
	for i := range minIndicatorSet {
		lines = append(lines, fmt.Sprintf("indicator.name.9%03d=x", i))
	}
	raw, _ := json.Marshal(strings.Join(lines, "\n"))
	return string(raw)
}

func TestParseMessages(t *testing.T) {
	m, size, err := parseMessages(strings.NewReader(messagesBody(
		"# comment", "", "footer=x", "indicator.name.1=Años = 1\r", "indicator.formula.1=a / b|a = 1", "indicator.definition.1=indicator.definition.1",
		"indicator.periodicity.1=  ", `indicator.description.1=uno\ndos\u00f1 \\ \q \u00`, "indicator.observations.1=PAD <90 y > 5 &amp; <a class=\"x\" href=\"/doc/a.pdf\">aquí</a><br/>fin",
	)))
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"name.1":         "Años = 1",
		"formula.1":      "a / b|a = 1",
		"definition.1":   "",
		"periodicity.1":  "",
		"description.1":  "uno\ndosñ \\ q \\u00",
		"observations.1": "PAD <90 y > 5 & aquí (https://inclasns.sanidad.gob.es/doc/a.pdf)\nfin",
	} {
		if m[key] != want {
			t.Errorf("%s = %q, want %q", key, m[key], want)
		}
	}
	if len(m) != minIndicatorSet+4 || size < len(m)*textBytes {
		t.Errorf("%d texts of %d bytes", len(m), size)
	}
	if got := m.lines("observations", "1"); len(got) != 2 || got[1] != "fin" {
		t.Errorf("lines = %q", got)
	}
	if got := m.lines("formula", "2"); got == nil || len(got) != 0 {
		t.Errorf("missing lines = %#v", got)
	}
	for name, body := range map[string]string{
		"not a string":   `{"a":1}`,
		"not JSON":       "indicator.name.1=x",
		"line without =": messagesBody("indicator.name.1 oops"),
		"few names":      `"indicator.name.1=x"`,
		"many lines":     `"` + strings.Repeat(`\n`, maxMessageLines+1) + `"`,
		"long":           `"` + strings.Repeat("a", maxMessageString+1) + `"`,
	} {
		var bad *formatError
		if _, _, err := parseMessages(strings.NewReader(body)); !errors.As(err, &bad) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestParseMessagesFollowsThePropertiesFormat(t *testing.T) {
	m, _, err := parseMessages(strings.NewReader(messagesBody(
		// None of these lines is a text of an indicator, so none may disable the tool.
		"foo bar", "foo:bar", "   ",
		`indicator.name.1=\uD83D\uDE00 x`,
		`indicator.name.2=\uD83D x`, `indicator.name.3=\uDE00\uD83D`, `indicator.name.4=\uD83D\u00f1`, `indicator.name.5=\uD83D\uZZZZ`,
		`indicator.name.6=uno \`, "  \tdos=3",
		"indicator.name.7=uno \\\r", "  dos \\\r", "  tres\r",
		`indicator.name.8=uno \\`, "indicator.name.9=dos",
		`# a comment does not continue \`, "indicator.name.10=diez",
	)))
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"name.1":  "\U0001F600 x",
		"name.2":  "\uFFFD x",
		"name.3":  "\uFFFD\uFFFD",
		"name.4":  "\uFFFDñ",
		"name.5":  "\uFFFD\\uZZZZ",
		"name.6":  "uno dos=3",
		"name.7":  "uno dos tres",
		"name.8":  `uno \`,
		"name.9":  "dos",
		"name.10": "diez",
	} {
		if m[key] != want {
			t.Errorf("%s = %q, want %q", key, m[key], want)
		}
	}
}

func TestLogicalLinesAtTheEndOfTheDocument(t *testing.T) {
	if got := logicalLines("a=1\\\n  b\nc=2\\"); len(got) != 2 || got[0] != "a=1b" || got[1] != "c=2" {
		t.Errorf("lines = %q", got)
	}
}
