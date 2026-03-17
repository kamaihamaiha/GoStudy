package main

import (
	"fmt"
	"sync"
	"time"
)

func shopping(name string, wait *sync.WaitGroup) {
	fmt.Printf("%s 购物 start.", name)
	time.Sleep(1 * time.Second)
	fmt.Printf("%s 购物 end.\n", name)
	wait.Done()
}

func main() {
	startTime := time.Now()
	var wait sync.WaitGroup
	wait.Add(3)
	go shopping("张三", &wait)
	go shopping("李四", &wait)
	go shopping("王五", &wait)
	wait.Wait()
	fmt.Printf("耗时：%v秒\n", time.Since(startTime).Seconds())
}
