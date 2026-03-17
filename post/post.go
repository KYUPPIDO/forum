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
	UserID := "1"
	title := r.FormValue("title")
	body := r.FormValue("body")
	categories := r.Form["categories"]
	IDnext := 0

	//categories ID
	General := "1"
	Help := "2"
	Offtopic := "3"
	Gaming := "4"
	Music := "5"
	Tech := "6"
	News := "7"

	Cat_ID := make([]string, 0)
	if len(categories) > 0 {
		for _, cat := range categories {
			switch cat {
			case "general":
				Cat_ID = append(Cat_ID, General)
			case "help":
				Cat_ID = append(Cat_ID, Help)
			case "offtopic":
				Cat_ID = append(Cat_ID, Offtopic)
			case "gaming":
				Cat_ID = append(Cat_ID, Gaming)
			case "music":
				Cat_ID = append(Cat_ID, Music)
			case "tech":
				Cat_ID = append(Cat_ID, Tech)
			case "news":
				Cat_ID = append(Cat_ID, News)
			}
		}
	}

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

	// Exécute l'INSERT
	_, err = stmt.Exec(UserID, title, body)
	if err != nil {
		fmt.Println("DB exec error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	// Récupère le dernier Post_id depuis sqlite_sequence
	err = db.QueryRow("SELECT seq FROM sqlite_sequence WHERE name='post'").Scan(&IDnext)
	if err != nil {
		fmt.Println("DB select seq error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	// Prépare et exécute l'INSERT dans Post_Categorie
	stmt2, err := db.Prepare("INSERT INTO Post_Categories(Cat_id, Post_id) VALUES(?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer stmt2.Close()

	for _, catID := range Cat_ID {
		_, err = stmt2.Exec(catID, IDnext)
		if err != nil {
			fmt.Println("DB exec error:", err)
			http.Error(w, "Database error", 500)
			return
		}
	}

	//log
	log.Print("New post by :", UserID)
	log.Print("title:", title)
	log.Print("body:", body)
	log.Print("categories:", Cat_ID)
	w.Write([]byte("Post created successfully"))
}
