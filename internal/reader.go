package internal

import (
	"os"
	_ "fmt"
	"strings"
)

func ReadDirectory(path string, opt *Options) ([]string, error) {

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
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
	//fmt.Println(allFiles)
	return allFiles, nil
}
