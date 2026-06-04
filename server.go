package main

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/errorpage"
	"forum/handlers"
	"forum/post"
	"forum/voting"
	"log"
	"net/http"
	"os"
	"syscall"
	"time"
	//"forum/users"
)

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lrw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(lrw, r)

		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, lrw.statusCode, time.Since(start))
	})
}

func ResetDatabase() error {

	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	// Multiple statements in one Exec (works with Exec, not Prepare)
	_, err = db.Exec(`
	DELETE FROM post_images;
        DELETE FROM users;
        DELETE FROM post;
		DELETE FROM Comments;
		DELETE FROM Likes;
		DELETE FROM Dislikes;
		UPDATE sqlite_sequence SET seq = 0 WHERE name IN ('users', 'post', 'Comments', 'Post_Categories');
		UPDATE sqlite_sequence SET seq = 0 WHERE name IN ('users', 'post', 'Comments', 'Post_Categories', 'Likes', 'Dislikes');
    `)

	if err != nil {
		return fmt.Errorf("failed to reset database: %v", err)
	}

	log.Println("Database reset successfully.")
	return nil
}

func EnsureImageStorage() error {
	db, err := sql.Open("sqlite3", "./database/forum.db")
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS post_images (
			post_id INTEGER NOT NULL PRIMARY KEY,
			mime_type TEXT NOT NULL DEFAULT '',
			image_data BLOB NOT NULL,
			created_at TEXT NOT NULL DEFAULT (date('now')),
			FOREIGN KEY(post_id) REFERENCES post(Post_id) ON DELETE CASCADE
		);

		INSERT OR IGNORE INTO post_images(post_id, mime_type, image_data)
		SELECT Post_id, '', img
		FROM post
		WHERE img IS NOT NULL AND length(img) > 0;
	`)
	if err != nil {
		return fmt.Errorf("failed to initialize image storage: %v", err)
	}

	return nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	if err := EnsureImageStorage(); err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	ResetDatabase()

	// Serve the main page file that already exists in the project root.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			errorpage.ServeErrorPage(w, http.StatusNotFound, "Page Not Found")
			return
		}
		http.ServeFile(w, r, "index.html")
	})

	//users.UserRegister()

	// Static assets.
	mux.Handle("/icon/", http.StripPrefix("/icon/", http.FileServer(http.Dir("icon"))))
	mux.Handle("/database/", http.StripPrefix("/database/", http.FileServer(http.Dir("database"))))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))
	mux.Handle("/css/", http.FileServer(http.Dir(".")))
	mux.Handle("/javascript/", http.FileServer(http.Dir(".")))
	mux.HandleFunc("/create-post", post.CreatePostHandler)
	mux.HandleFunc("/api/posts", post.GetPostsHandler)
	mux.HandleFunc("/api/post-image", post.GetPostImageHandler)
	mux.HandleFunc("/create-comment", post.CreateCommentHandler)
	mux.HandleFunc("/api/comments", post.GetCommentsHandler)
	mux.HandleFunc("/like", voting.HandleLike)
	mux.HandleFunc("/dislike", voting.HandleDislike)
	mux.HandleFunc("/register", handlers.RegisterHandler)
	mux.HandleFunc("/login", handlers.LoginHandler)
	mux.HandleFunc("/api/me", handlers.MeHandler)
	mux.HandleFunc("/logout", handlers.LogoutHandler)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Forum server starting on http://localhost%s", addr)
	err := http.ListenAndServe(addr, requestLogger(mux))
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			log.Fatalf("port %s is already in use. Stop the other process or run with: PORT=8081 go run .", port)
		}
		log.Fatalf("server stopped with error: %v", err)
	}
}
