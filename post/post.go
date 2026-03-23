package post

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type PostJSON struct {
	ID         int      `json:"id"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	Author     string   `json:"author"`
	Date       string   `json:"date"`
	Categories []string `json:"categories"`
	Image      string   `json:"image"`
}

func saveUploadedImage(file multipart.File, fileHeader *multipart.FileHeader) (string, error) {
	defer file.Close()

	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".jpg"
	}

	filename := fmt.Sprintf("post_%d%s", time.Now().UnixNano(), ext)
	filepath := filepath.Join("uploads", filename)

	out, err := os.Create(filepath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		return "", err
	}

	return filename, nil
}

func GetPostsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	db, err := sql.Open("sqlite3", "./database/forum.db")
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
		       COALESCE(p.image_path, '') AS image
		FROM post p
		LEFT JOIN logged_users u ON p.Creator_id = u.User_id
		LEFT JOIN Post_Categories pc ON p.Post_id = pc.Post_id
		LEFT JOIN categories c ON pc.Cat_id = c.ID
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

	r.ParseMultipartForm(32 << 20) // 32 MB max upload
	UserID := "1"
	title := r.FormValue("title")
	body := r.FormValue("body")
	categories := r.Form["categories"]
	imagePath := ""
	IDnext := 0

	// Handle image upload if provided
	imageFile, imageHeader, err := r.FormFile("image")
	if err == nil && imageFile != nil {
		imageFilename, err := saveUploadedImage(imageFile, imageHeader)
		if err == nil {
			imagePath = imageFilename
		} else {
			fmt.Println("Image save error:", err)
		}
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
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		fmt.Println("DB open error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer db.Close()

	// Prépare et exécute l'INSERT
	stmt, err := db.Prepare("INSERT INTO post(Creator_id, Post_title, Post_content, image_path) VALUES(?,?,?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer stmt.Close()

	// Exécute l'INSERT
	_, err = stmt.Exec(UserID, title, body, imagePath)
	if err != nil {
		fmt.Println("DB exec error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	// Récupère le dernier Post_id depuis sqlite_sequence
	err = db.QueryRow("SELECT seq FROM sqlite_sequence WHERE name='post'").Scan(&IDnext)
	if err != nil {
		fmt.Println("DB select seq error:", err)
		http.Error(w, "Database error", 500)
		return
	}

	// Prépare et exécute l'INSERT dans Post_Categorie
	stmt2, err := db.Prepare("INSERT INTO Post_Categories(Cat_id, Post_id) VALUES(?,?)")
	if err != nil {
		fmt.Println("DB prepare error:", err)
		http.Error(w, "Database error", 500)
		return
	}
	defer stmt2.Close()

	for _, catID := range Cat_ID {
		_, err = stmt2.Exec(catID, IDnext)
		if err != nil {
			fmt.Println("DB exec error:", err)
			http.Error(w, "Database error", 500)
			return
		}
	}

	//log
	log.Print("New post by :", UserID)
	log.Print("title:", title)
	log.Print("body:", body)
	log.Print("categories:", Cat_ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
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
