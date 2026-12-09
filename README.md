# Library
This is a terminal app that answers questions about a small library's
books and loans. It reads a book list and an activity log (borrows, returns, new copies and fine
payments) and shows:

- **Can I borrow?** Checks a student, book, start day and number of days against
  pending fines, the 3-book limit, the 7/28-day loan limits and free copies, and
  lists every reason when the answer is no.
- **Popular books.** Books by total days borrowed.
- **Usage ratio.** Books by days borrowed ÷ days available; the top book is starred.
- **Pending fines.** Unpaid fines on any day (the end of the log by default).

# Collaborators
Dohyoung Ko: Section 007R

Kunjoong(Charlie) Kim: Section 003R

Jonghyun Choi: Section 013R

Yoojun Kim: Section 002R


## Run

Requires Go 1.27 or later.

```bash
go run .                       # bundled sample data
go build -o bin/library .      # or build a single binary
./bin/library --data path/to/folder   # read booklist.txt and librarylog.txt from a folder
```
