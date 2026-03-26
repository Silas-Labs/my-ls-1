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
		
		name := entry.Name()
		if name[0] == '.' {
			continue
		}
		names = append(names, name)
	}

	return names, nil
}


package internal

import (
	"os"
	"strings"
)

func GetHiddenFiles(dirname string, showhidden bool) ([]string, error) {

	entries, err := os.ReadDir(dirname)

	if err != nil {
		return nil, err
	}

	allFiles := make([]string, 0, len(entries)+2)

	if showhidden {
		allFiles = append(allFiles, ".", "..")
	}

	for _, entry := range entries {
		if !showhidden && strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		allFiles = append(allFiles, entry.Name())
	}
	return allFiles, nil

}