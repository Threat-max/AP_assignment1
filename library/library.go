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

func (l *Library) BorrowBook(id string) error {
	b, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is borrowed", id)
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}

func (l *Library) ListBooks() []Book {
	var books []Book
	for _, b := range l.books {
		books = append(books, b)
	}
	return books
}
