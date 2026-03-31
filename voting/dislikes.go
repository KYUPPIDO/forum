package voting

import (
	"encoding/json"
	"net/http"
)

type DislikeResponse struct {
	Count int `json:"count"`
}

func HandleDislike(w http.ResponseWriter, r *http.Request) {
	Disliked := false

	postID := r.FormValue("post_id")
	userID := r.FormValue("user_id")

	if Disliked == false {
		// Increment the dislike count for the post
		_, err := db.Exec("INSERT INTO Dislikes (post_id, user_id) VALUES (?, ?)", postID, userID)
		if err != nil {
			http.Error(w, "Failed to dislike post", http.StatusInternalServerError)
			return
		}

		Disliked = true

	}

	if Disliked == true {
		// Decrement the dislike count for the post
		_, err := db.Exec("DELETE FROM Dislikes WHERE post_id = ? AND user_id = ?", postID, userID)
		if err != nil {
			http.Error(w, "Failed to undislike post", http.StatusInternalServerError)
			return
		}

		Disliked = false

	}

	// Get the current dislike count for the post
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM Dislikes WHERE post_id = ?", postID).Scan(&count)
	if err != nil {
		http.Error(w, "Failed to get dislike count", http.StatusInternalServerError)
		return
	}

	// Send back the count as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(DislikeResponse{Count: count})
}
