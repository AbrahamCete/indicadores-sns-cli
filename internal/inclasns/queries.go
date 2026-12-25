package inclasns

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// WaitingListsQuery selects regions (comma-separated, "all", or Spain if empty) and a year
// (the latest one if zero).
type WaitingListsQuery struct {
	Regions string
	Year    int
}

// IndicatorsQuery filters the catalogue.
type IndicatorsQuery struct {
	Search string
	Domain string
	Limit  int
	Offset int
}

// SeriesQuery selects the history of one indicator. Zero years leave the range open.
type SeriesQuery struct {
	Indicator string
	Regions   string
	From, To  int
	Sex       string
}

// CompareQuery selects two regions.
type CompareQuery struct {
	Indicator     string
	First, Second string
	Year          int
}

// RankingQuery selects an indicator and a year (the latest one if zero).
type RankingQuery struct {
	Indicator string
	Year      int
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func areaIDs(list []*area) []int {
	ids := make([]int, len(list))
	for i, a := range list {
		ids[i] = a.id
	}
	slices.Sort(ids) // equal selections share a cache entry
	return ids
}

func yearParam(year int) []int {
	if year == 0 {
		return []int{latestYearID}
	}
	return []int{yearIDs[year]}
}

func yearPtr(year int) *int {
	if year == 0 {
		return nil
	}
	return &year
}

func (c *Client) messages(ctx context.Context) (messages, time.Time, bool, error) {
	return fetch(ctx, c, MessagesPath, "the texts of the indicators", messagesTTL, parseMessages)
}

// answer is a response of the export together with the texts.
type answer struct {
	data   map[int]*dataset
	texts  messages
	source Source
}

// load reads the values and the texts at the same time.
func (c *Client) load(ctx context.Context, q dataRequest) (*answer, error) {
	type textsResult struct {
		m   messages
		err error
	}
	ch := make(chan textsResult, 1)
	textsCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		m, _, _, err := c.messages(textsCtx)
		ch <- textsResult{m, err}
	}()
	path := q.path()
	data, at, cached, err := fetch(ctx, c, path, "the indicator values", dataTTL, q.parse)
	if err != nil {
		cancel()
	}
	texts := <-ch
	if err := firstError(err, texts.err); err != nil {
		return nil, err
	}
	return &answer{data: data, texts: texts.m, source: c.source(path, at, cached)}, nil
}

func describe(e *Entry, texts messages) Indicator {
	coverage := coverageRegional
	if e.NationalOnly {
		coverage = coverageNational
	}
	return Indicator{
		ID: e.ID, Code: e.Code, Name: texts.text("name", e.Code), ShortName: texts.text("shortname", e.Code),
		Domain: groups[e.group].domain, Group: groups[e.group].name, KeyIndicator: e.KeyIndicator, Sex: e.Sex, Coverage: coverage,
	}
}

func (a *answer) measured(e *Entry) Measured {
	return Measured{Indicator: describe(e, a.texts), Format: a.data[e.ID].format}
}

// value returns the figure of a region. With year zero it is the newest one in the
// response, because the export resolves "latest" by itself.
func (d *dataset) value(a *area, year int) RegionValue {
	out := RegionValue{Region: a.region(), Year: yearPtr(year)}
	if year != 0 {
		out.Value = d.values[cellKey{a.id, year}]
		return out
	}
	for key, v := range d.values {
		if key.area == a.id && (out.Year == nil || key.year > *out.Year) {
			y := key.year
			out.Year, out.Value = &y, v
		}
	}
	return out
}

// notesWhere returns the notes that match, never nil.
func (d *dataset) notesWhere(match func(Note) bool) []Note {
	out := []Note{}
	for _, n := range d.notes {
		if match(n) {
			out = append(out, n)
		}
	}
	return out
}

// about reports whether the note applies to a region.
func (n Note) about(r Region) bool { return n.Region == nil || n.Region.Code == r.Code }

func (d *dataset) newestYear() int {
	newest := 0
	for key := range d.values {
		newest = max(newest, key.year)
	}
	return newest
}

func (d *dataset) allMissing() bool {
	for _, v := range d.values {
		if v != nil {
			return false
		}
	}
	return true
}

// caveats collects the warnings of a response in a stable order, without repetitions.
type caveats struct{ list []Warning }

func (w *caveats) add(code, message string) {
	if !slices.ContainsFunc(w.list, func(x Warning) bool { return x.Code == code && x.Message == message }) {
		w.list = append(w.list, Warning{Code: code, Message: message})
	}
}

func (w *caveats) scope() {
	w.add("regional_data_only", "INCLASNS has figures for Spain and its regions only. It has none for hospitals, health centres, or provinces.")
}

