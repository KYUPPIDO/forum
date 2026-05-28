package voting

import (
	"fmt"
	"forum/cookies"
	"net/http"
)

// retrieves the ID helper similar to GetcookieHandler
func GetUserID(r *http.Request) (string, error) {
	userUUID, err := cookies.Read(r, "user_session")

	if err != nil {
		return "", fmt.Errorf("user not authenticated")
	}
	if userUUID == "" {
		return "", fmt.Errorf("user not authenticated")
	}
	return userUUID, nil
}

func clearOppositeVote(postID string, userID string, tableName string) error {
	_, err := db.Exec("DELETE FROM "+tableName+" WHERE post_id = ? AND user_id = ?", postID, userID)
	return err
}