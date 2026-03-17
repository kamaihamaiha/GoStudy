package main

import "fmt"

// 定义结构体

type Class struct {
	name string
}
type Student struct {
	name  string
	class Class
}

func (s Student) intro() {
	fmt.Printf("I am %s, I am studying in %s\n", s.name, s.class.name)
}
func (s Student) study() {
	fmt.Printf("%s studying...\n", s.name)
}

func play(s Student) {
	fmt.Printf("%s playing...\n", s.name)
}

// 设置student name
func (s *Student) setName(name string) {
	s.name = name
}

func main() {
	var c = Class{"1班"}
	var s = Student{"张三", c}
	s.study()
	s.intro()
	play(s)
	s.setName("李四")
	s.intro()
	return
}
