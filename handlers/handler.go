package handlers

import (
	"fmt"
	"log"
	"net/http"
	"forum/users"
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Print("a")

	if r.Method == "POST" {

		email := r.FormValue("email")
		username := r.FormValue("username")
		password1 := r.FormValue("password1")
		password2 := r.FormValue("password2")

		if password1 != password2 {
			log.Print(w, "Passwords do not match")
			return
		}

		users.UserRegister(email,username,password1,w,r)
		log.Print(w, "Account created for %s", username)
	}
}
