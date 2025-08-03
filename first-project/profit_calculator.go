package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	revenue, _ := getUserInput("Revenue: ")
	expenses, _ := getUserInput("Expenses: ")
	taxRate, _ := getUserInput("Tax Rate: ")

	ebt, profit, ratio := calculateResult(revenue, expenses, taxRate)

	fmt.Println(ebt)
	fmt.Println(profit)
	fmt.Println(ratio)

	results := fmt.Sprintf("EBT: %.1f,\n Profit: %.1f,\n Ratio: %.3f", ebt, profit, ratio)
	os.WriteFile("investment.txt", []byte(results), 0644)
}

func getUserInput(info string) (float64, error) {
	var userInput float64
	fmt.Println(info);
	fmt.Scan(&userInput);

	if (userInput < 0) {
		return 0, errors.New("Value should be positive")
	}

	return userInput, nil
}

func calculateResult(revenue, expenses, taxRate float64) (float64, float64, float64) {
	ebt := revenue - expenses
	profit := ebt * (1 - taxRate/100)
	ratio := ebt / profit
	return ebt, profit, ratio
}