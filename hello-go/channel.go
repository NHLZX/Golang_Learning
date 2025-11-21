package main

import (
	"fmt"
	"time"
)

func main() {
	c := make(chan int)
	go func() {
		defer fmt.Println("goroutine结束")
		fmt.Println("goroutine运行中")
		c <- 10
		time.Sleep(2 * time.Second)
	}()
	num := <-c
	fmt.Println(num)
}
