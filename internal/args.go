package internal

import (
	"os"
	"strings"
	"path/filepath"
)

type Options struct {
	Dirs                     []string
	All, Long, Reverse, Time bool
}

func GetInputs() *Options {
	args := os.Args[1:]
	inputs := &Options{}

	for _, v := range args {

		// handle "-" as a filename, NOT a flag
		if v == "-" {
			inputs.Dirs = append(inputs.Dirs, v)
			continue
		}

		// handle flags
		if strings.HasPrefix(v, "-") && len(v) > 1 {
			for _, ch := range v[1:] {
				switch ch {
				case 'a':
					inputs.All = true
				case 'l':
					inputs.Long = true
				case 'r':
					inputs.Reverse = true
				case 't':
					inputs.Time = true
				}
			}
			continue
		}

		// normalize path
		cleanPath := filepath.Clean(v)
		inputs.Dirs = append(inputs.Dirs, cleanPath)
	}

	// default to current directory
	if len(inputs.Dirs) == 0 {
		inputs.Dirs = append(inputs.Dirs, ".")
	}

	return inputs
}
