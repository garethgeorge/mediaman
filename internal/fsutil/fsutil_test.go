package fsutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFuzzyMatchPath(t *testing.T) {
	// Create a temporary directory structure for testing
	tmpDir, err := os.MkdirTemp("", "fuzzy_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test files
	testFiles := []string{
		"test_file.txt",
		"test_file_2.txt",
		"another_file.txt",
		"subdir/nested_file.txt",
	}

	for _, file := range testFiles {
		fullPath := filepath.Join(tmpDir, file)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatalf("Failed to create dir: %v", err)
		}
		if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
	}

	tests := []struct {
		name     string
		input    string
		expected bool // whether we expect to find a match
	}{
		{
			name:     "exact match",
			input:    filepath.Join(tmpDir, "test_file.txt"),
			expected: true,
		},
		{
			name:     "fuzzy match with typo",
			input:    filepath.Join(tmpDir, "test_flie.txt"), // missing 'i'
			expected: true,
		},
		{
			name:     "fuzzy match nested file",
			input:    filepath.Join(tmpDir, "subdir/nested_flie.txt"), // missing 'i'
			expected: true,
		},
		{
			name:  "no match - too different",
			input: filepath.Join(tmpDir, "completely_different_name.txt"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := FuzzyMatchPath(tt.input)

			if tt.expected {
				if err != nil {
					t.Errorf("Expected to find match but got error: %v", err)
				}
				if result == "" {
					t.Errorf("Expected to find match but got empty result")
				}
				// Verify the result file actually exists
				if result != "" {
					if _, err := os.Stat(result); err != nil {
						t.Errorf("Fuzzy match result doesn't exist: %s", result)
					} else {
						t.Logf("Found match: %s", result)
					}
				}
			} else {
				if err == nil {
					t.Errorf("Expected no match but found: %s", result)
				}
			}
		})
	}
}

func TestLevenshteinDistance(t *testing.T) {
	tests := []struct {
		s1       string
		s2       string
		expected int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"abc", "abc", 0},
		{"abc", "ab", 1},
		{"abc", "abcd", 1},
		{"abc", "bbc", 1},
		{"test", "best", 1},
		{"kitten", "sitting", 3},
	}

	for _, tt := range tests {
		t.Run(tt.s1+"_"+tt.s2, func(t *testing.T) {
			result := LevenshteinDistance(tt.s1, tt.s2)
			if result != tt.expected {
				t.Errorf("LevenshteinDistance(%q, %q) = %d, expected %d",
					tt.s1, tt.s2, result, tt.expected)
			}
		})
	}
}
