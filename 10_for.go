package main

import (
	"fmt"
)

func main() {
	var sum int
	for i := 1; i <= 100; i++ {
		sum += i
	}
	fmt.Println(sum)

	// 死循环
	/*for {
		fmt.Println(time.Now())
		time.Sleep(2 * time.Second)
		fmt.Println("死循环")
	}*/

	// go 没有 while语句，但是可以用 for实现
	var index int = 1
	for index <= 10 {
		fmt.Println("index =", index)
		index++
	}
	index = 1
	// do while 模拟
	for {
		fmt.Println("index =", index)
		index++
		if index > 10 {
			break
		}
	}

	// 遍历切片
	var nameList = []string{"张三", "李四", "王五"}
	for i := 0; i < len(nameList); i++ {
		fmt.Println(nameList[i])
	}
	//或者
	for i, name := range nameList {
		fmt.Println(i, name)
	}
}
