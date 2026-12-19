package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	for i := range numbers {
		if i == 5 {
			break
		}
	}
	for i := range numbers {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}

	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if i*j >= 4 {
				break
			}
			fmt.Println(i * j)
		}
	}

}
