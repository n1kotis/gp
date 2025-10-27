package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func main() {
	var property string

	db, err := sql.Open("postgres", "user=postgres password=0139nov01 host=localhost port=5432 dbname=postgres sslmode=disable")
	if err != nil {
		panic(err)
	} else {
		fmt.Println("Подключение к БД успешно инициализировано")
	}

	TableCreate := `
	CREATE TABLE Number
	(
	Number integer NOT NULL,
	Property text COLLATE pg_catalog."default" NOT NULL
	)
	WITH (
	OIDS = FALSE
	)
	TABLESPACE pg_default;
	
	ALTER TABLE Number
	OWNER to postgres;
	`

	_, err = db.Exec(TableCreate)
	if err != nil {
		panic(err)
	} else {
		fmt.Println("Таблица с именем Numbers успешно создана")
	}

	insert, insertErr := db.Prepare("INSERT INTO Number VALUES($1,$2)")
	if insertErr != nil {
		panic(insertErr)
	}

	for i := 0; i < 100; i++ {
		if i%2 == 0 {
			property = "Even"
		} else {
			property = "Odd"
		}

		_, err = insert.Exec(i, property)
		if err != nil {
			panic(err)
		} else {
			fmt.Println("Число:", i, "является:", property)
		}
	}

	insert.Close()
	fmt.Println("Числа успешно добавлены")

	db.Close()
}
