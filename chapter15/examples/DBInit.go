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
	} else {
		fmt.Println("Подключение к БД успешно инициализировано")
	}

	DBCreate := `
	CREATE TABLE public.test (
	id integer,
	name character varying COLLATE pg_catalog."default"
	)
	WITH (
	OIDS = FALSE
	)
	`

	_, err = db.Exec(DBCreate)
	if err != nil {
		panic(err)
	} else {
		fmt.Println("Таблица успешно создана!")
	}

	db.Close()
}
