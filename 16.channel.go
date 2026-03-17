package main

import (
	"fmt"
	"sync"
	"time"
)

// 声明并初始化一个长度为0的信道
var moneyChannel = make(chan int)

func pay(name string, money int, wait *sync.WaitGroup) {
	fmt.Printf("%s 购物 start.", name)
	time.Sleep(1 * time.Second)
	fmt.Printf("%s 购物 end.\n", name)

	moneyChannel <- money
	wait.Done()
}

func main() {
	startTime := time.Now()
	var wait sync.WaitGroup
	wait.Add(3)
	go pay("张三", 2, &wait)
	go pay("李四", 3, &wait)
	go pay("王五", 4, &wait)

	go func() {
		defer close(moneyChannel)
		wait.Wait()
	}()

	var moneyList []int
	for money := range moneyChannel {
		moneyList = append(moneyList, money)
	}

	fmt.Println("支付完成：", moneyList)

	fmt.Printf("耗时：%v秒\n", time.Since(startTime).Seconds())
}
