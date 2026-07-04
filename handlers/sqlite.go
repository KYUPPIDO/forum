package handlers

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func init() {
	conn, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		log.Println(err)
		return
	}
	db = conn
}

func OpenConn() *sql.DB {
	return db
}

func CloseConn() {
	if db == nil {
		return
	}
	if err := db.Close(); err != nil {
		log.Println(err)
	}
}
