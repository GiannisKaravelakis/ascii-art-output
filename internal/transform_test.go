package internal

import "testing"

func TestTransformChar(t *testing.T) {
	// Sample ASCII map for testing (simplified 8-line art for 'A' and 'B')
	asciiMap := map[rune][]string{
		'A': {
			"  A  ",
			" A A ",
			"A   A",
			"A   A",
			"AAAAA",
			"A   A",
			"A   A",
			"A   A",
		},
		'B': {
			"BBBB ",
			"B   B",
			"B   B",
			"BBBB ",
			"B   B",
			"B   B",
			"B   B",
			"BBBB ",
		},
	}

	// Test case 1: Simple string without newlines
	result := TransformChar("AB", asciiMap)
	expected := "  A  BBBB \n A A B   B\nA   AB   B\nA   ABBBB \nAAAAAB   B\nA   AB   B\nA   AB   B\nA   ABBBB \n"
	if result != expected {
		t.Errorf("TestTransformChar simple string failed.\nExpected:\n%s\nGot:\n%s", expected, result)
	}

	// Test case 2: String with literal "\\n" (as per function logic)
	result2 := TransformChar("A\\nB", asciiMap)
	expected2 := "  A  \n A A \nA   A\nA   A\nAAAAA\nA   A\nA   A\nA   A\nBBBB \nB   B\nB   B\nBBBB \nB   B\nB   B\nB   B\nBBBB \n"
	if result2 != expected2 {
		t.Errorf("TestTransformChar with newline failed.\nExpected:\n%s\nGot:\n%s", expected2, result2)
	}

	// Test case 3: Empty string
	result3 := TransformChar("", asciiMap)
	expected3 := "\n"
	if result3 != expected3 {
		t.Errorf("TestTransformChar empty string failed.\nExpected: %q\nGot: %q", expected3, result3)
	}

	// Test case 4: Character not in map (should skip)
	result4 := TransformChar("AC", asciiMap)
	expected4 := "  A  \n A A \nA   A\nA   A\nAAAAA\nA   A\nA   A\nA   A\n"
	if result4 != expected4 {
		t.Errorf("TestTransformChar with missing char failed.\nExpected:\n%s\nGot:\n%s", expected4, result4)
	}
}
