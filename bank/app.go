package main

import "fmt"

func main () {
	fmt.Println("Welcome to bank!")
	bankBalance := 1000

	for {
		fmt.Println("Choose any")
		fmt.Println("1. Check bal")
		fmt.Println("2. Deposit")
		fmt.Println("3. Withdraw")
		fmt.Println("4. Exit")

		var choice int

		fmt.Scan(&choice)

		if choice == 1 {
		fmt.Println("Check Balance: ", bankBalance)
		} else if choice == 2 {
			var amountDeposited int

			fmt.Println("Amount to deposit: ")
			fmt.Scan(&amountDeposited)

			if (amountDeposited <= 0) {
				fmt.Println("Invalid amount, it must be greater than 0")
				continue
			}

			bankBalance += amountDeposited

			fmt.Println("Deposit money: ", amountDeposited)
		} else if choice == 3 {
			var amountWithdrawal int

			fmt.Println("Amount to withdraw: ")
			fmt.Scan(&amountWithdrawal)

			if (bankBalance < amountWithdrawal) {
				fmt.Println("Insufficient balance, please check your balance")
				continue
			} else if (amountWithdrawal <= 0) {
				fmt.Println("Invalid amount, it must be greater than 0")
				continue
			}

			bankBalance -= amountWithdrawal

			fmt.Println("Withdrawal money: ", amountWithdrawal)
		} else {
			fmt.Print("Thank you for visiting")
			return
		}
	}
}
