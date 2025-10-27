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

	UpdateStatement := `
	UPDATE test
	SET name = $1
	WHERE id = $2
	`

	updateResult, updateResultErr := db.Exec(UpdateStatement, "well", 2)
	if updateResultErr != nil {
		panic(updateResultErr)
	}

	updateRecords, updateRecordsErr := updateResult.RowsAffected()
	if updateRecordsErr != nil {
		panic(updateRecordsErr)
	}

	fmt.Println("Количество обновленных записей: ", updateRecords)

	db.Close()
}
