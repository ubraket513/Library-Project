package library

import (
	"math"
	"strings"
	"testing"
	"time"
)

// A loan of a book made before an "A" line adds that book does not count
// toward the book (Python only records it when the book exists at borrow time).
func TestLoanBeforeBookAddedNotCounted(t *testing.T) {
	lib, err := Load(strings.NewReader("Alpha#1#FALSE\n"),
		strings.NewReader("B#14#Dee#Zeta#11\nA#16#Zeta\n24\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := lib.BookLoans("Zeta"); len(got) != 0 {
		t.Errorf("BookLoans(Zeta) = %v, want none", got)
	}
	for _, r := range lib.UsageRatios() {
		if r.Name == "Zeta" && r.Percent != 0 {
			t.Errorf("Zeta ratio = %v, want 0", r.Percent)
		}
	}
	if d := lib.CanBorrow("Eve", "Zeta", 17, 2); !d.Allowed {
		t.Errorf("CanBorrow = %q, want allowed", d.Message())
	}
}

func TestLoadEmptyBookList(t *testing.T) {
	_, err := Load(strings.NewReader(""), strings.NewReader("200\n"))
	if err == nil || !strings.Contains(err.Error(), "no books") {
		t.Errorf("err = %v, want it to mention \"no books\"", err)
	}
}

func TestCanBorrowHugeDaysIsQuick(t *testing.T) {
	lib := loadBundled(t)
	begin := time.Now()
	d := lib.CanBorrow("Zed", "Intro to c", 250, 1_000_000_000)
	if time.Since(begin) > time.Second {
		t.Errorf("took %v", time.Since(begin))
	}
	if d.Message() != "You cannot borrow: this book can be borrowed for at most 7 days" {
		t.Errorf("got %q", d.Message())
	}
}

func TestCanBorrowMaxIntDays(t *testing.T) {
	lib := loadBundled(t)
	d := lib.CanBorrow("Zed", "Intro to c", 250, math.MaxInt)
	if d.Message() != "You cannot borrow: this book can be borrowed for at most 7 days" {
		t.Errorf("got %q", d.Message())
	}
}
