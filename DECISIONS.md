# DECISIONS

## 1. Map for books, slice for transactions
Books are in a map because every operation finds a book by ID,
and a map does it in one step: l.books[id]. Transactions are in a
slice because history is a list in time order, we only append
and print it. A map has random order, so history would be mixed up.

## 2. Pointer receiver
Deposit has (a *BankAccount). Without *, Go gives the method a
copy of the account: the copy gets the money, the real balance
stays 0.

## 3. How ListEmployees prints the right details
Employee is an interface with GetDetails(). Both employee types
have this method, so both fit in one map. Go calls the method of
the real type: full-time prints salary, part-time prints rate x hours.

## 4. Change: list books in the order they were added
A map has no order, so I would add order []string to Library,
append the ID in AddBook, and loop over order in ListBooks.
