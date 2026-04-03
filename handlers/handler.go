package handlers

import (
	"log"
	"net/http"
	"forum/users"
)

var Emails []string
var UserNames []string

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {

		email := r.FormValue("email")
		username := r.FormValue("username")
		password1 := r.FormValue("password1")
		password2 := r.FormValue("password2")

		if password1 != password2 {
			log.Print(w, "Passwords do not match")
			return
		}

		for _,Email := range Emails {
			if email == Email {

				return
			}
		}

		for _,User := range UserNames {
			if username == User {

				return
			}
		}

		Emails = append(Emails, email)
		UserNames = append(UserNames, username)

		users.UserRegister(email,username,password1,w,r)
		log.Print(w, "Account created for %s", username)
	}
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	username := ""
	email := ""
	ver := false
	if r.Method == "POST" {
		usernameNemail := r.FormValue("emailNusername")
		logpassword := r.FormValue("password")

<<<<<<< HEAD
<<<<<<< HEAD
=======
>>>>>>> 8977634 (feat: login func)
		for _,verif := range Emails {
			if verif == usernameNemail {
				username = usernameNemail
				ver = true
			}
		}
		for _,verif := range UserNames {
			if verif == usernameNemail {
				email = usernameNemail
				ver = true
			}
		}
<<<<<<< HEAD
		
<<<<<<< HEAD
=======
>>>>>>> 8912480 (feat: login init)
=======
>>>>>>> 8977634 (feat: login func)
=======
		if ver && username != "" {
			users.UserLoginU(usernameNemail,logpassword,w,r)
		} else if ver && email != ""{
			users.UserLoginE(usernameNemail,logpassword,w,r)
		} else {
			
			return
		}
>>>>>>> ca69f43 (feat: login without cookies)

	}
}
