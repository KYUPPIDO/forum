package post

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	UserID := "1"
	title := r.FormValue("title")
	body := r.FormValue("body")
	categories := r.Form["categories"]
	var imageBlob []byte

	// Read image file if provided
	file, fileHeader, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		imageBlob, err = io.ReadAll(file)
		if err != nil {
			fmt.Println("Image read error:", err)
			http.Error(w, "Failed to read image", 500)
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

	//categories ID
	General := "1"
	Help := "2"
	Offtopic := "3"
	Gaming := "4"
	Music := "5"
	Tech := "6"
	News := "7"

	Cat_ID := make([]string, 0)
	if len(categories) > 0 {
		for _, cat := range categories {
			switch cat {
			case "general":
				Cat_ID = append(Cat_ID, General)
			case "help":
				Cat_ID = append(Cat_ID, Help)
			case "offtopic":
				Cat_ID = append(Cat_ID, Offtopic)
			case "gaming":
				Cat_ID = append(Cat_ID, Gaming)
			case "music":
				Cat_ID = append(Cat_ID, Music)
			case "tech":
				Cat_ID = append(Cat_ID, Tech)
			case "news":
				Cat_ID = append(Cat_ID, News)
			}
		}
	}

	// Ouvre la DB
	db, err := sql.Open("sqlite3", forumDSN)
	if err != nil {
		fmt.Println("DB open error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		fmt.Println("DB begin error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer tx.Rollback()

	// Prépare et exécute l'INSERT du post (sans image)
	stmt, err := tx.Prepare("INSERT INTO post(Creator_id, Post_title, Post_content) VALUES(?,?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer stmt.Close()

	result, err := stmt.Exec(UserID, title, body)
	if err != nil {
		fmt.Println("DB exec error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	postID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("DB last insert id error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	if len(imageBlob) > 0 {
		mime := http.DetectContentType(imageBlob)
		stmtImg, err := tx.Prepare("INSERT INTO post_images(post_id, mime_type, image_data) VALUES(?,?,?)")
		if err != nil {
			fmt.Println("DB prepare image error:", err)
			http.Error(w, "Database error", 500)
			return
		}
		defer stmtImg.Close()

		_, err = stmtImg.Exec(postID, mime, imageBlob)
		if err != nil {
			fmt.Println("DB exec image error:", err)
			http.Error(w, "Database error", 500)
			return
		}
	}

	// Prépare et exécute l'INSERT dans Post_Categorie
	stmt2, err := tx.Prepare("INSERT INTO Post_Categories(Cat_id, Post_id) VALUES(?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer stmt2.Close()

	for _, catID := range Cat_ID {
		_, err = stmt2.Exec(catID, postID)
		if err != nil {
			fmt.Println("DB exec error:", err)
			http.Error(w, "Database error", 500)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		fmt.Println("DB commit error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	//log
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

/*

<!-- Post -->
<div class="post">
        <div class="post-header">
          <div class="avatar"></div>
          <span class="post-author">newuser_23</span>
          <span class="community">f/help</span>
          <span class="post-time">&middot; 5 h ago</span>
          <div class="post-categories">
            <span class="post-cat">Help</span>
          </div>
        </div>
        <h3>How do I reset my password?</h3>
        <p class="post-body">I forgot my password and the reset email never arrived. Has anyone else had this issue? Any workarounds?</p>
        <div class="post-actions">
          <div class="vote-group">
            <button class="vote-btn upvote" title="Like"><img src="icon/thumbsupempty.svg" alt="Like" class="vote-icon"></button>
            <span class="vote-count">234</span>
            <button class="vote-btn downvote" title="Dislike"><img src="icon/thumbsdownempty.svg" alt="Dislike" class="vote-icon"></button>
          </div>
            <button class="action-btn"><img src="icon/comment.svg" alt="Comments" class="vote-icon"> 18</button>
       </div>

			<!-- comment -->
           <div class="comment">
              <div class="comment-header">
                <div class="comment-avatar"></div>
                <span class="comment-author">dave_m</span>
                <span class="comment-time">&middot; 8 h ago</span>
              </div>
              <p class="comment-body">Quick question &mdash; where do I find the rules for each community?</p>
              <div class="comment-actions">
                <div class="vote-group vote-group-sm">
                  <button class="vote-btn upvote" title="Like"><img src="icon/thumbsupempty.svg" alt="Like" class="vote-icon"></button>
                  <span class="vote-count">5</span>
                  <button class="vote-btn downvote" title="Dislike"><img src="icon/thumbsdownempty.svg" alt="Dislike" class="vote-icon"></button>
                </div>
                <button class="comment-reply-btn">Reply</button>
              </div>
            </div>

            <!-- Add comment form -->
            <div class="add-comment logged-in-only">
              <div class="comment-avatar"></div>
              <form class="comment-form">
                <input type="text" placeholder="Add a comment..." class="comment-input">
                <button type="submit" class="btn-comment-submit">&#10148;</button>
              </form>
            </div>
          </div>
        </div>
      </div>
*/
