package book

import "fmt"

type Book struct {
	ISBN      string
	Title     string
	Author    string
	Pages     int
	Published string
	Cover     []byte
}

func (b Book) String() string {
	return fmt.Sprintf("['%s' by %s | %d pg | Published %s | cover | %s ]",
		b.Title, b.Author, b.Pages, b.Published, b.ISBN)
}

func AddBook() Book {
	book := Book{
		ISBN:      "9781399622066",
		Title:     "The Way of Kings",
		Author:    "Brandon Sanderson",
		Pages:     1052,
		Published: "March 2004",
		Cover:     []byte{},
	}
	return book
}
