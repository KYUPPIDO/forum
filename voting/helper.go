package voting

import (
	"fmt"
	"forum/cookies"
	"net/http"
)

func GetUserID(r *http.Request) (string, error) {
	u, valid := cookies.ValidateAuth(r)
	if !valid || u.Uuid == "" {
		return "", fmt.Errorf("user not authenticated")
	}
	return u.Uuid, nil
}

func clearOppositeVote(postID string, userID string, tableName string) error {
	_, err := db.Exec("DELETE FROM "+tableName+" WHERE post_id = ? AND user_id = ?", postID, userID)
	return err
}
