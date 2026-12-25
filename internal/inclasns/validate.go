package inclasns

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/AbrahamCete/indicadores-sns-cli/internal/safe"
)

// Bounds shared by the CLI and the MCP schemas.
const (
	DefaultLimit   = 50
	MaxLimit       = 200
	MaxOffset      = 100_000
	MaxQueryLength = 100
	MaxRegionsText = 400

	// IndicatorPattern accepts an identifier (160) or a four-digit code (8200).
	IndicatorPattern = `^[0-9]{1,4}$`
	codeDigits       = 4

	allRegions = "all"
)

var indicatorRe = regexp.MustCompile(IndicatorPattern)

func invalidf(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

func validatePage(limit, offset int) error {
	if limit < 1 || limit > MaxLimit {
		return invalidf("limit must be between 1 and %d", MaxLimit)
	}
	if offset < 0 || offset > MaxOffset {
		return invalidf("offset must be between 0 and %d", MaxOffset)
	}
	return nil
}

func validateYear(name string, year int) error {
	if _, ok := yearIDs[year]; year != 0 && !ok {
		return invalidf("%s must be between %d and %d", name, MinYear, MaxYear)
	}
	return nil
}

func validateText(name, s string, maxRunes int) error {
	switch {
	case s == "":
		return nil
	case safe.HasInvalidInput(s):
		return invalidf("%s contains invalid UTF-8, control, or BiDi characters", name)
	case foldText(s) == "":
		return invalidf("%s must contain letters or digits", name)
	case len([]rune(s)) > maxRunes:
		return invalidf("%s exceeds %d characters", name, maxRunes)
	}
	return nil
}

// parseIndicator resolves an identifier or a code. Some codes look like identifiers with
// leading zeros (0010 and 10 are different indicators), so four digits are always a code.
func parseIndicator(s string) (*Entry, error) {
	if !indicatorRe.MatchString(s) {
		return nil, invalidf("indicator must be an id such as 160 or a four-digit code such as 8200; use the indicator search to find it")
	}
	var e *Entry
	if len(s) == codeDigits {
		e = entryByCode[s]
	} else if id, err := strconv.Atoi(s); err == nil && s[0] != '0' {
		e = entryByID[id]
	}
	if e == nil {
		return nil, &NotFoundError{Message: fmt.Sprintf("INCLASNS has no indicator with the id or code %s", s)}
	}
	return e, nil
}

func parseRegion(name, s string) (*area, error) {
	if err := validateText(name, s, MaxQueryLength); err != nil {
		return nil, err
	}
	if a := areaByName[foldText(s)]; a != nil {
		return a, nil
	}
	return nil, invalidf("%s must be Spain, an autonomous community, Ceuta, or Melilla, as a name or a code such as Madrid or MD", name)
}

// parseRegions resolves a comma-separated list, "all", or nothing, which means Spain.
func parseRegions(s string) ([]*area, error) {
	if s == "" {
		return []*area{areaByID[spainID]}, nil
	}
	if err := validateText("ccaa", s, MaxRegionsText); err != nil {
		return nil, err
	}
	if foldText(s) == allRegions {
		return everyArea(), nil
	}
	var list []*area
	seen := map[int]bool{}
	for _, part := range strings.Split(s, ",") {
		if foldText(part) == "" {
			return nil, invalidf("ccaa has an empty entry")
		}
		a, err := parseRegion("ccaa", part)
		if err != nil {
			return nil, err
		}
		if !seen[a.id] {
			seen[a.id] = true
			list = append(list, a)
		}
	}
	return list, nil
}

func everyArea() []*area {
	list := make([]*area, len(areas))
	for i := range areas {
		list[i] = &areas[i]
	}
	return list
}

// requireRegional rejects regions for the indicators that only have figures for Spain.
func requireRegional(e *Entry, list []*area) error {
	for _, a := range list {
		if e.NationalOnly && a.id != spainID {
			return invalidf("indicator %d (%s) has figures for Spain only, not for regions", e.ID, e.Code)
		}
	}
	return nil
}

// resolveSex applies the default, which is the total, or women for the indicators that
// have no total.
func resolveSex(e *Entry, sex string) (string, error) {
	if sex == "" {
		if e.Sex == sexWomenOnly {
			return SexWomen, nil
		}
		return SexTotal, nil
	}
	if _, ok := sexIDs[sex]; !ok {
		return "", invalidf("sex must be total, men, or women")
	}
	return sex, nil
}

func domainMatcher(domain string) (func(*Entry) bool, error) {
	if err := validateText("domain", domain, MaxQueryLength); err != nil {
		return nil, err
	}
	match := wordMatcher(domain)
	known := make([]bool, len(groups))
	found := false
	names := make([]string, len(groups))
	for i, g := range groups {
		known[i] = match(&g.domain, &g.name)
		found = found || known[i]
		names[i] = g.name
	}
	if !found {
		return nil, invalidf("domain matches no heading of INCLASNS; the headings are Salud, Determinantes sociales de la salud, Sistema sanitario, %s", strings.Join(names, ", "))
	}
	return func(e *Entry) bool { return known[e.group] }, nil
}
