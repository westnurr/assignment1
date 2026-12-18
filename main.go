package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/westnurr/assignment1/bank"
	"github.com/westnurr/assignment1/company"
	"github.com/westnurr/assignment1/library"
	"github.com/westnurr/assignment1/shapes"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n===Assignment 1===")
		fmt.Println("1.Library")
		fmt.Println("2.Shapes")
		fmt.Println("3.Company")
		fmt.Println("4.Bank")
		fmt.Println("0.Exit")
		fmt.Print("> ")
		if !input.Scan() {
			return
		}
		switch input.Text() {
		case "1":
			library.RunMenu(input)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(input)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Choose 0,1,2,3 or 4")
		}
	}
}
