package main

import "fmt"

func hello(name string) {
	fmt.Println("hello", name)
}

// 如果多个参数类型一样，可以省略中间参数的类型
func sum(a, b, c int) {
	fmt.Println(a + b + c)
}

func sum2(nums ...int) {
	sum := 0
	for _, num := range nums {
		sum += num
	}
	fmt.Println(sum)
}

// 返回值
func sum3(a, b int) int {
	return a + b
}

// 返回两个值
func sum4(a, b int) (int, int) {
	return a + b, a - b
}

// 命名返回值
func r4() (val string, ret bool) {
	val = "hello"
	ret = true
	return val, ret
}

func main() {
	hello("张三")
	sum(1, 2, 3)
	sum2(1, 2, 3, 4)

	// 匿名函数
	var getName = func() string {
		return "张三"
	}

	fmt.Println(getName())
}
