package main

import "fmt"

func main() {
	count := 0
	word := ""
	words := map[string]int{
		"Gonna": 3,
		"You":   3,
		"Give":  2,
		"Never": 1,
		"Up":    4,
	}
	for key, value := range words {
		if value > count {
			count = value
			word = key
		}
	}
	fmt.Println("Most popular word: ", word)
	fmt.Println("With a count of: ", count)
}
