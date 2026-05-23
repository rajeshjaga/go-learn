package example

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
	conStr := os.Getenv("DB_URI")

	db, err := sql.Open("postgres", conStr)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}
	return db, nil
}

func queryTable(db *sql.DB) {
	err := `CREATE TABLE numbers (number INT, id INT UNIQUE)`
	db.Exec(err)
	fmt.Printf(err)
}

func MutateData(db *sql.DB, randomNumber int) string {
	err := `INSERT INTO random_number (number) VALUES($1);`
	db.Exec(err, randomNumber)
	return err
}

func QueryData(db *sql.DB) {
	rows, err := db.Query(`SELECT * FROM random_number;`)
	if err != nil {
		log.Fatal(err)
	}

	defer rows.Close()
}
