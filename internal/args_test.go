package internal

import (
	"os"
	"testing"
)

func TestGetInputs(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected *Options
	}{
		{
			name: "no arguments defaults to current directory",
			args: []string{},
			expected: &Options{
				Dirs: []string{"."},
				All:  false, Long: false, Reverse: false, Time: false,
			},
		},
		{
			name: "single directory argument",
			args: []string{"/home"},
			expected: &Options{
				Dirs: []string{"/home"},
				All:  false, Long: false, Reverse: false, Time: false,
			},
		},
		{
			name: "multiple directory arguments",
			args: []string{"/home", "/var", "/tmp"},
			expected: &Options{
				Dirs: []string{"/home", "/var", "/tmp"},
				All:  false, Long: false, Reverse: false, Time: false,
			},
		},
		{
			name: "flag -a only",
			args: []string{"-a"},
			expected: &Options{
				Dirs:    []string{"."},
				All:     true,
				Long:    false, Reverse: false, Time: false,
			},
		},
		{
			name: "flag -l only",
			args: []string{"-l"},
			expected: &Options{
				Dirs:    []string{"."},
				All:     false,
				Long:    true, Reverse: false, Time: false,
			},
		},
		{
			name: "flag -r only",
			args: []string{"-r"},
			expected: &Options{
				Dirs:    []string{"."},
				All:     false,
				Long:    false, Reverse: true, Time: false,
			},
		},
		{
			name: "flag -t only",
			args: []string{"-t"},
			expected: &Options{
				Dirs:    []string{"."},
				All:     false,
				Long:    false, Reverse: false, Time: true,
			},
		},
		{
			name: "combined flags -al",
			args: []string{"-al"},
			expected: &Options{
				Dirs:    []string{"."},
				All:     true,
				Long:    true, Reverse: false, Time: false,
			},
		},
		{
			name: "combined flags -ltr",
			args: []string{"-ltr"},
			expected: &Options{
				Dirs:    []string{"."},
				All:     false,
				Long:    true, Reverse: true, Time: true,
			},
		},
		{
			name: "directory with flags",
			args: []string{"-la", "/home"},
			expected: &Options{
				Dirs:    []string{"/home"},
				All:     true,
				Long:    true, Reverse: false, Time: false,
			},
		},
		{
			name: "multiple directories with flags",
			args: []string{"-t", "/home", "/var"},
			expected: &Options{
				Dirs:    []string{"/home", "/var"},
				All:     false,
				Long:    false, Reverse: false, Time: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original args and restore after test
			oldArgs := os.Args
			defer func() { os.Args = oldArgs }()

			os.Args = append([]string{"cmd"}, tt.args...)
			result := GetInputs()

			// Compare Dirs slices
			if len(result.Dirs) != len(tt.expected.Dirs) {
				t.Errorf("Dirs: got %v, want %v", result.Dirs, tt.expected.Dirs)
			}
			for i := range result.Dirs {
				if i < len(tt.expected.Dirs) && result.Dirs[i] != tt.expected.Dirs[i] {
					t.Errorf("Dir[%d]: got %s, want %s", i, result.Dirs[i], tt.expected.Dirs[i])
				}
			}

			// Compare flags
			if result.All != tt.expected.All {
				t.Errorf("All: got %v, want %v", result.All, tt.expected.All)
			}
			if result.Long != tt.expected.Long {
				t.Errorf("Long: got %v, want %v", result.Long, tt.expected.Long)
			}
			if result.Reverse != tt.expected.Reverse {
				t.Errorf("Reverse: got %v, want %v", result.Reverse, tt.expected.Reverse)
			}
			if result.Time != tt.expected.Time {
				t.Errorf("Time: got %v, want %v", result.Time, tt.expected.Time)
			}
		})
	}
}