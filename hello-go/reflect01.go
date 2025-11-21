// 反射允许我们返回数据的类型和值
// ValueOf
// TypeOf
package main

import (
	"fmt"
	"reflect"
)

type resume struct {
	Name string `info:"name"` // 正确：使用反引号
	Sex  string `info:"sex"`  // 正确：使用反引号
}

func findTag(str interface{}) {
	t := reflect.TypeOf(str)
	for i := 0; i < t.NumField(); i++ {
		tagString := t.Field(i).Tag.Get("info")
		fmt.Println("tag:", tagString)
	}
}
func main() {
	var re resume
	findTag(re)

}
