package library

import (
	"encoding/json"
	"os"
	"testing"
)

// expected mirrors testdata/expected.json: answers recorded from the original
// Python version of this program.
type expected struct {
	LastDay int `json:"last_day"`
	Books   []struct {
		Name       string  `json:"name"`
		Restricted bool    `json:"restricted"`
		Copies     [][]int `json:"copies"`
		Loans      [][]int `json:"loans"`
	} `json:"books"`
	Loans []struct {
		Student  string  `json:"student"`
		Book     string  `json:"book"`
		Start    int     `json:"start"`
		Due      int     `json:"due"`
		Returned int     `json:"returned"`
		Fines    [][]int `json:"fines"`
	} `json:"loans"`
	Popular []struct {
		Name string `json:"name"`
		Days int    `json:"days"`
	} `json:"popular"`
	Ratios []struct {
		Name    string  `json:"name"`
		Percent float64 `json:"percent"`
	} `json:"ratios"`
	Fines map[string][]struct {
		Student string `json:"student"`
		Amount  int    `json:"amount"`
	} `json:"fines"`
	Borrow []struct {
		Student string `json:"student"`
		Book    string `json:"book"`
		Start   int    `json:"start"`
		Days    int    `json:"days"`
		Allowed bool   `json:"allowed"`
		Message string `json:"message"`
	} `json:"borrow"`
}

func loadExpected(t *testing.T) expected {
	t.Helper()
	raw, err := os.ReadFile("testdata/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	var exp expected
	if err := json.Unmarshal(raw, &exp); err != nil {
		t.Fatal(err)
	}
	return exp
}

func loadBundled(t *testing.T) *Library {
	t.Helper()
	books, err := os.Open("../data/booklist.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer books.Close()
	log, err := os.Open("../data/librarylog.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	lib, err := Load(books, log)
	if err != nil {
		t.Fatal(err)
	}
	return lib
}
