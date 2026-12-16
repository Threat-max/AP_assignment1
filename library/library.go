package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}
type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{make(map[string]Book)}
}

func (l *Library) AddBook(book Book) error {
	_, ok := l.books[book.ID]
	if ok {
		return fmt.Errorf("book %s already exists", book.ID)
	}
	l.books[book.ID] = book
	return nil
}
