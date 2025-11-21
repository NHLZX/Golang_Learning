package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Id   int
	Name string
	Age  int
}

func (this User) Call() {
	fmt.Printf("%v\n", this)
}

func (this User) Hello(name string) {
	fmt.Printf("Hello %s, I am %s\n", name, this.Name)
}

func reflectnum(arg any) {
	fmt.Println("type = ", reflect.TypeOf(arg))
	fmt.Println("value = ", reflect.ValueOf(arg))

	inputType := reflect.TypeOf(arg)
	inputValue := reflect.ValueOf(arg)

	for i := 0; i < inputType.NumField(); i++ {
		field := inputType.Field(i)
		value := inputValue.Field(i).Interface()
		fmt.Printf("%s:%v = %v\n", field.Name, field.Type, value)
	}

	for i := 0; i < inputType.NumMethod(); i++ {
		method := inputType.Method(i)
		fmt.Printf("method name:%s\n", method.Name)
	}

}

func main() {
	// var num int = 1

	// reflectnum(num)

	user := User{1, "A", 10}

	reflectnum(user)

}
