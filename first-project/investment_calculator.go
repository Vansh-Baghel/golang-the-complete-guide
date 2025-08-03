package main

import (
	"fmt"
	"math"
)

func investmentCalculator() {
	var investmentAmount float64
	var returnRate float64
	var yr float64

	fmt.Scan(&investmentAmount)

	futureReturn := investmentAmount * math.Pow(1 + returnRate / 100, yr)
	fmt.Println("future return: ", futureReturn);
	fmt.Println("investmentAmount: ", investmentAmount);
	fmt.Printf("Future Value: %.1f", 5.684)
}
