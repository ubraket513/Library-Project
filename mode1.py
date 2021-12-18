# Collaborators : Dohyoung Ko, Kunjoong(Charlie) Kim, Jonghyun Choi, Yoojun Kim

import init as init
import mode5 as m5

#######################################check fine#########################################################


def checkFine(Student, name, day):
    finelist = m5.getPendingFines(day, Student)
    isIntheList = False
    for fine in finelist:
        if fine[0] == name:
            isIntheList = True
            break
    if isIntheList:
        if fine[1] == 0:
            return False
        else:
            return True
    else:
        return False


######################################################borrow########################################
# calculate number of books after borrowing


def borrow(check, borrowTime, z):
    borrowRange = list(range(borrowTime[z][0], borrowTime[z][1]+1))
    i = 0
    while i < len(check):
        if check[i][1] == 0:
            check[i][1] = 0
        elif check[i][0] in borrowRange:
            check[i][1] = check[i][1] - 1
        i += 1
    return check

######################################check number books#####################################################


def findBookRow(Book, name):
    for line in Book:
        if line[0] == name:
            return line


def checkNumberBooks(Bookdata):
    borrowTime = Bookdata[3]
    check = []
    largest = init.getLogDate()

    numberRange = list(range(1, largest+1))
    # [days,number of books]
    for number in numberRange:
        check.append([number, 0])

    changeDate = []
    for item in Bookdata[1]:
        changeDate.append(item)
    # change copies of books in 2d list
    j = 0
    while j < len(check):
        i = 0
        while i < len(changeDate):
            if check[j][0] == changeDate[i][0]:
                check[j][1] = changeDate[i][1]
                break
            else:
                check[j][1] = check[j-1][1]
            i += 1
        j += 1
    # calculate number of books after other people borrowing
    for z in range(0, len(borrowTime)):
        check = borrow(check, borrowTime, z)
    return check

#####################################Check available using dates#######################################

# check if the person can borrow base on the number of book(if 0 books can't borrow)


def checkAvailableDates(check, start_date, num_of_days):
    end_date = int(start_date + num_of_days)
    isValid = True
    
    
    for j in range(start_date-1, end_date):
        day = []
        numberBook = []
        days = check[j][0]
        numberBooks = check[j][1]
        day.append(days)
        numberBook.append(numberBooks)
    
        if isValid == False:
            break
        elif numberBooks != 0:
            isValid = True
            break
        else:
            for testDate in range(start_date, end_date+1):
                for item in day:
                    if item == testDate:
                        index1 = int(day.index(item))
                        if numberBook[index1] == 0:
                            isValid = False
                            break
    return isValid

################################### Check student books ################


singleStudentLst = []


def singleStudent(Student, student_name, singleStudentLst):
    for i in range(0, len(Student)):
        if Student[i][0] == student_name:
            singleStudentLst.append(Student[i])
    return singleStudentLst


# get a largest day
largestBorrowDay = init.getLogDate()

# get a smallest day

borrowDayList = []


def dayList(singleStudentLst):
    borrow = []
    for i in range(0, len(singleStudentLst)):
        whenBorrow = singleStudentLst[i][2]
        borrow.append(whenBorrow)
    borrow.sort()

    smallestBorrowDay = borrow[0]

    for i in range(smallestBorrowDay, largestBorrowDay + 1):
        borrowDayList.append([i, 0])

# change the numbers of the list


def canBorrow(borrowDayList):
    for i in range(0, len(singleStudentLst)):
        whenBorrow = singleStudentLst[i][2]
        whenReturn = singleStudentLst[i][4]
        studentBorrow = list(range(whenBorrow, whenReturn+1))

    # change coies of books
        i = 0
        while i < len(borrowDayList):
            if borrowDayList[i][0] in studentBorrow:
                borrowDayList[i][1] = borrowDayList[i][1] + 1
            else:
                borrowDayList[i][1] = borrowDayList[i][1]
            i += 1


def checkIfBorrow(borrowDayList, start_date, num_of_days):

    isPossible = True

    if len(borrowDayList) == 0:
        isPossible = True
    else:
        finalNumber = 0
        for item in borrowDayList:
            if item[0] == start_date + num_of_days:
                finalNumber = item[1]

        isPossible = True
        if finalNumber >= 3:
            isPossible = False
    return isPossible


# main


def checkStudentBooks(Student, student_name, start_date, num_of_days):
    singleStudent(Student, student_name, singleStudentLst)
    if len(singleStudentLst) != 0:
        dayList(singleStudentLst)
    canBorrow(borrowDayList)
    return checkIfBorrow(borrowDayList, start_date, num_of_days)

#########################################Main######################################


def checkAvailable(student_name, start_date, num_of_days, book_name, Book, Student):
    # 1. Check if the user has a pending fine -> if hasFine is True, user has a pending fine.
    hasFine = checkFine(Student, student_name, start_date)

    # 2. Check if the user has borrowed over 3 books -> if True -> True: didn't borrow 3 books, False: did borrow over 3 books
    yesBook = checkStudentBooks(Student, student_name, start_date, num_of_days)

    # Check if the requested days are available
    data = findBookRow(Book, book_name)
    check = checkNumberBooks(data)
    
    #restriction
    restr = data[2]
    if restr == True:
        if num_of_days > 7:
            yesBook = False
    else:
        if num_of_days > 28:
            yesBook = False
    

    # 3. if hasBook is True, there is a book for a user to borrow
    hasBook = checkAvailableDates(check, start_date, num_of_days)

    
    if not hasFine:
        if yesBook:
            if hasBook:
                print("You can borrow")
            else:
                print("You cannot borrow")
        else:
            print("You cannot borrow")
    else:
        print("You cannot borrow")