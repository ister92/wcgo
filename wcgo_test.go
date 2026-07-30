package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokenize(t *testing.T) {
	got := Tokenize("Shell shell, SHELL-shock 42!")
	want := []string{"shell", "shell", "shell", "shock", "42"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestTokenizeEmpty(t *testing.T) {
	if got := Tokenize("   ...  "); len(got) != 0 {
		t.Fatalf("expected no tokens, got %v", got)
	}
}

func TestCounterTopOrder(t *testing.T) {
	c := NewCounter()
	c.AddAll("beta alpha beta gamma alpha beta")
	top := c.Top(2)
	if len(top) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(top))
	}
	if top[0].Word != "beta" || top[0].Count != 3 {
		t.Fatalf("unexpected first row: %+v", top[0])
	}
	if top[1].Word != "alpha" || top[1].Count != 2 {
		t.Fatalf("unexpected second row: %+v", top[1])
	}
	if c.Total() != 6 || c.Unique() != 3 {
		t.Fatalf("totals: total=%d unique=%d", c.Total(), c.Unique())
	}
}

func TestCounterTieBreakAlphabetical(t *testing.T) {
	c := NewCounter()
	c.AddAll("delta charlie bravo")
	top := c.Top(3)
	want := []string{"bravo", "charlie", "delta"}
	for i, w := range want {
		if top[i].Word != w {
			t.Fatalf("position %d: got %q, want %q", i, top[i].Word, w)
		}
	}
}

func TestTopZeroAndOversized(t *testing.T) {
	c := NewCounter()
	c.AddAll("one two two")
	if got := c.Top(0); len(got) != 0 {
		t.Fatalf("Top(0) returned %d rows", len(got))
	}
	if got := c.Top(99); len(got) != 2 {
		t.Fatalf("Top(99) returned %d rows", len(got))
	}
}

func TestSplitArgsOrderIndependent(t *testing.T) {
	flagArgs, files := splitArgs([]string{"notes.txt", "--top", "3"})
	if len(files) != 1 || files[0] != "notes.txt" {
		t.Fatalf("unexpected files: %v", files)
	}
	joined := strings.Join(flagArgs, " ")
	if joined != "--top 3" {
		t.Fatalf("unexpected flag args: %q", joined)
	}
}

func TestRunTableOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("go go gopher go gopher rust"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if err := run([]string{path, "--top", "2"}, &out, &errBuf); err != nil {
		t.Fatalf("run failed: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "6 tokens, 3 unique") {
		t.Fatalf("missing summary: %q", text)
	}
	if !strings.Contains(text, "go") || !strings.Contains(text, "gopher") {
		t.Fatalf("missing rows: %q", text)
	}
	if strings.Contains(text, "rust") {
		t.Fatalf("top 2 should not include rust: %q", text)
	}
}

func TestRunJSONOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("a b b"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if err := run([]string{path, "--json"}, &out, &errBuf); err != nil {
		t.Fatalf("run failed: %v", err)
	}
	if !strings.Contains(out.String(), "\"unique\": 2") {
		t.Fatalf("unexpected json: %q", out.String())
	}
}

func TestRunMissingFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	if err := run([]string{"does-not-exist.txt"}, &out, &errBuf); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
