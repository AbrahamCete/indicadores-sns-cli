package inclasns

import (
	"encoding/json"
	"errors"
	"html"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Budgets of one JSON document. The largest live response that this client requests (one
// indicator, 20 regions, 36 years) has 0.1 MB, and the texts have 0.5 MB in one string.
const (
	maxJSONDepth     = 12
	maxJSONElements  = 60_000
	maxDataString    = 16 << 10
	maxMessageString = 2 << 20
	maxNumberLength  = 64

	maxMessageLines = 20_000
	minIndicatorSet = 150 // fewer indicator names mean that the format changed
)

// jsonGuard enforces the depth, element, and string budgets on the raw bytes, before the
// JSON decoder buffers or allocates anything for them.
type jsonGuard struct {
	r         io.Reader
	maxString int

	depth, elements, length int
	inString, escaped       bool
}

func (g *jsonGuard) Read(p []byte) (int, error) {
	n, err := g.r.Read(p)
	for _, c := range p[:n] {
		if g.inString {
			g.length++
			switch {
			case g.length > g.maxString:
				return 0, formatErrorf("a JSON string is too long")
			case g.escaped:
				g.escaped = false
			case c == '\\':
				g.escaped = true
			case c == '"':
				g.inString = false
			}
			continue
		}
		switch c {
		case '"':
			g.inString, g.length = true, 0
		case '{', '[':
			g.depth++
			g.elements++
		case '}', ']':
			g.depth--
		case ',':
			g.elements++
		}
		if g.depth > maxJSONDepth {
			return 0, formatErrorf("the JSON is nested too deeply")
		}
		if g.elements > maxJSONElements {
			return 0, formatErrorf("the JSON has too many elements")
		}
	}
	return n, err
}

// decodeJSON reads exactly one JSON value from r.
func decodeJSON(r io.Reader, maxString int, dst any) error {
	dec := json.NewDecoder(&jsonGuard{r: r, maxString: maxString})
	if err := dec.Decode(dst); err != nil {
		return jsonError(err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return jsonError(err)
		}
		return formatErrorf("unexpected content after the JSON value")
	}
	return nil
}

// jsonError hides the details of syntax and type errors, and keeps every other cause.
func jsonError(err error) error {
	var syntax *json.SyntaxError
	var kind *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		return formatErrorf("malformed JSON")
	case errors.As(err, &kind):
		return formatErrorf("a JSON value has an unexpected type")
	case errors.Is(err, io.EOF):
		return formatErrorf("the response is empty")
	}
	return err
}

// cell is a value of the export: a JSON number, or the string "NaN" for a missing figure.
type cell struct {
	present bool
	value   *float64
}

func (c *cell) UnmarshalJSON(raw []byte) error {
	c.present, c.value = true, nil
	switch s := string(raw); {
	case s == `"NaN"` || s == "null":
		return nil
	case s[0] == '"' || s[0] == '{' || s[0] == '[' || s == "true" || s == "false":
		return formatErrorf("a value is neither a number nor NaN")
	default:
		v, err := parseDecimal(s)
		if err != nil {
			return err
		}
		c.value = &v
		return nil
	}
}

var decimalRe = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]{1,3})?$`)

// parseDecimal accepts plain decimal numbers only. strconv.ParseFloat alone would also
// accept hexadecimal floats, underscores, infinities, and NaN.
func parseDecimal(s string) (float64, error) {
	if len(s) > maxNumberLength || !decimalRe.MatchString(s) {
		return 0, formatErrorf("a value is not a decimal number")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, formatErrorf("a value is out of range")
	}
	return v, nil
}

type rawRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type rawIndicator struct {
	Indicator struct {
		ID            int     `json:"id"`
		Code          string  `json:"code"`
		Unit          *string `json:"unit"`
		NumberFormat  *string `json:"numberFormat"`
		SourceURL     *string `json:"sourceUrl"`
		TemporalNotes []struct {
			Date     []int   `json:"date"`
			Text     *string `json:"noteES"`
			AreaCode *rawRef `json:"areaCode"`
		} `json:"temporalNotes"`
	} `json:"indicator"`
	Data []struct {
		Sex   rawRef `json:"sex"`
		Area  rawRef `json:"areaCode"`
		NSE   rawRef `json:"nse"`
		NSC   rawRef `json:"nsc"`
		NSI   rawRef `json:"nsi"`
		Year  rawRef `json:"year"`
		Value cell   `json:"value"`
	} `json:"data"`
}

type cellKey struct{ area, year int }

// dataset holds the values of one indicator for one sex.
type dataset struct {
	format    Format
	sourceURL *string
	notes     []Note
	values    map[cellKey]*float64
}

// dataRequest is one call of the export. Regions and years are identifiers.
type dataRequest struct {
	indicators []int
	areas      []int
	years      []int
	sex        int
}

func joinInts(list []int) string {
	var b strings.Builder
	for i, n := range list {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(n))
	}
	return b.String()
}

func (q dataRequest) path() string {
	return DataPath + "?indicators=" + joinInts(q.indicators) + "&areaCode=" + joinInts(q.areas) + "&year=" + joinInts(q.years) +
		"&sex=" + strconv.Itoa(q.sex) + "&nse=" + strconv.Itoa(nseTotalID) + "&nsc=" + strconv.Itoa(nscTotalID) + "&nsi=" + strconv.Itoa(nsiTotalID)
}

func toSet(list []int) map[int]bool {
	m := make(map[int]bool, len(list))
	for _, n := range list {
		m[n] = true
	}
	return m
}

// Approximate memory of the parsed structures, for the budget of the cache.
const (
	valueBytes   = 64 // a map cell, its key, and the number
	datasetBytes = 256
	textBytes    = 64 // two string headers and a map cell
)

// parse reads a response and checks that it answers this request: the export ignores
// unknown filters without an error, so a renumbered filter would give wrong figures.
func (q dataRequest) parse(r io.Reader) (map[int]*dataset, int, error) {
	var raw []rawIndicator
	if err := decodeJSON(r, maxDataString, &raw); err != nil {
		return nil, 0, err
	}
	wantIndicator, wantArea, wantYear := toSet(q.indicators), toSet(q.areas), toSet(q.years)
	open := wantYear[latestYearID] || wantYear[firstYearID]
	out, size := make(map[int]*dataset, len(raw)), 0
	for i := range raw {
		ind := &raw[i].Indicator
		e := entryByID[ind.ID]
		if e == nil || !wantIndicator[ind.ID] || ind.Code != e.Code || out[ind.ID] != nil {
			return nil, 0, formatErrorf("the indicators differ from the requested ones")
		}
		d := &dataset{
			format:    Format{Unit: textOrNil(ind.Unit), NumberFormat: textOrNil(ind.NumberFormat)},
			sourceURL: textOrNil(ind.SourceURL),
			values:    make(map[cellKey]*float64, len(raw[i].Data)),
		}
		size += datasetBytes + textSize(d.format.Unit) + textSize(d.format.NumberFormat) + textSize(d.sourceURL)
		for _, n := range ind.TemporalNotes {
			// Some notes are empty placeholders.
			text := textOrNil(n.Text)
			if text == nil || len(n.Date) == 0 || foldText(*text) == "" || foldText(*text) == "nota" {
				continue
			}
			note := Note{Year: n.Date[0], Text: *text}
			if n.AreaCode != nil {
				a := areaByID[n.AreaCode.ID]
				if a == nil {
					return nil, 0, formatErrorf("a note has an unknown region")
				}
				region := a.region()
				note.Region = &region
			}
			d.notes = append(d.notes, note)
			size += textBytes + len(note.Text)
		}
		for j := range raw[i].Data {
			row := &raw[i].Data[j]
			a := areaByID[row.Area.ID]
			if a == nil || !wantArea[a.id] || row.Area.Name != a.slug {
				return nil, 0, formatErrorf("a region differs from the requested ones")
			}
			year, ok := parseYear(row.Year)
			if !ok || !open && !wantYear[row.Year.ID] {
				return nil, 0, formatErrorf("a year differs from the requested ones")
			}
			if !row.Value.present {
				return nil, 0, formatErrorf("a value is missing")
			}
			// If an indicator lacks the requested breakdown, the export answers with the one that
			// it has and with "NaN". A figure of another breakdown must never pass as the answer.
			if row.Value.value != nil && (row.Sex.ID != q.sex || row.NSE.ID != nseTotalID || row.NSC.ID != nscTotalID || row.NSI.ID != nsiTotalID) {
				return nil, 0, formatErrorf("a breakdown differs from the requested one")
			}
			key := cellKey{a.id, year}
			if old, dup := d.values[key]; dup && !sameValue(old, row.Value.value) {
				return nil, 0, formatErrorf("a region has two values for the same year")
			}
			d.values[key] = row.Value.value
		}
		size += len(d.values) * valueBytes
		out[ind.ID] = d
	}
	if len(out) != len(wantIndicator) {
		return nil, 0, formatErrorf("an indicator is missing")
	}
	return out, size, nil
}

func sameValue(a, b *float64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// parseYear checks a year against the embedded identifiers. Years after the snapshot get
// identifiers unknown to it, and are accepted by name.
func parseYear(ref rawRef) (int, bool) {
	digits, ok := strings.CutPrefix(ref.Name, "year")
	if !ok || len(digits) != 4 || !isAllASCIIDigits(digits) {
		return 0, false
	}
	year, _ := strconv.Atoi(digits)
	if known, ok := yearByID[ref.ID]; ok {
		return year, year == known
	}
	return year, year > MaxYear && year < 2100
}

func textOrNil(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func textSize(s *string) int {
	if s == nil {
		return 0
	}
	return len(*s)
}

const indicatorPrefix = "indicator."

// messages holds the texts of the indicators by key, without the "indicator." prefix.
type messages map[string]string

// parseMessages decodes the texts twice: the body is one JSON string that contains a
// document in the format of Java properties.
func parseMessages(r io.Reader) (messages, int, error) {
	var doc string
	if err := decodeJSON(r, maxMessageString, &doc); err != nil {
		return nil, 0, err
	}
	if strings.Count(doc, "\n") > maxMessageLines {
		return nil, 0, formatErrorf("the document has too many lines")
	}
	m, size, names := messages{}, 0, 0
	for _, line := range logicalLines(doc) {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			// The document has the texts of the whole site. Only the ones of the indicators matter.
			if !strings.HasPrefix(line, indicatorPrefix) {
				continue
			}
			return nil, 0, formatErrorf("a line of an indicator has no value")
		}
		// An untranslated text repeats its key.
		short, ok := strings.CutPrefix(key, indicatorPrefix)
		if !ok || value == key {
			continue
		}
		value = strings.TrimSpace(cleanMarkup(unescapeProperty(value)))
		if value == "" {
			continue
		}
		if strings.HasPrefix(short, "name.") {
			names++
		}
		short = strings.Clone(short) // do not keep the whole document in memory
		value = strings.Clone(value)
		m[short] = value
		size += len(short) + len(value) + textBytes
	}
	if names < minIndicatorSet {
		return nil, 0, formatErrorf("the document has too few indicator names")
	}
	return m, size, nil
}

// logicalLines splits a document in the format of Java properties. It omits blank lines and
// comments, and joins a line that ends in an unescaped backslash with the next one, without
// the leading blanks of the latter.
func logicalLines(doc string) []string {
	var out []string
	var joined strings.Builder
	continued := false
	for _, line := range strings.Split(doc, "\n") {
		line = strings.TrimLeft(strings.TrimSuffix(line, "\r"), " \t\f")
		if !continued && (line == "" || line[0] == '#' || line[0] == '!') {
			continue
		}
		slashes := len(line) - len(strings.TrimRight(line, `\`))
		if slashes%2 == 1 {
			joined.WriteString(line[:len(line)-1])
			continued = true
			continue
		}
		if continued {
			joined.WriteString(line)
			line = joined.String()
			joined.Reset()
			continued = false
		}
		out = append(out, line)
	}
	if continued {
		out = append(out, joined.String())
	}
	return out
}

// hexEscape reads the escape \uXXXX at the start of s.
func hexEscape(s string) (rune, bool) {
	if len(s) < 6 || s[0] != '\\' || s[1] != 'u' {
		return 0, false
	}
	v, err := strconv.ParseUint(s[2:6], 16, 16)
	return rune(v), err == nil
}

// unescapeProperty resolves the escapes of the Java properties format.
func unescapeProperty(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'f':
			b.WriteByte('\f')
		case 'u':
			r, ok := hexEscape(s[i-1:])
			if !ok {
				b.WriteString(`\u`)
				continue
			}
			i += 4
			// Characters outside the basic plane are two escapes. Half a pair becomes U+FFFD.
			if utf16.IsSurrogate(r) {
				low, _ := hexEscape(s[i+1:])
				if r = utf16.DecodeRune(r, low); r != utf8.RuneError {
					i += 6
				}
			}
			b.WriteRune(r)
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

var (
	anchorRe = regexp.MustCompile(`(?is)<a\s[^>]*?href="([^"]*)"[^>]*>(.*?)</a>`)
	breakRe  = regexp.MustCompile(`(?i)<br\s*/?>`)
)

// cleanMarkup turns the few links in the texts into plain text. It leaves other uses of
// "<" alone, because many definitions have comparisons such as "PAD <90 mm Hg".
func cleanMarkup(s string) string {
	if strings.Contains(s, "<") {
		s = anchorRe.ReplaceAllStringFunc(s, func(link string) string {
			m := anchorRe.FindStringSubmatch(link)
			target := m[1]
			if strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "//") {
				target = DefaultBaseURL + target
			}
			return m[2] + " (" + target + ")"
		})
		s = breakRe.ReplaceAllString(s, "\n")
	}
	return html.UnescapeString(s)
}

func (m messages) text(field, code string) *string {
	if v, ok := m[field+"."+code]; ok {
		return &v
	}
	return nil
}

// lines splits a text where the site breaks it: at "|" and at line breaks.
func (m messages) lines(field, code string) []string {
	out := []string{}
	for _, part := range strings.FieldsFunc(m[field+"."+code], func(r rune) bool { return r == '|' || r == '\n' || r == '\r' }) {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
