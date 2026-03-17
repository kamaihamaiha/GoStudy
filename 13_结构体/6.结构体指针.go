package main

import "fmt"

type UserInfo struct {
	Name string
}

func (u *UserInfo) setName(name string) {
	u.Name = name
}

func main() {
	user := UserInfo{
		Name: "张三",
	}
	user.setName("张三...")
	fmt.Println(user.Name)
}
