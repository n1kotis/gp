package main

import "fmt"

//Создаем функцию, которая возращает карту с ключами типа string и значениями типа string
func getUsers() map[string]string {
	users := map[string]string{ //Определяем тип карты с ключами, затем инициализируем с некоторыми элементами
		"305": "Sue",
		"204": "Bob",
		"631": "Jake",
	}
	users["073"] = "Tracy" //Добавляем новый элемент
	return users
}

func main() {
	fmt.Println("Users:", getUsers())
}
