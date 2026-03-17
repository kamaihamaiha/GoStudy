package main

import "fmt"

// defer 用于注册延迟调用
// 这些调用直到 return 前才被执行
// 多个 defer语句，按先进后出方式执行，谁离return越近，越先执行
// defer 语句中的变量在defer 声明时就确定
func main() {
	defer func() {
		fmt.Println("defer 1")
	}()

	defer func() {
		fmt.Println("defer 2")
	}()

	defer fmt.Println("defer 3")
	return
}
