package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')
	return strings.TrimSpace(input), err
}

func createBill() bill {
	reader := bufio.NewReader(os.Stdin)
	name, _ := getInput("Create a name for the bill: ", reader)
	return newBill(name)
}

func promptOptions(b bill) {
	reader := bufio.NewReader(os.Stdin)
	opt, _ := getInput("choose an option (a-add item, s-save file, t-add tip): ", reader)
	switch opt {
	case "a":
		item, _ := getInput("Item name: ", reader)
		price, _ := getInput("Item Price: ", reader)
		p, err := strconv.ParseFloat(price, 64)
		if err != nil {
			fmt.Println("the price is not a number")
			promptOptions(b)
		}
		b.addItem(item, p)
		fmt.Println("Item added - ", item, price)
		promptOptions(b)
	case "s":
		b.save()
		fmt.Println("File saved at bills/" + b.name + ".txt")
	case "t":
		tip, _ := getInput("Enter tip amount($): ", reader)
		t, err := strconv.ParseFloat(tip, 64)
		if err != nil {
			fmt.Println("the tip amount is not a number")
		}
		b.updateTip(t)
		fmt.Println("Tip added - ", tip)
		promptOptions(b)
	default:
		fmt.Println("choose a valid option")
		promptOptions(b)
	}
}

func main() {
	bill := createBill()
	promptOptions(bill)
}
