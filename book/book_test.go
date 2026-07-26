package book_test

import (
	"cmp"
	"runa/book"
	"slices"
	"testing"
)

func TestAddBook_AddsBookToRuna(t *testing.T) {
	t.Parallel()
	library := getTestLibrary()
	_, ok := library.GetBook("2")
	if ok {
		t.Fatal("book already present")
	}
	library.AddBook(book.Book{
		ID:     "2",
		Title:  "The Great Hunt",
		Author: "Jordan, Robert",
		Copies: 2,
	})
	_, ok = library.GetBook("2")
	if !ok {
		t.Fatalf("added book not found")
	}
}

func TestShowLibrary_ShowsAllBooksInLibrary(t *testing.T) {
	t.Parallel()
	library := getTestLibrary()
	want := []book.Book{
		{
			Title:  "The Eye of the World",
			Author: "Jordan, Robert",
			Copies: 2,
			ID:     "1",
		},
	}
	got := library.GetAllBooks()
	slices.SortFunc(got, func(a, b book.Book) int {
		return cmp.Compare(a.Author, b.Author)
	})
	if !slices.Equal(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestGetBook_FindsBookInLibraryByID(t *testing.T) {
	t.Parallel()
	library := getTestLibrary()
	want := book.Book{
		Title:  "The Eye of the World",
		Author: "Jordan, Robert",
		Copies: 2,
		ID:     "1",
	}
	got, ok := library.GetBook("1")
	if !ok {
		t.Fatal("book not found")
	}
	if want != got {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestGetBook_ReturnsFalseWhenBookNotFound(t *testing.T) {
	t.Parallel()
	library := getTestLibrary()
	_, ok := library.GetBook("nonexistent ID")
	if ok {
		t.Fatal("want false for nonexistent ID, got true")
	}
}

func TestSetCopies_SetsNumberOfCopiesToGivenValue(t *testing.T) {
	t.Parallel()
	book := book.Book{
		Copies: 5,
	}
	err := book.SetCopies(2)
	if err != nil {
		t.Fatal(err)
	}
	if book.Copies != 2 {
		t.Errorf("want 2 copeis, got %d", book.Copies)
	}
}

func TestSetCopies_ReturnsErrorIfCopiesNegative(t *testing.T) {
	t.Parallel()
	book := book.Book{}
	err := book.SetCopies(-1)
	if err == nil {
		t.Error("want error for negative copies, got nil")
	}
}

func TestOpenLibrary_LoadsLibraryDataFromFile(t *testing.T) {
	t.Parallel()
	library, err := book.OpenLibrary("book/testdata/library")
	if err != nil {
		t.Fatal(err)
	}
	want := []book.Book{
		{
			Title:  "The Eye of the World",
			Author: "Jordan, Robert",
			Copies: 2,
			ID:     "1",
		},
	}
	got := library.GetAllBooks()
	slices.SortFunc(got, func(a, b book.Book) int {
		return cmp.Compare(a.Author, b.Author)
	})
	if !slices.Equal(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func getTestLibrary() book.Library {
	return book.Library{
		"1": {
			Title:  "The Eye of the World",
			Author: "Jordan, Robert",
			Copies: 2,
			ID:     "1",
		},
	}
}
