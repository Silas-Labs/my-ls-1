// main.go
package main

import (
	"fmt"
	"my-ls-1/internal"
	"os"
	"strings"
)

func main() {
	inputs := internal.GetInputs()
	var filesToPrint []string
	var dirsToPrint []string

	for _, path := range inputs.Dirs {
		// Start with Lstat (don't follow links yet)
		info, err := os.Lstat(path)
		if err != nil {
			fmt.Printf("ls: cannot access '%s': No such file or directory\n", path)
			continue
		}

		// THE SYMLINK LOGIC GATE:
		// We follow the link (treat it as a directory) ONLY IF:
		// 1. It is already a directory
		// 2. OR it's a link AND we aren't using -l
		// 3. OR it's a link AND the user explicitly added a trailing slash (e.g., "link/")
		shouldFollow := info.IsDir() || (!inputs.Long && info.Mode()&os.ModeSymlink != 0) || (strings.HasSuffix(path, "/"))

		if shouldFollow {
			// Try to see what's at the end of the link
			realInfo, err := os.Stat(path)
			if err == nil && realInfo.IsDir() {
				dirsToPrint = append(dirsToPrint, path)
				continue
			}
		}

		// Otherwise, it's treated as a file (the link itself)
		filesToPrint = append(filesToPrint, path)
	}

	internal.SortAtoZ(filesToPrint)
	internal.SortAtoZ(dirsToPrint)

	if len(filesToPrint) > 0 {
		internal.PrintLong(".", filesToPrint, false)
	}

	for i, path := range dirsToPrint {
		if len(filesToPrint) > 0 || i > 0 {
			fmt.Println()
		}
		if inputs.Recursive || (len(filesToPrint)+len(dirsToPrint) > 1) {
			fmt.Printf("%s:\n", path)
		}
		listDir(path, inputs, false)
	}
}

func listDir(path string, inputs *internal.Options, isSubDir bool) {
	if isSubDir {
		fmt.Printf("\n%s:\n", path)
	}

	files, err := internal.ReadDirectory(path, inputs)
	if err != nil {
		return
	}

	// Apply sorting
	if inputs.Time {
		internal.SortByTime(files, path)
	} else {
		internal.SortAtoZ(files)
	}
	if inputs.Reverse {
		internal.ReverseSort(files)
	}

	if inputs.Long {
		internal.PrintLong(path, files, true)
	} else {
		internal.PrintShort(path, files)
	}

	if inputs.Recursive {
		for _, name := range files {
			if name == "." || name == ".." {
				continue
			}

			fullPath := internal.JoinPaths(path, name)
			fInfo, err := os.Lstat(fullPath)
			if err == nil && fInfo.IsDir() {
				listDir(fullPath, inputs, true)
			}
		}
	}
}