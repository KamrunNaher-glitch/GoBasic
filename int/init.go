package main
import "fmt"

var a=10
func main(){
	fmt.Println(a)
}

func init(){
	fmt.Println(a)
	a= 20
}

// Init function - you can not call this ,computer calls this autometically