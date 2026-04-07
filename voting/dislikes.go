package voting

import (
	"encoding/json"
	"net/http"
)

type DislikeResponse struct {
	Count int `json:"count"`
}

func HandleDislike(w http.ResponseWriter, r *http.Request) {
	postID := r.URL.Query().Get("post_id")
	userID := r.URL.Query().Get("user_id")

	if postID == "" || userID == "" {
		http.Error(w, "Missing post_id or user_id", http.StatusBadRequest)
		return
	}

	// GET request - just return the count
	if r.Method == "GET" {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM Dislikes WHERE post_id = ?", postID).Scan(&count)
		if err != nil {
			http.Error(w, "Failed to get dislike count", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(DislikeResponse{Count: count})
		return
	}

	// POST request - toggle dislike
	// Check if user already disliked this post
	var existingDislike int
	err := db.QueryRow("SELECT COUNT(*) FROM Dislikes WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&existingDislike)
	if err != nil {
		http.Error(w, "Failed to check dislike status", http.StatusInternalServerError)
		return
	}

	if existingDislike > 0 {
		// User already disliked - remove the dislike
		_, err := db.Exec("DELETE FROM Dislikes WHERE post_id = ? AND user_id = ?", postID, userID)
		if err != nil {
			http.Error(w, "Failed to remove dislike", http.StatusInternalServerError)
			return
		}
	} else {
		// User hasn't disliked - add the dislike
		_, err := db.Exec("INSERT INTO Dislikes (post_id, user_id) VALUES (?, ?)", postID, userID)
		if err != nil {
			http.Error(w, "Failed to dislike post", http.StatusInternalServerError)
			return
		}
	}

	// Get the current dislike count for the post
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM Dislikes WHERE post_id = ?", postID).Scan(&count)
	if err != nil {
		http.Error(w, "Failed to get dislike count", http.StatusInternalServerError)
		return
	}

	// Send back the count as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(DislikeResponse{Count: count})
}
