package main

import "fmt"

func main() {
	fmt.Println("Start")
	goto Skip
	fmt.Print("this should be skiipped")
Skip:
	fmt.Println("there is some skipped text")

}
l
