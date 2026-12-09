package library

import (
	"fmt"
	"strings"
)

// Borrowing rules (Python mode 1).
const (
	MaxBooks          = 3  // books a student may hold at the same time
	RestrictedLimit   = 7  // longest loan of a restricted book, in days
	UnrestrictedLimit = 28 // longest loan of an unrestricted book, in days
)

// Decision is the answer to "can this student borrow this book?".
type Decision struct {
	Allowed bool
	Reasons []string // empty when Allowed
}

// Message is the one-line answer, worded as in the Python program.
func (d Decision) Message() string {
	if d.Allowed {
		return "You can borrow"
	}
	return "You cannot borrow: " + strings.Join(d.Reasons, "; ")
}

func rejected(reason string) Decision {
	return Decision{Reasons: []string{reason}}
}

// CanBorrow checks whether the student can borrow the book from day start for
// the given number of days (0 checks the start day only).
func (l *Library) CanBorrow(student, book string, start, days int) Decision {
	b, ok := l.Book(book)
	if !ok {
		return rejected(fmt.Sprintf("the library does not have '%s'", book))
	}
	if start < 1 || days < 0 {
		return rejected("the starting date must be 1 or later and the number of days 0 or more")
	}

	// Requested days are start … start+days-1, or just start when days is 0.
	// After the last day anything changes, every day looks the same, so the
	// check stops one day past it: a huge number of days stays quick.
	span := max(1, l.lastChange()+2-start) // days from start to one past the last change
	last := start + min(max(days, 1), span) - 1
	requested := make([]int, 0, last-start+1)
	for d := start; d <= last; d++ {
		requested = append(requested, d)
	}

	var reasons []string
	if l.hasPendingFine(student, start) {
		reasons = append(reasons, "the student has a pending fine")
	}
	if !l.holdsFewerThanMax(student, requested) {
		reasons = append(reasons, fmt.Sprintf("the student already holds %d books", MaxBooks))
	}
	limit := UnrestrictedLimit
	if b.Restricted {
		limit = RestrictedLimit
	}
	if days > limit {
		reasons = append(reasons, fmt.Sprintf("this book can be borrowed for at most %d days", limit))
	}
	if !l.copyFree(b, requested) {
		reasons = append(reasons, "no copy is available for the requested days")
	}
	return Decision{Allowed: len(reasons) == 0, Reasons: reasons}
}

// lastChange is the last day on which a copy count, a loan or the log changes.
func (l *Library) lastChange() int {
	last := l.LastDay
	for _, b := range l.Books {
		last = max(last, b.Copies[len(b.Copies)-1].Day)
	}
	for _, ln := range l.Loans {
		last = max(last, ln.Returned)
	}
	return last
}

// isOut reports whether a loan keeps its copy out of the library on day d.
// A copy borrowed on day Start is back on day Returned.
func isOut(ln Loan, d int) bool {
	return ln.Start <= d && d < ln.Returned
}

func (l *Library) hasPendingFine(student string, day int) bool {
	for _, f := range l.PendingFines(day) {
		if f.Student == student {
			return f.Amount > 0
		}
	}
	return false
}

func (l *Library) holdsFewerThanMax(student string, days []int) bool {
	for _, d := range days {
		holding := 0
		for _, ln := range l.Loans {
			if ln.Student == student && isOut(ln, d) {
				holding++
			}
		}
		if holding >= MaxBooks {
			return false
		}
	}
	return true
}

// copiesOn is the number of copies the library owns on day d.
func copiesOn(b Book, d int) int {
	copies := 0
	for _, c := range b.Copies {
		if c.Day > d {
			break
		}
		copies = c.Copies
	}
	return copies
}

func (l *Library) copyFree(b Book, days []int) bool {
	loans := l.BookLoans(b.Name)
	for _, d := range days {
		out := 0
		for _, ln := range loans {
			if isOut(ln, d) {
				out++
			}
		}
		if copiesOn(b, d)-out <= 0 {
			return false
		}
	}
	return true
}
