package handlers

import (
	"forum/users"
	"log"
	"net/http"
)

var Emails []string
var UserNames []string

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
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
			if um == username {
				uisused = true
			}
		}
		UserNames = append(UserNames, username)
		Emails = append(Emails, email)
		if eisused || uisused {
			log.Print(w, "Email or username already used")
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if password1 != password2 {
			log.Print(w, "Passwords do not match")
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		users.UserRegister(email, username, password1, w, r)
		log.Print(w, "Account created for %s", username)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	username := ""
	email := ""
	ver := false
	if r.Method == "POST" {
		usernameNemail := r.FormValue("emailNusername")
		logpassword := r.FormValue("password")

		for _,verif := range Emails {
			if verif == usernameNemail {
				email = usernameNemail
				ver = true
			}
		}
		for _,verif := range UserNames {
			if verif == usernameNemail {
				username = usernameNemail
				ver = true
			}
		}
		if ver && username != "" {
			users.UserLoginU(usernameNemail,logpassword,w,r)
		} else if ver && email != ""{
			users.UserLoginE(usernameNemail,logpassword,w,r)
		} else {
			
			return
		}

	}
}
