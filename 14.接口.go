package main

import "fmt"

// 定义 sing 接口
type SingInterface interface {
	sing()
}

// 定义 sing 方法
func dealSing(c SingInterface) {
	// 类型断言(方式1)
	s, ok := c.(Chicken)
	fmt.Println(s, ok)

	// 类型断言(方式2)
	switch animType := c.(type) {
	case Chicken:
		fmt.Println(animType)
	case Duck:
		fmt.Println(animType)
	}
	s.sing()
}

type Chicken struct {
	Name string
}

// 定义Chicken 方法
func (c Chicken) sing() {
	fmt.Println(c.Name, "sing")
}

type Duck struct {
	Name string
}

func (d Duck) sing() {
	fmt.Println(d.Name, "sing")
}

// 空接口
type EmptyInterface interface{}

func My_Print(a EmptyInterface) {
	fmt.Println("from empty interface", a)
}

func MyPrint(val any) {
	fmt.Println("from any", val)
}
func main() {
	c := Chicken{Name: "小鸡"}
	c.sing()
	dealSing(c)

	d := Duck{Name: "小鸭"}
	//d.sing()
	dealSing(d)

	My_Print(d)
	MyPrint(d)
}
