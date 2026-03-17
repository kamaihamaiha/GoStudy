package main

import "fmt"

func main() {
	// 声明
	var m map[string]int
	// 初始化
	m = make(map[string]int)
	m["one"] = 1
	m["two"] = 2
	m["three"] = 3
	fmt.Println(m)

	value := m["one"]
	v, s := m["two"] //v: key对应的value  s: key是否存在
	fmt.Println(value)
	fmt.Println(v, s)

	// delete
	delete(m, "one")
	fmt.Println(m)
}
