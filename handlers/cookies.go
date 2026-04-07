package handlers

import (
	"bytes"
	"database/sql"
	"encoding/gob"
	"log"
	"net/http"
)

var secret []byte

const forumDSN = "file:./database/forum.db?_busy_timeout=10000&_journal_mode=WAL"

type User struct {
	Uuid string
}

func setCookieHandler(w http.ResponseWriter, r *http.Request) {

	// opening forum.db
	db, err := sql.Open("sqlite3", forumDSN)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	// get the id
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id required", http.StatusBadRequest)
		return
	}

	var buf bytes.Buffer
	var user User
	err = db.QueryRow("SELECT uuid FROM users WHERE id = ?", userID).Scan(&user.Uuid)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "user not found", http.StatusNotFound)
		} else {
			log.Println(err)
			http.Error(w, "server error", http.StatusInternalServerError)
		}
		return
	}

	err = gob.NewEncoder(&buf).Encode(&user)
	if err != nil {
		log.Println(err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	// les paramètre du cookie (exemple)
	cookie := http.Cookie{
		Name:     "exampleCookie",
		Value:    buf.String(),
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	// envoie le cookie au browser
	http.SetCookie(w, &cookie)
	if err != nil {
		log.Println(err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	// status du cookie
	w.Write([]byte("cookie set!"))
}
