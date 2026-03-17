package main

import "fmt"

func main() {

	// 第一种：条件
	var age int
	fmt.Println("请输入你的年龄：")
	fmt.Scan(&age)
	switch {
	case age < 6:
		fmt.Println("baby")
		fallthrough // 继续执行下一个case
	case age < 18:
		fmt.Println("child")
	case age >= 18 && age < 60:
		fmt.Println("working age")
	case age >= 60:
		fmt.Println("retired")
	default:
		fmt.Println("invalid age")
	}

	// 第2种：值
	var weekDay int
	fmt.Println("请输入今天周几：")
	fmt.Scan(&weekDay)
	switch weekDay {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	default:
		fmt.Println("Invalid input")
	}
}
