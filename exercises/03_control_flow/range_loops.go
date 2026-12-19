package main

import "fmt"

func main() {
	numbers := []int{10, 20, 30, 40, 50}
	fruits := []string{"apple", "banana", "cherry"}
	message := "Hello"
	scores := map[string]int{"Alice": 95, "Bob": 87, "Charlie": 92}

	for i, val := range numbers {
		fmt.Println(i, val)
	}

	for i, _ := range fruits {
		fmt.Println(i)
	}
	for i := range message {
		fmt.Println(i)
	}

	for i, v := range scores {
		fmt.Println(i, v)
	}
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3

	close(ch)

	for i := range ch {
		fmt.Println(i)
	}

}
