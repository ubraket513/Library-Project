// Package library reads the book list and activity log and answers questions
// about them. It is a port of the Python program in the repository root
// (init.py and mode1.py–mode5.py) and must give the same answers.
package library

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Fine per late day for restricted and unrestricted books.
const (
	restrictedFineRate   = 5
	unrestrictedFineRate = 1
)

// CopyChange records that from Day on, the library owns Copies copies.
type CopyChange struct{ Day, Copies int }

// FineChange records that from Day on, a loan's unpaid fine is Amount.
type FineChange struct{ Day, Amount int }

// Book is one title in the library.
type Book struct {
	Name       string
	Restricted bool
	Copies     []CopyChange // chronological; the first entry is {1, n} from the book list
}

// Loan is one borrow of a book by a student.
type Loan struct {
	Student, Book string
	Start, Due    int          // Due = Start + days borrowed
	Returned      int          // after Load always set (the last log day if never returned)
	Fines         []FineChange // starts as [{1, 0}]
	Counted       bool         // the book existed when it was borrowed, so the loan counts toward it
}

// Library holds everything read from the two files.
type Library struct {
	Books   []Book // book list order, then books added by "A" lines in log order
	Loans   []Loan // log order
	LastDay int    // the end-of-log day
}

// Load reads a book list ("name#copies#TRUE|FALSE" per line) and an activity log.
func Load(books, log io.Reader) (*Library, error) {
	lib := &Library{}
	if err := eachLine(books, func(n int, f []string) error {
		return lib.addListedBook(f)
	}); err != nil {
		return nil, fmt.Errorf("booklist.txt: %w", err)
	}
	if err := eachLine(log, func(n int, f []string) error {
		return lib.apply(f)
	}); err != nil {
		return nil, fmt.Errorf("librarylog.txt: %w", err)
	}
	if len(lib.Books) == 0 {
		return nil, fmt.Errorf("booklist.txt: no books")
	}
	if lib.LastDay == 0 {
		return nil, fmt.Errorf("librarylog.txt: no end-of-log day (a line with just a number)")
	}
	// Books not returned by the end of the log count as returned that day.
	for i := range lib.Loans {
		if lib.Loans[i].Returned == 0 {
			lib.returnLoan(i, lib.LastDay)
		}
	}
	return lib, nil
}

// eachLine calls f with the trimmed '#'-separated fields of every non-blank line.
func eachLine(r io.Reader, f func(n int, fields []string) error) error {
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		fields := strings.Split(line, "#")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		if err := f(n, fields); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
	}
	return sc.Err()
}

func numbers(fields ...string) ([]int, error) {
	out := make([]int, len(fields))
	for i, s := range fields {
		v, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("%q is not a whole number", s)
		}
		out[i] = v
	}
	return out, nil
}

func (l *Library) addListedBook(f []string) error {
	if len(f) != 3 {
		return fmt.Errorf("expected name#copies#TRUE|FALSE")
	}
	n, err := numbers(f[1])
	if err != nil {
		return err
	}
	var restricted bool
	switch f[2] {
	case "TRUE":
		restricted = true
	case "FALSE":
	default:
		return fmt.Errorf("restriction must be TRUE or FALSE, not %q", f[2])
	}
	l.Books = append(l.Books, Book{Name: f[0], Restricted: restricted, Copies: []CopyChange{{1, n[0]}}})
	return nil
}

// apply processes one log line.
func (l *Library) apply(f []string) error {
	if len(f) == 1 {
		n, err := numbers(f[0])
		if err != nil {
			return err
		}
		l.LastDay = n[0]
		return nil
	}
	wantFields := map[string]int{"B": 5, "R": 4, "A": 3, "P": 4}
	want, ok := wantFields[f[0]]
	if !ok {
		return fmt.Errorf("unknown record type %q", f[0])
	}
	if len(f) != want {
		return fmt.Errorf("%s record needs %d fields, has %d", f[0], want, len(f))
	}
	switch f[0] {
	case "B": // B#day#student#book#days
		n, err := numbers(f[1], f[4])
		if err != nil {
			return err
		}
		_, exists := l.Book(f[3])
		l.Loans = append(l.Loans, Loan{
			Student: f[2], Book: f[3], Start: n[0], Due: n[0] + n[1],
			Fines: []FineChange{{1, 0}}, Counted: exists,
		})
	case "R": // R#day#student#book
		n, err := numbers(f[1])
		if err != nil {
			return err
		}
		// The student's most recent unreturned borrow of the book; ignore if none.
		for i := len(l.Loans) - 1; i >= 0; i-- {
			ln := l.Loans[i]
			if ln.Student == f[2] && ln.Book == f[3] && ln.Returned == 0 {
				l.returnLoan(i, n[0])
				break
			}
		}
	case "A": // A#day#book
		n, err := numbers(f[1])
		if err != nil {
			return err
		}
		l.addCopy(f[2], n[0])
	case "P": // P#day#student#amount
		n, err := numbers(f[1], f[3])
		if err != nil {
			return err
		}
		l.pay(f[2], n[0], n[1])
	}
	return nil
}

func (l *Library) returnLoan(i, day int) {
	ln := &l.Loans[i]
	ln.Returned = day
	rate := 0
	if b, ok := l.Book(ln.Book); ok {
		rate = unrestrictedFineRate
		if b.Restricted {
			rate = restrictedFineRate
		}
	}
	ln.Fines = append(ln.Fines, FineChange{day, max(0, rate*(day-ln.Due))})
}

func (l *Library) addCopy(name string, day int) {
	for i := range l.Books {
		if l.Books[i].Name == name {
			b := &l.Books[i]
			b.Copies = append(b.Copies, CopyChange{day, b.Copies[len(b.Copies)-1].Copies + 1})
			return
		}
	}
	l.Books = append(l.Books, Book{Name: name, Copies: []CopyChange{{day, 1}}})
}

// pay pays off the student's fines in loan order; money left over is ignored.
func (l *Library) pay(student string, day, amount int) {
	for i := range l.Loans {
		if amount <= 0 {
			return
		}
		ln := &l.Loans[i]
		owed := ln.Fines[len(ln.Fines)-1].Amount
		if ln.Student != student || owed == 0 {
			continue
		}
		if amount >= owed {
			amount -= owed
			ln.Fines = append(ln.Fines, FineChange{day, 0})
		} else {
			ln.Fines = append(ln.Fines, FineChange{day, owed - amount})
			amount = 0
		}
	}
}

// Book returns the book with the given name.
func (l *Library) Book(name string) (Book, bool) {
	for _, b := range l.Books {
		if b.Name == name {
			return b, true
		}
	}
	return Book{}, false
}

// BookLoans returns the loans of a book that count toward it (the book
// existed when it was borrowed), in log order.
func (l *Library) BookLoans(name string) []Loan {
	var out []Loan
	for _, ln := range l.Loans {
		if ln.Book == name && ln.Counted {
			out = append(out, ln)
		}
	}
	return out
}
