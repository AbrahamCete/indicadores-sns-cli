package inclasns

import (
	"strings"
	"unicode"
)

// latinFold maps the lowercase letters of Latin-1, Latin Extended-A, and Romanian to
// unmarked ones. Some of them, such as ł, have no canonical decomposition.
var latinFold = func() *strings.Replacer {
	var pairs []string
	for _, row := range []string{
		"a àáâãäåāăą", "c çćĉċč", "d ðďđ", "e èéêëēĕėęě", "g ĝğġģ", "h ĥħ", "i ìíîïĩīĭįı", "j ĵ",
		"k ķĸ", "l ĺļľŀł", "n ñńņňŋ", "o òóôõöøōŏő", "r ŕŗř", "s śŝşšſș", "t ţťŧț", "u ùúûüũūŭůűų",
		"w ŵ", "y ýÿŷ", "z źżž", "ae æ", "ij ĳ", "n ŉ", "oe œ", "ss ß", "th þ",
	} {
		plain, letters, _ := strings.Cut(row, " ")
		for _, l := range letters {
			pairs = append(pairs, string(l), plain)
		}
	}
	return strings.NewReplacer(pairs...)
}()

// foldText lowercases s, removes Latin diacritics, precomposed or combining, and turns
// punctuation into single spaces.
func foldText(s string) string {
	folded := latinFold.Replace(strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, s))
	return strings.Join(strings.FieldsFunc(folded, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// wordMatcher reports whether every word of query starts a word of the given texts, in
// any order, so "espera" finds "Esperanza" but "era" does not. An empty
// query matches everything.
func wordMatcher(query string) func(texts ...*string) bool {
	words := strings.Fields(foldText(query))
	return func(texts ...*string) bool {
		if len(words) == 0 {
			return true
		}
		var all strings.Builder
		for _, t := range texts {
			if t != nil {
				all.WriteByte(' ')
				all.WriteString(foldText(*t))
			}
		}
		s := all.String()
		for _, w := range words {
			if !strings.Contains(s, " "+w) {
				return false
			}
		}
		return true
	}
}
