package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

type ValidationError struct {
	Field   string
	Problem string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Problem)
}

var ErrUnavailable = errors.New("book is not available")

type Book struct {
	ID        int
	Title     string
	Available bool
}

var catalog = []Book{
	{ID: 1, Title: "The Go Programming Language", Available: true},
	{ID: 2, Title: "Learning Go", Available: false},
}

func FindBook(id int) (Book, error) {
	for _, b := range catalog {
		if b.ID == id {
			return b, nil
		}
	}
	return Book{}, &NotFoundError{ID: id}
}

func BorrowBook(id int, member string) error {
	if strings.TrimSpace(member) == "" {
		return &ValidationError{Field: "member", Problem: "must not be empty"}
	}
	book, err := FindBook(id)
	if err != nil {
		return fmt.Errorf("borrow book %d: %w", id, err)
	}
	if !book.Available {
		return fmt.Errorf("borrow book %d: %w", id, ErrUnavailable)
	}
	return nil
}

func Status(err error) (int, string) {
	var notFound *NotFoundError
	var invalid *ValidationError

	code := http.StatusInternalServerError
	switch {
	case err == nil:
		code = http.StatusOK
	case errors.As(err, &notFound):
		code = http.StatusNotFound
	case errors.As(err, &invalid):
		code = http.StatusBadRequest
	case errors.Is(err, ErrUnavailable):
		code = http.StatusConflict
	}
	return code, http.StatusText(code)
}

/*
 Explanation
 checkWrong returns a typed nil pointer. An interface value is nil only when
 both its type and its value are nil. Here the type is *NotFoundError, so
 checkWrong(true) == nil is false. */

func checkWrong(ok bool) error {
	var e *NotFoundError
	if !ok {
		e = &NotFoundError{ID: 0}
	}
	return e
}

func checkRight(ok bool) error {
	if !ok {
		return &NotFoundError{ID: 0}
	}
	return nil
}

func report(label string, err error) {
	code, text := Status(err)
	if err == nil {
		fmt.Printf("%s: %d %s\n", label, code, text)
		return
	}
	fmt.Printf("%s: %d %s: %v\n", label, code, text, err)
}

func main() {
	report(`borrow(1, "Aruzhan")`, BorrowBook(1, "Aruzhan"))
	report(`borrow(2, "Dias")`, BorrowBook(2, "Dias"))
	report(`borrow(42, "Dias")`, BorrowBook(42, "Dias"))
	report(`borrow(2, " ")`, BorrowBook(2, " "))

	code, text := Status(errors.New("disk failure"))
	fmt.Printf("unknown error: %d %s\n", code, text)

	fmt.Println("checkWrong(true) == nil:", checkWrong(true) == nil)
	fmt.Println("checkRight(true) == nil:", checkRight(true) == nil)
}
