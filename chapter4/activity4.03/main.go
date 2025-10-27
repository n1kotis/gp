package main

import "fmt"

func days() []string {
	d1 := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

	d1 = append([]string{d1[6]}, d1[:6]...)
	return d1
}

func main() {
	fmt.Println(days())
}
