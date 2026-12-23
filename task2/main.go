package main

import (
	"fmt"
)

type Book struct {
	ID        int
	Title     string
	Year      int
	Available bool
}

func Filter(books []Book, keep func(Book) bool) []Book {
	result := []Book{}
	for _, book := range books {
		if keep(book) {
			result = append(result, book)
		}
	}
	return result
}

func Paginate(books []Book, page, size int) ([]Book, int, error) {
	if page < 1 || size < 1 {
		return nil, 1, fmt.Errorf("page and size must be positive, got page=%d size=%d", page, size)
	}

	totalPages := (len(books) + size - 1) / size
	if totalPages == 0 {
		totalPages = 1
	}

	if page > totalPages {
		return nil, totalPages, fmt.Errorf("page %d out of range 1-%d", page, totalPages)
	}

	lo := (page - 1) * size
	hi := lo + size

	if hi > len(books) {
		hi = len(books)
	}

	return books[lo:hi:hi], totalPages, nil
}

func RemoveByID(books []Book, id int) ([]Book, bool) {
	result := make([]Book, 0, len(books))
	found := false

	for _, book := range books {
		if book.ID == id && !found {
			found = true
			continue
		}
		result = append(result, book)
	}

	return result, found
}

func InsertAt(books []Book, i int, b Book) ([]Book, error) {
	if i < 0 || i > len(books) {
		return nil, fmt.Errorf("index %d out of range 0-%d", i, len(books))
	}

	result := make([]Book, 0, len(books)+1)
	result = append(result, books[:i]...)
	result = append(result, b)
	result = append(result, books[i:]...)

	return result, nil
}

func main() {
	books := []Book{
		{1, "The Gopher's Handbook", 2026, true},
		{2, "Concurrency in Practice", 2019, false},
		{3, "Web Apps with Gin", 2024, true},
		{4, "Databases for Gophers", 2021, true},
		{5, "Testing in Go", 2018, true},
		{6, "Clean Go Code", 2023, false},
		{7, "Go Patterns", 2025, true},
	}

	filtered := Filter(books, func(b Book) bool {
		return b.Available && b.Year >= 2020
	})

	ids := func(books []Book) []int {
		result := []int{}
		for _, b := range books {
			result = append(result, b.ID)
		}
		return result
	}

	fmt.Println("available since 2020:", ids(filtered))

	for page := 1; page <= 3; page++ {
		result, total, _ := Paginate(books, page, 3)
		fmt.Printf("page %d/%d: %v\n", page, total, ids(result))
	}

	_, _, err := Paginate(books, 4, 3)
	fmt.Println("error:", err)

	_, _, err = Paginate(books, 1, 0)
	fmt.Println("error:", err)

	page, _, _ := Paginate(books, 1, 3)
	page = append(page, Book{99, "New Book", 2026, true})
	fmt.Printf("after append to page 1, books[3].ID = %d | page: %v\n", books[3].ID, ids(page))

	removed, found := RemoveByID(books, 4)
	fmt.Println("remove 4:", ids(removed), found, "| original:", ids(books))

	_, found = RemoveByID(books, 42)
	fmt.Println("remove 42 found:", found)

	inserted, _ := InsertAt(books, 0, Book{8, "Inserted Book", 2026, true})
	fmt.Println("insert at 0:", ids(inserted))

	_, err = InsertAt(books, 9, Book{8, "Inserted Book", 2026, true})
	fmt.Println("error:", err)
}
