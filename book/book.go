package book

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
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

func OpenLibrary(path string) (Library, error) {
	file, err := os.Open(path) // open the file you're interested in
	if err != nil {            // check if the file exists and return err if no file
		return nil, err
	}
	defer file.Close() // defer says run file.Close() whenever and wherever it may be needed
	library := Library{}
	err = json.NewDecoder(file).Decode(&library)
	if err != nil {
		return nil, err
	}
	return library, nil
}

func (book *Book) SetCopies(copies int) error { // sets Book as a pointer for book, that way values will be updated and not just copied
	if copies < 0 {
		return fmt.Errorf("negative number of copies: %d", copies)
	}
	book.Copies = copies
	return nil
}
