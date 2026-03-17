package main

import "fmt"

func main() {

	// 单字节字符
	var a byte = 'a'
	fmt.Printf("%c %d\n", a, a)

	// 多字节字符
	var b rune = '中'
	fmt.Printf("%c %d\n", b, b)

	// 字符串(多行)
	var greeting string = `hello world
	你好，世界`
	fmt.Println(greeting)

	// 零值问题：基本数据类型只声明不复制，那么就会用默认值；int->0，bool->false，string->""
}
