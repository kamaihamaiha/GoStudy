package main

import "fmt"

// 值传递
func change_name_1(name string) {
	name = "小王"
}

// 引用传递
func change_name_2(name *string) {
	*name = "小李"
}

func main() {
	var name string = "张三"
	fmt.Println(name)
	change_name_1(name)
	fmt.Println(name)
	change_name_2(&name)
	fmt.Println(name)
}
