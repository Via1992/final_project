package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

const schema string = `CREATE TABLE IF NOT EXISTS scheduler (
            "id" INTEGER PRIMARY KEY AUTOINCREMENT,
			"date" VARCHAR(8) NOT NULL DEFAULT "",
            "title" VARCHAR(250) NOT NULL DEFAULT "",
            "comment" VARCHAR(250),
            "repeat" VARCHAR(128));
		CREATE INDEX IF NOT EXISTS indexname ON scheduler (date);`

var db *sql.DB

func Init(source string) error {
	var err error
	db, err = sql.Open("sqlite", source)
	if err != nil {
		return err
	}

	err = db.Ping()
	if err != nil {
		return err
	}

	_, err = db.Exec(schema)
	if err != nil {
		return err
	}

	log.Println("База данных и таблица успешно созданы.")
	return nil
}
