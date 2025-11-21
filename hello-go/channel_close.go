package main

import (
	"fmt"
)

func main() {
	c := make(chan int)
	go func() {
		defer fmt.Println("goroutine结束")
		for i := 0; i < 4; i++ {
			fmt.Println("goroutine运行中len(c)=", len(c), "cap(c)=", cap(c))
			c <- i
		}
		close(c)
		//关闭管道,通知接收方不再有数据发送，然后main函数就会结束
	}()

	// for {
	// 	if data, ok := <-c; ok {
	// 		fmt.Printf("num=%d\n", data)
	// 	} else {
	// 		fmt.Println("通道已关闭，读取结束")
	// 		break
	// 	}
	// }

	for data := range c {
		fmt.Printf("num=%d\n", data)
	}
	fmt.Println("main函数结束")
}
