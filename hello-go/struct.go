package main

import "fmt"

type myint int

type Book struct {
	title  string
	author string
	price  float64
}

func ChangeBook(book *Book) {
	book.price = 39.99
}

func main() {
	var a myint = 5
	var b int = 10
	fmt.Printf("type of a: %T, value of a: %d\n", a, b)

	var book Book
	book.title = "The Go Programming Language"
	book.author = "Alan A. A. Donovan"
	book.price = 44.95

	fmt.Printf("Book Title: %s\n", book.title)
	fmt.Printf("Book Author: %s\n", book.author)
	fmt.Printf("Book Price: $%.2f\n", book.price)

	ChangeBook(&book)
	fmt.Printf("Updated Book Price: $%.2f\n", book.price)
}
