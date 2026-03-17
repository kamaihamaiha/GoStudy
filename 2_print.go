package main

import "fmt"

func main() {
	fmt.Println("hello world")
	fmt.Printf("%d人\n", 100)
	fmt.Printf("%T,%T\n", 99.9, "$")
	fmt.Printf("%v,%v\n", 99.9, "$")
	fmt.Printf("%v\n", "")
	fmt.Printf("%#v\n", "")

	// 接收打印的值
	var a = fmt.Sprintf("%d", 100)
	fmt.Println(a)
}
