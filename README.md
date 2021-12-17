# Penn State Fall 2021 Computer Science 131 Final Project: Library

# Collaborators

### Dohyoung Ko

Section 007R

### Kunjoong(Charlie) Kim

Section 003R

### Jonghyun Choi

Section 013R

### Yoojun Kim

Section 002R

# How to execute the program

<ol>
  <li>Open main.py and execute it</li>
  <li>Select the mode you want by entering corresponding number key</li>
  <li>Follow the instructions given by each mode</li>
  <li>You will get the result and be returned to the main menu</li>
</ol>

# Detailed Structure of the Program

We divided the entire program into several pieces for efficiency and better code-reading for others. This section will describe how each python files in the program works and how all those are interconnected together to produce designated output required by the assignment.

## main.py

This main.py file will control the flow of the entire program. By executing this file, user is able to calculate given five prompts.

1.  Can a student borrow a book on a particular day for a certain number of days?
2.  What are the most borrowed/popular books in the library?
3.  Which books have the highest borrow ratio?
4.  Sorted lists of most borrowed books / books with highest usage ratio.
5.  What are the pending fines at the end of the log/at a specific day in the log?
    Press any other key to exit

Type the number key corresponding to the mode and follow the instructions. main.py file imports all other python files include mode1, mode2, mode3, mode4, mode5, and preprocess module named init.py Then, it uses functions defined inside of each file to produce the output.

## init.py

This init.py file pre-processes the text files given by the system(booklist.txt, librarylog.txt) and construct two different databases called _Book_ and _Student_.

### Book Database

Book database is constructed in the following format.

| Book Name         | Copies with respect to the Time Interval | Book Restrictions | Borrowed and Returned Dates with respect to the Time Interval                                                                                                                                                                                                                                                                                                                                      |
| ----------------- | ---------------------------------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 'Intro to python' | [[1, 2], [45, 3]]                        | True              | [[1, 2], [1, 7], [3, 7], [11, 17], [11, 12], [13, 19], [18, 22], [21, 22], [25, 30], [26, 30], [31, 33], [34, 41], [34, 36], [40, 44], [44, 48], [47, 50], [50, 54], [53, 55], [53, 54], [55, 58], [56, 61], [59, 61], [62, 66], [62, 69], [64, 68], [67, 71], [72, 78], [72, 73], [74, 80], [78, 81], [81, 84], [83, 89], [83, 86], [85, 90], [89, 95], [92, 93], [95, 97], [98, 104], [98, 100]] |
| 'Dragon reborn'   | [[1, 1]]                                 | False             | [[166, 199]]                                                                                                                                                                                                                                                                                                                                                                                       |
| 'Cooking 101'     | [[30, 1]]                                | False             | [[50, 55], [56, 71], [74, 80], [81, 101]]                                                                                                                                                                                                                                                                                                                                                          |

The column denoted by _Copies with respect to the Time Interval_ shows how the number of copies of a book has changed as time goes on. For example, [[1, 2], [45, 3]] indicates that on Day 1, there were 2 copies. Then, on Day 45, 2 copies are added so that the total number of copies became 3.

Similarly, the column denoted by _Borrowed and Returned Dates with respect to the Time_ shows the entire record of the borrow-return dates listed in the _librarylog.txt_ file. For example, [[50, 55], [56, 71], [74, 80], [81, 101]] indicates that the book has borrowed for 4 times in total: From Day 50 to 55, 56 to 71, 74 to 80, and 81 to 101.

### Student Database

Next, the Student database is constructed in the following format:

| Student Name | Book Name           | Borrow Date | Expected Return Date | Exact Return Date | Amount of Fines with respect to Time Interval |
| ------------ | ------------------- | ----------- | -------------------- | ----------------- | --------------------------------------------- |
| 'Adam'       | 'Intro to python'   | 1           | 2                    | 2                 | [[1, 0], [2, 0]]                              |
| 'Kendra'     | 'Intro to assembly' | 139         | 146                  | 148               | [[1, 0], [148, 10]]                           |
| 'Bob'        | 'Intro to assembly' | 150         | 157                  | 158               | [[1, 0], [158, 5], [160, 2]]                  |

