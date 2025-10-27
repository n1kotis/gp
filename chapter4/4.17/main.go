package main

import "fmt"

//Определяем структуры на уровне пакета
type user struct {
	name    string
	age     int
	balance float64
	member  bool
}

func getUsers() []user {
	//Инициализация с использованием ключей и значений
	u1 := user{
		name:    "Tracy",
		age:     51,
		balance: 98.43,
		member:  true,
	}
	// =//=, но если пропущены пункты, они будут замещены 0
	u2 := user{
		age:  19,
		name: "Nick",
	}
	//В данном случае надо инициализировать все значения по порядку, иначе будет ошибка
	u3 := user{
		"Bob",
		25,
		0,
		false,
	}
	var u4 user //Тут u4 имеет 0 значение, поэтому дальше мы ему выдадим
	u4.name = "Sue"
	u4.age = 31
	u4.member = true
	u4.balance = 17.09
	return []user{u1, u2, u3, u4}
}

func main() {
	users := getUsers()
	for i := 0; i < len(users); i++ {
		fmt.Printf("%v: %#v\n", i, users[i])
	}
}
