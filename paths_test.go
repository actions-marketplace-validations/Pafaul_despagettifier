package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandPathPatterns_LiteralFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.go")
	if err := os.WriteFile(p, []byte("package x"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := expandPathPatterns([]string{p})
	if err != nil {
		t.Fatalf("expandPathPatterns: %v", err)
	}
	if len(got) != 1 || got[0] != p {
		t.Fatalf("got %v want [%q]", got, p)
	}
}

func TestExpandPathPatterns_GlobMultiple(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.go", "b.go", "c.txt"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	pattern := filepath.Join(dir, "*.go")
	got, err := expandPathPatterns([]string{pattern})
	if err != nil {
		t.Fatalf("expandPathPatterns: %v", err)
	}
	want := []string{
		filepath.Join(dir, "a.go"),
		filepath.Join(dir, "b.go"),
	}
	if len(got) != len(want) {
		t.Fatalf("got len %d %v want len %d %v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestExpandPathPatterns_DedupeAndSort(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "z.go")
	if err := os.WriteFile(p, []byte("package x"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := expandPathPatterns([]string{p, p, filepath.Join(dir, "*.go")})
	if err != nil {
		t.Fatalf("expandPathPatterns: %v", err)
	}
	if len(got) != 1 || got[0] != p {
		t.Fatalf("got %v want single path %q", got, p)
	}
}

func TestExpandPathPatterns_TwoPatterns(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.go")
	b := filepath.Join(dir, "b.go")
	for _, path := range []string{a, b} {
		if err := os.WriteFile(path, []byte("package x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := expandPathPatterns([]string{a, b})
	if err != nil {
		t.Fatalf("expandPathPatterns: %v", err)
	}
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("got %v want [%q %q]", got, a, b)
	}
}

func TestExpandPathPatterns_NoMatches(t *testing.T) {
	dir := t.TempDir()
	pattern := filepath.Join(dir, "*.missing")
	_, err := expandPathPatterns([]string{pattern})
	if err == nil {
		t.Fatal("expected error for no matches")
	}
}

func TestExpandPathPatterns_LiteralMissing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.go")
	_, err := expandPathPatterns([]string{missing})
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestExpandPathPatterns_LiteralDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := expandPathPatterns([]string{filepath.Join(dir, "sub")})
	if err == nil {
		t.Fatal("expected error for directory")
	}
}

func TestHasGlobMeta(t *testing.T) {
	if !hasGlobMeta("*.go") || !hasGlobMeta("?x") || !hasGlobMeta("[a]") {
		t.Fatal("expected glob meta")
	}
	if hasGlobMeta("foo.go") {
		t.Fatal("unexpected glob meta")
	}
}
