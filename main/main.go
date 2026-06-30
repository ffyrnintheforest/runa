package main

import (
	"fmt"

	"book.go"
)

func main() {
	fmt.Println("Welcome to runa")
	b := book.AddBook()
	fmt.Println("Books in 'The Library'\n", b)
}
