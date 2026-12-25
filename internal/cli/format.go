package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/inclasns"
	"github.com/AbrahamCete/indicadores-sns-cli/internal/safe"
)

func writeJSON(ctx context.Context, w io.Writer, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return writeBytesContext(ctx, w, safe.WireEscapeJSON(buf.Bytes()))
}

// humanWriter builds terminal output. Every text is sanitized before it is formatted, so
// upstream text can never reach the terminal raw, and an unterminated escape sequence in
// one field cannot hide the others.
type humanWriter struct{ buf bytes.Buffer }

func (h *humanWriter) line(format string, args ...any) {
	clean := make([]any, len(args))
	for i, arg := range args {
		if s, ok := arg.(string); ok {
			arg = safe.SanitizeText(s)
		}
		clean[i] = arg
	}
	// The second pass covers arguments of other types.
	h.buf.WriteString(safe.SanitizeText(fmt.Sprintf(format, clean...)))
	h.buf.WriteByte('\n')
}

func (h *humanWriter) page(p inclasns.Page) {
	h.line("Matched: %d  Returned: %d  Offset: %d", p.TotalMatched, p.Returned, p.Offset)
	if p.NextOffset != nil {
		h.line("Next page: --offset %d", *p.NextOffset)
	}
}

func (h *humanWriter) warnings(warnings []inclasns.Warning) {
	for _, w := range warnings {
		h.line("Warning [%s]: %s", w.Code, w.Message)
	}
}

func (h *humanWriter) footer(warnings []inclasns.Warning, src inclasns.Source) {
	h.warnings(warnings)
	h.line("Source: %s. Retrieved: %s. Terms: %s", src.Provider, src.RetrievedAt, src.Terms)
	if src.Transport == inclasns.TransportLocalLoopbackOverride {
		h.line("Notice: INDICADORES_SNS_BASE_URL loopback override active; data was fetched from a local loopback server, not from the Ministry of Health.")
	}
}

func textOr(p *string) string {
	if p == nil {
		return "N/A"
	}
	return *p
}

func yearOr(p *int) string {
	if p == nil {
		return "N/A"
	}
	return strconv.Itoa(*p)
}

// numberOr prints every digit that INCLASNS publishes.
func numberOr(p *float64) string {
	if p == nil {
		return "N/A"
	}
	return strconv.FormatFloat(*p, 'f', -1, 64)
}

func (h *humanWriter) indicator(m inclasns.Indicator) {
	h.line("%d (code %s) | %s", m.ID, m.Code, textOr(m.Name))
}

func (h *humanWriter) value(v inclasns.RegionValue) {
	h.line("  %s (%s) | %s | %s", v.Region.Name, v.Region.Code, yearOr(v.Year), numberOr(v.Value))
}

func (h *humanWriter) notes(notes []inclasns.Note) {
	for _, n := range notes {
		where := "all regions"
		if n.Region != nil {
			where = n.Region.Name
		}
		h.line("Note for %d, %s: %s", n.Year, where, n.Text)
	}
}

func renderWaitingLists(h *humanWriter, r *inclasns.WaitingListsResult) {
	for _, l := range r.WaitingLists {
		h.indicator(l.Indicator.Indicator)
		for _, v := range l.Values {
			h.value(v)
		}
	}
	h.footer(r.Warnings, r.Source)
}

func renderIndicators(h *humanWriter, r *inclasns.IndicatorsResult) {
	h.page(r.Page)
	for _, i := range r.Rows {
		h.indicator(i)
		h.line("  %s > %s | sex: %s | coverage: %s", i.Domain, i.Group, i.Sex, i.Coverage)
	}
	h.footer(r.Warnings, r.Source)
}

func renderSeries(h *humanWriter, r *inclasns.SeriesResult) {
	h.indicator(r.Indicator.Indicator)
	h.line("Sex: %s", r.Sex)
	for _, s := range r.Series {
		h.line("%s (%s)", s.Region.Name, s.Region.Code)
		if len(s.Points) == 0 {
			h.line("  no figures")
		}
		for _, p := range s.Points {
			h.line("  %d  %s", p.Year, numberOr(p.Value))
		}
	}
	h.notes(r.Notes)
	h.footer(r.Warnings, r.Source)
}

func renderCompare(h *humanWriter, r *inclasns.CompareResult) {
	h.indicator(r.Indicator.Indicator)
	h.line("Sex: %s", r.Sex)
	h.value(r.First)
	h.value(r.Second)
	h.line("Difference (first minus second): %s", numberOr(r.Difference))
	h.line("Reference:")
	h.value(r.Spain)
	h.notes(r.Notes)
	h.footer(r.Warnings, r.Source)
}

func renderRanking(h *humanWriter, r *inclasns.RankingResult) {
	h.indicator(r.Indicator.Indicator)
	h.line("Sex: %s  Year: %s  Order: highest value first", r.Sex, yearOr(r.Year))
	for _, v := range r.Rows {
		h.line("  %2d  %s (%s) | %s", v.Rank, v.Region.Name, v.Region.Code, numberOr(&v.Value))
	}
	h.line("Reference:")
	h.value(r.Spain)
	h.notes(r.Notes)
	h.footer(r.Warnings, r.Source)
}

func (h *humanWriter) paragraphs(title string, lines []string) {
	if len(lines) == 0 {
		h.line("%s: N/A", title)
		return
	}
	h.line("%s:", title)
	for _, l := range lines {
		h.line("  %s", l)
	}
}

func renderSheet(h *humanWriter, r *inclasns.SheetResult) {
	i := r.Indicator
	h.indicator(i.Indicator)
	h.line("Short name: %s", textOr(i.ShortName))
	h.line("Domain: %s > %s | sex: %s | coverage: %s", i.Domain, i.Group, i.Sex, i.Coverage)
	h.line("Unit: %s | number format: %s", textOr(i.Unit), textOr(i.NumberFormat))
	h.line("Description: %s", textOr(r.Description))
	h.paragraphs("Formula", r.Formula)
	h.paragraphs("Definitions", r.Definitions)
	h.paragraphs("Observations", r.Observations)
	h.line("Periodicity: %s", textOr(r.Periodicity))
	h.line("Data source: %s | %s", textOr(r.DataSource), textOr(r.DataSourceURL))
	h.notes(r.Notes)
	h.line("Sheet: %s", r.SheetURL)
	h.footer(r.Warnings, r.Source)
}
