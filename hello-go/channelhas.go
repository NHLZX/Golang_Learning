package main

import (
	"fmt"
)

func main() {
	c := make(chan int, 2) //带缓冲区的通道

	fmt.Println("len(c)=", len(c), "cap(c)=", cap(c))

	go func() {
		defer fmt.Println("goroutine结束")

		for i := 0; i < 4; i++ {
			//fmt.Println("goroutine运行中len(c)=", len(c), "cap(c)=", cap(c))
			c <- i
			fmt.Println("子goroutine运行中len(c)=", len(c), "cap(c)=", cap(c))
		}
	}()

	for i := 0; i < 4; i++ {
		num := <-c
		fmt.Printf("num=%d\n", num)
	}

	fmt.Println("main函数结束")

}
