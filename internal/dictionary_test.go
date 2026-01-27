package internal

import (
	"os"
	"testing"
)

func TestDictionary(t *testing.T) {
	// Use the existing standard.txt file for testing
	file, err := os.Open("../data/standard.txt")
	if err != nil {
		t.Skipf("standard.txt not found: %v", err)
	}
	defer file.Close()

	asciiMap, err := Dictionary(file)
	if err != nil {
		t.Fatalf("Dictionary returned error: %v", err)
	}

	// Check that the map has some expected characters
	if len(asciiMap) == 0 {
		t.Error("ASCII map is empty")
	}

	// Check a specific character
	if lines, exists := asciiMap['A']; !exists {
		t.Error("Character 'A' not found in map")
	} else if len(lines) != 8 {
		t.Errorf("Character 'A' should have 8 lines, got %d", len(lines))
	}

	// Check another character
	if lines, exists := asciiMap['1']; !exists {
		t.Error("Character '1' not found in map")
	} else if len(lines) != 8 {
		t.Errorf("Character '1' should have 8 lines, got %d", len(lines))
	}
}

func TestFileRead(t *testing.T) {
	// Change to project root directory for relative paths
	os.Chdir("..")

	// Test with existing banner files
	testCases := []struct {
		flagType string
	}{
		{"standard"},
		{"shadow"},
		{"thinkertoy"},
	}

	for _, tc := range testCases {
		t.Run(tc.flagType, func(t *testing.T) {
			asciiMap, err := FileRead(tc.flagType)
			if err != nil {
				t.Errorf("FileRead(%s) returned error: %v", tc.flagType, err)
			}
			if asciiMap == nil {
				t.Errorf("FileRead(%s) returned nil map", tc.flagType)
			}

			// Check that some common characters are present
			if _, exists := asciiMap['A']; !exists {
				t.Errorf("Character 'A' not found in %s map", tc.flagType)
			}
			if len(asciiMap['A']) != 8 {
				t.Errorf("Character 'A' should have 8 lines, got %d", len(asciiMap['A']))
			}
		})
	}
}
