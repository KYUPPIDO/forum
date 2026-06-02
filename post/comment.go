package post

import (
	"database/sql"
	"encoding/json"
	"forum/voting"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

type CommentJSON struct {
	ID      int    `json:"id"`
	PostID  int    `json:"post_id"`
	Content string `json:"content"`
	Author  string `json:"author"`
	Date    string `json:"date"`
}

func GetCommentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	db, err := sql.Open("sqlite3", forumDSN)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	postID := r.URL.Query().Get("post_id")

	var rows *sql.Rows
	if postID != "" {
		rows, err = db.Query(`
			SELECT c.Comment_id, c.Linked_post, c.Comment_content,
			       COALESCE(u.username, 'unknown') AS author,
			       c.created_at
			FROM Comments c
			LEFT JOIN users u ON c.Creator_id = u.User_id
			WHERE c.Linked_post = ?
			ORDER BY c.Comment_id DESC`, postID)
	} else {
		rows, err = db.Query(`
			SELECT c.Comment_id, c.Linked_post, c.Comment_content,
			       COALESCE(u.username, 'unknown') AS author,
			       c.created_at
			FROM Comments c
			LEFT JOIN users u ON c.Creator_id = u.User_id
			ORDER BY c.Comment_id DESC`)
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	comments := make([]CommentJSON, 0)
	for rows.Next() {
		var c CommentJSON
		if err := rows.Scan(&c.ID, &c.PostID, &c.Content, &c.Author, &c.Date); err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		comments = append(comments, c)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(comments); err != nil {
		http.Error(w, "Encode error", http.StatusInternalServerError)
	}
}

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()
	// Verify User via cookie
	userUUID, err := voting.GetUserID(r)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	dbAuth, err := sql.Open("sqlite3", forumDSN)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer dbAuth.Close()

	var userID string
	if err := dbAuth.QueryRow("SELECT user_ID FROM users WHERE uuid = ?", userUUID).Scan(&userID); err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	postID := r.FormValue("post_id")
	content := r.FormValue("content")

	if postID == "" || content == "" {
		http.Error(w, "Missing post_id or content", http.StatusBadRequest)
		return
	}

	db, err := sql.Open("sqlite3", forumDSN)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	stmt, err := db.Prepare("INSERT INTO Comments( Creator_id, Linked_post, Comment_content) VALUES(?,?,?)")
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	_, err = stmt.Exec(userID, postID, content)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	log.Print("New comment by:", userID)
	log.Print("post_id:", postID)
	log.Print("content:", content)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
