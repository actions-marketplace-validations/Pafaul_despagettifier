package main

import (
	"testing"
)

func TestParseSortMode(t *testing.T) {
	tests := []struct {
		in      string
		want    SortMode
		wantErr bool
	}{
		{"", SortNone, false},
		{"complexity", SortComplexity, false},
		{"line", SortLine, false},
		{"name", SortName, false},
		{"bogus", SortNone, true},
	}

	for _, tt := range tests {
		got, err := parseSortMode(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("parseSortMode(%q) want error", tt.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("parseSortMode(%q): %v", tt.in, err)
		}
		if got != tt.want {
			t.Errorf("parseSortMode(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
