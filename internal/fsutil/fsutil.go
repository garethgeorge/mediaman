package fsutil

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FuzzyMatchPath attempts to find a path similar to p using fuzzy matching.
// It first checks if p exists exactly. If not, it walks up the directory tree
// and searches for paths with low Levenshtein distance from the target.
func FuzzyMatchPath(p string, maxEditDistance int) (string, error) {
	// First check if the path exists exactly
	if _, err := os.Stat(p); err == nil {
		return p, nil
	}

	// Clean the path and get absolute path for consistent handling
	absPath, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Split path into segments
	pathSegments := strings.Split(filepath.Clean(absPath), string(filepath.Separator))
	if len(pathSegments) == 0 {
		return "", fmt.Errorf("invalid path: %s", p)
	}

	// Try walking up the directory tree, starting from the full path
	for i := len(pathSegments) - 1; i >= 1; i-- {
		searchRoot := string(filepath.Separator) + filepath.Join(pathSegments[:i]...)

		// Get the target path relative to search root
		targetPath := filepath.Join(pathSegments[i:]...)

		// Check if search root exists
		if _, err := os.Stat(searchRoot); os.IsNotExist(err) {
			continue
		}

		// Search for fuzzy matches in this directory tree
		match, found, err := findFuzzyMatch(searchRoot, targetPath, maxEditDistance)
		if err != nil {
			continue // Try the next level up
		}
		if found {
			return match, nil
		}
	}

	return "", fmt.Errorf("no fuzzy match found for path: %s", p)
}

// findFuzzyMatch searches for files with low edit distance from targetPath within searchRoot
func findFuzzyMatch(searchRoot, targetPath string, maxDistance int) (string, bool, error) {
	var bestMatch string
	var bestDistance int = maxDistance // Only consider matches with distance < maxDistance
	var fileCount int
	const maxFiles = 1000

	err := filepath.Walk(searchRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		fileCount++
		if fileCount > maxFiles {
			return fmt.Errorf("file count exceeded limit")
		}

		// Get relative path from search root
		relPath, err := filepath.Rel(searchRoot, path)
		if err != nil {
			return nil
		}

		// Calculate Levenshtein distance
		distance := LevenshteinDistance(targetPath, relPath)

		// Update best match if this is better
		if distance < bestDistance {
			bestDistance = distance
			bestMatch = path
		}

		return nil
	})

	if err != nil && !strings.Contains(err.Error(), "file count exceeded") {
		return "", false, err
	}

	if bestMatch != "" {
		return bestMatch, true, nil
	}

	return "", false, nil
}

// LevenshteinDistance calculates the Levenshtein distance between two strings
func LevenshteinDistance(s1, s2 string) int {
	if len(s1) == 0 {
		return len(s2)
	}
	if len(s2) == 0 {
		return len(s1)
	}

	// Create a matrix to store distances
	matrix := make([][]int, len(s1)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(s2)+1)
	}

	// Initialize first row and column
	for i := 0; i <= len(s1); i++ {
		matrix[i][0] = i
	}
	for j := 0; j <= len(s2); j++ {
		matrix[0][j] = j
	}

	// Fill the matrix
	for i := 1; i <= len(s1); i++ {
		for j := 1; j <= len(s2); j++ {
			cost := 0
			if s1[i-1] != s2[j-1] {
				cost = 1
			}

			matrix[i][j] = min(
				matrix[i-1][j]+1,      // deletion
				matrix[i][j-1]+1,      // insertion
				matrix[i-1][j-1]+cost, // substitution
			)
		}
	}

	return matrix[len(s1)][len(s2)]
}

// min returns the minimum of three integers
func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
