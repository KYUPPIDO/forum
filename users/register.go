package users

import (
	"database/sql"
	"fmt"
	"forum/cookies"
	"forum/errorpage"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

func UserRegister(email, username, password string, w http.ResponseWriter, r *http.Request) {
	uid := uuid.NewString()

	// Hash le mot de passe avant stockage, jamais de mot de passe en clair
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Password hash error:", err)
		errorpage.ServeErrorPage(w, http.StatusInternalServerError, "Registration error")
		return
	}

	// Ouvre la DB
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		fmt.Println("DB open error:", err)
		errorpage.ServeErrorPage(w, http.StatusInternalServerError, "Database error")
		return
	}
	defer db.Close()

	// Prépare et exécute l'INSERT
	stmt, err := db.Prepare("INSERT INTO users(email,username,password,is_logged,uuid) VALUES(?,?,?,?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		errorpage.ServeErrorPage(w, http.StatusInternalServerError, "Database error")
		return
	}
	defer stmt.Close()

	// execute insert and capture result to get last insert id
	result, err := stmt.Exec(email, username, string(hashed), 1, uid)
	if err != nil {
		fmt.Println("DB exec error:", err)
		errorpage.ServeErrorPage(w, http.StatusInternalServerError, "Database error")
		return
	}

	lastID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("LastInsertId error:", err)
		errorpage.ServeErrorPage(w, http.StatusInternalServerError, "Database error")
		return
	}

	// gives the user id to the cookies before redirecting
	r.URL.RawQuery = "user_id=" + strconv.FormatInt(lastID, 10)

	tabId := r.FormValue("tab_id")
	cookies.SetCookieHandler(w, r, int(lastID), tabId)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
