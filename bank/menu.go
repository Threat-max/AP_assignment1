package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func RunMenu() {
	acc := NewBankAccount("KZ0001", "Arsen")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("1.Deposit")
		fmt.Println("2.Withdraw")
		fmt.Println("3.Balance")
		fmt.Println("4.History")
		fmt.Println("5.Exit")
		choice := readline(reader, "Choose: ")

		switch choice {
		case "1":
			amount, err := readAmount(reader)
			if err == nil {
				err = acc.Deposit(amount)
			}
			printResult(err, "Deposit successful")
		case "2":
			amount, err := readAmount(reader)
			if err == nil {
				err = acc.Withdraw(amount)
			}
			printResult(err, "Withdrawal successful")
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions")
			}
			for i, t := range acc.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "5":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func readline(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// string -> float64, e.g. "100.5" -> 100.5
func readAmount(reader *bufio.Reader) (float64, error) {
	text := readline(reader, "Amount: ")
	amount, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", text)
	}
	return amount, nil
}

func printResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(success)
	}
}
