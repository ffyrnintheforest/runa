package main

import (
	"fmt"
	"runa/book"
)

func main() {
	library, err := book.OpenLibrary("book/testdata/library")
	if err != nil {
		fmt.Printf("opening library: %v\n", err)
		return
	}
	for _, book := range library.GetAllBooks() {
		fmt.Println(book)
	}
}
