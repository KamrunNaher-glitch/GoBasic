package print

import "fmt"
type User struct {
	Name string
	Age int
	Salary float64
}

func main(){
	habi := User{
		Name: "Keya",
		Age: 30,
		Salary: 0,
	}
	p := &habi
	fmt.Println(*p)
	fmt.Println(habi.Age)
	
}