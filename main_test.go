package main

import (
	"pafaul/despagettifier/language/golang"
	"pafaul/despagettifier/language/js"
	"pafaul/despagettifier/language/rust"
	"testing"
)

func TestLanguageRegistry_ProcessorsConfigured(t *testing.T) {
	jsLang, ok := languages["js"]
	if !ok {
		t.Fatalf("language registry must include js")
	}
	if jsLang.Processor == nil {
		t.Fatalf("js processor must be configured")
	}
	if _, ok := jsLang.Processor.(*js.Processor); !ok {
		t.Fatalf("js processor has unexpected type")
	}

	goLang, ok := languages["go"]
	if !ok {
		t.Fatalf("language registry must include go")
	}
	if goLang.Processor == nil {
		t.Fatalf("go processor must be configured")
	}
	if _, ok := goLang.Processor.(*golang.Processor); !ok {
		t.Fatalf("go processor has unexpected type")
	}

	rustLang, ok := languages["rust"]
	if !ok {
		t.Fatalf("language registry must include rust")
	}
	if rustLang.Processor == nil {
		t.Fatalf("rust processor must be configured")
	}
	if _, ok := rustLang.Processor.(*rust.Processor); !ok {
		t.Fatalf("rust processor has unexpected type")
	}
}

func TestLanguageRegistry_SuitableFilename(t *testing.T) {
	testCases := []struct {
		filename    string
		expectedKey string
	}{
		{filename: "sample.js", expectedKey: "js"},
		{filename: "sample.go", expectedKey: "go"},
		{filename: "sample.rs", expectedKey: "rust"},
	}

	for _, tc := range testCases {
		matchedKey := ""
		for key, lang := range languages {
			if lang.SuitableFilename(tc.filename) {
				matchedKey = key
				break
			}
		}

		if matchedKey != tc.expectedKey {
			t.Fatalf("expected language %q for %q, got %q", tc.expectedKey, tc.filename, matchedKey)
		}
	}
}
