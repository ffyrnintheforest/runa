package main

import (
	"fmt"
	"os"
	"runa/book"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: find <BOOK ID>")
		return
	}
	library, err := book.OpenLibrary("book/testdata/library")
	if err != nil {
		fmt.Printf("opening library: %v\n", err)
		return
	}
	ID := os.Args[1]
	book, ok := library.GetBook(ID)
	if !ok {
		fmt.Println("Sorry, I couln't find that book in the libray.")
		return
	}
	fmt.Println(book)
}
