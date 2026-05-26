package users

import (
	"database/sql"
	"fmt"
	"forum/cookies"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)


func UserRegister(email, username, password string, w http.ResponseWriter,r *http.Request) {
	uid := uuid.NewString()

	// Ouvre la DB
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		fmt.Println("DB open error:", err)
		http.Error(w, "Datbase error", 500)
		return
	}
	defer db.Close()

	// Prépare et exécute l'INSERT
	stmt, err := db.Prepare("INSERT INTO users(email,username,password,is_logged,uuid) VALUES(?,?,?,?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer stmt.Close()

	// execute insert and capture result to get last insert id
	result, err := stmt.Exec(email, username, password, 1, uid)
	if err != nil {
		fmt.Println("DB exec error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	lastID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("LastInsertId error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	// gives the user id to the cookies before redirecting
	r.URL.RawQuery = "user_id=" + strconv.FormatInt(lastID, 10)

	// call cookie setter (pass uuid string as before) and then redirect
	cookies.SetCookieHandler(w, r, int(lastID))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}