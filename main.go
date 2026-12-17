package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/yerassell/ap1_assignment1/bank"
	"github.com/yerassell/ap1_assignment1/company"
	"github.com/yerassell/ap1_assignment1/library"
	"github.com/yerassell/ap1_assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== Menu ===")
		fmt.Println("1. Library   2. Shapes   3. Company   4. Bank   0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.RunMenu()
		case "3":
			company.RunMenu(scanner)
		case "4":
			bank.RunMenu(scanner)
		case "0":
			fmt.Println("Bye.")
			return
		default:
			fmt.Println("Invalid choice. Choose option from 0 to 4.")
		}
	}
}
