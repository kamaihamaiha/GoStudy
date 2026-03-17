package main

// 类型别名; 不能绑定方法
type MyCode = int

func main() {
	var c MyCode = 10
	println(c)
}
