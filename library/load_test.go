package library

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func pairs[T any](items []T, f func(T) []int) [][]int {
	out := [][]int{}
	for _, it := range items {
		out = append(out, f(it))
	}
	return out
}

func sortPairs(p [][]int) [][]int {
	s := slices.Clone(p)
	slices.SortFunc(s, func(a, b []int) int { return slices.Compare(a, b) })
	return s
}

func TestLoadMatchesPython(t *testing.T) {
	lib, exp := loadBundled(t), loadExpected(t)

	if lib.LastDay != exp.LastDay {
		t.Errorf("LastDay = %d, want %d", lib.LastDay, exp.LastDay)
	}
	if len(lib.Books) != len(exp.Books) {
		t.Fatalf("%d books, want %d", len(lib.Books), len(exp.Books))
	}
	for i, want := range exp.Books {
		got := lib.Books[i]
		if got.Name != want.Name || got.Restricted != want.Restricted {
			t.Errorf("book %d = %q restricted=%v, want %q restricted=%v",
				i, got.Name, got.Restricted, want.Name, want.Restricted)
		}
		copies := pairs(got.Copies, func(c CopyChange) []int { return []int{c.Day, c.Copies} })
		if !reflect.DeepEqual(copies, want.Copies) {
			t.Errorf("%s copies = %v, want %v", want.Name, copies, want.Copies)
		}
		// Python swaps positions of identical [start, due] intervals on return,
		// so compare the intervals as sorted lists.
		loans := pairs(lib.BookLoans(want.Name), func(l Loan) []int { return []int{l.Start, l.Returned} })
		if !reflect.DeepEqual(sortPairs(loans), sortPairs(want.Loans)) {
			t.Errorf("%s loans = %v, want %v", want.Name, loans, want.Loans)
		}
	}

	if len(lib.Loans) != len(exp.Loans) {
		t.Fatalf("%d loans, want %d", len(lib.Loans), len(exp.Loans))
	}
	for i, want := range exp.Loans {
		got := lib.Loans[i]
		fines := pairs(got.Fines, func(f FineChange) []int { return []int{f.Day, f.Amount} })
		if got.Student != want.Student || got.Book != want.Book || got.Start != want.Start ||
			got.Due != want.Due || got.Returned != want.Returned || !reflect.DeepEqual(fines, want.Fines) {
			t.Errorf("loan %d = %+v (fines %v), want %+v", i, got, fines, want)
		}
	}
}

func TestLoadAddsUnlistedBook(t *testing.T) {
	lib := loadBundled(t)
	b, ok := lib.Book("Cooking 101")
	if !ok {
		t.Fatal("Cooking 101 not found")
	}
	if b.Restricted {
		t.Error("Cooking 101 should be unrestricted")
	}
	if !reflect.DeepEqual(b.Copies, []CopyChange{{30, 1}}) {
		t.Errorf("Cooking 101 copies = %v, want [{30 1}]", b.Copies)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := []struct {
		name, books, log, want string
	}{
		{"bad day", "Intro to c#3#TRUE\n", "B#x#Adam#Intro to c#3\n200\n", "line 1"},
		{"no end-of-log day", "Intro to c#3#TRUE\n", "B#1#Adam#Intro to c#3\n", "end-of-log"},
		{"bad restriction", "Book#2#MAYBE\n", "200\n", "line 1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Load(strings.NewReader(c.books), strings.NewReader(c.log))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want it to mention %q", err, c.want)
			}
		})
	}
}
