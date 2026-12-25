package inclasns

import (
	"regexp"
	"strconv"
	"testing"
)

func TestSnapshotIsConsistent(t *testing.T) {
	if len(catalogue) != 186 || len(entryByID) != 186 || len(entryByCode) != 186 {
		t.Errorf("%d indicators, %d ids, %d codes", len(catalogue), len(entryByID), len(entryByCode))
	}
	women, national := 0, 0
	for _, e := range catalogue {
		if len(e.Code) != codeDigits || e.ID < 1 || e.ID > 999 || e.group >= len(groups) {
			t.Errorf("bad entry %+v", e)
		}
		if e.Sex == sexWomenOnly {
			women++
		}
		if e.NationalOnly {
			national++
		}
	}
	if women != 3 || national != 7 {
		t.Errorf("%d for women only, %d national", women, national)
	}
	if len(areas) != 20 || areaByID[33] != nil || areaByID[spainID].slug != "espana" || areaByID[andalusiaID].slug != "andalucia" {
		t.Errorf("%d areas", len(areas))
	}
	for id := 30; id <= 50; id++ {
		if (areaByID[id] == nil) != (id == 33) {
			t.Errorf("area %d", id)
		}
	}
	if len(yearIDs) != 36 || len(yearByID) != 36 || yearIDs[MinYear] != 3 || yearIDs[2014] != 27 || yearIDs[2015] != 64 || yearIDs[2016] != 66 || yearIDs[2019] != 70 || yearIDs[2020] != 89 || yearIDs[MaxYear] != 94 {
		t.Errorf("years = %v", yearIDs)
	}
	for _, w := range waitingIndicators {
		if entryByID[w.id] == nil || !halfYearIndicators[w.id] {
			t.Errorf("waiting list %d", w.id)
		}
	}
	for id := range halfYearIndicators {
		if groups[entryByID[id].group].name != "Accesibilidad" {
			t.Errorf("waiting list %d is not about access", id)
		}
	}
}

func TestParseIndicatorTellsIDsFromCodes(t *testing.T) {
	for in, id := range map[string]int{"160": 160, "8200": 160, "10": 10, "0010": 199, "0000": 198} {
		if e, err := parseIndicator(in); err != nil || e.ID != id {
			t.Errorf("%s = %+v, %v", in, e, err)
		}
	}
	for _, in := range []string{"", "010", "3", "9999", "0160", "00", "16O", "-1", "82000", "١٦٠"} {
		if e, err := parseIndicator(in); err == nil {
			t.Errorf("%q = %+v", in, e)
		}
	}
}

func TestRegions(t *testing.T) {
	for in, code := range map[string]string{"madrid": "MD", "Comunidad de Madrid": "MD", "md": "MD", "CATALUÑA": "CT", "cataluna": "CT", "Castilla - La Mancha": "CM",
		"castilla y leon": "CL", "euskadi": "PV", "la rioja": "RI", "España": "ES", "Illes Balears": "IB", "Melilla": "ML"} {
		if a, err := parseRegion("ccaa", in); err != nil || a.code != code {
			t.Errorf("%s = %+v, %v", in, a, err)
		}
	}
	for _, in := range []string{"castilla", "33", "50", "Lisboa", "madrid,", ",", "all,madrid", "a\u202eb"} {
		if list, err := parseRegions(in); err == nil {
			t.Errorf("%q = %d regions", in, len(list))
		}
	}
	if list, err := parseRegions("ALL"); err != nil || len(list) != 20 {
		t.Errorf("all = %d, %v", len(list), err)
	}
	if list, err := parseRegions("MD, madrid,ES"); err != nil || len(list) != 2 {
		t.Errorf("repeated = %d, %v", len(list), err)
	}
}

// mainPage extracts the filters and the menu of the /main page.
type mainPage struct {
	indicators []mainIndicator
	areas      map[int]bool
	years      map[int]string
}

type mainIndicator struct {
	id     int
	group  group
	sexed  bool
	listed bool
}

var (
	menuRe = regexp.MustCompile(`(?s)<h2 class="domainDimension">([^<]*)</h2>|<span class="indicatorGroup">([^<]*)</span>|menu-entry (\w+) [^>]*>\s*<input type="checkbox" id="group-(\d+)" class="([^"]*)"`)
	areaRe = regexp.MustCompile(`id="variableState-areaCode-(\d+)"`)
	yearRe = regexp.MustCompile(`<label for="variableState-year-(\d+)">([^<]*)</label>`)
)

func parseMain(page string) mainPage {
	out := mainPage{areas: map[int]bool{}, years: map[int]string{}}
	var g group
	for _, m := range menuRe.FindAllStringSubmatch(page, -1) {
		switch {
		case m[1] != "":
			g.domain = m[1]
		case m[2] != "":
			g.name = m[2]
		default:
			id, _ := strconv.Atoi(m[4])
			out.indicators = append(out.indicators, mainIndicator{id: id, group: g, listed: m[3] == "SHORT_LIST", sexed: regexp.MustCompile(`\bsexed\b`).MatchString(m[5])})
		}
	}
	for _, m := range areaRe.FindAllStringSubmatch(page, -1) {
		id, _ := strconv.Atoi(m[1])
		out.areas[id] = true
	}
	for _, m := range yearRe.FindAllStringSubmatch(page, -1) {
		id, _ := strconv.Atoi(m[1])
		out.years[id] = m[2]
	}
	return out
}

func TestParseMain(t *testing.T) {
	page := parseMain(`<label for="variableState-year-94">2025</label><input id="variableState-areaCode-50" />
<h2 class="domainDimension">Salud</h2> <span class="indicatorGroup">Mortalidad</span>
<div class="fa menu-entry SHORT_LIST mortalidad_1 fa-square-o">
 <input type="checkbox" id="group-12" class="absolutes-true sexed" value="12" />`)
	if len(page.indicators) != 1 || page.indicators[0] != (mainIndicator{12, group{"Salud", "Mortalidad"}, true, true}) || !page.areas[50] || page.years[94] != "2025" {
		t.Errorf("page = %+v", page)
	}
}
