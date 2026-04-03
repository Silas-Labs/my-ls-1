package internal

import (
	"strings"
	"time"
	"os"
)

func SortAtoZ(names []string) {
	for i :=0; i < len(names)-1; i++ {
		for j := 0; j < len(names)-1-i; j++ {
			left := strings.TrimPrefix(names[j], ".")
			right := strings.TrimPrefix(names[j+1], ".")
			
			if strings.ToLower(left) > strings.ToLower(right) {
				names[j],names[j+1] = names[j+1],names[j]
			}
		}
	}
}

func SortByTime(files []string, path string) {
	fileInfo := make([]struct {
		name string
		time time.Time
	}, len(files))

	for i, file := range files {
		fullpath := path
		if path != "." && file != "." && file != ".." {
			fullpath = path + "/" + file
		}
		
		if file == "." || file == ".." {
			fileInfo[i].name = file
			fileInfo[i].time = time.Time{}
			continue
		}

		info, err := os.Stat(fullpath)
		if err != nil {
			fileInfo[i].name = file
			fileInfo[i].time = time.Time{}
			continue
		}
		fileInfo[i].name = file
		fileInfo[i].time = info.ModTime()
	}
	
	for i := 0; i < len(fileInfo)-1; i++ {
		for j := 0; j < len(fileInfo)-1-i; j++ {
			if fileInfo[j].time.Before(fileInfo[j+1].time) {
				fileInfo[j], fileInfo[j+1] = fileInfo[j+1], fileInfo[j]
			}
		}
	}
	
	for i := 0; i < len(files); i++ {
		files[i] = fileInfo[i].name
	}
}


func ReverseSort(files []string){
	for i,j:=0,len(files)-1;i<j;i,j=i+1,j-1{
		files[i],files[j]=files[j],files[i]
	}
}