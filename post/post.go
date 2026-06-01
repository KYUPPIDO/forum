package post

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"forum/voting"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

const forumDSN = "file:./database/forum.db?_busy_timeout=10000&_journal_mode=WAL"

func isAllowedImageMIME(mime string) bool {
	switch mime {
	case "image/jpeg", "image/png", "image/gif", "image/webp", "image/bmp":
		return true
	default:
		return false
	}
}

type PostJSON struct {
	ID         int      `json:"id"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	Author     string   `json:"author"`
	Date       string   `json:"date"`
	Categories []string `json:"categories"`
	Image      string   `json:"image"`
}

func GetPostsHandler(w http.ResponseWriter, r *http.Request) {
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

	rows, err := db.Query(`
		SELECT p.Post_id, p.Post_title, p.Post_content,
		       COALESCE(u.username, 'unknown') AS author,
		       p.created_at,
		       COALESCE(GROUP_CONCAT(c.name, ','), '') AS categories,
		       CASE WHEN pi.post_id IS NOT NULL
		            THEN '/api/post-image?post_id=' || p.Post_id
		            ELSE ''
		       END AS image_url
		FROM post p
		LEFT JOIN users u ON p.Creator_id = u.User_id
		LEFT JOIN Post_Categories pc ON p.Post_id = pc.Post_id
		LEFT JOIN categories c ON pc.Cat_id = c.ID
		LEFT JOIN post_images pi ON p.Post_id = pi.post_id
		GROUP BY p.Post_id
		ORDER BY p.Post_id DESC`)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := make([]PostJSON, 0)
	for rows.Next() {
		var p PostJSON
		var cats string
		if err := rows.Scan(&p.ID, &p.Title, &p.Body, &p.Author, &p.Date, &cats, &p.Image); err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if cats != "" {
			p.Categories = strings.Split(cats, ",")
		} else {
			p.Categories = []string{}
		}
		posts = append(posts, p)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		http.Error(w, "Encode error", http.StatusInternalServerError)
	}
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ouverture unique de la DB
	db, err := sql.Open("sqlite3", forumDSN)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	// Récupération de l'UUID de l'utilisateur via le cookie
	userUUID, err := voting.GetUserID(r)
	if err != nil {
		log.Print("GetUserID error:", err)
		http.Error(w, "User not authenticated", http.StatusUnauthorized)
		return
	}
	log.Print("userUUID:", userUUID)

	// Résolution de l'UUID en user_ID numérique
	var UserID string
	if err := db.QueryRow("SELECT user_ID FROM users WHERE uuid = ?", userUUID).Scan(&UserID); err != nil {
		log.Print("QueryRow error:", err, " for uuid:", userUUID)
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}
	log.Print("UserID resolved:", UserID)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	body := r.FormValue("body")
	categories := r.Form["categories"]
	var imageBlob []byte

	// Lecture de l'image si fournie
	file, fileHeader, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		imageBlob, err = io.ReadAll(file)
		if err != nil {
			fmt.Println("Image read error:", err)
			http.Error(w, "Failed to read image", http.StatusInternalServerError)
			return
		}

		if len(imageBlob) == 0 {
			http.Error(w, "Empty image file", http.StatusBadRequest)
			return
		}

		mime := http.DetectContentType(imageBlob)
		if !isAllowedImageMIME(mime) {
			http.Error(w, "Unsupported file type. Allowed: jpg, png, gif, webp, bmp", http.StatusBadRequest)
			return
		}

		log.Print("Image uploaded: ", fileHeader.Filename, " Size: ", len(imageBlob))
	} else if !errors.Is(err, http.ErrMissingFile) {
		http.Error(w, "Invalid image upload", http.StatusBadRequest)
		return
	}

	// Correspondance catégorie -> ID
	categoryMap := map[string]string{
		"general":  "1",
		"help":     "2",
		"offtopic": "3",
		"gaming":   "4",
		"music":    "5",
		"tech":     "6",
		"news":     "7",
	}

	Cat_ID := make([]string, 0)
	for _, cat := range categories {
		if id, ok := categoryMap[cat]; ok {
			Cat_ID = append(Cat_ID, id)
		}
	}

	// Transaction
	tx, err := db.Begin()
	if err != nil {
		fmt.Println("DB begin error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// INSERT du post
	stmt, err := tx.Prepare("INSERT INTO post(Creator_id, Post_title, Post_content) VALUES(?,?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	result, err := stmt.Exec(UserID, title, body)
	if err != nil {
		fmt.Println("DB exec error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	postID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("DB last insert id error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// INSERT de l'image si présente
	if len(imageBlob) > 0 {
		mime := http.DetectContentType(imageBlob)
		stmtImg, err := tx.Prepare("INSERT INTO post_images(post_id, mime_type, image_data) VALUES(?,?,?)")
		if err != nil {
			fmt.Println("DB prepare image error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		defer stmtImg.Close()

		_, err = stmtImg.Exec(postID, mime, imageBlob)
		if err != nil {
			fmt.Println("DB exec image error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	// INSERT des catégories
	stmt2, err := tx.Prepare("INSERT INTO Post_Categories(Cat_id, Post_id) VALUES(?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer stmt2.Close()

	for _, catID := range Cat_ID {
		_, err = stmt2.Exec(catID, postID)
		if err != nil {
			fmt.Println("DB exec error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		fmt.Println("DB commit error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	log.Print("New post by :", UserID)
	log.Print("title:", title)
	log.Print("body:", body)
	log.Print("categories:", Cat_ID)
	if len(imageBlob) > 0 {
		log.Print("image size:", len(imageBlob))
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func GetPostImageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "Missing post_id", http.StatusBadRequest)
		return
	}

	if _, err := strconv.Atoi(postID); err != nil {
		http.Error(w, "Invalid post_id", http.StatusBadRequest)
		return
	}

	db, err := sql.Open("sqlite3", forumDSN)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var mimeType string
	var imageData []byte
	err = db.QueryRow("SELECT mime_type, image_data FROM post_images WHERE post_id = ?", postID).Scan(&mimeType, &imageData)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if mimeType == "" {
		mimeType = http.DetectContentType(imageData)
	}

	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(imageData)
}
