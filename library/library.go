package library

import (
	"bufio"
	"fmt"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}

	l.Books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	l.Books[id] = book

	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	l.Books[id] = book

	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book

	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	return available
}

func Run(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		if !scanner.Scan() {
			return
		}

		switch scanner.Text() {
		case "1":
			var book Book

			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			book.ID = scanner.Text()

			fmt.Print("Title: ")
			if !scanner.Scan() {
				return
			}
			book.Title = scanner.Text()

			fmt.Print("Author: ")
			if !scanner.Scan() {
				return
			}
			book.Author = scanner.Text()

			if err := lib.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added!")
			}

		case "2":
			fmt.Print("Book ID: ")
			if !scanner.Scan() {
				return
			}

			if err := lib.BorrowBook(scanner.Text()); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed!")
			}

		case "3":
			fmt.Print("Book ID: ")
			if !scanner.Scan() {
				return
			}

			if err := lib.ReturnBook(scanner.Text()); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned!")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			}

			for _, book := range books {
				fmt.Printf("%s | %s | %s\n",
					book.ID, book.Title, book.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice!")
		}
	}
}
