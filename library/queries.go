package library

import "sort"

// BookDays is a book and the total days it was borrowed.
type BookDays struct {
	Name string
	Days int
}

// BookRatio is a book and the share of its available copy-days it was borrowed.
type BookRatio struct {
	Name    string
	Percent float64
}

// StudentFine is a student's total unpaid fine.
type StudentFine struct {
	Student string
	Amount  int
}

// Popular lists books by total days borrowed, most first (Python mode 2).
func (l *Library) Popular() []BookDays {
	out := make([]BookDays, 0, len(l.Books))
	for _, b := range l.Books {
		out = append(out, BookDays{b.Name, l.daysBorrowed(b.Name)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Days > out[j].Days })
	return out
}

func (l *Library) daysBorrowed(name string) int {
	days := 0
	for _, ln := range l.BookLoans(name) {
		days += ln.Returned - ln.Start
	}
	return days
}

// UsageRatios lists books by days borrowed ÷ copy-days available × 100,
// highest first (Python modes 3 and 4).
func (l *Library) UsageRatios() []BookRatio {
	out := make([]BookRatio, 0, len(l.Books))
	for _, b := range l.Books {
		copyDays := 0
		for i, c := range b.Copies {
			next := l.LastDay
			if i+1 < len(b.Copies) {
				next = b.Copies[i+1].Day
			}
			copyDays += (next - c.Day) * c.Copies
		}
		percent := 0.0
		if copyDays != 0 {
			percent = float64(l.daysBorrowed(b.Name)) / float64(copyDays) * 100
		}
		out = append(out, BookRatio{b.Name, percent})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Percent > out[j].Percent })
	return out
}

// FineOn is the loan's unpaid fine on the given day: the latest fine change
// on or before that day, or 0 before the first one.
func (l *Library) FineOn(loan Loan, day int) int {
	fine := 0
	for _, f := range loan.Fines {
		if f.Day > day {
			break
		}
		fine = f.Amount
	}
	return fine
}

// PendingFines lists students with an unpaid fine on the given day, largest
// first (Python mode 5). Ties keep the order Python lists them in: a student
// enters the list at their first loan with a fine on that day.
func (l *Library) PendingFines(day int) []StudentFine {
	var out []StudentFine
	index := map[string]int{}
	for _, ln := range l.Loans {
		fine := l.FineOn(ln, day)
		if i, ok := index[ln.Student]; ok {
			out[i].Amount += fine
		} else if fine > 0 {
			index[ln.Student] = len(out)
			out = append(out, StudentFine{ln.Student, fine})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Amount > out[j].Amount })
	return out
}
