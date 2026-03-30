package voting

import (
	"database/sql"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

type Like struct {
	postID int
	userID int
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

}
