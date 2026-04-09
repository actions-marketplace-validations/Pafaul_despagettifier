package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func hasGlobMeta(s string) bool {
	return strings.ContainsAny(s, "*?[")
}

// expandPathPatterns resolves each argument to concrete file paths: glob patterns
// use filepath.Glob; otherwise the path must exist as a regular file.
// Results are deduplicated and sorted lexicographically.
func expandPathPatterns(patterns []string) ([]string, error) {
	seen := make(map[string]struct{})
	for _, p := range patterns {
		if p == "" {
			continue
		}
		paths, err := pathsFromPattern(p)
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			seen[path] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("no files matched")
	}
	out := make([]string, 0, len(seen))
	for path := range seen {
		out = append(out, path)
	}
	sort.Strings(out)
	return out, nil
}

func pathsFromPattern(p string) ([]string, error) {
	if hasGlobMeta(p) {
		matches, err := filepath.Glob(p)
		if err != nil {
			return nil, fmt.Errorf("invalid pattern %q: %w", p, err)
		}
		var files []string
		for _, m := range matches {
			st, err := os.Stat(m)
			if err != nil || st.IsDir() {
				continue
			}
			files = append(files, m)
		}
		return files, nil
	}

	path := filepath.Clean(p)
	st, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("could not access %q: %w", p, err)
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%q is a directory, expected a file", p)
	}
	return []string{path}, nil
}
