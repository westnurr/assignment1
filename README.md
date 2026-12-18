# Assignment 1 – Go Basics
## Author
 -Name: Nurassyl Ilyas
 -Group: SE-2536

## Project Description

This project contains four exercises written in Go.

- Library – manages books and borrowing.
- Shapes – calculates area and perimeter.
- Company – manages employees.
- Bank – handles deposits, withdrawals and transaction history.

## How to Run

Open the terminal in the assignment1 folder.

Run the program using

```bash
go run .
```

The main menu contains

```text
=== Assignment 1 ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
```

To check the code, run

```bash
go vet ./...
```

## Sample Session – Library

```text
> 1
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: Java
Author: Nurassyl
Book added.

> 4
B1: Java by Nurassyl
```

## Sample Session – Shapes

Select 2 from the main menu.

```text
Rectangle area: 10.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

## Sample Session – Company

Select 3 from the main menu.

```text
Full-time employee: ID=1, Name=Aruzhan, Monthly salary=500000.00
Part-time employee: ID=2, Name=Dias, Hourly rate=2500.00, Hours worked=40.00, Pay=100000.00
```

## Sample Session – Bank

```text
> 4
=== Bank ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 100
Deposit successful.

> 3
Balance: 100.00

> 4
Deposit: 100.00
```

## Project Structure

```text
assignment1/
├── main.go
├── go.mod
├── library/
│   └── library.go
├── shapes/
│   └── shapes.go
├── company/
│   └── company.go
├── bank/
│   └── bank.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```