package voting

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"forum/cookies"
	"net/http"
)

// retrieves the ID helper similar to GetcookieHandler
func GetUserID(r *http.Request) (string, error) {
	payload, err := cookies.Read(r, "user_session")
	if err != nil || payload == "" {
		return "", fmt.Errorf("user not authenticated")
	}
	
	var u cookies.User
	buf := bytes.NewBufferString(payload)
	if err := gob.NewDecoder(buf).Decode(&u); err != nil {
		return "", fmt.Errorf("invalid session payload")
	}
	if u.Uuid == "" {
		return "", fmt.Errorf("user not authenticated")
	}
	return u.Uuid, nil
}

func clearOppositeVote(postID string, userID string, tableName string) error {
	_, err := db.Exec("DELETE FROM "+tableName+" WHERE post_id = ? AND user_id = ?", postID, userID)
	return err
}
