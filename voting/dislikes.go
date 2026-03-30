package voting

import (
	"net/http"
)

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

	}

	if Disliked == true {
		// Decrement the dislike count for the post
		_, err := db.Exec("DELETE FROM Dislikes WHERE post_id = ? AND user_id = ?", postID, userID)
		if err != nil {
			http.Error(w, "Failed to undislike post", http.StatusInternalServerError)
			return
		}

	}

}
