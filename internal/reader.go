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