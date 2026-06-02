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
	password := ""

	username := db.QueryRow("SELECT password FROM users WHERE username = ?;", name)
	err := username.Scan(&password)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if password == logpassword {
		// mark logged in and set session cookie
		_, _ = db.Exec("UPDATE users SET is_logged = 1 WHERE username = ?;", name)
		var userID int
		_ = db.QueryRow("SELECT User_id FROM users WHERE username = ?;", name).Scan(&userID)
		if userID > 0 {
			getCookieHandler(w, r)
			cookies.SetCookieHandler(w, r, userID, r.FormValue("tab_id"))
		}

	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func UserLoginE(name, logpassword string, w http.ResponseWriter, r *http.Request) {
	password := ""

	email := db.QueryRow("SELECT password FROM users WHERE email = ?;", name)
	err := email.Scan(&password)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if password == logpassword {
		_, _ = db.Exec("UPDATE users SET is_logged = 1 WHERE username = ?;", name)
		var userID int
		_ = db.QueryRow("SELECT User_id FROM users WHERE username = ?;", name).Scan(&userID)
		if userID > 0 {
			getCookieHandler(w, r)
			cookies.SetCookieHandler(w, r, userID, r.FormValue("tab_id"))
		}

	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func getCookieHandler(w http.ResponseWriter, r *http.Request) {
	// Validate/read existing cookie, but never write response content here.
	_, err := cookies.Read(r, "user_session")
	if err != nil {
		switch {
		case errors.Is(err, http.ErrNoCookie):
			return
		case errors.Is(err, err):
			log.Println("invalid cookie")
		default:
			log.Println(err)
		}
		return
	}
}
