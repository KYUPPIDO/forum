package handlers

import (
	"bytes"
	"database/sql"
	"encoding/base64"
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

func Write(w http.ResponseWriter, cookie http.Cookie) error {
	// Encode the cookie value using base64.
	cookie.Value = base64.URLEncoding.EncodeToString([]byte(cookie.Value))

	// Check the total length of the cookie contents.
	if len(cookie.String()) > 4096 {
		return bytes.ErrTooLarge
	}

	// Write the cookie
	http.SetCookie(w, &cookie)

	return nil
}

func Read(r *http.Request, name string) (string, error) {
	// Read the cookie
	cookie, err := r.Cookie(name)
	if err != nil {
		return "", err
	}

	// Decode the base64-encoded cookie value. return err if not encoded properly
	value, err := base64.URLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return "", err
	}

	// Return the decoded cookie value.
	return string(value), nil
}
