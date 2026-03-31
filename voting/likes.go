package voting

import (
	"database/sql"
	"encoding/json"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

type Like struct {
	postID int
	userID int
}

type LikeResponse struct {
	Count int `json:"count"`
}

const forumDSN = "file:./database/forum.db?_busy_timeout=10000&_journal_mode=WAL"

var db *sql.DB

func init() {
	var err error
	db, err = sql.Open("sqlite3", forumDSN)
	if err != nil {
		panic(err)
	}
}

func HandleLike(w http.ResponseWriter, r *http.Request) {
	Liked := false
	postID := r.FormValue("post_id")
	userID := r.FormValue("user_id")

	if Liked == false {
		// Increment the like count for the post
		_, err := db.Exec("INSERT INTO Likes (post_id, user_id) VALUES (?, ?)", postID, userID)
		if err != nil {
			http.Error(w, "Failed to like post", http.StatusInternalServerError)
			return
		}

	}

	if Liked == true {
		// Decrement the like count for the post
		_, err := db.Exec("DELETE FROM Likes WHERE post_id = ? AND user_id = ?", postID, userID)
		if err != nil {
			http.Error(w, "Failed to unlike post", http.StatusInternalServerError)
			return
		}

	}

	// Get the current like count for the post
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM Likes WHERE post_id = ?", postID).Scan(&count)
	if err != nil {
		http.Error(w, "Failed to get like count", http.StatusInternalServerError)
		return
	}

	// Send back the count as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LikeResponse{Count: count})
}
