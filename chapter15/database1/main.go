package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", "user=postgres password=0139nov01 host=localhost port=5432 dbname=postgres sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	fmt.Println("Подключение к БД успешно инициализировано!")

	if err := db.Ping(); err != nil {
		panic(err)
	}
	fmt.Println("Все в порядке - можно работать!")

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS table_name (
		column1 TEXT NOT NULL,
		column2 INTEGER,
		column3 TIMESTAMP
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		panic(err)
	}
	fmt.Println("Таблица успешно создана!")
}
