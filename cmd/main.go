package main

import (
	"my-ls-1/internal"
	"fmt"
)

func main() {

	inputs := internal.GetInputs()
	paths := inputs.Dirs

	for _, path := range paths {
		files, err := internal.ReadDirectory(path, inputs)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		for _, file := range files {
			fmt.Println(file)
		}
	}
}