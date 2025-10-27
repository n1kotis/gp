package main

import (
	"fmt"
	"os"
)

func getUsers() map[string]string {
	return map[string]string{
		"305": "Sue",
		"204": "Bob",
		"631": "Jake",
		"073": "Tracy",
	}
}

func getUser(id string) (string, bool) {
	users := getUsers()
	user, exists := users[id]
	return user, exists
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("User ID not passed")
		os.Exit(1)
	}
	user, exists := getUser(os.Args[1])
	if !exists {
		fmt.Printf("Passed used ID (%v) not found.", os.Args[1])
		os.Exit(1)
	}
	fmt.Println("hi,", user)
}
