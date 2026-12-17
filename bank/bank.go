package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, Transaction{Type: "Deposit", Amount: amount, BalanceAfter: b.Balance})
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withrawal amount must be greater than 0")
	}
	if amount > b.Balance {
		return fmt.Errorf("withrawal amount must not be more than the balance")
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, Transaction{Type: "Withrawal", Amount: amount, BalanceAfter: b.Balance})
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) PrintHistory() {
	if len(b.Transactions) == 0 {
		fmt.Println("No transactions")
		return
	}
	for _, t := range b.Transactions {
		fmt.Printf("Type: %s, Amount: %.2f, Balance after %.2f\n", t.Type, t.Amount, t.BalanceAfter)
	}
}

func RunMenu(scanner *bufio.Scanner) {
	fmt.Print("Account number: ")
	if !scanner.Scan() {
		return
	}
	number := strings.TrimSpace(scanner.Text())
	fmt.Print("Holder name: ")
	if !scanner.Scan() {
		return
	}
	holder := strings.TrimSpace(scanner.Text())
	account := &BankAccount{AccountNumber: number, HolderName: holder}
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit   2. Withdrawal   3. Balance   4. Transaction history   0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Print("Amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: amount must be a number")
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Successful deposit %.2f. New balance: %.2f\n", amount, account.GetBalance())
			}

		case "2":
			fmt.Print("Amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: amount must be a number")
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Successful withdraw %.2f. New balance: %.2f\n", amount, account.GetBalance())
			}

		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())

		case "4":
			account.PrintHistory()

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
