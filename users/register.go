package users

import (
	"database/sql"
	"fmt"
	"net/http"
	_ "github.com/mattn/go-sqlite3"
	"github.com/google/uuid"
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

	_, err = stmt.Exec(email, username, password, 1, uid)
	if err != nil {
		fmt.Println("DB exec error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
