package main

import "fmt"

func value() {
	age := 32 // regular variable

	var agePointer *int

	agePointer = &age

	fmt.Println("Age:", *agePointer)

	getAdultYearsWithPointer(&age)
	fmt.Println(age)
}

func getAdultYearsWithPointer(age *int) int {
	return *age - 18
}