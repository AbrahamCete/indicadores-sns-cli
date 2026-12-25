package inclasns

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasnstest"
)

func hasWarning(list []Warning, code string) bool {
	return slices.ContainsFunc(list, func(w Warning) bool { return w.Code == code })
}

func text(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func num(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestWaitingLists(t *testing.T) {
	c, srv := newTestClient(t)
	res, err := c.WaitingLists(context.Background(), WaitingListsQuery{Regions: "madrid,ES,ceuta"})
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, l := range res.WaitingLists {
		ids = append(ids, l.Indicator.ID)
	}
	if !slices.Equal(ids, []int{160, 353, 141, 169, 352, 150}) || srv.Hits.Load() != 2 {
		t.Errorf("ids = %v, hits = %d", ids, srv.Hits.Load())
	}
	v := res.WaitingLists[0].Values
	if v[0].Region.Code != "MD" || num(v[0].Value) != 49.92 || *v[0].Year != 2025 || num(v[1].Value) != 121.92 {
		t.Errorf("values = %+v", v)
	}
	if v[2].Region.Name != "Ceuta" || v[2].Value != nil || v[2].Year == nil {
		t.Errorf("a NaN must be null: %+v", v[2])
	}
	// The export has no row for Ceuta in the other indicators.
	if o := res.WaitingLists[1].Values[2]; o.Value != nil || o.Year != nil {
		t.Errorf("missing row = %+v", o)
	}
	for _, code := range []string{"regional_data_only", "series_break_andalucia_2018", "latest_year_may_be_june", "specialty_breakdown_in_pdf"} {
		if !hasWarning(res.Warnings, code) {
			t.Errorf("no warning %s", code)
		}
	}
	if res.SpecialtyBreakdowns != WaitingListReportURL || res.Source.Provider != AttributionText || res.Source.Terms != TermsURL || res.Source.Transport != TransportLocalLoopbackOverride {
		t.Errorf("source = %+v", res.Source)
	}

	old, err := c.WaitingLists(context.Background(), WaitingListsQuery{Year: 2024})
	if err != nil || num(old.WaitingLists[0].Values[0].Value) != 125.55267198845242 || hasWarning(old.Warnings, "latest_year_may_be_june") {
		t.Errorf("2024 = %+v, %v", old, err)
	}
	if !hasWarning(old.Warnings, "no_data") || *old.WaitingLists[1].Values[0].Year != 2024 {
		t.Errorf("missing year = %+v", old.WaitingLists[1])
	}
	md, err := c.WaitingLists(context.Background(), WaitingListsQuery{Regions: "MD"})
	if err != nil || hasWarning(md.Warnings, "series_break_andalucia_2018") {
		t.Errorf("Madrid = %+v, %v", md, err)
	}
}

func TestIndicators(t *testing.T) {
	c, _ := newTestClient(t)
	search := func(q IndicatorsQuery) *IndicatorsResult {
		t.Helper()
		if q.Limit == 0 {
			q.Limit = MaxLimit
		}
		res, err := c.Indicators(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if r := search(IndicatorsQuery{}); r.TotalMatched != 186 {
		t.Errorf("all = %+v", r.Page)
	}
	if r := search(IndicatorsQuery{Search: "ESPERA dias quirurgica"}); r.TotalMatched != 1 || r.Rows[0].ID != 160 || r.Rows[0].Sex != sexTotalOnly || r.Rows[0].Coverage != coverageRegional {
		t.Errorf("search = %+v", r.Rows)
	}
	if r := search(IndicatorsQuery{Search: "3160"}); r.TotalMatched != 1 || r.Rows[0].Sex != sexWomenOnly {
		t.Errorf("code = %+v", r.Rows)
	}
	if r := search(IndicatorsQuery{Domain: "mortalidad"}); r.TotalMatched != 15 || r.Rows[0].Group != "Mortalidad" {
		t.Errorf("group = %+v", r.Page)
	}
	if r := search(IndicatorsQuery{Domain: "sistema sanitario", Limit: 10, Offset: 5}); r.TotalMatched != 114 || r.Returned != 10 || *r.NextOffset != 15 {
		t.Errorf("domain = %+v", r.Page)
	}
	if r := search(IndicatorsQuery{Search: "zzz"}); r.Rows == nil || r.TotalMatched != 0 {
		t.Errorf("no match = %+v", r)
	}
	if r := search(IndicatorsQuery{Search: "1000"}); r.Rows[0].Name != nil {
		t.Errorf("a missing name must be null: %+v", r.Rows[0])
	}
}

func TestSeries(t *testing.T) {
	c, _ := newTestClient(t)
	get := func(q SeriesQuery) *SeriesResult {
		t.Helper()
		res, err := c.Series(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	r := get(SeriesQuery{Indicator: "8200", Regions: "ES,MD,AR"})
	years := []int{}
	for _, p := range r.Series[0].Points {
		years = append(years, p.Year)
	}
	if !slices.Equal(years, []int{2017, 2018, 2024, 2025}) || len(r.Series[1].Points) != 2 || r.Series[2].Points == nil || !hasWarning(r.Warnings, "regions_without_data") {
		t.Errorf("series = %+v", r)
	}
	if r := get(SeriesQuery{Indicator: "160", From: 2018, To: 2024}); len(r.Series[0].Points) != 2 {
		t.Errorf("range = %+v", r.Series)
	}
	// "Latest" of this indicator is 2024, before the range.
	if r := get(SeriesQuery{Indicator: "12", From: 2025}); len(r.Series[0].Points) != 0 {
		t.Errorf("range after the data = %+v", r.Series)
	}
}

func TestSeriesBySex(t *testing.T) {
	c, _ := newTestClient(t)
	tests := []struct {
		indicator, sex string
		usedSex        string
		value          any
		warning        string
	}{
		{"12", "", SexTotal, 49.0, ""},
		{"12", SexMen, SexMen, 74.28033300705627, ""},
		{"12", SexWomen, SexWomen, 29.5, ""},
		{"160", SexMen, SexMen, nil, "sex_breakdown_unavailable"},
		{"160", SexWomen, SexWomen, nil, "sex_breakdown_unavailable"},
		{"62", "", SexWomen, 9.14, "women_only"},
		{"62", SexWomen, SexWomen, 9.14, "women_only"},
		{"62", SexTotal, SexTotal, nil, "sex_breakdown_unavailable"},
		{"62", SexMen, SexMen, nil, "sex_breakdown_unavailable"},
	}
	for _, tt := range tests {
		r, err := c.Series(context.Background(), SeriesQuery{Indicator: tt.indicator, Sex: tt.sex, From: 2024})
		if err != nil {
			t.Errorf("%s %s: %v", tt.indicator, tt.sex, err)
			continue
		}
		if p := r.Series[0].Points; len(p) == 0 || num(p[0].Value) != tt.value || r.Sex != tt.usedSex {
			t.Errorf("%s %s = %+v for %s", tt.indicator, tt.sex, p, r.Sex)
		}
		for _, code := range []string{"sex_breakdown_unavailable", "women_only"} {
			if hasWarning(r.Warnings, code) != (tt.warning == code) {
				t.Errorf("%s %s: warnings = %+v", tt.indicator, tt.sex, r.Warnings)
			}
		}
	}
}

func TestNotes(t *testing.T) {
	c, _ := newTestClient(t)
	for regions, want := range map[string]int{"ES": 1, "ES,AR": 2} {
		r, err := c.Series(context.Background(), SeriesQuery{Indicator: "12", Regions: regions})
		if err != nil || len(r.Notes) != want || r.Notes[0].Year != 2024 {
			t.Errorf("%s: notes = %+v, %v", regions, r, err)
		}
	}
	if r, err := c.Series(context.Background(), SeriesQuery{Indicator: "12", To: 2023}); err != nil || len(r.Notes) != 0 {
		t.Errorf("notes outside the range = %+v, %v", r.Notes, err)
	}
}

func TestCompare(t *testing.T) {
	c, _ := newTestClient(t)
	r, err := c.Compare(context.Background(), CompareQuery{Indicator: "160", First: "Madrid", Second: "Cataluña"})
	if err != nil || num(r.First.Value) != 49.92 || num(r.Second.Value) != 142.0 || num(r.Difference) != -92.08 || num(r.Spain.Value) != 121.92 {
		t.Fatalf("compare = %+v, %v", r, err)
	}
	r, err = c.Compare(context.Background(), CompareQuery{Indicator: "160", First: "ES", Second: "Ceuta", Year: 2025})
	if err != nil || r.Difference != nil || r.Second.Value != nil || !hasWarning(r.Warnings, "regions_without_data") {
		t.Fatalf("compare with a missing figure = %+v, %v", r, err)
	}
	r, err = c.Compare(context.Background(), CompareQuery{Indicator: "62", First: "ES", Second: "AN"})
	if err != nil || r.Sex != SexWomen || num(r.Difference) != -0.72 {
		t.Fatalf("compare for women = %+v, %v", r, err)
	}
}

func TestRanking(t *testing.T) {
	c, _ := newTestClient(t)
	r, err := c.Ranking(context.Background(), RankingQuery{Indicator: "160"})
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, v := range r.Rows {
		got += string(rune('0'+v.Rank)) + v.Region.Code + " "
	}
	if got != "1AN 2CT 3IB 3GA 5MD " || len(r.WithoutData) != 14 || *r.Year != 2025 || num(r.Spain.Value) != 121.92 || !hasWarning(r.Warnings, "rank_is_not_quality") {
		t.Errorf("ranking = %s, %+v", got, r)
	}
	if r, err := c.Ranking(context.Background(), RankingQuery{Indicator: "160", Year: 1990}); err != nil || len(r.Rows) != 0 || len(r.WithoutData) != 19 || !hasWarning(r.Warnings, "no_data") {
		t.Errorf("empty year = %+v, %v", r, err)
	}
}

func TestSheet(t *testing.T) {
	c, _ := newTestClient(t)
	r, err := c.Sheet(context.Background(), "160")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Formula) != 3 || r.Formula[2] != "b = Total de pacientes = pendientes" {
		t.Errorf("formula = %q", r.Formula)
	}
	want := []string{"Lista de espera estructural.", "Control <90 mm Hg \u00a0y >5.", "Véase la metodología (https://inclasns.sanidad.gob.es/doc/m.pdf)."}
	if !slices.Equal(r.Definitions, want) {
		t.Errorf("definitions = %q", r.Definitions)
	}
	if text(r.DataSource) != "SISLE-SNS. Ministerio de Sanidad" || text(r.Periodicity) != "Semestral" || r.SheetURL != "https://inclasns.sanidad.gob.es/indicator-sheet?id=160" || r.Indicator.Unit != nil || text(r.Indicator.NumberFormat) != "#" {
		t.Errorf("sheet = %+v", r)
	}
	r, err = c.Sheet(context.Background(), "12")
	if err != nil || len(r.Observations) != 0 || r.Observations == nil || r.Description != nil || len(r.Notes) != 2 {
		t.Errorf("a placeholder must be empty: %+v, %v", r, err)
	}
}

func TestInvalidQueriesMakeNoRequest(t *testing.T) {
	c, srv := newTestClient(t)
	ctx := context.Background()
	run := map[string]func() error{
		"year":        func() error { _, err := c.WaitingLists(ctx, WaitingListsQuery{Year: 1989}); return err },
		"future year": func() error { _, err := c.Ranking(ctx, RankingQuery{Indicator: "160", Year: 2026}); return err },
		"range":       func() error { _, err := c.Series(ctx, SeriesQuery{Indicator: "160", From: 2020, To: 2019}); return err },
		"sex":         func() error { _, err := c.Series(ctx, SeriesQuery{Indicator: "160", Sex: "hombre"}); return err },
		"domain":      func() error { _, err := c.Indicators(ctx, IndicatorsQuery{Domain: "zzz", Limit: 1}); return err },
		"limit":       func() error { _, err := c.Indicators(ctx, IndicatorsQuery{Limit: MaxLimit + 1}); return err },
		"same region": func() error {
			_, err := c.Compare(ctx, CompareQuery{Indicator: "160", First: "MD", Second: "madrid"})
			return err
		},
		"missing region":  func() error { _, err := c.Compare(ctx, CompareQuery{Indicator: "160", First: "MD"}); return err },
		"national":        func() error { _, err := c.Ranking(ctx, RankingQuery{Indicator: "105"}); return err },
		"national region": func() error { _, err := c.Series(ctx, SeriesQuery{Indicator: "105", Regions: "MD"}); return err },
		"long regions": func() error {
			_, err := c.WaitingLists(ctx, WaitingListsQuery{Regions: strings.Repeat("MD,", 200)})
			return err
		},
	}
	for name, f := range run {
		var bad *ValidationError
		if err := f(); !errors.As(err, &bad) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	var nf *NotFoundError
	if _, err := c.Sheet(ctx, "9999"); !errors.As(err, &nf) {
		t.Errorf("unknown indicator: %v", err)
	}
	if srv.Hits.Load() != 0 {
		t.Errorf("%d requests", srv.Hits.Load())
	}
	if _, err := c.Series(ctx, SeriesQuery{Indicator: "105"}); err != nil {
		t.Errorf("national series: %v", err)
	}
}

func TestNewerYearThanTheSnapshot(t *testing.T) {
	c, srv := newTestClient(t)
	row := strings.Replace(inclasnstest.Row(50, 2025, 51, "99.5"), `"id":94,"name":"year2025"`, `"id":95,"name":"year2026"`, 1)
	srv.SetBody(DataPath, "["+inclasnstest.Entry(160, "8200", "", inclasnstest.Row(50, 2025, 51, "121.92"), row)+"]")
	r, err := c.Series(context.Background(), SeriesQuery{Indicator: "160"})
	if err != nil || len(r.Series[0].Points) != 2 || r.Series[0].Points[1].Year != 2026 {
		t.Fatalf("series = %+v, %v", r, err)
	}
}

func message(list []Warning, code string) string {
	for _, w := range list {
		if w.Code == code {
			return w.Message
		}
	}
	return ""
}

func TestUpdateDatesPointToTheNewsOfTheSite(t *testing.T) {
	c, _ := newTestClient(t)
	res, err := c.WaitingLists(context.Background(), WaitingListsQuery{})
	if err != nil {
		t.Fatal(err)
	}
	want := "The newest year of the waiting lists can hold the situation of 30 June until the ministry publishes the one of 31 December. The news panel of https://inclasns.sanidad.gob.es/main gives the cut-off date of the newest figures."
	if got := message(res.Warnings, "latest_year_may_be_june"); got != want {
		t.Errorf("warning = %q", got)
	}
	want = "The data export has no update date. INCLASNS lists its quarterly updates by source on https://inclasns.sanidad.gob.es/main: that is the update date to cite under the terms of use."
	if res.Source.UpdateNote != want {
		t.Errorf("update note = %q", res.Source.UpdateNote)
	}
}

func TestWaitingListsNameTheRegionsWithoutData(t *testing.T) {
	c, _ := newTestClient(t)
	missing := func(q WaitingListsQuery) []string {
		t.Helper()
		res, err := c.WaitingLists(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, w := range res.Warnings {
			if w.Code == "regions_without_data" {
				out = append(out, w.Message)
			}
		}
		return out
	}
	got := missing(WaitingListsQuery{Regions: "ES,MD,AN,CE", Year: 2025})
	if len(got) != 6 || got[0] != "No figure of indicator 160 for: Ceuta. Null means not available, not zero." ||
		got[1] != "No figure of indicator 353 for: Andalucía, Ceuta. Null means not available, not zero." {
		t.Errorf("warnings = %q", got)
	}
	if got := missing(WaitingListsQuery{Regions: "ES,MD"}); len(got) != 0 {
		t.Errorf("complete data: warnings = %q", got)
	}
}

func TestSeriesBreaks(t *testing.T) {
	c, srv := newTestClient(t)
	srv.SetText("indicator.observations.1130", "Un comentario.|A partir del año 2020, ruptura de serie por revisión de los datos de Cataluña.")
	srv.SetText("indicator.observations.3160", "Rotura de cadera, sin otra relación.")
	get := func(indicator, regions string) []Warning {
		t.Helper()
		r, err := c.Series(context.Background(), SeriesQuery{Indicator: indicator, Regions: regions})
		if err != nil {
			t.Fatal(err)
		}
		return r.Warnings
	}
	if got := message(get("12", "ES"), "series_break"); !strings.Contains(got, "indicator 12") || !strings.Contains(got, "sheet") {
		t.Errorf("warning = %q", got)
	}
	// The break of Andalucía has its own warning, for the regions that it affects.
	for _, tt := range [][2]string{{"160", "ES"}, {"160", "MD"}, {"62", "ES"}} {
		if got := message(get(tt[0], tt[1]), "series_break"); got != "" {
			t.Errorf("%v: warning = %q", tt, got)
		}
	}
	srv.SetText("indicator.observations.8200", "Rotura de serie (diciembre 2018) en Andalucía.|Ruptura de la serie en 2024.")
	c = NewClient(WithBaseURL(srv.URL))
	if w := get("160", "ES"); !hasWarning(w, "series_break") || !hasWarning(w, "series_break_andalucia_2018") {
		t.Errorf("a second break: warnings = %+v", w)
	}
}

func TestCompareAndRankingKeepTheNotes(t *testing.T) {
	c, _ := newTestClient(t)
	for _, tt := range []struct {
		first, second string
		year          int
		want          string
	}{
		{"AR", "MD", 2023, "Dato de 2022"},
		{"MD", "CT", 2023, ""},
		{"AR", "MD", 2024, "Ruptura de serie"},
		{"AR", "MD", 0, "Ruptura de serie"}, // the year of the figure of Spain
	} {
		r, err := c.Compare(context.Background(), CompareQuery{Indicator: "12", First: tt.first, Second: tt.second, Year: tt.year})
		if err != nil {
			t.Fatal(err)
		}
		if got := noteTexts(r.Notes); r.Notes == nil || got != tt.want {
			t.Errorf("%+v: notes = %q", tt, got)
		}
	}
	for year, want := range map[int]string{2023: "Dato de 2022", 2024: "Ruptura de serie", 0: "Ruptura de serie", 2022: ""} {
		r, err := c.Ranking(context.Background(), RankingQuery{Indicator: "12", Year: year})
		if err != nil {
			t.Fatal(err)
		}
		if got := noteTexts(r.Notes); r.Notes == nil || got != want {
			t.Errorf("ranking of %d: notes = %q", year, got)
		}
	}
}

func noteTexts(notes []Note) string {
	var texts []string
	for _, n := range notes {
		texts = append(texts, n.Text)
	}
	return strings.Join(texts, "|")
}
