package main

import (
	"my-ls-1/internal"
	"fmt"
)

func main() {

	files, err := internal.ReadDirectory(".")
	if err != nil {
		fmt.Println("Error:", err)
	}

	for _, file := range files {
		fmt.Println(file)
	}
}