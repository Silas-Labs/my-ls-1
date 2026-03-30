package internal

import (
	"os"
	"fmt"
	"strings"
)

func ReadDirectory(path string, opt *Options) ([]string, error) {

	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("error reading directory: ", err)
	}

	allFiles := make([]string, 0, len(entries)+2)
	if  opt.All {
		allFiles = append(allFiles, ".", "..")
	}
	
	for _, entry := range entries {
		name := entry.Name()
		if !opt.All && strings.HasPrefix(name, ".") {
			continue
		}
		allFiles = append(allFiles, name)
	}
	SortAtoZ(allFiles)
	return allFiles, nil
}
