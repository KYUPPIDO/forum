package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	Conn *sql.DB
}

var Database DB

func (db *DB) OpenConn() {
	conn, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		log.Println(err)
		return
	}
	db.Conn = conn
}

func (db *DB) CloseConn() {
	err := db.Conn.Close()
	if err != nil {
		log.Println(err)
		return
	}
}
