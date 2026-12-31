package domain

import "strings"

// partTokens name the part on a sheet and say nothing about the piece.
var partTokens = map[string]bool{
	"flöte": true, "floete": true, "oboe": true, "klarinette": true, "fagott": true,
	"saxophon": true, "trompete": true, "flügelhorn": true, "fluegelhorn": true,
	"horn": true, "posaune": true, "tenorhorn": true, "bariton": true, "euphonium": true,
	"tuba": true, "schlagzeug": true, "percussion": true, "pauken": true,
	"partitur": true, "direktion": true, "stimme": true, "score": true, "part": true,
	"in": true, "es": true, "b": true, "c": true, "f": true,
	"1": true, "2": true, "3": true, "4": true, "i": true, "ii": true, "iii": true,
}

// sheetTokens lowercases, strips punctuation and part tokens, and
// returns the remaining words.
func sheetTokens(s string) []string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == 'ä' || r == 'ö' || r == 'ü' || r == 'ß' {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	var tokens []string
	for _, tok := range strings.Fields(b.String()) {
		if !partTokens[tok] {
			tokens = append(tokens, tok)
		}
	}
	return tokens
}

// tokenMatches reports whether a name token appears in the OCR tokens,
// tolerating one edit for words of five or more characters (OCR noise like
// "armen1an").
func tokenMatches(nameTok string, ocrTokens []string) bool {
	for _, ocrTok := range ocrTokens {
		if ocrTok == nameTok {
			return true
		}
		if len(nameTok) >= 5 && almostEqual(nameTok, ocrTok) {
			return true
		}
	}
	return false
}

// almostEqual reports whether a and b are within edit distance 1.
func almostEqual(a, b string) bool {
	la, lb := len(a), len(b)
	if la > lb {
		a, b, la, lb = b, a, lb, la
	}
	if lb-la > 1 {
		return false
	}
	i, j, edits := 0, 0, 0
	for i < la && j < lb {
		if a[i] == b[j] {
			i++
			j++
			continue
		}
		edits++
		if edits > 1 {
			return false
		}
		if la == lb {
			i++ // substitution
		}
		j++ // insertion into a / skip in b
	}
	return edits+(lb-j) <= 1
}

// matchScore scores how well OCR text from a photographed first page
// matches a note name, 0–100. The name side dominates: a short title fully
// contained in noisy OCR output should score high.
func matchScore(ocrText, noteName string) int {
	nameTokens := sheetTokens(noteName)
	ocrTokens := sheetTokens(ocrText)
	if len(nameTokens) == 0 || len(ocrTokens) == 0 {
		return 0
	}
	matched := 0
	for _, tok := range nameTokens {
		if tokenMatches(tok, ocrTokens) {
			matched++
		}
	}
	return matched * 100 / len(nameTokens)
}
