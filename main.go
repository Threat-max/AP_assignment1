package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Threat-max/assignment1/bank"
	"github.com/Threat-max/assignment1/company"
	"github.com/Threat-max/assignment1/library"
	"github.com/Threat-max/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("=== Main menu ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			library.RunMenu()
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu()
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
