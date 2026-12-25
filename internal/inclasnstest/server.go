// Package inclasnstest provides a fake INCLASNS for tests. It answers any query of the
// export with a few figures, and imitates the quirks of the live service.
package inclasnstest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// Paths of the documents that Server has.
const (
	DataPath     = "/export/data"
	MessagesPath = "/messages/messages_ES.properties"
)

var slugs = map[int]string{50: "espana", 30: "andalucia", 31: "aragon", 32: "asturias", 34: "baleares", 35: "canarias", 36: "cantabria",
	37: "castillayleon", 38: "castillalamancha", 39: "cataluna", 40: "comunidadvalenciana", 41: "extremadura", 42: "galicia", 43: "madrid",
	44: "murcia", 45: "navarra", 46: "paisvasco", 47: "riojala", 48: "ceuta", 49: "melilla"}

var sexNames = map[int]string{1: "hombre", 2: "mujer", 51: "total"}

func yearID(year int) int {
	switch {
	case year <= 2014:
		return year - 1990 + 3
	case year >= 2020:
		return year - 2020 + 89
	}
	return map[int]int{2015: 64, 2016: 66, 2017: 68, 2018: 69, 2019: 70}[year]
}

// Key identifies a figure.
type Key struct{ Area, Year, Sex int }

// Indicator is a fake indicator. Values are raw JSON. OnlySex is the breakdown that the
// service answers with, as "NaN", when it lacks the requested one.
type Indicator struct {
	Code    string
	OnlySex int
	Notes   string
	Values  map[Key]string
}

func indicators() map[int]*Indicator {
	total := func(code string, spain, madrid string) *Indicator {
		return &Indicator{Code: code, OnlySex: 51, Values: map[Key]string{{50, 2025, 51}: spain, {43, 2025, 51}: madrid}}
	}
	return map[int]*Indicator{
		160: {Code: "8200", OnlySex: 51, Values: map[Key]string{
			{50, 2017, 51}: "106.14326038755435", {50, 2018, 51}: "129.01301311709923", {50, 2024, 51}: "125.55267198845242", {50, 2025, 51}: "121.92",
			{43, 2024, 51}: "48.09", {43, 2025, 51}: "49.92", {30, 2025, 51}: "172.75", {39, 2025, 51}: "142.0",
			{42, 2025, 51}: "72.79", {34, 2025, 51}: "72.79", {48, 2025, 51}: `"NaN"`}},
		353: total("8540", "21.64", "0.82"),
		141: total("8010", "17.7", "11.23"),
		169: total("8290", "101.82", "68.38"),
		352: total("8530", "61.48", "63.46"),
		150: total("8100", "84.42", "134.69"),
		12: {Code: "1130", OnlySex: 51,
			Notes:  `{"id":1,"date":[2024,1,1,0,0,0,0],"noteES":"Ruptura de serie"},{"id":2,"date":[2023,1,1,0,0,0,0],"noteES":"Dato de 2022","areaCode":{"id":31,"name":"aragon"}},{"id":3,"date":[2024,1,1,0,0,0,0],"noteES":"."}`,
			Values: map[Key]string{{50, 2023, 51}: "50.5", {50, 2024, 51}: "49", {50, 2024, 1}: "74.28033300705627", {50, 2024, 2}: "2.95E1"}},
		62:  {Code: "3160", OnlySex: 2, Values: map[Key]string{{50, 2024, 2}: "9.14", {30, 2024, 2}: "9.86"}},
		105: {Code: "6010", OnlySex: 51, Values: map[Key]string{{50, 2024, 51}: "3091.664214829478"}},
	}
}

func texts() map[string]string {
	m := map[string]string{
		"indicator.name.8200":              "Tiempo medio de espera (días) para una intervención quirúgica no urgente",
		"indicator.shortname.8200":         "Tiempo espera intervenciones quirúrgicas no urgentes",
		"indicator.description.8200":       "Tiempo medio de espera (días) para una intervención quirúrgica no urgente",
		"indicator.formula.8200":           "a / b|a = Días de espera|b = Total de pacientes = pendientes",
		"indicator.definition.8200":        `Lista de espera estructural.\nControl <90 mm Hg &nbsp;y >5.| |Véase la <a href="/doc/m.pdf" target="_blank">metodología</a>.`,
		"indicator.observations.8200":      "Rotura de serie (diciembre 2018) en Andalucía. ",
		"indicator.sourceDescription.8200": "SISLE-SNS. Ministerio de Sanidad",
		"indicator.periodicity.8200":       "Semestral",
		"indicator.name.8290":              "Tiempo medio de espera para una primera consulta Atención Especializada",
		"indicator.name.1130":              "Mortalidad por cardiopatía isquémica",
		"indicator.observations.1130":      "indicator.observations.1130",
		"indicator.name.3160":              "Interrupciones voluntarias del embarazo en menores de 20 años",
		"indicator.name.6010":              "Gasto sanitario (total) por habitante",
		"footer.title":                     "Texto ajeno",
	}
	for i := 0; i < 180; i++ { // fillers with codes that are not in the catalogue
		m[fmt.Sprintf("indicator.name.9%03d", i)] = "Relleno"
	}
	return m
}