// data adds the caveats that depend on the indicator and on its values.
func (w *caveats) data(e *Entry, d *dataset, sex string, list []*area) {
	id := strconv.Itoa(e.ID)
	switch {
	case !d.allMissing():
	case e.Sex == sexWomenOnly && sex != SexWomen:
		w.add("sex_breakdown_unavailable", "Indicator "+id+" is published for women only, so it has no figures for the requested sex. Use women.")
	case sex != SexTotal && e.Sex == sexTotalOnly:
		w.add("sex_breakdown_unavailable", "Indicator "+id+" has no breakdown by sex, so every value is null. Use total.")
	case sex != SexTotal:
		w.add("sex_breakdown_unavailable", "INCLASNS has no figures by sex for this selection of indicator "+id+". Use total.")
	default:
		w.add("no_data", "INCLASNS has no figures for this selection of indicator "+id+". Null means not available, not zero.")
	}
	if e.Sex == sexWomenOnly && sex == SexWomen {
		w.add("women_only", "Indicator "+id+" is published for women only.")
	}
	if andalusiaBreakIndicators[e.ID] && slices.ContainsFunc(list, func(a *area) bool { return a.id == spainID || a.id == andalusiaID }) {
		w.add("series_break_andalucia_2018", "Andalucía changed how it counts waiting patients in December 2018. Do not compare its figures, or those of Spain, before and after that date.")
	}
	if halfYearIndicators[e.ID] {
		if d.newestYear() >= MaxYear {
			w.add("latest_year_may_be_june", "The newest year of the waiting lists can hold the situation of 30 June until the ministry publishes the one of 31 December. The news panel of "+UpdatesURL+" gives the cut-off date of the newest figures.")
		}
		w.add("specialty_breakdown_in_pdf", "INCLASNS has no waiting lists by medical specialty. The ministry publishes them in a PDF that this tool does not read: "+WaitingListReportURL)
	}
}

// seriesBreak points to the sheet when the ministry records a break of the series there,
// other than the one of Andalucía, which has its own warning.
func (w *caveats) seriesBreak(e *Entry, observations []string) {
	for _, line := range observations {
		text := foldText(line)
		if !strings.Contains(text, "serie") || !strings.Contains(text, "rotura") && !strings.Contains(text, "ruptura") {
			continue
		}
		if andalusiaBreakIndicators[e.ID] && strings.Contains(text, "andalucia") {
			continue
		}
		id := strconv.Itoa(e.ID)
		w.add("series_break", "The ministry records a break in the series of indicator "+id+", so its figures before and after it are not comparable. The observations of its sheet say when, and which regions it affects: read the sheet of indicator "+id+".")
		return
	}
}

// missingRegions names the regions without a figure. The subject is empty, or says which
// indicator lacks them when the response has several.
func (w *caveats) missingRegions(subject string, names []Region) {
	if len(names) == 0 {
		return
	}
	text := ""
	for i, r := range names {
		if i > 0 {
			text += ", "
		}
		text += r.Name
	}
	w.add("regions_without_data", "No figure"+subject+" for: "+text+". Null means not available, not zero.")
}

// WaitingLists returns the six general waiting list indicators.
func (c *Client) WaitingLists(ctx context.Context, q WaitingListsQuery) (*WaitingListsResult, error) {
	list, err := parseRegions(q.Regions)
	if err := firstError(err, validateYear("year", q.Year)); err != nil {
		return nil, err
	}
	ids := make([]int, len(waitingIndicators))
	for i, w := range waitingIndicators {
		ids[i] = w.id
	}
	a, err := c.load(ctx, dataRequest{indicators: ids, areas: areaIDs(list), years: yearParam(q.Year), sex: sexTotalID})
	if err != nil {
		return nil, err
	}
	res := &WaitingListsResult{RequestedYear: yearPtr(q.Year), WaitingLists: []WaitingList{}, SpecialtyBreakdowns: WaitingListReportURL, Source: a.source}
	var w caveats
	w.scope()
	for _, spec := range waitingIndicators {
		e, d := entryByID[spec.id], a.data[spec.id]
		row := WaitingList{Topic: spec.topic, Measure: spec.measure, Indicator: a.measured(e), Values: []RegionValue{}}
		var missing []Region
		for _, r := range list {
			v := d.value(r, q.Year)
			if v.Value == nil {
				missing = append(missing, v.Region)
			}
			row.Values = append(row.Values, v)
		}
		res.WaitingLists = append(res.WaitingLists, row)
		w.data(e, d, SexTotal, list)
		w.missingRegions(" of indicator "+strconv.Itoa(e.ID), missing)
	}
	res.Warnings = w.list
	return res, nil
}

