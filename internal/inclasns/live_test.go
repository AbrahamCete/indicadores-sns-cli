package inclasns

import (
	"context"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestLive reads the real service. It makes about thirteen requests.
func TestLive(t *testing.T) {
	if os.Getenv("INDICADORES_SNS_LIVE") != "1" {
		t.Skip("set INDICADORES_SNS_LIVE=1 to query INCLASNS")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	c := NewClient()

	t.Run("drift", func(t *testing.T) { liveDrift(ctx, t, c) })
	t.Run("texts", func(t *testing.T) { liveTexts(ctx, t, c) })
	t.Run("catalogue", func(t *testing.T) { liveCatalogue(ctx, t, c) })

	t.Run("waiting lists", func(t *testing.T) {
		res, err := c.WaitingLists(ctx, WaitingListsQuery{Regions: "all", Year: 2025})
		if err != nil {
			t.Fatal(err)
		}
		// The figures of 2025 are final since the third quarter of 2026.
		want := map[int][2]float64{160: {121.92, 49.92}, 353: {21.64, 0.82}, 169: {101.82, 68.38}, 352: {61.48, 63.46}}
		for _, l := range res.WaitingLists {
			if len(l.Values) != 20 || l.Indicator.Name == nil {
				t.Errorf("%d: %d values", l.Indicator.ID, len(l.Values))
			}
			for _, v := range l.Values {
				if v.Value == nil {
					t.Errorf("%d: no figure for %s", l.Indicator.ID, v.Region.Name)
					continue
				}
				w, ok := want[l.Indicator.ID]
				if i := strings.Index("ES MD", v.Region.Code); ok && i >= 0 {
					t.Logf("%d %s = %v", l.Indicator.ID, v.Region.Code, *v.Value)
					if *v.Value != w[i/3] {
						t.Errorf("%d %s = %v, want %v", l.Indicator.ID, v.Region.Code, *v.Value, w[i/3])
					}
				}
			}
		}
	})

	t.Run("sex", func(t *testing.T) {
		men, err := c.Series(ctx, SeriesQuery{Indicator: "160", Sex: SexMen, From: 2023})
		if err != nil || !hasWarning(men.Warnings, "sex_breakdown_unavailable") || len(men.Series[0].Points) == 0 || men.Series[0].Points[0].Value != nil {
			t.Errorf("160 for men = %+v, %v", men, err)
		}
		split, err := c.Series(ctx, SeriesQuery{Indicator: "12", Sex: SexWomen, From: 2020})
		if err != nil || hasWarning(split.Warnings, "sex_breakdown_unavailable") || split.Series[0].Points[0].Value == nil {
			t.Errorf("12 for women = %+v, %v", split, err)
		}
		women, err := c.Ranking(ctx, RankingQuery{Indicator: "62"})
		if err != nil || women.Sex != SexWomen || len(women.Rows) < 17 {
			t.Errorf("ranking of 62 = %+v, %v", women, err)
		}
	})

	t.Run("notes and breaks", func(t *testing.T) {
		const note = "Dato correspondiente a 2014"
		r, err := c.Ranking(ctx, RankingQuery{Indicator: "217", Year: 2015})
		if err != nil || !strings.Contains(noteTexts(r.Notes), note) {
			t.Errorf("ranking of 217 = %+v, %v", r, err)
		}
		cmp, err := c.Compare(ctx, CompareQuery{Indicator: "217", First: "AR", Second: "MD", Year: 2015})
		if err != nil || !strings.Contains(noteTexts(cmp.Notes), note) {
			t.Errorf("comparison of 217 = %+v, %v", cmp, err)
		}
		staff, err := c.Series(ctx, SeriesQuery{Indicator: "65", Regions: "CT", From: 2018})
		if err != nil || !hasWarning(staff.Warnings, "series_break") {
			t.Errorf("series of 65 = %+v, %v", staff, err)
		}
		// The breaks known on 25 December 2026, except the four of Andalucía. The document also
		// has texts on breaks of 3090 and 3100, which are no longer in the catalogue.
		m, _, _, err := c.messages(ctx)
		if err != nil {
			t.Fatal(err)
		}
		breaks := 0
		for i := range catalogue {
			var w caveats
			w.seriesBreak(&catalogue[i], m.lines("observations", catalogue[i].Code))
			breaks += len(w.list)
		}
		if breaks < 12 {
			t.Errorf("%d indicators with a break, want at least 12", breaks)
		}
	})

	t.Run("sheet", func(t *testing.T) {
		s, err := c.Sheet(ctx, "8200")
		if err != nil || len(s.Formula) != 3 || len(s.Definitions) < 3 || !strings.Contains(strings.Join(s.Observations, " "), "Andalucía") || s.DataSource == nil {
			t.Errorf("sheet = %+v, %v", s, err)
		}
	})
}

func liveDrift(ctx context.Context, t *testing.T, c *Client) {
	page, _, _, err := fetch(ctx, c, "/main", "the main page", time.Minute, func(r io.Reader) (mainPage, int, error) {
		raw, err := io.ReadAll(r)
		// The warnings and the citation advice send users to this news panel.
		for _, want := range []string{"Actualización en el", "Listas de espera, "} {
			if err == nil && !strings.Contains(string(raw), want) {
				t.Errorf("the news panel lacks %q", want)
			}
		}
		return parseMain(string(raw)), 0, err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("/main has %d indicators, %d regions, %d years", len(page.indicators), len(page.areas), len(page.years))
	if len(page.indicators) != len(catalogue) {
		t.Errorf("%d indicators, the catalogue has %d", len(page.indicators), len(catalogue))
	}
	for i, got := range page.indicators {
		e := entryByID[got.id]
		if e == nil {
			t.Errorf("new indicator %d", got.id)
			continue
		}
		if groups[e.group] != got.group || e.KeyIndicator != got.listed || i < len(catalogue) && catalogue[i].ID != got.id {
			t.Errorf("indicator %d changed: %+v", got.id, got)
		}
	}
	for id := range page.areas {
		if areaByID[id] == nil {
			t.Errorf("new region %d", id)
		}
	}
	if len(page.areas) != len(areas) {
		t.Errorf("%d regions", len(page.areas))
	}
	for id, label := range page.years {
		if year, ok := yearByID[id]; id != latestYearID && id != firstYearID && (!ok || strconv.Itoa(year) != label) {
			t.Errorf("year %d is %s", id, label)
		}
	}
	if len(page.years) != len(yearIDs)+2 {
		t.Errorf("%d years", len(page.years))
	}
}

func liveTexts(ctx context.Context, t *testing.T, c *Client) {
	m, _, _, err := c.messages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d texts", len(m))
	for _, e := range catalogue {
		if m.text("name", e.Code) == nil || m.text("shortname", e.Code) == nil {
			t.Errorf("indicator %d has no name", e.ID)
		}
		for _, field := range []string{"name", "description", "formula", "definition", "observations", "sourceDescription", "periodicity"} {
			for _, bad := range []string{"</", "&nbsp;", `\n`, "indicator." + field} {
				if v := m[field+"."+e.Code]; strings.Contains(v, bad) {
					t.Errorf("%s of %d contains %q", field, e.ID, bad)
				}
			}
		}
	}
	if name := m.text("name", "8200"); name == nil || !strings.HasPrefix(*name, "Tiempo medio de espera (días)") {
		t.Errorf("name of 8200 = %v", name)
	}
}

// liveCatalogue asks for all 186 indicators at once, which also checks every code.
func liveCatalogue(ctx context.Context, t *testing.T, c *Client) {
	ids := []int{}
	for _, e := range catalogue {
		ids = append(ids, e.ID)
	}
	var wg sync.WaitGroup
	defer wg.Wait()
	for _, sex := range []int{sexTotalID, sexMenID, sexWomenID} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			checkFigures(ctx, t, c, ids, sex)
		}()
	}
	var nf *NotFoundError
	if _, err := c.Sheet(ctx, "9999"); !errors.As(err, &nf) {
		t.Errorf("unknown indicator: %v", err)
	}
}

// checkFigures compares the figures of all indicators for one sex with the catalogue.
func checkFigures(ctx context.Context, t *testing.T, c *Client, ids []int, sex int) {
	q := dataRequest{indicators: ids, areas: []int{34, 39, 43, spainID}, years: []int{latestYearID}, sex: sex}
	data, _, _, err := fetch(ctx, c, q.path(), "all indicators", time.Minute, q.parse)
	if err != nil {
		t.Error(err)
		return
	}
	withValue := 0
	for i := range catalogue {
		e := &catalogue[i]
		d := data[e.ID]
		if !d.allMissing() {
			withValue++
		}
		want := sex == sexTotalID && e.Sex != sexWomenOnly || sex == sexWomenID && e.Sex != sexTotalOnly || sex == sexMenID && e.Sex == sexSplit
		if d.allMissing() == want {
			t.Errorf("indicator %d (%s): figures for sex %d = %v", e.ID, e.Sex, sex, !want)
		}
		regional := false
		for key, v := range d.values {
			regional = regional || key.area != spainID && v != nil
		}
		if usual, _ := resolveSex(e, ""); sexIDs[usual] == sex && regional == e.NationalOnly {
			t.Errorf("indicator %d: regional figures = %v", e.ID, regional)
		}
	}
	t.Logf("sex %d: %d of %d indicators have figures", sex, withValue, len(data))
}
