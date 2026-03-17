package main

import (
	"fmt"
	"io"
	"net"
)

func main() {

	conn, err := net.Dial("tcp", "127.0.0.1:8081")
	if err != nil {
		fmt.Println("dial failed", err)
		return
	}

	go func() {
		for {
			var buf []byte = make([]byte, 1024)
			n, err := conn.Read(buf)
			// 客户端退出
			if err == io.EOF {
				break
			}
			fmt.Println(string(buf[0:n]))
		}
	}()

	for {
		var input_txt string
		fmt.Printf("请输入：")
		fmt.Scan(&input_txt)
		if input_txt == "q" {
			conn.Close()
			break
		}
		conn.Write([]byte(input_txt))

	}
}
