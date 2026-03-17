package main

import (
	"fmt"
	"io"
	"net"
)

func main() {
	// 创建tcp服务端监听地址
	addr, _ := net.ResolveTCPAddr("tcp", "127.0.0.1:8081")
	// tcp 监听
	listen, _ := net.ListenTCP("tcp", addr)

	for {
		// 等待连接
		conn, err := listen.AcceptTCP()
		if err != nil {
			fmt.Println("accept failed", err)
			break
		}
		fmt.Println("tcp server bind addr: ", addr.String())

		// 获取客户端地址
		fmt.Println(conn.RemoteAddr().String() + " connected")

		// 读取客户端传来的数据
		for {
			var buffer []byte = make([]byte, 1024)
			n, err := conn.Read(buffer)

			// 客户端退出
			if err == io.EOF {
				fmt.Println(conn.RemoteAddr().String() + " disconnected")
				break
			}
			fmt.Println(string(buffer[:n]))
		}
	}

	/*for {
		conn, err := listen.AcceptTCP()
		if err != nil {
			fmt.Println("accept failed", err)
			continue
		}
		fmt.Println(conn.RemoteAddr())

		conn.Write([]byte("welcome"))
		// 2second 后close
		time.Sleep(2 * time.Second)
		conn.Close()
	}*/
}
