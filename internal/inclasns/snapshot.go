package inclasns

import "strings"

// Identifiers that the export expects for "total" in each breakdown.
const (
	sexMenID   = 1
	sexWomenID = 2
	sexTotalID = 51
	nseTotalID = 71
	nscTotalID = 79
	nsiTotalID = 84

	spainID     = 50
	andalusiaID = 30
)

// Values of --sex.
const (
	SexTotal = "total"
	SexMen   = "men"
	SexWomen = "women"
)

var sexIDs = map[string]int{SexTotal: sexTotalID, SexMen: sexMenID, SexWomen: sexWomenID}

// Which figures by sex an indicator has.
const (
	sexTotalOnly = "total_only"
	sexSplit     = "total_men_women"
	sexWomenOnly = "women_only"
)

const (
	coverageRegional = "spain_and_regions"
	coverageNational = "spain_only"
)

type group struct{ domain, name string }

// Entry is one indicator of the embedded catalogue.
type Entry struct {
	ID           int
	Code         string // four digits, a key different from ID
	group        int
	KeyIndicator bool   // the ministry marks it as a key indicator (its "short list")
	Sex          string // sexTotalOnly, sexSplit, or sexWomenOnly
	NationalOnly bool   // only Spain has values
}

var entryByID, entryByCode = func() (map[int]*Entry, map[string]*Entry) {
	ids, codes := make(map[int]*Entry, len(catalogue)), make(map[string]*Entry, len(catalogue))
	for i := range catalogue {
		e := &catalogue[i]
		ids[e.ID], codes[e.Code] = e, e
	}
	return ids, codes
}()

// area is a region of the export. Slug is the name that responses use.
type area struct {
	id         int
	code, slug string
	name       string
	aliases    string // folded names separated by "|"
}

func (a *area) region() Region { return Region{Code: a.code, Name: a.name} }

// areas lists every region of the export. The identifier 33 does not exist.
var areas = []area{
	{50, "ES", "espana", "España", "spain|total nacional|nacional"},
	{30, "AN", "andalucia", "Andalucía", "andalusia"},
	{31, "AR", "aragon", "Aragón", ""},
	{32, "AS", "asturias", "Principado de Asturias", "asturias"},
	{34, "IB", "baleares", "Illes Balears", "baleares|islas baleares|balearic islands|balears"},
	{35, "CN", "canarias", "Canarias", "islas canarias|canary islands"},
	{36, "CB", "cantabria", "Cantabria", ""},
	{37, "CL", "castillayleon", "Castilla y León", "castile and leon"},
	{38, "CM", "castillalamancha", "Castilla-La Mancha", "castile la mancha"},
	{39, "CT", "cataluna", "Cataluña", "catalunya|catalonia"},
	{40, "VC", "comunidadvalenciana", "Comunitat Valenciana", "comunidad valenciana|valencia|valencian community"},
	{41, "EX", "extremadura", "Extremadura", ""},
	{42, "GA", "galicia", "Galicia", ""},
	{43, "MD", "madrid", "Comunidad de Madrid", "madrid"},
	{44, "MC", "murcia", "Región de Murcia", "murcia"},
	{45, "NC", "navarra", "Comunidad Foral de Navarra", "navarra|navarre|nafarroa"},
	{46, "PV", "paisvasco", "País Vasco", "euskadi|basque country"},
	{47, "RI", "riojala", "La Rioja", "rioja"},
	{48, "CE", "ceuta", "Ceuta", ""},
	{49, "ML", "melilla", "Melilla", ""},
}

var areaByID, areaByName = func() (map[int]*area, map[string]*area) {
	ids, names := map[int]*area{}, map[string]*area{}
	for i := range areas {
		a := &areas[i]
		ids[a.id] = a
		names[foldText(a.code)] = a
		names[foldText(a.name)] = a
		for _, alias := range strings.Split(a.aliases, "|") {
			if alias != "" {
				names[alias] = a
			}
		}
	}
	return ids, names
}()

// Bounds of the embedded year identifiers.
const (
	MinYear = 1990
	MaxYear = 2025

	latestYearID = 28 // the newest year of each indicator
	firstYearID  = 29 // the oldest year of each indicator
)

// yearIDs maps years to the identifiers of the export, which are not consecutive.
var yearIDs = func() map[int]int {
	m := map[int]int{2015: 64, 2016: 66, 2017: 68, 2018: 69, 2019: 70}
	for y := 1990; y <= 2014; y++ {
		m[y] = y - 1990 + 3
	}
	for y := 2020; y <= 2025; y++ {
		m[y] = y - 2020 + 89
	}
	return m
}()

var yearByID = func() map[int]int {
	m := make(map[int]int, len(yearIDs))
	for y, id := range yearIDs {
		m[id] = y
	}
	return m
}()

// waitingIndicators are the indicators that waiting-lists shows, in order.
var waitingIndicators = []struct {
	id             int
	topic, measure string
}{
	{160, "surgery", "mean_wait_days"},
	{353, "surgery", "percent_waiting_over_6_months"},
	{141, "surgery", "patients_waiting_per_1000_inhabitants"},
	{169, "first_specialist_visit", "mean_wait_days"},
	{352, "first_specialist_visit", "percent_waiting_over_2_months"},
	{150, "first_specialist_visit", "patients_waiting_per_1000_inhabitants"},
}

// halfYearIndicators come from the waiting list system, whose newest year can hold the
// June figure. The last three are waits for single procedures.
var halfYearIndicators = map[int]bool{160: true, 353: true, 141: true, 169: true, 352: true, 150: true, 354: true, 355: true, 356: true}

// andalusiaBreakIndicators have a break in December 2018, according to their sheets.
var andalusiaBreakIndicators = map[int]bool{160: true, 141: true, 169: true, 150: true}
