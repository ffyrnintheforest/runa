package main

import (
	"fmt"
	"runa/book"
)

func main() {
	library := book.ShowLIbrary()
	for _, book := range library.GetAllBooks() {
		fmt.Println(book)
	}
}
