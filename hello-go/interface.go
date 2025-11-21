package main

//实现多态
import "fmt"

type Animal interface {
	Speak() string
}
type Cat struct {
	name string
}
type Dog struct {
	name string
}

func (c Cat) Speak() string {
	return c.name + " 喵喵喵"
}

func (d Dog) Speak() string {
	return d.name + " wang"
}
func speakanimal(a Animal) {
	fmt.Println(a.Speak())
}

func main() {

	cat := Cat{name: "mimi"}
	speakanimal(cat)
	dog := Dog{name: "doudou"}
	speakanimal(dog)

}
