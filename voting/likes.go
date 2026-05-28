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
	ID   int `json:"id,omitempty"`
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
	postID := r.URL.Query().Get("post_id")

	if postID == "" {
		http.Error(w, "Missing post_id", http.StatusBadRequest)
		return
	}

	// return the count of likes 
	if r.Method == "GET" {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM Likes WHERE post_id = ?", postID).Scan(&count)
		if err != nil {
			http.Error(w, "Failed to get like count", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(LikeResponse{Count: count})
		return
	}

	userUUID, err := GetUserID(r)
	if err != nil {
		http.Error(w, "User not authenticated", http.StatusUnauthorized)
		return
	}

	// check if user liked post before 
	var existingLike int
	err = db.QueryRow("SELECT COUNT(*) FROM Likes WHERE post_id = ? AND user_id = ?", postID, userUUID).Scan(&existingLike)
	if err != nil {
		http.Error(w, "Failed to check like status", http.StatusInternalServerError)
		return
	}
	// user already like so remove like else add like in db
	if existingLike > 0 {
		_, err := db.Exec("DELETE FROM Likes WHERE post_id = ? AND user_id = ?", postID, userUUID)
		if err != nil {
			http.Error(w, "Failed to unlike post", http.StatusInternalServerError)
			return
		}
	} else {
		if err := clearOppositeVote(postID, userUUID, "Dislikes"); err != nil {
			http.Error(w, "Failed to clear dislike", http.StatusInternalServerError)
			return
		}
		_, err := db.Exec("INSERT INTO Likes (post_id, user_id) VALUES (?, ?)", postID, userUUID)
		if err != nil {
			http.Error(w, "Failed to like post", http.StatusInternalServerError)
			return
		}
	}

	// Get the current like count for the post
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM Likes WHERE post_id = ?", postID).Scan(&count)
	if err != nil {
		http.Error(w, "Failed to get like count", http.StatusInternalServerError)
		return
	}

	// Send count to js as json
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LikeResponse{Count: count})
}
