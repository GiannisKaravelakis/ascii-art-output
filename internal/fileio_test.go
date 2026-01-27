package internal

import (
	"os"
	"testing"
)

func TestWriteFile(t *testing.T) {
	// Test successful write
	tempFile, err := os.CreateTemp("", "test_write_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tempFile.Close() // Close so WriteFile can open it
	defer os.Remove(tempFile.Name())

	content := "Hello World\nThis is a test content."
	err = WriteFile(tempFile.Name(), content)
	if err != nil {
		t.Errorf("WriteFile failed: %v", err)
	}

	// Read back and verify
	data, err := os.ReadFile(tempFile.Name())
	if err != nil {
		t.Errorf("ReadFile failed: %v", err)
	}
	if string(data) != content {
		t.Errorf("Expected content %q, got %q", content, string(data))
	}

	// Test writing to an invalid path (should return error)
	err = WriteFile("/invalid/directory/that/does/not/exist/file.txt", "content")
	if err == nil {
		t.Error("Expected error when writing to invalid path, but got nil")
	}

	// Test writing empty content
	tempFile2, err := os.CreateTemp("", "test_empty_*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tempFile2.Close()
	defer os.Remove(tempFile2.Name())

	err = WriteFile(tempFile2.Name(), "")
	if err != nil {
		t.Errorf("WriteFile failed for empty content: %v", err)
	}

	data2, err := os.ReadFile(tempFile2.Name())
	if err != nil {
		t.Errorf("ReadFile failed: %v", err)
	}
	if string(data2) != "" {
		t.Errorf("Expected empty content, got %q", string(data2))
	}
}
