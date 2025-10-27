package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func main() {
	var id int
	var name string

	db, err := sql.Open("postgres", "user=postgres password=0139nov01 host=localhost port=5432 dbname=postgres sslmode=disable")
	if err != nil {
		panic(err)
	} else {
		fmt.Println("Подключение к БД успешно инициализировано")
	}

	rows, err := db.Query("SELECT * FROM test")
	if err != nil {
		panic(err)
	}

	for rows.Next() {
		err := rows.Scan(&id, &name)
		if err != nil {
			panic(err)
		}
		fmt.Println("Извлечение данных из БД: %d $s\n", id, name)
	}

	err = rows.Err()
	if err != nil {
		panic(err)
	}

	err = rows.Close()
	if err != nil {
		panic(err)
	}

	db.Close()
}
