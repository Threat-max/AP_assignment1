package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunMenu() {
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("1.Add book")
		fmt.Println("2.Borrow book")
		fmt.Println("3.Return book")
		fmt.Println("4.List book")
		fmt.Println("5.Exit")

		fmt.Print("Choose: ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			id := readline(reader, "ID ")
			title := readline(reader, "Title")
			author := readline(reader, "Author")
			book := Book{ID: id, Title: title, Author: author}
			err := lib.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added")
			}
		case "2":
			id := readline(reader, "ID: ")
			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed")
			}
		case "3":
			id := readline(reader, "ID: ")
			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned")
			}
		case "4":
			books := lib.ListBooks()
			if len(books) == 0 {
				fmt.Println("No books")
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s | borrowed: %t\n", b.ID, b.Title, b.Author, b.IsBorrowed)
			}
		case "5":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func readline(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
