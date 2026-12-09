package library

import (
	"reflect"
	"testing"
)

func TestCanBorrowMatchesPython(t *testing.T) {
	lib, exp := loadBundled(t), loadExpected(t)
	if len(exp.Borrow) == 0 {
		t.Fatal("no borrow cases in expected.json")
	}
	for _, c := range exp.Borrow {
		d := lib.CanBorrow(c.Student, c.Book, c.Start, c.Days)
		if d.Allowed != c.Allowed || d.Message() != c.Message {
			t.Errorf("%s %q day %d for %d: got %v %q, want %v %q",
				c.Student, c.Book, c.Start, c.Days, d.Allowed, d.Message(), c.Allowed, c.Message)
		}
	}
}

func TestCanBorrowIsRepeatable(t *testing.T) {
	lib := loadBundled(t)
	first := lib.CanBorrow("Yonke", "Intro to python", 3, 2)
	second := lib.CanBorrow("Yonke", "Intro to python", 3, 2)
	if !reflect.DeepEqual(first, second) {
		t.Errorf("second check %+v differs from first %+v", second, first)
	}
}
