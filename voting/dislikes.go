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

	if postID == "" {
		http.Error(w, "Missing post_id", http.StatusBadRequest)
		return
	}

	// sends the count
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

	userUUID, err := GetUserID(r)
	if err != nil {
		http.Error(w, "User not authenticated", http.StatusUnauthorized)
		return
	}

	// check user dislike post before
	var existingDislike int
	err = db.QueryRow("SELECT COUNT(*) FROM Dislikes WHERE post_id = ? AND user_id = ?", postID, userUUID).Scan(&existingDislike)
	if err != nil {
		http.Error(w, "Failed to check dislike status", http.StatusInternalServerError)
		return
	}

	// if dilike true then remove if dislike false then add dislike to db
	if existingDislike > 0 {
		_, err := db.Exec("DELETE FROM Dislikes WHERE post_id = ? AND user_id = ?", postID, userUUID)
		if err != nil {
			http.Error(w, "Failed to remove dislike", http.StatusInternalServerError)
			return
		}
	} else {
		if err := clearOppositeVote(postID, userUUID, "Likes"); err != nil {
			http.Error(w, "Failed to clear like", http.StatusInternalServerError)
			return
		}
		_, err := db.Exec("INSERT INTO Dislikes (post_id, user_id) VALUES (?, ?)", postID, userUUID)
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

	// Send Json
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(DislikeResponse{Count: count})
}
