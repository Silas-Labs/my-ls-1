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

	fileInfo := make([]fileData, 0, len(files))

	for _, file := range files {
		fullpath := filepath.Join(path, file)

		info, err := os.Stat(fullpath)
		if err != nil {
			fileInfo = append(fileInfo, fileData{file, time.Unix(0, 0)})
			continue
		}

		fileInfo = append(fileInfo, fileData{file, info.ModTime()})
	}

	sort.Slice(fileInfo, func(i, j int) bool {
		return fileInfo[i].time.After(fileInfo[j].time)
	})

	sort.SliceStable(fileInfo, func(i, j int) bool {
	ti := fileInfo[i].time.Unix()
	tj := fileInfo[j].time.Unix()

	if ti != tj {
		return ti > tj
	}

	// keep original order if same second
	return false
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
