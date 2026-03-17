package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name     string `json:"name"`
	Age      int    `json:"age,omitempty"` //  omitempty 表示如果字段为零值则忽略
	Password string `json:"-"`             // 转json 时忽略
}

func main() {
	user := User{
		Name:     "张三",
		Password: "123456",
	}

	// 转成 json str
	data, _ := json.Marshal(user)
	json_str := string(data)
	fmt.Println(json_str)
	return
}
