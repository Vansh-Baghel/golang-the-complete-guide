package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4}
	moreNumbers := []int{5, 1, 2}

	// transformerFn1 := getTransformerFunction(&numbers)
	// transformerFn2 := getTransformerFunction(&moreNumbers)

	transformedNumbers := transformNumbers(&numbers, double)
	moreTransformedNumbers := transformNumbers(&moreNumbers, triple)

	fmt.Println(transformedNumbers)
	fmt.Println(moreTransformedNumbers)
}

func transformNumbers(numbers *[]int, transform func(int) int) []int {
	dNumbers := []int{}

	for _, val := range *numbers {
		dNumbers = append(dNumbers, transform(val))
	}

	return dNumbers
}

func double(num int) int {
	return num * 2
}

func triple(number int) int {
	return number * 3
}

func getTransformerFunction(numbers *[]int) func(int) int {
	if (*numbers)[0] == 1 {
		return double
	} else {
		return triple
	}
}
