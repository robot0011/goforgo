package main

import "fmt"

func main() {
	for i := 0; i < 6; i++ {
		fmt.Println(i)
	}
	for i := 0; i <= 10; i++ {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}
	count := 1
	for count < 5 {
		fmt.Println(count)
		count++
	}

	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Println(i * j)
		}
	}
}
