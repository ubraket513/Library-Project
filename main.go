// Command library is a terminal app that answers questions about a library's
// book list and activity log.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"

	tea "charm.land/bubbletea/v2"

	"library-tui/library"
	"library-tui/ui"
)

//go:embed data/booklist.txt data/librarylog.txt
var bundled embed.FS

// loadLibrary reads booklist.txt and librarylog.txt from dir, or the bundled
// sample when dir is empty.
func loadLibrary(dir string) (*library.Library, error) {
	var files fs.FS
	if dir == "" {
		sub, err := fs.Sub(bundled, "data")
		if err != nil {
			return nil, err
		}
		files = sub
	} else {
		files = os.DirFS(dir)
	}
	books, err := files.Open("booklist.txt")
	if err != nil {
		return nil, fmt.Errorf("cannot open booklist.txt: %w", err)
	}
	defer books.Close()
	log, err := files.Open("librarylog.txt")
	if err != nil {
		return nil, fmt.Errorf("cannot open librarylog.txt: %w", err)
	}
	defer log.Close()
	return library.Load(books, log)
}

func main() {
	dir := flag.String("data", "", "folder with booklist.txt and librarylog.txt (default: bundled sample)")
	flag.Parse()

	lib, err := loadLibrary(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "library:", err)
		os.Exit(1)
	}
	if _, err := tea.NewProgram(ui.New(lib)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "library:", err)
		os.Exit(1)
	}
}
