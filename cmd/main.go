package main

import (
	"fmt"

	"my-ls-1/internal"
)

func main() {
	inputs := internal.GetInputs()

	for _, path := range inputs.Dirs {

		files, err := internal.ReadDirectory(path, inputs)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		// ---- sorting ----
		if inputs.Time {
			internal.SortByTime(files, path)
		}

		if inputs.Reverse {
			internal.ReverseSort(files)
		}

		// ---- printing ----
		if inputs.Long {
			internal.PrintLong(path, files)
		} else {
			internal.PrintShort(path, files)
		}
	}
}
