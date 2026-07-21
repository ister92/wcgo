package main

import (
	"encoding/json"
	"fmt"
	"io"
)

// Report is the machine readable shape emitted by --json.
type Report struct {
	File   string  `json:"file"`
	Total  int     `json:"total"`
	Unique int     `json:"unique"`
	Top    []Entry `json:"top"`
}

// WriteText renders the human readable summary and frequency table.
func WriteText(w io.Writer, rep Report) error {
	if _, err := fmt.Fprintf(w, "%s: %d tokens, %d unique\n", rep.File, rep.Total, rep.Unique); err != nil {
		return err
	}
	for i, e := range rep.Top {
		if _, err := fmt.Fprintf(w, "%2d. %-20s %d\n", i+1, e.Word, e.Count); err != nil {
			return err
		}
	}
	return nil
}

// WriteJSON renders the report as indented JSON with a trailing newline.
func WriteJSON(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
