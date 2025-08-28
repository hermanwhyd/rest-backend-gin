package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite" // pure Go sqlite driver
)

func main() {
	db, err := sql.Open("sqlite", "./data.db") // pakai "sqlite" bukan "sqlite3"
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("SQLite DB opened successfully (no gcc needed)")
}
