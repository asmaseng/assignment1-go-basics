package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/asmaseng/assignment1-go-basics/bank"
	"github.com/asmaseng/assignment1-go-basics/company"
	"github.com/asmaseng/assignment1-go-basics/library"
	"github.com/asmaseng/assignment1-go-basics/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n====== MAIN MENU ======")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose: ")

		if !scanner.Scan() {
			return
		}

		switch scanner.Text() {
		case "1":
			library.Run(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice!")
		}
	}
}
