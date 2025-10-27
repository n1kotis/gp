package main

import "fmt"

func bibaAndBoba(num [10]int) [10]int {
	for i := 0; i < len(num); i++ {
		num[i] = i + 1
	}
	return num
}

func main() {
	var num [10]int
	num = bibaAndBoba(num)
	fmt.Println(num)
}
