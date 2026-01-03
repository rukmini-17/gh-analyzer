package analyzer

import (
	"testing"
)

// TestAnalyzeRepositories_Empty checks if the function handles empty input safely
func TestAnalyzeRepositories_Empty(t *testing.T) {
	repos := []string{}
	results := AnalyzeRepositories(repos)

	if len(results) != 0 {
		t.Errorf("Expected 0 results for empty input, got %d", len(results))
	}
}

// TestAnalyzeRepositories_Invalid checks if it handles bad strings without crashing
func TestAnalyzeRepositories_Invalid(t *testing.T) {
	repos := []string{"invalid-format-string", "another-bad-one"}
	results := AnalyzeRepositories(repos)

	// We expect 0 results because the format is wrong, but it should NOT crash
	if len(results) != 0 {
		t.Errorf("Expected 0 results for invalid input, got %d", len(results))
	}
}
