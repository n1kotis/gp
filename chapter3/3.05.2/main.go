package main

import "fmt"

func main() {
	message := []string{"value"}
	if message == nil {
		fmt.Println("error, unexpected nil value")
		return
	}
	fmt.Println(message)
}
