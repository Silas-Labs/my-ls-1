package main

import (
	"fmt"
	"os"
	"my-ls-1/internal"
)

func main() {
	inputs := internal.GetInputs()

	for _, path := range inputs.Dirs {

		info, err := os.Lstat(path)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		// CASE 1: FILE

		if !info.IsDir() {
			files := []string{info.Name()}

			if inputs.Long {
				internal.PrintLong(".", files)
			} else {
				internal.PrintShort(".", files)
			}
			continue
		}

		// CASE 2: DIRECTORY

		files, err := internal.ReadDirectory(path, inputs)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		if inputs.Time {
			internal.SortByTime(files, path)
		} else {
			internal.SortAtoZ(files)
		}

		if inputs.Reverse {
			internal.ReverseSort(files)
		}

		if inputs.Long {
			internal.PrintLong(path, files)
		} else {
			internal.PrintShort(path, files)
		}
	}
}