// Server is a fake INCLASNS.
type Server struct {
	*httptest.Server
	Hits atomic.Int32
	// Before runs first; it returns true when it has answered the request.
	Before func(w http.ResponseWriter, r *http.Request) bool

	mu         sync.Mutex
	bodies     map[string]string
	texts      map[string]string
	indicators map[int]*Indicator
}

// New starts a fake INCLASNS.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{bodies: map[string]string{}, texts: texts(), indicators: indicators()}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

// SetBody replaces the answer to every request of a path. An empty body restores it.
func (s *Server) SetBody(path, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bodies[path] = body
}

// SetText replaces or adds one text.
func (s *Server) SetText(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.texts[key] = value
}

// SetValue replaces or adds one figure, as raw JSON.
func (s *Server) SetValue(indicator int, key Key, raw string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.indicators[indicator].Values[key] = raw
}

// Messages returns the document of texts: a JSON string with one property per line.
func (s *Server) Messages() string {
	lines := make([]string, 0, len(s.texts))
	for k, v := range s.texts {
		lines = append(lines, k+"="+v)
	}
	sort.Strings(lines)
	raw, _ := json.Marshal("# comment\n" + strings.Join(lines, "\n") + "\n")
	return string(raw)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.Hits.Add(1)
	if s.Before != nil && s.Before(w, r) {
		return
	}
	s.mu.Lock()
	body := s.bodies[r.URL.Path]
	if body == "" {
		switch r.URL.Path {
		case MessagesPath:
			body = s.Messages()
		case DataPath:
			body = s.data(r)
		}
	}
	s.mu.Unlock()
	if body == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	_, _ = w.Write([]byte(body))
}

func ints(s string) []int {
	var out []int
	for _, p := range strings.Split(s, ",") {
		n, _ := strconv.Atoi(p)
		out = append(out, n)
	}
	return out
}

// data answers like the live export: indicators in its own order, unknown ones omitted,
// and without rows for years that have no figures.
func (s *Server) data(r *http.Request) string {
	q := r.URL.Query()
	ids, sex := ints(q.Get("indicators")), ints(q.Get("sex"))[0]
	sort.Sort(sort.Reverse(sort.IntSlice(ids)))
	var out []string
	for _, id := range ids {
		ind := s.indicators[id]
		if ind == nil {
			continue
		}
		years := map[int]bool{}
		newest := 0
		for k := range ind.Values {
			newest = max(newest, k.Year)
		}
		for _, y := range ints(q.Get("year")) {
			for k := range ind.Values {
				if yearID(k.Year) == y || y == 28 && k.Year == newest {
					years[k.Year] = true
				}
			}
		}
		var rows []string
		for _, area := range ints(q.Get("areaCode")) {
			for y := range years {
				rowSex, value := sex, ind.Values[Key{area, y, sex}]
				if _, ok := ind.Values[Key{area, y, ind.OnlySex}]; value == "" && ok {
					rowSex, value = ind.OnlySex, `"NaN"`
				}
				if value != "" {
					rows = append(rows, Row(area, y, rowSex, value))
				}
			}
		}
		out = append(out, Entry(id, ind.Code, ind.Notes, rows...))
	}
	return "[" + strings.Join(out, ",") + "]"
}

// Row is one figure of the export.
func Row(area, year, sex int, value string) string {
	return fmt.Sprintf(`{"sex":{"id":%d,"name":%q},"areaCode":{"id":%d,"name":%q},"nse":{"id":71,"name":"net"},"nsc":{"id":79,"name":"cst"},"nsi":{"id":84,"name":"nit"},"year":{"id":%d,"name":"year%d"},"value":%s}`,
		sex, sexNames[sex], area, slugs[area], yearID(year), year, value)
}

// Entry is one indicator of the export with its rows.
func Entry(id int, code, notes string, rows ...string) string {
	return fmt.Sprintf(`{"indicator":{"id":%d,"name":%q,"code":%q,"listType":"SHORT_LIST","temporalNotes":[%s],"numberFormat":"#","unit":"","sourceUrl":"https://www.sanidad.gob.es/fuente.htm","variables":[{"id":2,"name":"year","weight":1}]},"data":[%s]}`,
		id, code, code, notes, strings.Join(rows, ","))
}
