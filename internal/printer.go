package internal

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"syscall"
)

func ReadDetails(paths []string) {
	for _, v := range paths {

		info, err := os.Lstat(v)
		if err != nil {
			fmt.Println(err)
			continue
		}

		// If directory → list contents
		if info.IsDir() {
			entries, err := os.ReadDir(v)
			if err != nil {
				fmt.Println(err)
				continue
			}

			// ---- total calculation ----
			var total int64
			for _, entry := range entries {
				fullPath := v + "/" + entry.Name()
				i, err := os.Lstat(fullPath)
				if err != nil {
					continue
				}

				sys, ok := i.Sys().(*syscall.Stat_t)
				if ok {
					total += sys.Blocks
				}
			}
			fmt.Println("total:", total/2)

			// ---- print each file ----
			for _, entry := range entries {
				fullPath := v + "/" + entry.Name()

				i, err := os.Lstat(fullPath)
				if err != nil {
					fmt.Println(err)
					continue
				}

				sys, ok := i.Sys().(*syscall.Stat_t)
				if !ok {
					continue
				}

				var out strings.Builder

				// permissions (includes file type)
				out.WriteString(i.Mode().String() + " ")

				// links
				out.WriteString(strconv.FormatUint(uint64(sys.Nlink), 10) + " ")

				// user
				usr, err := user.LookupId(strconv.Itoa(int(sys.Uid)))
				username := "unknown"
				if err == nil {
					username = usr.Username
				}
				out.WriteString(username + " ")

				// group
				grp, err := user.LookupGroupId(strconv.Itoa(int(sys.Gid)))
				groupname := "unknown"
				if err == nil {
					groupname = grp.Name
				}
				out.WriteString(groupname + " ")

				// size
				out.WriteString(strconv.FormatInt(sys.Size, 10) + " ")

				// time
				out.WriteString(i.ModTime().Format("Jan 2 15:04") + " ")

				name := i.Name()

				// ---- symlink support ----
				if i.Mode()&os.ModeSymlink != 0 {
					target, err := os.Readlink(fullPath)
					if err == nil {
						name = "\033[33m"+name +" -> "+ target+"\033[0m "
					}
				}

				// optional coloring
				if i.IsDir() {
					out.WriteString("\033[34m" + name + "\033[0m")
				} else {
					out.WriteString("\033[32m" + name + "\033[0m")
				}

				fmt.Println(out.String())
			}

		} else {
			// ---- single file case ----

			sys, ok := info.Sys().(*syscall.Stat_t)
			if !ok {
				continue
			}

			var out strings.Builder

			out.WriteString(info.Mode().String() + " ")

			usr, _ := user.LookupId(strconv.Itoa(int(sys.Uid)))
			grp, _ := user.LookupGroupId(strconv.Itoa(int(sys.Gid)))

			out.WriteString(usr.Username + " ")
			out.WriteString(grp.Name + " ")

			out.WriteString(strconv.FormatInt(sys.Size, 10) + " ")
			out.WriteString(info.ModTime().Format("Jan 02 15:04") + " ")

			name := info.Name()

			// symlink
			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(v)
				if err == nil {
					name += " -> " + target
				}
			}

			out.WriteString(name)

			fmt.Println(out.String())
		}
	}
}
