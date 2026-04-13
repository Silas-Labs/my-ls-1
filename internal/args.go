package internal

import (
	"os"
	"strings"
)

type Options struct {
	Dirs                     []string
	All, Long, Reverse, Time bool
}

func GetInputs() *Options {
	args := os.Args[1:]
	inputs := &Options{}

	for _, v := range args {
		// Handle flags like -alrR
		if strings.HasPrefix(v, "-") {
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
		// Handle directories
		inputs.Dirs = append(inputs.Dirs, v)
	}

	if len(inputs.Dirs) == 0 {
		inputs.Dirs = append(inputs.Dirs, ".")
	}
	return inputs
}
