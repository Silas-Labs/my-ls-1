package internal

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func SortAtoZ(names []string) {
	for i := 0; i < len(names)-1; i++ {
		for j := 0; j < len(names)-1-i; j++ {
			left := strings.TrimPrefix(names[j], ".")
			right := strings.TrimPrefix(names[j+1], ".")

			if strings.ToLower(left) > strings.ToLower(right) {
				names[j], names[j+1] = names[j+1], names[j]
			}
		}
	}
}

func SortByTime(files []string, path string) {
	type fileData struct {
		name string
		time time.Time
	}

	fileInfo := make([]fileData, len(files))

	for i, file := range files {
		fullpath := filepath.Join(path, file)

		info, err := os.Stat(fullpath)
		if err != nil {
			fileInfo[i] = fileData{file, time.Unix(0, 0)}
			continue
		}

		fileInfo[i] = fileData{file, info.ModTime()}
	}

	sort.SliceStable(fileInfo, func(i, j int) bool {
		ti := fileInfo[i].time
		tj := fileInfo[j].time

		// Compare seconds first
		if ti.Unix() != tj.Unix() {
			return ti.Unix() > tj.Unix()
		}

		// Then nanoseconds
		if ti.Nanosecond() != tj.Nanosecond() {
			return ti.Nanosecond() > tj.Nanosecond()
		}

		// Final fallback: name (like ls)
		return fileInfo[i].name < fileInfo[j].name
	})

	for i := range files {
		files[i] = fileInfo[i].name
	}
}

func ReverseSort(files []string) {
	for i, j := 0, len(files)-1; i < j; i, j = i+1, j-1 {
		files[i], files[j] = files[j], files[i]
	}
}
