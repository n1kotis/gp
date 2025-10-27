package main

import (
	"database/sql"
	"fmt"
	"math/big"

	_ "github.com/lib/pq"
)

func main() {
	var number int64
	var prop string
	var primeSum int64
	var newNumber int64

	db, err := sql.Open("postgres", "user=postgres password=0139nov01 host=localhost port=5432 dbname=postgres sslmode=disable")
	if err != nil {
		panic(err)
	} else {
		fmt.Println("Подключение к БД успешно инициализировано")
	}

	allTheNumbers := "SELECT * FROM Number"
	numbers, err := db.Prepare(allTheNumbers)
	if err != nil {
		panic(err)
	}

	primeSum = 0
	result, err := numbers.Query()
	if err != nil {
		panic(err)
	}

	fmt.Println("Список простых чисел:")
	for result.Next() {
		err = result.Scan(&number, &prop)
		if err != nil {
			panic(err)
		}

		if big.NewInt(number).ProbablyPrime(0) {
			primeSum += number
			fmt.Print(" ", number)
		}
	}

	err = numbers.Close()
	if err != nil {
		panic(err)
	}

	fmt.Println("\nОбщая сумма простых чисел в диапозоне:", primeSum)

	remove := "DELETE FROM Number WHERE Property=$1"
	removeResult, err := db.Exec(remove, "Even")
	if err != nil {
		panic(err)
	}

	modifiedRecords, err := removeResult.RowsAffected()
	if err != nil {
		panic(err)
	}

	fmt.Println("Количество удаленных строк:", modifiedRecords)
	fmt.Println("Обновление чисел...")

	update := "UPDATE Number SET Number=$1 WHERE Number=$2 AND Property=$3"

	allTheNumbers = "SELECT * FROM Number"
	numbers, err = db.Prepare(allTheNumbers)
	if err != nil {
		panic(err)
	}

	result, err = numbers.Query()
	if err != nil {
		panic(err)
	}

	for result.Next() {
		err = result.Scan(&number, &prop)
		if err != nil {
			panic(err)
		}

		newNumber = number + primeSum

		_, err = db.Exec(update, newNumber, number, prop)
		if err != nil {
			panic(err)
		}
	}

	err = numbers.Close()
	if err != nil {
		panic(err)
	}

	fmt.Println("Выполнение завершено...")

	db.Close()
}
