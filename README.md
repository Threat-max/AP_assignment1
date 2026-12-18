# Assignment 1 – Go Basics

One Go module with four packages: `library`, `shapes`, `company`, `bank`.
`main.go` shows the main menu and starts the chosen part.

## How to run
go run .

Main menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit.

## Sample sessions

### Library
Choose: 2
ID: 2
Error: book 2 not found

### Shapes
Triangle 3-4-5: area 6.00, perimeter 12.00

### Company
Employee 1 added.
Error: employee with ID 1 already exists
[1] Aida - full-time, salary 450000.00 per month

### Bank
Amount: 100
Deposit successful
Amount: 500
Error: insufficient funds: balance 100.00

## Files
- library/library.go, library/menu.go – books, borrow/return, menu
- shapes/shapes.go, shapes/demo.go – Shape interface, 4 shapes
- company/company.go, company/demo.go – Employee interface, Company
- bank/bank.go, bank/menu.go – BankAccount, deposit/withdraw, menu
