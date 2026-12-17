package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
	}
}
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{
		Type: "Deposit", Amount: amount,
	})
	return nil
}
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawl amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient balance")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type: "Withdraw", Amount: amount,
	})
	return nil
}
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
func RunMenu(input *bufio.Scanner) {
	account := NewBankAccount("A001", "Account Holder")
	for {
		fmt.Println("\n===Bank===")
		fmt.Println("1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back")
		fmt.Print(">")
		if !input.Scan() {
			return
		}
		switch input.Text() {
		case "1":
			fmt.Print("Amount: ")
			if !input.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(input.Text()), 64)
			if err == nil {
				err = account.Deposit(amount)
			}
			if err != nil {
				fmt.Println("Error: ", err)
			} else {
				fmt.Println("Deposit successful")
			}
		case "2":
			fmt.Print("Amount: ")
			if !input.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(input.Text()), 64)
			if err == nil {
				err = account.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error: ", err)
			} else {
				fmt.Println("Withdraw successful")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No Transactions yet")
			}
			for _, t := range account.Transactions {
				fmt.Printf("%s: %.2f\n", t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Choose 0,1,2,3,or 4")
		}
	}
}
