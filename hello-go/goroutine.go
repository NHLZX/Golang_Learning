package main

import (
	"fmt"
	"time"
)

func main() {
	go func() {
		defer fmt.Println("Adefer")

		func() {
			defer fmt.Println("Bdefer")
			//return
			fmt.Println("B")
		}()
		return
		fmt.Println("A")
	}()

	//有参数的
	go func(a int, b int) bool {
		defer fmt.Println("Cdefer")
		fmt.Println(a + b)
		return true
	}(1, 2)

	//死循环
	for {
		time.Sleep(1 * time.Second)
	}
}
