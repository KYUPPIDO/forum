package errorpage

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

type ErrorPageData struct {
	Code    int
	Message string
}

func ServeErrorPage(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)

	// Since current working directory for the server is usually the project root
	tmplPath := filepath.Join("error.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		// Fallback if template parsing fails
		log.Printf("Error parsing error.html: %v", err)
		http.Error(w, message, status)
		return
	}

	data := ErrorPageData{
		Code:    status,
		Message: message,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Printf("Error executing error template: %v", err)
	}
}
