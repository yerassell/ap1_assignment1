package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("=== Menu ===")
		fmt.Print("1. Library   ")
		fmt.Print("2. Shapes   ")
		fmt.Print("3. Company   ")
		fmt.Print("4. Bank   ")
		fmt.Println("0. Exit   ")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Println("Library: not implemented yet")
		case "2":
			fmt.Println("Shapes: not implemented yet")
		case "3":
			fmt.Println("Company: not implemented yet")
		case "4":
			fmt.Println("Bank: not implemented yet")
		case "0":
			fmt.Println("Bye.")
			return
		default:
			fmt.Println("Invalid choice. Choose option from 0 to 4.")
		}
	}
}
