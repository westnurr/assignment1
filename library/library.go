package library

import (
	"bufio"
	"fmt"
	"sort"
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
		return fmt.Errorf("Book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("Book  %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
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
	var available []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	sort.Slice(available, func(i, j int) bool {
		return available[i].ID < available[j].ID
	})
	return available
}
func RunMenu(input *bufio.Scanner) {
	lib := NewLibrary()
	for {
		fmt.Println("\n===Library===")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		fmt.Print("> ")
		if !input.Scan() {
			return
		}
		switch input.Text() {
		case "1":
			fmt.Print("ID: ")
			if !input.Scan() {
				return
			}
			id := strings.TrimSpace(input.Text())
			fmt.Print("Title: ")
			if !input.Scan() {
				return
			}
			title := strings.TrimSpace(input.Text())
			fmt.Print("Author: ")
			if !input.Scan() {
				return
			}
			author := strings.TrimSpace(input.Text())
			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error", err)
			} else {
				fmt.Println("Book added")
			}
		case "2":
			fmt.Print("Book ID: ")
			if !input.Scan() {
				return
			}
			if err := lib.ReturnBook(strings.TrimSpace(input.Text())); err != nil {
				fmt.Println("Error", err)
			} else {
				fmt.Println("Book returned")
			}
		case "3":
			fmt.Print("Book ID: ")
			if !input.Scan() {
				return
			}
			if err := lib.ReturnBook(strings.TrimSpace(input.Text())); err != nil {
				fmt.Println("Error", err)
			} else {
				fmt.Println("Book returned")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books")
			}
			for _, book := range books {
				fmt.Printf("%s: %s by %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Choose 0,1,2,3 or 4")
		}
	}
}
