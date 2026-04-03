package users

import (
	"net/http"
	"database/sql"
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
	password := ""

	bitch := db.QueryRow("SELECT password FROM users WHERE username = ?;",name)
	err := bitch.Scan(&password)
    if err != nil {
        http.Error(w, "Database error", http.StatusInternalServerError)
        return
    }

	if password == logpassword {
		db.QueryRow("UPDATE users SET is_logged = 1 WHERE username = ?;",name)

	}
}

func UserLoginE(name, logpassword string, w http.ResponseWriter, r *http.Request) {
	password := ""

	bitch := db.QueryRow("SELECT password FROM users WHERE email = ?;",name)
	err := bitch.Scan(&password)
    if err != nil {
        http.Error(w, "Database error", http.StatusInternalServerError)
        return
    }

	if password == logpassword {
		db.QueryRow("UPDATE users SET is_logged = 1 WHERE  email = ?;",name)

	}
}