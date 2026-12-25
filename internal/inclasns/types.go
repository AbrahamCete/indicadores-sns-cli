// Package inclasns implements a hardened, strictly read-only client for INCLASNS, the key
// indicators of the Spanish National Health System published by the Ministry of Health.
package inclasns

import "time"

const (
	// DefaultBaseURL is the official origin of INCLASNS.
	DefaultBaseURL = "https://inclasns.sanidad.gob.es"

	// DefaultTimeout bounds one command or tool call, which makes at most two requests.
	DefaultTimeout = 60 * time.Second

	// UserAgent is the honest descriptive User-Agent sent with every request.
	UserAgent = "indicadores-sns-cli/0.1 (+https://github.com/AbrahamCete/indicadores-sns-cli)"

	// AttributionText is the citation that the terms of use suggest, verbatim.
	AttributionText = "Ministerio de Sanidad. S.G. Información Sanitaria. Indicadores Clave del Sistema Nacional de Salud (INCLASNS)"
	// TermsURL holds the reuse conditions.
	TermsURL = "https://inclasns.sanidad.gob.es/terms"
	// UpdatesURL is the page whose news panel lists the quarterly updates of INCLASNS by source,
	// with the cut-off date of the waiting lists.
	UpdatesURL = "https://inclasns.sanidad.gob.es/main"
	// WaitingListReportURL is the newest official waiting list report known to this version.
	// It has the breakdown by specialty, which INCLASNS does not publish.
	WaitingListReportURL = "https://www.sanidad.gob.es/estadEstudios/estadisticas/inforRecopilaciones/docs/LISTAS_PUBLICACION_jun2026.pdf"

	// TransportLocalLoopbackOverride marks responses obtained through INDICADORES_SNS_BASE_URL.
	TransportLocalLoopbackOverride = "local_loopback_override"

	updateNote = "The data export has no update date. INCLASNS lists its quarterly updates by source on " + UpdatesURL + ": that is the update date to cite under the terms of use."
)

const (
	// DataPath is the export of indicator values.
	DataPath = "/export/data"
	// MessagesPath is the document with the Spanish texts of the site.
	MessagesPath = "/messages/messages_ES.properties"
	sheetPath    = "/indicator-sheet?id="
)

// Source exposes provenance, terms, and attribution for every response.
type Source struct {
	Provider    string `json:"provider"`
	Terms       string `json:"terms"`
	URL         string `json:"url"`
	RetrievedAt string `json:"retrieved_at"`
	UpdateNote  string `json:"update_note"`
	Cached      bool   `json:"cached"`
	Transport   string `json:"transport,omitempty"`
}

// Warning is a structured data-quality caveat.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Page describes the returned slice of all matching rows.
type Page struct {
	TotalMatched int  `json:"total_matched"`
	Offset       int  `json:"offset"`
	Limit        int  `json:"limit"`
	Returned     int  `json:"returned"`
	NextOffset   *int `json:"next_offset"`
}

// paginate returns the requested slice of rows, never nil, and its description.
func paginate[T any](rows []T, limit, offset int) ([]T, Page) {
	start := min(offset, len(rows))
	page := append([]T{}, rows[start:min(start+limit, len(rows))]...)
	p := Page{TotalMatched: len(rows), Offset: offset, Limit: limit, Returned: len(page)}
	if next := offset + len(page); len(page) > 0 && next < len(rows) {
		p.NextOffset = &next
	}
	return page, p
}

// Indicator identifies one indicator. Names are the Spanish ones of the ministry, and are
// nil if INCLASNS has none.
type Indicator struct {
	ID           int     `json:"id"`
	Code         string  `json:"code"`
	Name         *string `json:"name"`
	ShortName    *string `json:"short_name"`
	Domain       string  `json:"domain"`
	Group        string  `json:"group"`
	KeyIndicator bool    `json:"key_indicator"`
	Sex          string  `json:"sex_breakdown"`
	Coverage     string  `json:"coverage"`
}

// Format describes how INCLASNS presents the values of an indicator.
type Format struct {
	Unit         *string `json:"unit"`
	NumberFormat *string `json:"number_format"`
}

// Measured is an indicator together with the format of its values.
type Measured struct {
	Indicator
	Format
}

// Region is Spain, an autonomous community, or an autonomous city.
type Region struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// RegionValue is the value of one region. Value is nil when INCLASNS has no figure.
type RegionValue struct {
	Region Region   `json:"region"`
	Year   *int     `json:"year"`
	Value  *float64 `json:"value"`
}

