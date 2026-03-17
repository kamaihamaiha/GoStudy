package main

import "fmt"

// init 函数是特殊的函数：
// 1. init 不能被其他函数调用，函数会在 main 函数执行之前自动被调用
// 2. 不能作为参数传入
// 3. 不能传入参数，不能有返回值
// 4. 一个go文件可以有多个 init函数，按照先后顺序执行

var db int

func init() {
	db = 10
	fmt.Println("connect db success!")
	fmt.Println("init 1")
}

func init() {
	fmt.Println("init 2")
}

func main() {
	fmt.Println(db)
	fmt.Println("main")
}
