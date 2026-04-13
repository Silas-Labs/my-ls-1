package internal

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSortAtoZ(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "single element",
			input:    []string{"file"},
			expected: []string{"file"},
		},
		{
			name:     "already sorted",
			input:    []string{"a", "b", "c"},
			expected: []string{"a", "b", "c"},
		},
		{
			name:     "reverse order",
			input:    []string{"c", "b", "a"},
			expected: []string{"a", "b", "c"},
		},
		{
			name:     "case insensitive",
			input:    []string{"B", "a", "C"},
			expected: []string{"a", "B", "C"},
		},
		{
			name:     "dot files trimmed",
			input:    []string{".b", "a", ".c"},
			expected: []string{"a", ".b", ".c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SortAtoZ(tt.input)
			for i := range tt.input {
				if tt.input[i] != tt.expected[i] {
					t.Errorf("index %d: got %s, want %s", i, tt.input[i], tt.expected[i])
				}
			}
		})
	}
}

func TestReverseSort(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "single element",
			input:    []string{"a"},
			expected: []string{"a"},
		},
		{
			name:     "two elements",
			input:    []string{"a", "b"},
			expected: []string{"b", "a"},
		},
		{
			name:     "three elements",
			input:    []string{"a", "b", "c"},
			expected: []string{"c", "b", "a"},
		},
		{
			name:     "four elements",
			input:    []string{"a", "b", "c", "d"},
			expected: []string{"d", "c", "b", "a"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ReverseSort(tt.input)
			for i := range tt.input {
				if tt.input[i] != tt.expected[i] {
					t.Errorf("index %d: got %s, want %s", i, tt.input[i], tt.expected[i])
				}
			}
		})
	}
}

func TestSortByTime(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "ls-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test files with different modification times
	files := []string{"oldest.txt", "middle.txt", "newest.txt"}
	paths := make([]string, len(files))

	// Create files with timestamps in reverse order (newest first)
	now := time.Now()
	for i, name := range files {
		fullPath := filepath.Join(tmpDir, name)
		paths[i] = fullPath
		f, err := os.Create(fullPath)
		if err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
		f.Close()

		// Set modification time: newest.txt gets now, middle gets -1 hour, oldest gets -2 hours
		var modTime time.Time
		switch name {
		case "newest.txt":
			modTime = now
		case "middle.txt":
			modTime = now.Add(-1 * time.Hour)
		case "oldest.txt":
			modTime = now.Add(-2 * time.Hour)
		}
		if err := os.Chtimes(fullPath, modTime, modTime); err != nil {
			t.Fatalf("Failed to set mod time: %v", err)
		}
	}

	// Read directory entries
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read dir: %v", err)
	}

	fileNames := make([]string, len(entries))
	for i, entry := range entries {
		fileNames[i] = entry.Name()
	}

	// Sort by time (newest first)
	SortByTime(fileNames, tmpDir)

	// Verify order: newest, middle, oldest
	expected := []string{"newest.txt", "middle.txt", "oldest.txt"}
	for i := range fileNames {
		if fileNames[i] != expected[i] {
			t.Errorf("position %d: got %s, want %s", i, fileNames[i], expected[i])
		}
	}
}

func TestSortByTimeWithDotFiles(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ls-test-dot-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create regular and dot files
	files := []string{".hidden", "visible.txt"}
	now := time.Now()

	for _, name := range files {
		fullPath := filepath.Join(tmpDir, name)
		f, err := os.Create(fullPath)
		if err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
		f.Close()
		if err := os.Chtimes(fullPath, now, now); err != nil {
			t.Fatalf("Failed to set mod time: %v", err)
		}
	}

	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read dir: %v", err)
	}

	fileNames := make([]string, len(entries))
	for i, entry := range entries {
		fileNames[i] = entry.Name()
	}

	// Should not panic with dot files
	SortByTime(fileNames, tmpDir)

	// Both files should still be present
	if len(fileNames) != 2 {
		t.Errorf("Expected 2 files, got %d", len(fileNames))
	}
}