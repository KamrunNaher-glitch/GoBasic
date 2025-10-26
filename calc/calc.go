package calc

import "fmt"

func calculate() (result int) {
	fmt.Println("frist", result)

	show := func() {
		result = result + 10
		fmt.Println("defer", result)
	}
	defer show()

	result = 5
	fmt.Println("second", result)

	return
}

func calc() int {
	result := 0
	fmt.Println("frist", result)

	show := func() {
		result = result + 10
		fmt.Println("defer", result)
	}

	defer show()

	result = 5
	fmt.Println("second", result)
}

func main() {
	a := calculate()
	fmt.Println("main frist", a)
	b := calc()
	fmt.Println("second frist", b)
}