// Indicators searches the catalogue.
func (c *Client) Indicators(ctx context.Context, q IndicatorsQuery) (*IndicatorsResult, error) {
	inDomain, err := domainMatcher(q.Domain)
	if err := firstError(err, validateText("search", q.Search, MaxQueryLength), validatePage(q.Limit, q.Offset)); err != nil {
		return nil, err
	}
	texts, at, cached, err := c.messages(ctx)
	if err != nil {
		return nil, err
	}
	match := wordMatcher(q.Search)
	rows := []Indicator{}
	for i := range catalogue {
		e := &catalogue[i]
		id := strconv.Itoa(e.ID)
		if d := describe(e, texts); inDomain(e) && match(d.Name, d.ShortName, texts.text("description", e.Code), &d.Domain, &d.Group, &id, &e.Code) {
			rows = append(rows, d)
		}
	}
	res := &IndicatorsResult{Source: c.source(MessagesPath, at, cached)}
	res.Rows, res.Page = paginate(rows, q.Limit, q.Offset)
	var w caveats
	w.scope()
	w.add("embedded_catalogue", "The list of indicators is a copy of 25 December 2026. Indicators added later are missing.")
	res.Warnings = w.list
	return res, nil
}

// Series returns the history of an indicator.
func (c *Client) Series(ctx context.Context, q SeriesQuery) (*SeriesResult, error) {
	e, err := parseIndicator(q.Indicator)
	if err != nil {
		return nil, err
	}
	list, err := parseRegions(q.Regions)
	sex, sexErr := resolveSex(e, q.Sex)
	if err := firstError(err, sexErr, validateYear("from", q.From), validateYear("to", q.To)); err != nil {
		return nil, err
	}
	if q.From != 0 && q.To != 0 && q.From > q.To {
		return nil, invalidf("from must not be after to")
	}
	if err := requireRegional(e, list); err != nil {
		return nil, err
	}
	years := []int{}
	for y := max(q.From, MinYear); y <= MaxYear && (q.To == 0 || y <= q.To); y++ {
		years = append(years, yearIDs[y])
	}
	if q.To == 0 {
		years = append(years, latestYearID) // also finds years newer than this version
	}
	a, err := c.load(ctx, dataRequest{indicators: []int{e.ID}, areas: areaIDs(list), years: years, sex: sexIDs[sex]})
	if err != nil {
		return nil, err
	}
	d := a.data[e.ID]
	res := &SeriesResult{Indicator: a.measured(e), Sex: sex, From: yearPtr(q.From), To: yearPtr(q.To), Series: []Series{}, Source: a.source,
		Notes: d.notesWhere(func(n Note) bool {
			return n.Year >= q.From && (q.To == 0 || n.Year <= q.To) && slices.ContainsFunc(list, func(r *area) bool { return n.about(r.region()) })
		})}
	var missing []Region
	for _, r := range list {
		s, found := Series{Region: r.region(), Points: []Point{}}, false
		for key, v := range d.values {
			// "Latest" can be older than the requested range.
			if key.area == r.id && key.year >= q.From {
				s.Points = append(s.Points, Point{Year: key.year, Value: v})
				found = found || v != nil
			}
		}
		slices.SortFunc(s.Points, func(x, y Point) int { return cmp.Compare(x.Year, y.Year) })
		if !found {
			missing = append(missing, r.region())
		}
		res.Series = append(res.Series, s)
	}
	var w caveats
	w.scope()
	w.data(e, d, sex, list)
	w.seriesBreak(e, a.texts.lines("observations", e.Code))
	w.missingRegions("", missing)
	res.Warnings = w.list
	return res, nil
}

// single loads one indicator for one year.
func (c *Client) single(ctx context.Context, e *Entry, list []*area, year int) (*answer, *dataset, string, error) {
	sex, err := resolveSex(e, "")
	if err != nil {
		return nil, nil, "", err
	}
	a, err := c.load(ctx, dataRequest{indicators: []int{e.ID}, areas: areaIDs(list), years: yearParam(year), sex: sexIDs[sex]})
	if err != nil {
		return nil, nil, "", err
	}
	return a, a.data[e.ID], sex, nil
}

