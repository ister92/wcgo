// Package main implements a small unique-word counter.
//
// Tokenisation follows one rule: a word is a maximal run of Unicode
// letters and digits. Case is folded with unicode.ToLower so that
// "Shell" and "shell" collapse to the same key.
package main

import (
	"strings"
	"unicode"
)

// Tokenize splits text into normalised word tokens.
//
// Punctuation, whitespace and symbols act as separators and are
// discarded. The returned slice preserves input order, which keeps the
// behaviour easy to reason about in tests even though the counter
// itself is order independent.
func Tokenize(text string) []string {
	tokens := make([]string, 0, len(text)/6)
	var b strings.Builder
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		if b.Len() > 0 {
			tokens = append(tokens, b.String())
			b.Reset()
		}
	}
	if b.Len() > 0 {
		tokens = append(tokens, b.String())
	}
	return tokens
}
