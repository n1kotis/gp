package main

import (
	"fmt"
	"math/rand"
)

func main() {
	for {
		r := rand.Intn(10)
		if r%4 == 0 {
			fmt.Println("skip")
			continue
		} else if r%5 == 0 {
			fmt.Println("stop")
			break
		}
		fmt.Println(r)
	}
}
