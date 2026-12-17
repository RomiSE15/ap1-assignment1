package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Item is anything the library can lend.
type Item interface {
	ID() string
	Title() string
	LoanDays() int
}

type Book struct {
	id, title, author string
	pages             int
}

type Magazine struct {
	id, title string
	issue     int
}

type DVD struct {
	id, title string
	minutes   int
}

func (b Book) ID() string     { return b.id }
func (b Book) Title() string  { return b.title }
func (b Book) LoanDays() int  { return 21 }
func (b Book) String() string { return fmt.Sprintf("Book %s %q", b.id, b.title) }

func (m Magazine) ID() string     { return m.id }
func (m Magazine) Title() string  { return m.title }
func (m Magazine) LoanDays() int  { return 7 }
func (m Magazine) String() string { return fmt.Sprintf("Magazine %s %q", m.id, m.title) }

func (d DVD) ID() string     { return d.id }
func (d DVD) Title() string  { return d.title }
func (d DVD) LoanDays() int  { return 3 }
func (d DVD) String() string { return fmt.Sprintf("DVD %s %q", d.id, d.title) }

// ByTitle sorts items by title, ignoring case.
type ByTitle []Item

func (a ByTitle) Len() int      { return len(a) }
func (a ByTitle) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a ByTitle) Less(i, j int) bool {
	return strings.ToLower(a[i].Title()) < strings.ToLower(a[j].Title())
}

// DueDate returns the date when the item must be returned.
func DueDate(it Item, borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, it.LoanDays())
}

// Describe returns the type-specific detail of the item.
func Describe(it Item) string {
	switch v := it.(type) {
	case Book:
		return fmt.Sprintf("by %s, %d pages", v.author, v.pages)
	case Magazine:
		return fmt.Sprintf("issue %d", v.issue)
	case DVD:
		return fmt.Sprintf("%d min", v.minutes)
	default:
		return "unknown item"
	}
}

func main() {
	items := []Item{
		Book{"B-1", "The Gopher's Handbook", "A. Gopher", 352},
		Book{"B-2", "web Apps with Gin", "D. Coder", 280},
		Magazine{"M-7", "Go Monthly", 42},
		Magazine{"M-3", "Algorithms Today", 7},
		DVD{"D-1", "Gophers in Space", 95},
	}
	sort.Sort(ByTitle(items))

	borrowed := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	for _, it := range items {
		due := DueDate(it, borrowed).Format("02 Jan 2006")
		fmt.Printf("%-5s%-23s%-25sdue %s\n", it.ID(), it.Title(), Describe(it), due)
	}

	for _, i := range []int{0, 2} {
		if s, ok := items[i].(fmt.Stringer); ok {
			fmt.Println(s)
		}
	}
}
