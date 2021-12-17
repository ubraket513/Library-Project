def getPopularBooks(Book):
    # Most borrowed books = days borrowed in total
    borrowList = []
    # Iterate through all books in the database
    for i in range(len(Book)):
        obj = Book[i]
        borrowTime = 0
        for timeTuple in obj[3]:
            borrowTime += (timeTuple[1]-timeTuple[0])
        borrowList.append([obj[0], borrowTime])
    return borrowList


def getMaxBorrowed(borrowList):
    maxTime = -1
    maxBook = ""
    for item in range(borrowList):
        if item[1] > maxTime:
            maxTime = item[1]
            maxBook = item[0]
    return maxBook


def sortList(borrowList):
    pass
