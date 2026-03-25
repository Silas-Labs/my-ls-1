package internal

import (
	"os"
	"strings"
)

func ReadDirPath() []string {
	args :=  os.Args[1:]

	dirPath :=[]string{}

	if len(args) == 0 {
		dirPath = append(dirPath, ".")
		return dirPath
	}

	for _, v := range args {
		if strings.Contains(v,"/") || v == "." || v==".."{
			dirPath = append(dirPath, v)
		}
	}

	return dirPath
}