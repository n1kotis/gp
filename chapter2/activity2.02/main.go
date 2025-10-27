package main

import (
	"fmt"
	"strconv"
)

func main() {
	var word string
	for i := 1; i < 101; i++ {
		word = ""
		if i%3 == 0 {
			word += "Fizz"
		}
		if i%5 == 0 {
			word += "Buzz"
		}
		if word == "" {
			word = strconv.Itoa(i)
		}
		fmt.Println(word)
	}
}
