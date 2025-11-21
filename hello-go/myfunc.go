package main

import "fmt"

func myfunc(arg interface{}) {
	fmt.Println("  ")
	fmt.Println(arg)

	//区分数据类型
	//断言机制
	value, ok := arg.(string)
	if ok {
		fmt.Println("字符串类型:", value)
	} else {
		fmt.Println("非字符串类型:", arg)
		fmt.Printf("类型是%T\n", arg)
	}

}

type Book struct {
	auth string
}

func main() {
	var a int = 10
	myfunc(a)
	myfunc("abc")
}
