package library

import (
	"bufio"
	"fmt"
	"strings"
)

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
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) HasBook(id string) bool {
	_, ok := l.books[id]
	return ok
}

func (l *Library) BorrowBook(id string) error {
	book, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0, len(l.books))
	for _, b := range l.books {
		if !b.IsBorrowed {
			available = append(available, b)
		}
	}
	return available
}

func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book   2. Borrow   3. Return   4. List available   0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())
			if lib.HasBook(id) {
				fmt.Printf("Error: book with ID %s already exists\n", id)
				continue
			}
			fmt.Print("Title: ")
			if !scanner.Scan() {
				return
			}
			title := strings.TrimSpace(scanner.Text())
			fmt.Print("Author: ")
			if !scanner.Scan() {
				return
			}
			author := strings.TrimSpace(scanner.Text())

			if err := lib.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			if err := lib.BorrowBook(strings.TrimSpace(scanner.Text())); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			if err := lib.ReturnBook(strings.TrimSpace(scanner.Text())); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No books available.")
				continue
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
