package internal


func ReverseSort(files []string){
	for i,j:=0,len(files)-1;i<j;i,j=i+1,j-1{
		files[i],files[j]=files[j],files[i]
	}
}