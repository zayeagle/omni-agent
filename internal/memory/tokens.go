package memory

import (
	"strings"
	"unicode"
)

var stopWords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "to": true,
	"in": true, "on": true, "for": true, "of": true, "is": true, "it": true,
	"this": true, "that": true, "with": true, "from": true, "be": true,
}

func tokenize(text string) []string {
	text = strings.ToLower(text)
	var tokens []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		t := cur.String()
		cur.Reset()
		if stopWords[t] || len(t) < 2 {
			return
		}
		tokens = append(tokens, t)
	}
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return tokens
}

func overlapScore(query, doc []string) float64 {
	if len(query) == 0 || len(doc) == 0 {
		return 0
	}
	docSet := make(map[string]int, len(doc))
	for _, t := range doc {
		docSet[t]++
	}
	var hits int
	for _, t := range query {
		if docSet[t] > 0 {
			hits++
		}
	}
	return float64(hits) / float64(len(query))
}
