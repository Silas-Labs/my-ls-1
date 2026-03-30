package internal

import (
	"strings"
	"fmt"
	"os"
	"os/user"
	"strconv"
	"syscall"
	"time"
)

func ReadDetails(path []string){
	for _, v := range path {
		var permissions strings.Builder
		info, err :=os.Lstat(v)

		if err !=nil{
			fmt.Println(err.Error())
			continue
		}

		//Add d if Directory and - if file
		if info.IsDir(){
			permissions.WriteString("d")
		}else{
			permissions.WriteString("-")
		}
		
		//add permissions
		permissions .WriteString(info.Mode().Perm().String()[1:]+" ")

		sys := info.Sys().(*syscall.Stat_t)
		//add user
		name,_ := user.LookupId(strconv.Itoa(int(sys.Uid)))
		permissions.WriteString(name.Username+" ")

		//add group
		grp,_ := user.LookupGroupId(strconv.Itoa(int(sys.Gid)))
		permissions.WriteString(grp.Name+" ")

		//add size
		permissions.WriteString(strconv.Itoa(int(sys.Size))+" ")

		//add time
		ctime := time.Unix(sys.Ctim.Sec,sys.Ctim.Nsec) 
		permissions.WriteString(ctime.Format("Jan 02 15:04")+" ")

		//add user
		if info.IsDir(){
			permissions.WriteString("\033[31m"+info.Name()+"\033[0m")
		} else {
			permissions.WriteString("\033[33m"+info.Name()+"\033[0m")
		}
		fmt.Println(permissions.String())
	}

}