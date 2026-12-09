package main

import (
	"strings"
	"testing"
)

func TestLoadEmbedded(t *testing.T) {
	lib, err := loadLibrary("")
	if err != nil {
		t.Fatal(err)
	}
	if lib.LastDay != 200 || len(lib.Books) != 10 {
		t.Errorf("LastDay=%d books=%d, want 200 and 10", lib.LastDay, len(lib.Books))
	}
}

func TestLoadFromDir(t *testing.T) {
	lib, err := loadLibrary("data") // read from disk instead of the embedded copy
	if err != nil {
		t.Fatal(err)
	}
	if lib.LastDay != 200 {
		t.Errorf("LastDay=%d, want 200", lib.LastDay)
	}
}

func TestLoadMissingDir(t *testing.T) {
	_, err := loadLibrary(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "booklist.txt") {
		t.Errorf("err = %v, want it to mention booklist.txt", err)
	}
}
