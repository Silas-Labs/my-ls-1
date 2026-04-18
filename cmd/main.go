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
		// 1. Get raw info (don't follow links yet)
		info, err := os.Lstat(path)
		if err != nil {
			if strings.HasSuffix(path, "/") {
            basePath := strings.TrimSuffix(path, "/")
            if baseInfo, baseErr := os.Lstat(basePath); baseErr == nil && !baseInfo.IsDir() {
                fmt.Printf("ls: cannot access '%s': Not a directory\n", path)
                continue
            }
        }
			fmt.Printf("ls: cannot access '%s': No such file or directory\n", path)
			continue
		}

		// 2. CHECK FOR TRAILING SLASH ERROR
		// If path is "README.md/" it must be a directory (or a link to one)
		if strings.HasSuffix(path, "/") {
			realInfo, err := os.Stat(path)
			if err != nil || !realInfo.IsDir() {
				fmt.Printf("ls: cannot access '%s': Not a directory\n", path)
				continue
			}
		}

		// 3. DECIDE: TREAT AS FILE OR DIR?
		isLink := info.Mode()&os.ModeSymlink != 0
		
		// Rules for following a link provided as an argument:
		// - Follow if it's a directory
		// - Follow if it's a link AND (no -l flag OR has a trailing slash)
		shouldFollow := info.IsDir() || (isLink && (!inputs.Long || strings.HasSuffix(path, "/")))

		if shouldFollow {
			realInfo, err := os.Stat(path)
			if err == nil && realInfo.IsDir() {
				dirsToPrint = append(dirsToPrint, path)
				continue
			}
		}

		// Otherwise, it's a file (or a link we are NOT following)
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