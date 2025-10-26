package goruntime

import (
	"fmt"
	"time"
)

func printHello(num int) {
	fmt.Println("Hello Keya", num)
}

func main(){
	go printHello(1)
	go printHello(2)
	go printHello(3)
	go printHello(4)
	go printHello(5)

	time.Sleep(5 *time.Second)
}