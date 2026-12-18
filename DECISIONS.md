# Decisions

## 1. Map and slice

In `library/library.go`, I use a map to store books by ID.
This makes it easy to find books and check for duplicate IDs.
In `bank/bank.go`, I use a slice to keep transactions in order.
If I swapped them, finding books would require searching a slice, and the map would not preserve transaction order.

## 2. Pointer receiver

In `bank/bank.go`, `Deposit()` uses a pointer receiver because it changes the account balance and transaction history.
With a value receiver, the balance would change only in a copy of the account.
I can check this by depositing 100 and calling `GetBalance()` on the same account.

## 3. Employee interface

In `company/company.go`, the map stores values of type `Employee`.
Both `FullTimeEmployee` and `PartTimeEmployee` implement `GetDetails()`.
When `ListEmployees()` calls this method, Go uses the implementation for the actual employee type.

## 4. Listing books in insertion order

A map does not preserve the order in which books were added.
I would add an `IDs []string` field to the `Library` struct in `library/library.go`.
`AddBook()` would append each new ID to this slice.
`ListAvailableBooks()` would follow the IDs in order and return only books that are not borrowed.

## Checkpoint – week 2 practice, 18.12.2026

Nurassyl, SE-2536. Reviewer: Nurken.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 0:18, 0 hint(s) – Deposit loses its star.
- Change race: How many are out? – 3/3 tests in 0:01.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                     |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------ |
| 1   | go run, menu, go vet | Passed | go run . started successfully. All four menu options worked. Exit 0 closed the program. go vet ./... produced no output. |
| 2   | Library errors       | Passed | Adding B1 twice returned a duplicate ID error. Borrowing X9 returned a book not found error.                             |
| 3   | Shapes 3-4-5         | Passed | The 3-4-5 triangle printed area 6.00 and perimeter 12.00.                                                                |
| 4   | Bank edge cases      | Passed | Deposit 0 and withdrawal 150 were refused. History showed only Deposit: 100.00.                                          |

- The clearest name, and why: ListAvailableBooks – the name clearly says it lists available books.
- The least clear name, and why: b – the name is too short. Book would make its meaning clearer.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                  | Req. | Topic                 | Result | My prediction                     | Did what A1 asks |
| --------------------- | ---- | --------------------- | ------ | --------------------------------- | ---------------- |
| Who prints the error? | L4   | Errors and edge cases | ✓      | –                                 | yes              |
| Same employee twice   | C4   | Maps                  | ✓      | employee with ID 1 already exists | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                                             | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                                            | ✓      |
| The exact error message when you borrow a book that does not exist.            | Error book X9 not found                                                               | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit(), Withdraw(), and GetBalance() use pointer receivers (*BankAccount).         | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | The loop uses a type switch (shape.(type)) to identify each shape and print its name. | ✓      |
| Key type and value type of the map in Company.                                 | Key type: uint64 Value type: Employee                                                 | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

I fixed the Library menu so that option 2 calls BorrowBook() instead of ReturnBook().
I also corrected the duplicate employee error message in AddEmployee().