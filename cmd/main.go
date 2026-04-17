package main

import (
	"fmt"
	"my-ls-1/internal"
	"os"
)

func main() {
	inputs := internal.GetInputs()

	var filesToPrint []string
	var dirsToPrint []string

	for _, path := range inputs.Dirs {
		info, err := os.Lstat(path)
		if err != nil {
			// This matches your "cannot access" error
			fmt.Printf("ls: cannot access '%s': No such file or directory\n", path)
			continue
		}
		if info.IsDir() {
			dirsToPrint = append(dirsToPrint, path)
		} else {
			filesToPrint = append(filesToPrint, path)
		}
	}

	// SORT THE ARGUMENTS ALPHABETICALLY
	internal.SortAtoZ(dirsToPrint)

	// Process files...
	if len(filesToPrint) > 0 {
		if inputs.Time {
			internal.SortByTime(filesToPrint, ".")
		} else {
			internal.SortAtoZ(filesToPrint)
		}
			if inputs.Reverse {
			internal.ReverseSort(filesToPrint)
		}
			if inputs.Long {
			internal.PrintLong(".", filesToPrint, false)
		} else {
			internal.PrintShort(".", filesToPrint)
		}	
	}

	// Process directories...
	for i, path := range dirsToPrint {
		if len(filesToPrint) > 0 || i > 0 {
			fmt.Println()
		}
		// Header for multiple paths or recursion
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