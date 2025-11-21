package main

import "fmt"

type Human struct {
	name string
	sex  string
}

type SuperHuman struct {
	Human
	level int
}

// 重写eat
func (this *SuperHuman) Eat() {
	fmt.Printf("SuperHuman %s is eating\n", this.name)
}

func (this *SuperHuman) Fly() {
	fmt.Printf("%s is flying at level %d\n", this.name, this.level)
}

func (this *Human) Eat() {
	fmt.Printf("%s is eating\n", this.name)
}

func (this *Human) Sleep() {
	fmt.Printf("%s is sleeping\n", this.name)
}

func main() {

	h := Human{"zhang", "nan"}
	h.Eat()
	h.Sleep()
	sh := SuperHuman{Human{"li", "nv"}, 10}
	sh.name = "liu"
	sh.Eat()
	sh.Sleep()
	sh.Fly()
}
