package main

import "fmt"

func applyTwice(f func(int) int, x int) int {
	return f(f(x))
}

// 返回一个闭包：把 n "记住"，并返回一个把输入加上 n 的函数
func makeAdder(n int) func(int) int {
	return func(x int) int {
		return x + n
	}
}

// 把函数应用到整型切片的每个元素上（类似 map）
func mapInts(a []int, f func(int) int) []int {
	res := make([]int, len(a))
	for i, v := range a {
		res[i] = f(v)
	}
	return res
}

// 过滤整型切片（类似 filter）
func filterInts(a []int, pred func(int) bool) []int {
	res := make([]int, 0, len(a))
	for _, v := range a {
		if pred(v) {
			res = append(res, v)
		}
	}
	return res
}

// 函数组合：返回一个新函数，等于 f(g(x))
func compose(f, g func(int) int) func(int) int {
	return func(x int) int { return f(g(x)) }
}

func main() {
	// 演示 makeAdder 闭包
	add5 := makeAdder(5)
	fmt.Println("add5(10) =", add5(10)) // 15

	// 演示 applyTwice
	double := func(x int) int { return x * 2 }
	fmt.Println("applyTwice(double, 3) =", applyTwice(double, 3)) // 12

	// 演示 mapInts
	nums := []int{1, 2, 3, 4, 5}
	sq := func(x int) int { return x * x }
	fmt.Println("map sq:", mapInts(nums, sq)) // [1 4 9 16 25]

	// 演示 filterInts
	isEven := func(x int) bool { return x%2 == 0 }
	fmt.Println("filter even:", filterInts(nums, isEven)) // [2 4]

	// 演示 compose
	add1 := makeAdder(1)
	times3 := func(x int) int { return x * 3 }
	// times3(add1(x))
	add1ThenTimes3 := compose(times3, add1)
	fmt.Println("compose times3(add1(4)) =", add1ThenTimes3(4)) // (4+1)*3 = 15
}
