package main

import "fmt"

func main() {
	age := 20
	temperature := 25
	score := 85
	if age >= 18 {
		fmt.Println("You are an adult")
	}
	if temperature >= 18 {
		fmt.Println("It's hot outside")
	} else {
		fmt.Println("It's not hot outside")
	}

	if score >= 90 {
		fmt.Print("Grade: A")
	} else if score >= 80 {
		fmt.Print("Grade: B")
	} else if score >= 70 {
		fmt.Print("Grade: C")
	} else {
		fmt.Print("Grade: D")
	}

}
