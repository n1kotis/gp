package main

import (
	"fmt"
)

func elements() []string {
	el1 := []string{"Good", "Good", "Bad", "Good", "Good"}
	var n = 2
	el1 = append(el1[:n], el1[n+1:]...)
	return el1
}

func main() {
	fmt.Println(elements())
}