// WaitingList is one waiting list indicator with its values.
type WaitingList struct {
	Topic     string        `json:"topic"`
	Measure   string        `json:"measure"`
	Indicator Measured      `json:"indicator"`
	Values    []RegionValue `json:"values"`
}

// WaitingListsResult holds the waiting lists of the selected regions.
type WaitingListsResult struct {
	RequestedYear       *int          `json:"requested_year"` // nil for the latest one
	WaitingLists        []WaitingList `json:"waiting_lists"`
	SpecialtyBreakdowns string        `json:"specialty_breakdowns_pdf"`
	Warnings            []Warning     `json:"warnings"`
	Source              Source        `json:"source"`
}

// IndicatorsResult is a page of the catalogue.
type IndicatorsResult struct {
	Page
	Rows     []Indicator `json:"rows"`
	Warnings []Warning   `json:"warnings"`
	Source   Source      `json:"source"`
}

// Point is the value of one year.
type Point struct {
	Year  int      `json:"year"`
	Value *float64 `json:"value"`
}

// Series holds the values of one region, oldest first.
type Series struct {
	Region Region  `json:"region"`
	Points []Point `json:"points"`
}

// Note is a remark of INCLASNS on one year, for one region or for all of them.
type Note struct {
	Year   int     `json:"year"`
	Region *Region `json:"region"`
	Text   string  `json:"text"`
}

// SeriesResult holds the history of one indicator.
type SeriesResult struct {
	Indicator Measured  `json:"indicator"`
	Sex       string    `json:"sex"`
	From      *int      `json:"from"`
	To        *int      `json:"to"`
	Series    []Series  `json:"series"`
	Notes     []Note    `json:"notes"`
	Warnings  []Warning `json:"warnings"`
	Source    Source    `json:"source"`
}

// CompareResult compares two regions, with Spain as a reference.
type CompareResult struct {
	Indicator     Measured    `json:"indicator"`
	Sex           string      `json:"sex"`
	RequestedYear *int        `json:"requested_year"`
	First         RegionValue `json:"first"`
	Second        RegionValue `json:"second"`
	Difference    *float64    `json:"difference"` // first minus second
	Spain         RegionValue `json:"spain"`
	Notes         []Note      `json:"notes"`
	Warnings      []Warning   `json:"warnings"`
	Source        Source      `json:"source"`
}

// RankedValue is a region with its position. Equal values share a position.
type RankedValue struct {
	Rank   int     `json:"rank"`
	Region Region  `json:"region"`
	Value  float64 `json:"value"`
}

// RankingResult orders the regions from the highest value to the lowest.
type RankingResult struct {
	Indicator     Measured      `json:"indicator"`
	Sex           string        `json:"sex"`
	RequestedYear *int          `json:"requested_year"`
	Year          *int          `json:"year"`
	Order         string        `json:"order"`
	Rows          []RankedValue `json:"rows"`
	WithoutData   []Region      `json:"without_data"`
	Spain         RegionValue   `json:"spain"`
	Notes         []Note        `json:"notes"`
	Warnings      []Warning     `json:"warnings"`
	Source        Source        `json:"source"`
}

// SheetResult is the technical sheet of one indicator.
type SheetResult struct {
	Indicator     Measured  `json:"indicator"`
	Description   *string   `json:"description"`
	Formula       []string  `json:"formula"`
	Definitions   []string  `json:"definitions"`
	Observations  []string  `json:"observations"`
	Periodicity   *string   `json:"periodicity"`
	DataSource    *string   `json:"data_source"`
	DataSourceURL *string   `json:"data_source_url"`
	Notes         []Note    `json:"notes"`
	SheetURL      string    `json:"sheet_url"`
	Warnings      []Warning `json:"warnings"`
	Source        Source    `json:"source"`
}

// ValidationError indicates invalid input, detected before any network access (exit code 2).
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// NotFoundError indicates that INCLASNS has no such indicator (exit code 3).
type NotFoundError struct{ Message string }

func (e *NotFoundError) Error() string { return e.Message }

// UpstreamError indicates an upstream, network, or response failure (exit code 1).
type UpstreamError struct {
	StatusCode int
	Blocked    bool
	RetryAfter string
	Message    string
}

func (e *UpstreamError) Error() string { return e.Message }
