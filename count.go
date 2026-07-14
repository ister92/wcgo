package main

import "sort"

// Entry is one row of the frequency table.
type Entry struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

// Counter accumulates token frequencies.
type Counter struct {
	counts map[string]int
	total  int
}

// NewCounter returns an empty Counter ready for use.
func NewCounter() *Counter {
	return &Counter{counts: make(map[string]int)}
}

// Add records one occurrence of word. Empty strings are ignored so
// callers can pass raw tokenizer output without filtering.
func (c *Counter) Add(word string) {
	if word == "" {
		return
	}
	c.counts[word]++
	c.total++
}

// AddAll tokenises text and records every token it produces.
func (c *Counter) AddAll(text string) {
	for _, tok := range Tokenize(text) {
		c.Add(tok)
	}
}

// Total reports how many tokens were counted, duplicates included.
func (c *Counter) Total() int {
	return c.total
}

// Unique reports how many distinct words were seen.
func (c *Counter) Unique() int {
	return len(c.counts)
}

// Top returns at most n entries ordered by descending count. Ties are
// broken alphabetically so repeated runs print identical output.
//
// A zero or negative n yields an empty slice; an n larger than the
// number of distinct words simply returns every row.
func (c *Counter) Top(n int) []Entry {
	entries := make([]Entry, 0, len(c.counts))
	for w, k := range c.counts {
		entries = append(entries, Entry{Word: w, Count: k})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Count != entries[j].Count {
			return entries[i].Count > entries[j].Count
		}
		return entries[i].Word < entries[j].Word
	})
	if n <= 0 {
		return entries[:0]
	}
	if n < len(entries) {
		entries = entries[:n]
	}
	return entries
}
