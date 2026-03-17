package post

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()

	title := r.FormValue("title")
	body := r.FormValue("body")

	// Ouvre la DB
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		fmt.Println("DB open error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer db.Close()

	// Prépare et exécute l'INSERT
	stmt, err := db.Prepare("INSERT INTO post(Creator_id, Post_title, Post_content) VALUES(?,?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer stmt.Close()

	_, err = stmt.Exec("1", title, body)
	if err != nil {
		fmt.Println("DB exec error:", err)
		http.Error(w, "Database error", 500)
		log.Print("New post by : 1")
		log.Print("title:", title)
		log.Print("body:", body)
		return
	}

	fmt.Println("Post inserted:", title, body)
	w.Write([]byte("Post created successfully"))
}