// Compare returns the values of two regions and of Spain.
func (c *Client) Compare(ctx context.Context, q CompareQuery) (*CompareResult, error) {
	e, err := parseIndicator(q.Indicator)
	if err != nil {
		return nil, err
	}
	first, err1 := parseRequiredRegion("ccaa1", q.First)
	second, err2 := parseRequiredRegion("ccaa2", q.Second)
	if err := firstError(err1, err2, validateYear("year", q.Year)); err != nil {
		return nil, err
	}
	if first == second {
		return nil, invalidf("the two regions must be different")
	}
	pair := []*area{first, second}
	if err := requireRegional(e, pair); err != nil {
		return nil, err
	}
	spain := areaByID[spainID]
	list := pair
	if first != spain && second != spain {
		list = append(list, spain)
	}
	a, d, sex, err := c.single(ctx, e, list, q.Year)
	if err != nil {
		return nil, err
	}
	res := &CompareResult{Indicator: a.measured(e), Sex: sex, RequestedYear: yearPtr(q.Year),
		First: d.value(first, q.Year), Second: d.value(second, q.Year), Spain: d.value(spain, q.Year), Source: a.source}
	// The newest figures of the regions can be of different years.
	res.Notes = d.notesWhere(func(n Note) bool {
		return slices.ContainsFunc([]RegionValue{res.First, res.Second, res.Spain}, func(v RegionValue) bool {
			return v.Year != nil && *v.Year == n.Year && n.about(v.Region)
		})
	})
	var w caveats
	w.scope()
	w.data(e, d, sex, list)
	var missing []Region
	for _, v := range []RegionValue{res.First, res.Second} {
		if v.Value == nil {
			missing = append(missing, v.Region)
		}
	}
	w.missingRegions("", missing)
	if len(missing) == 0 {
		if *res.First.Year == *res.Second.Year {
			diff := math.Round((*res.First.Value-*res.Second.Value)*1e9) / 1e9
			res.Difference = &diff
		} else {
			w.add("different_years", "The newest figures of the two regions are of different years, so there is no difference between them.")
		}
	}
	res.Warnings = w.list
	return res, nil
}

func parseRequiredRegion(name, s string) (*area, error) {
	if s == "" {
		return nil, invalidf("%s is required", name)
	}
	return parseRegion(name, s)
}

// Ranking orders the regions by value for one year.
func (c *Client) Ranking(ctx context.Context, q RankingQuery) (*RankingResult, error) {
	e, err := parseIndicator(q.Indicator)
	if err != nil {
		return nil, err
	}
	list := everyArea()
	if err := firstError(validateYear("year", q.Year), requireRegional(e, list)); err != nil {
		return nil, err
	}
	a, d, sex, err := c.single(ctx, e, list, q.Year)
	if err != nil {
		return nil, err
	}
	// All rows must be of one year.
	year := q.Year
	if year == 0 {
		year = d.newestYear()
	}
	res := &RankingResult{Indicator: a.measured(e), Sex: sex, RequestedYear: yearPtr(q.Year), Year: yearPtr(year), Order: "highest_value_first",
		Rows: []RankedValue{}, WithoutData: []Region{}, Spain: d.value(areaByID[spainID], year), Source: a.source,
		// A ranking has every region, so only the year matters.
		Notes: d.notesWhere(func(n Note) bool { return n.Year == year })}
	for _, r := range list {
		if r.id == spainID {
			continue
		}
		if v := d.values[cellKey{r.id, year}]; v != nil {
			res.Rows = append(res.Rows, RankedValue{Region: r.region(), Value: *v})
		} else {
			res.WithoutData = append(res.WithoutData, r.region())
		}
	}
	slices.SortStableFunc(res.Rows, func(x, y RankedValue) int { return cmp.Compare(y.Value, x.Value) })
	for i := range res.Rows {
		res.Rows[i].Rank = i + 1
		if i > 0 && res.Rows[i].Value == res.Rows[i-1].Value {
			res.Rows[i].Rank = res.Rows[i-1].Rank
		}
	}
	var w caveats
	w.scope()
	w.add("rank_is_not_quality", "Rank 1 is the highest value, which is not always the best one: a long wait also ranks first.")
	w.data(e, d, sex, list)
	w.missingRegions("", res.WithoutData)
	res.Warnings = w.list
	return res, nil
}

// Sheet returns the technical sheet of an indicator.
func (c *Client) Sheet(ctx context.Context, indicator string) (*SheetResult, error) {
	e, err := parseIndicator(indicator)
	if err != nil {
		return nil, err
	}
	spain := []*area{areaByID[spainID]}
	a, d, sex, err := c.single(ctx, e, spain, 0)
	if err != nil {
		return nil, err
	}
	res := &SheetResult{
		Indicator:   a.measured(e),
		Description: a.texts.text("description", e.Code), Formula: a.texts.lines("formula", e.Code),
		Definitions: a.texts.lines("definition", e.Code), Observations: a.texts.lines("observations", e.Code),
		Periodicity: a.texts.text("periodicity", e.Code), DataSource: a.texts.text("sourceDescription", e.Code), DataSourceURL: d.sourceURL,
		Notes: append([]Note{}, d.notes...), SheetURL: DefaultBaseURL + sheetPath + strconv.Itoa(e.ID), Source: a.source,
	}
	var w caveats
	w.scope()
	w.data(e, d, sex, spain)
	if res.DataSourceURL != nil {
		w.add("unchecked_source_url", "data_source_url is the address that INCLASNS gives. This tool does not check it, and some of them no longer work.")
	}
	res.Warnings = w.list
	return res, nil
}
