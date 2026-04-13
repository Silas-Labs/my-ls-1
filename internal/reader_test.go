package internal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadDirectory(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ls-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test files
	testFiles := []string{"file1.txt", "file2.txt", ".hidden.txt"}
	for _, name := range testFiles {
		f, err := os.Create(filepath.Join(tmpDir, name))
		if err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
		f.Close()
	}

	// Create a subdirectory
	if err := os.Mkdir(filepath.Join(tmpDir, "subdir"), 0755); err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}

	tests := []struct {
		name      string
		opt       *Options
		expectLen int
		contains  []string
		notContain []string
	}{
		{
			name: "without -a flag, hide dot files",
			opt: &Options{
				All: false,
			},
			expectLen:  3, // file1.txt, file2.txt, subdir (no .hidden.txt, no . or ..)
			contains:   []string{"file1.txt", "file2.txt", "subdir"},
			notContain: []string{".hidden.txt", ".", ".."},
		},
		{
			name: "with -a flag, show dot files and . ..",
			opt: &Options{
				All: true,
			},
			expectLen:  6, // ., .., file1.txt, file2.txt, .hidden.txt, subdir
			contains:   []string{".", "..", "file1.txt", "file2.txt", ".hidden.txt", "subdir"},
			notContain: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files, err := ReadDirectory(tmpDir, tt.opt)
			if err != nil {
				t.Fatalf("ReadDirectory failed: %v", err)
			}

			if len(files) != tt.expectLen {
				t.Errorf("Expected %d files, got %d: %v", tt.expectLen, len(files), files)
			}

			for _, expected := range tt.contains {
				found := false
				for _, f := range files {
					if f == expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected to find %q, but not present", expected)
				}
			}

			for _, unexpected := range tt.notContain {
				for _, f := range files {
					if f == unexpected {
						t.Errorf("Found %q, but should be hidden", unexpected)
					}
				}
			}
		})
	}
}

func TestReadDirectoryError(t *testing.T) {
	opt := &Options{All: false}
	_, err := ReadDirectory("/nonexistent/path/that/does/not/exist", opt)
	if err == nil {
		t.Error("Expected error for non-existent directory, got nil")
	}
}
