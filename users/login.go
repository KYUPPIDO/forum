package users

import (
	"database/sql"
	"errors"
	"forum/cookies"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

const forumDSN = "file:./database/forum.db?_busy_timeout=10000&_journal_mode=WAL"

var db *sql.DB

func init() {
	var err error
	db, err = sql.Open("sqlite3", forumDSN)
	if err != nil {
		panic(err)
	}
}

func UserLoginU(name, logpassword string, w http.ResponseWriter, r *http.Request) {
	getCookieHandler(w, r)
	password := ""

	bitch := db.QueryRow("SELECT password FROM users WHERE username = ?;", name)
	err := bitch.Scan(&password)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if password == logpassword {
		db.QueryRow("UPDATE users SET is_logged = 1 WHERE username = ?;", name)

	}
}

func UserLoginE(name, logpassword string, w http.ResponseWriter, r *http.Request) {
	getCookieHandler(w, r)
	password := ""

	bitch := db.QueryRow("SELECT password FROM users WHERE email = ?;", name)
	err := bitch.Scan(&password)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if password == logpassword {
		db.QueryRow("UPDATE users SET is_logged = 1 WHERE  email = ?;", name)

	}
}

func getCookieHandler(w http.ResponseWriter, r *http.Request) {
	// Use the Read() function to retrieve the cookie value, additionally
	// checking for the ErrInvalidValue error and handling it as necessary.
	value, err := handlers.Read(r, "exampleCookie")
	if err != nil {
		switch {
		case errors.Is(err, http.ErrNoCookie):
			http.Error(w, "cookie not found", http.StatusBadRequest)
		case errors.Is(err, err):
			http.Error(w, "invalid cookie", http.StatusBadRequest)
		default:
			log.Println(err)
			http.Error(w, "server error", http.StatusInternalServerError)
		}
		return
	}

	w.Write([]byte(value))
}
