package main

import (
	"fmt"
	"sort"
)

func main() {
	// 定义字符串切片
	var nameList []string
	nameList = append(nameList, "张三")
	nameList = append(nameList, "李四")
	fmt.Println(nameList)
	fmt.Println(len(nameList))

	// 创建指定长度的切片
	var ageList = make([]int, 9)
	fmt.Println(ageList)

	// 从数组中切出来
	titleArray := [5]string{"A", "B", "C", "D", "E"}
	var titleSliceFull = titleArray[:]
	var titleSlice = titleArray[1:4]
	fmt.Println(titleSliceFull)
	fmt.Println(titleSlice)

	// 排序
	var scoreSlice = []int{90, 70, 80, 60, 100}
	sort.Ints(scoreSlice)
	fmt.Println(scoreSlice)
}
