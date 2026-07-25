package book

import (
	"fmt"
	"maps"
	"runa/book"
	"slices"
)

type Book struct {
	ID        string // TODO: figure out how to create UUID and assign it as a string to the Book ID
	ISBN      string
	Title     string
	Author    string
	Pages     int
	Copies    int
	Published string
}

type Library map[string]Book

func (book Book) String() string {
	return fmt.Sprintf("[ ID %s | '%s' by %s | %d pg | %d copies | Published %s |  %s ]",
		book.ID, book.Title, book.Author, book.Pages, book.Copies, book.Published, book.ISBN)
}

func (library Library) GetAllBooks() []Book {
	return slices.Collect(maps.Values(library))
}

func (library Library) AddBook(book Book) {
	library[book.ID] = book
}

func (library Library) GetBook(ID string) (Book, bool) {
	book, ok := library[ID]
	return book, ok
}

func OpenLibrary() {
	library, err := book.OpenLibrary("library")
	if err != nil {
		fmt.Printf("opening library: %v\n", err)
		return
	}
}

func ShowLibrary() Library {
	return Library{
		"1": {
			Title:  "The Eye of the World",
			Author: "Jordan, Robert",
			Copies: 2,
			ID:     "1",
		},
	}
}

func (book *Book) SetCopies(copies int) error { // sets Book as a pointer for book, that way values will be updated and not just copied
	if copies < 0 {
		return fmt.Errorf("negative number of copies: %d", copies)
	}
	book.Copies = copies
	return nil
}
