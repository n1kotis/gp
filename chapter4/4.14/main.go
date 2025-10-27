package main

import (
	"fmt"
	"os"
)

// Создаем функцию, которая возращает карту с ключами типа string и значениями типа string
func getUsers() map[string]string {
	return map[string]string{ //Тут определеям тип карты и инициализируем ее данными, после возвращем ее и завершаем функцию
		"305": "Sue",
		"204": "Bob",
		"631": "Jake",
		"073": "Tracy",
	}
}

// В этой функции на входе получаем строку, а на выходе строку и булево значение
func getUser(id string) (string, bool) {
	users := getUsers()
	user, exists := users[id]
	return user, exists
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Users ID not passed")
		os.Exit(1)
	}
	userID := os.Args[1]
	name, exists := getUser(userID)
	if !exists {
		fmt.Printf("Passed used ID (%v) not found.\nUsers:\n", userID)
		for key, value := range getUsers() {
			fmt.Println("   ID:", key, "Name:", value)
		}
		os.Exit(1)
	}
	fmt.Println("Name:", name)
}