For each line in _librarylog.txt_ except for the book addition operation, is formatted into this form, which describes brief information about a student's borrow and return data.
The column denoted by _Amount of Fines with respect to Time Interval_ shows how a student's fine has changed with respect to the time. For example, [[1, 0], [158, 5], [160, 2]] indicates that Bob did not have any fine before Day 158. As he returned the book 'Intro to assembly' late, he has a fine of 5 since the Day 158. Then, his fine is reduced to 2 since he paid fine of 3 by Day 160.

## mode1.py

There mode1.py checks the readers
Charlie is babo

## mode2.py

This mode2.py file provides answers to the second prompt: finding the most popular books based on the number of days borrowed by all users of the library.
First, the code will generate a list of all books and its total borrow days sorted in an descending order. Then, it will return the name of the most popular book.

## mode3.py

This mode3.py is designed to determine the borrow ratio of the book. In order to do so, we collected data from files and extracted them in form of 2D-list.
From files, we extracted title of book and putted in list 'booktitle'

Then, our plan was to determine ratio. In order to do so, it was vital to determine the amount of book. Since some books were added, we had to consider that changes as well. Hence, we tried to seperate values.

We separated values by rented days and total available days(considered amount of books as well)
So the equation to find availability was (end of log - first day)×total amount of copy.

The end of log was 200. When copies were only one, we considered total availability as (200-1)×1 = 199.
When changes were added, however, we had to manipulate the equation. Let's say that there were 2 books at the beginning. Then, another book with same title was added in day 45. For such case, we made equation to adjust.

total availability = (day added - first day)×original amount + (end of log - date added)×changed amount

Let's say there was one book at beginning, but another book with same title was added in day 45.
Then total availability would be (45-1)×1+(200-45)×2

We made separate list named 'total availability' to put all datas in seperate list. The next step was to find the total amount of use.
When we get data, it is intepreted in on column like this: [3, 5],[4, 8], or [2, 16], which is in form of [a, b]
When it's in form of that, we tried to find total amount of time borrowed.
'a' represents borrowed date, and 'b' represents returning date.

In one column, our goal is to determine total amount of time, calculating each element under one book.
Borrowed time would be b-a. In order to calculate total time for rent, we used for loops to go for every possible times per borrow.
When it comes to example, it would be like this.

[5-3]+[8-4]+[16-2] = 3+4+14 = 21
Hence, total time for rent is 21.

Again, we collected these datas to seperate list 'borrowed'.
Then we made list ratio. I made another separate list 'ratio'
With for loop, we repeated process of finding borrowed/total availability.

With in for loop, we made function for book ratio.
for i in range(len(borrowed)):
d = (borrowed[i]/total availability[i])
ratiotest.append(d)

With that, we got list containing ratios.
Then we made 2D list that would save book title in first column and ratio in second column.

After that, with using for loop, we compared ratio(second column of 2D-list) and determined max value, as well as book title with that ratio.
Through that, the title of book with highest ratio and specific value will be printed.

## mode4.py

With 2D list shaped in mode3, mode4 will sort them in descending order, comparing numbers of ratio.
Ratio was in second column, so our goal was to compare with second column only.
Based on selection sort, we made program to compare each element and replace bigger element in order.
Nested loop was used to execute complicated process of comparing and sorting second column of the 2D-list.

## mode5.py

This mode5.py file has functions that address the pending fines at a selected date. It iterates through all student borrow/return data from the Student database and add current amount of fine to the list where the name and fine is given in pairs. As the code transverses through the list, the fine will be added to the list. Then, the _getFineByIndex_ function finds the fine accumulated before the given date. The code eventually prints out the list of [person's name, his/her amount of fine].
