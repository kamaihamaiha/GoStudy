package main

import "fmt"

func main() {
	var age int
	fmt.Println("请输入你的年龄：")
	fmt.Scan(&age)
	if age < 18 {
		fmt.Println("小孩")
	} else if age >= 18 && age < 60 {
		fmt.Println("劳动年龄")
	} else {
		fmt.Println("退休了")
	}
}
