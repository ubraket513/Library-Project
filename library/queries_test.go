package library

import (
	"math"
	"strconv"
	"testing"
)

func TestPopularMatchesPython(t *testing.T) {
	lib, exp := loadBundled(t), loadExpected(t)
	got := lib.Popular()
	if len(got) != len(exp.Popular) {
		t.Fatalf("%d rows, want %d", len(got), len(exp.Popular))
	}
	for i, want := range exp.Popular {
		if got[i].Name != want.Name || got[i].Days != want.Days {
			t.Errorf("row %d = %+v, want %+v", i, got[i], want)
		}
	}
	if got[0].Name != "Intro to c" || got[0].Days != 399 {
		t.Errorf("top = %+v, want Intro to c 399", got[0])
	}
}

func TestUsageRatiosMatchPython(t *testing.T) {
	lib, exp := loadBundled(t), loadExpected(t)
	got := lib.UsageRatios()
	if len(got) != len(exp.Ratios) {
		t.Fatalf("%d rows, want %d", len(got), len(exp.Ratios))
	}
	for i, want := range exp.Ratios {
		if got[i].Name != want.Name || math.Abs(got[i].Percent-want.Percent) > 1e-9 {
			t.Errorf("row %d = %+v, want %+v", i, got[i], want)
		}
	}
	if got[0].Name != "Lord of chaos" || math.Abs(got[0].Percent-81.16) > 0.01 {
		t.Errorf("top = %+v, want Lord of chaos ≈ 81.16", got[0])
	}
}

func TestPendingFinesMatchPython(t *testing.T) {
	lib, exp := loadBundled(t), loadExpected(t)
	for key, want := range exp.Fines {
		day, _ := strconv.Atoi(key)
		got := lib.PendingFines(day)
		if len(got) != len(want) {
			t.Errorf("day %d: %v, want %v", day, got, want)
			continue
		}
		for i := range want {
			if got[i].Student != want[i].Student || got[i].Amount != want[i].Amount {
				t.Errorf("day %d: %v, want %v", day, got, want)
				break
			}
		}
	}
}

func TestPendingFinesBeforeLog(t *testing.T) {
	lib := loadBundled(t)
	for _, day := range []int{0, -5} {
		if got := lib.PendingFines(day); len(got) != 0 {
			t.Errorf("day %d: %v, want none", day, got)
		}
	}
}
