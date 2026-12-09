# Library

A full-screen terminal app that answers questions about a small library's
books and loans, written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea)
and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

It reads a book list and an activity log (borrows, returns, new copies and fine
payments) and shows:

- **Can I borrow?** Checks a student, book, start day and number of days against
  pending fines, the 3-book limit, the 7/28-day loan limits and free copies, and
  lists every reason when the answer is no.
- **Popular books.** Books by total days borrowed.
- **Usage ratio.** Books by days borrowed ÷ days available; the top book is starred.
- **Pending fines.** Unpaid fines on any day (the end of the log by default).

## Run

Requires Go 1.27 or later.

```bash
go run .                       # bundled sample data
go build -o bin/library .      # or build a single binary
./bin/library --data path/to/folder   # read booklist.txt and librarylog.txt from a folder
```

## Keys

| Key | Action |
|---|---|
| `↑`/`↓` or `k`/`j` | Move in the menu; the right panel follows |
| `enter` | Open the form on the right, or check it |
| `tab` / `shift+tab` | Next / previous field |
| `←`/`→` | Change the book (on the Book field) |
| `esc` | Back to the menu |
| `q` | Quit (from the menu) |
| `ctrl+c` | Quit from anywhere |

## Data format

`booklist.txt` has one book per line: `name#copies#TRUE|FALSE` (TRUE = restricted).

`librarylog.txt` has one event per line, and ends with a line holding just the last day:

| Line | Meaning |
|---|---|
| `B#day#student#book#days` | Borrow for a number of days |
| `R#day#student#book` | Return |
| `A#day#book` | Add a copy (or a new, unrestricted book) |
| `P#day#student#amount` | Pay fines |

Late returns are fined 5 per day for restricted books and 1 per day otherwise.

## Layout

```
main.go      entry point, bundled data, --data flag
library/     reading the files and answering the questions (no UI code)
ui/          the Bubble Tea app: menu, screens, styles
data/        the bundled sample data
```

## Tests

```bash
go test ./...
```

`library/testdata/expected.json` holds answers recorded from the original
Python version of this program; the tests check the Go code gives the same ones.

## Credits

Started as the Penn State CS 131 (Fall 2021) final project by Dohyoung Ko,
Kunjoong (Charlie) Kim, Jonghyun Choi and Yoojun Kim, originally written in Python.
