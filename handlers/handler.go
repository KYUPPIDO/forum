package handlers

import (
	"fmt"
	"log"
	"net/http"
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {

		email := r.FormValue("email")
		username := r.FormValue("username")
		password1 := r.FormValue("password1")
		password2 := r.FormValue("password2")

		if password1 != password2 {
			fmt.Fprintf(w, "Passwords do not match")
			return
		}

		log.Print("Email:", email)
		log.Print("Username:", username)
		log.Print("Password:", password1)

		log.Print(w, "Account created for %s", username)
	}
}
