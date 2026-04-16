package main

import (
	"fmt"
	"os"
	"path/filepath"
	"my-ls-1/internal"
)

func main() {
	inputs := internal.GetInputs()

	for i, path := range inputs.Dirs {
		info, err := os.Lstat(path)
		if err != nil {
			fmt.Printf("ls: cannot access '%s': %v\n", path, err)
			continue
		}

		// CASE 1: INPUT IS A FILE
		if !info.IsDir() {
			dir := filepath.Dir(path)
			fileName := filepath.Base(path)
			files := []string{fileName}

			if inputs.Long {
				// showTotal is FALSE for individual files
				internal.PrintLong(dir, files, false)
			} else {
				internal.PrintShort(dir, files)
			}
			continue
		}

		// CASE 2: INPUT IS A DIRECTORY
		// Print header if there are multiple arguments
		if len(inputs.Dirs) > 1 {
			fmt.Printf("%s:\n", path)
		}

		listDir(path, inputs, false)

		// Newline between arguments
		if i < len(inputs.Dirs)-1 {
			fmt.Println()
		}
	}
}

func listDir(path string, inputs *internal.Options, isSubDir bool) {
	// Print header for recursive calls
	if isSubDir {
		fmt.Printf("\n%s:\n", path)
	}

	files, err := internal.ReadDirectory(path, inputs)
	if err != nil {
		fmt.Printf("ls: reading directory '%s': %v\n", path, err)
		return
	}

	// Sorting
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
		// showTotal is TRUE for directory listings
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
			fullPath := filepath.Join(path, name)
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