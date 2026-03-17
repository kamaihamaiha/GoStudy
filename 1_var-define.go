package main

import (
	"fmt"
	"go_study/config"
)

// 全局变量
var name_1 string
var (
	age_1 int = 1
	age_2 int = 2
)

// 常量
const version = "1.0.0"

func main() {
	var a int = 1
	fmt.Println(a)

	var name string
	name = "gopher"
	fmt.Println(name)

	// 短声明
	name2 := "gopher"
	fmt.Println(name2)

	// 引入其他包定义的常量
	fmt.Println(config.Version)
	fmt.Println(config.BuildTime)
}
