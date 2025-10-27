package main

import "fmt"

func main() {
	loglevel := "Привет мир!"
	for index, runeVal := range loglevel {
		fmt.Println(index, string(runeVal))
	}
}
