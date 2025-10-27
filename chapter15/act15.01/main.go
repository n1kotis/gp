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
	UPDATE Users
	SET email = $1
	WHERE id = $2
	`

	updateResult, updateResultErr := db.Exec(UpdateStatement, "user@packt.com", 1)
	if updateResultErr != nil {
		panic(updateResultErr)
	}

	updateRecords, updateRecordsErr := updateResult.RowsAffected()
	if updateRecordsErr != nil {
		panic(updateRecordsErr)
	}

	fmt.Println("Количество обновленных записей: ", updateRecords)

	DeleteStatement := `
	DELETE FROM Users 
	WHERE id = $1
	`
	DeleteResult, DeleteResultErr := db.Exec(DeleteStatement, 2)
	if DeleteResultErr != nil {
		panic(DeleteResultErr)
	}
	DeletedRecords, DeletedRecordsErr := DeleteResult.RowsAffected()
	if DeletedRecordsErr != nil {
		panic(DeletedRecordsErr)
	}
	fmt.Println("Количество удаленных записей:", DeletedRecords)

	db.Close()
}
