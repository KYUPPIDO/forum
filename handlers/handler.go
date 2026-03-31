package handlers

import (
	"fmt"
	"log"
	"net/http"
	"forum/users"
)

var Emails []string
var UserNames []string

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Print("a")

	if r.Method == "POST" {

		email := r.FormValue("email")
		username := r.FormValue("username")
		password1 := r.FormValue("password1")
		password2 := r.FormValue("password2")
		eisused := false
		uisused := false
		for _, em := range Emails {
			if em == email {
				eisused = true
			}
		}
		for _, um := range UserNames {
			if um == email {
				uisused = true
			}
		}
		if eisused {
			return
		}
		if uisused {
			return
		}
		UserNames = append(UserNames, username)
		Emails = append(Emails, email)

		if password1 != password2 {
			log.Print(w, "Passwords do not match")
			return
		}

		users.UserRegister(email,username,password1,w,r)
		log.Print(w, "Account created for %s", username)
	}
}
