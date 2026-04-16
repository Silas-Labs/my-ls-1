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

	// First pass: Sort inputs into files and directories
	for _, path := range inputs.Dirs {
		info, err := os.Lstat(path)
		if err != nil {
			fmt.Printf("ls: cannot access '%s': %v\n", path, err)
			continue
		}
		if info.IsDir() {
			dirsToPrint = append(dirsToPrint, path)
		} else {
			filesToPrint = append(filesToPrint, path)
		}
	}

	// 1. Process individual files FIRST (Standard ls behavior)
	if len(filesToPrint) > 0 {
		// Individual files do not get a header and showTotal is false
		if inputs.Long {
			internal.PrintLong(".", filesToPrint, false)
		} else {
			internal.PrintShort(".", filesToPrint)
		}
	}

	// 2. Process directories SECOND
	for i, path := range dirsToPrint {
		// Newline if we previously printed files or are between multiple directories
		if len(filesToPrint) > 0 || i > 0 {
			fmt.Println()
		}

		// Header is printed if there are multiple arguments (files + dirs)
		// or if Recursive is active
		if inputs.Recursive || (len(filesToPrint)+len(dirsToPrint) > 1) {
			displayPath := path
			for len(displayPath) > 1 && displayPath[len(displayPath)-1] == '/' {
				displayPath = displayPath[:len(displayPath)-1]
			}
			fmt.Printf("%s:\n", path)
		}

		listDir(path, inputs, false)
	}
}

func listDir(path string, inputs *internal.Options, isSubDir bool) {
	// Print header for subdirectories in recursive calls
	if isSubDir {
		fmt.Printf("\n%s:\n", path)
	}

	files, err := internal.ReadDirectory(path, inputs)
	if err != nil {
		fmt.Printf("ls: reading directory '%s': %v\n", path, err)
		return
	}

	// Sorting logic
	if inputs.Time {
		internal.SortByTime(files, path)
	} else {
		internal.SortAtoZ(files)
	}
	if inputs.Reverse {
		internal.ReverseSort(files)
	}

	// Printing
	if inputs.Long {
		internal.PrintLong(path, files, true)
	} else {
		internal.PrintShort(path, files)
	}

	// Recursion (-R)
	if inputs.Recursive {
		for _, name := range files {
			if name == "." || name == ".." {
				continue
			}

			// Manual Path Join (No filepath package)
			var fullPath string
			if path == "." || path == "" {
				fullPath = name
			} else if strings.HasSuffix(path, "/") {
				fullPath = path + name
			} else {
				fullPath = path + "/" + name
			}

			fInfo, err := os.Lstat(fullPath)
			if err != nil {
				continue
			}
			if fInfo.IsDir() {
				listDir(fullPath, inputs, true)
			}
		}
	}
}
