package book

import (
	"testing"
)

func TestAddBook_AddsBookToRuna(t *testing.T) {
	b := AddBook()

	if b.Title != "The Way of Kings" {
		t.Errorf("got title %q, want %q", b.Title, "The Way of Kings")
	}
	if b.Author != "Brandon Sanderson" {
		t.Errorf("got author %q, want %q", b.Author, "Brandon Sanderson")
	}

}
