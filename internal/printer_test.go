package internal

import (
	"os"
	"path/filepath"
	"testing"
)

// Test that PrintShort doesn't panic
func TestPrintShortNoPanic(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ls-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a test file
	f, err := os.Create(filepath.Join(tmpDir, "test.txt"))
	if err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}
	f.Close()

	files := []string{"test.txt"}

	// Should not panic
	PrintShort(tmpDir, files)
}

// Test that PrintLong doesn't panic
func TestPrintLongNoPanic(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ls-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a test file
	f, err := os.Create(filepath.Join(tmpDir, "test.txt"))
	if err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}
	f.Close()

	files := []string{"test.txt"}

	// Should not panic
	PrintLong(tmpDir, files, false)
}

// Test empty directory handling
func TestPrintEmptyDirectory(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ls-test-empty-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	files := []string{}

	// Should not panic
	PrintShort(tmpDir, files)
	PrintLong(tmpDir, files, false)
}
