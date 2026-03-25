package internal

import (
	"os"
	"fmt"
)

func ReadDirectory(path string) ([]string, error) {

	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("error reading directory: ", err)
	}

	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names, nil
}