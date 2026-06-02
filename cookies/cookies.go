package cookies

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/gob"
	"errors"
	"log"
	"net/http"
)

var secret = []byte("je-suis-un-secret-malicieux-tu-me-vois")

const forumDSN = "file:./database/forum.db?_busy_timeout=10000&_journal_mode=WAL"

type User struct {
	Uuid  string
	TabId string
}

func SetCookieHandler(w http.ResponseWriter, r *http.Request, userID int, tabId string) {

	// opening forum.db
	db, err := sql.Open("sqlite3", forumDSN)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var buf bytes.Buffer
	var user User
	err = db.QueryRow("SELECT uuid FROM users WHERE User_id = ?", userID).Scan(&user.Uuid)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "user not found", http.StatusNotFound)
		} else {
			log.Println(err)
			http.Error(w, "server error", http.StatusInternalServerError)
		}
		return
	}
	user.TabId = tabId

	// cryptage du cookie pour eviter la prise de donée sensible
	err = gob.NewEncoder(&buf).Encode(&user)
	if err != nil {
		log.Println(err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	// les paramètre du cookie (exemple)
	cookie := http.Cookie{
		Name:     "user_session",
		Value:    string(buf.String()),
		Secure:   true,
		Path:     "/",
		MaxAge:   3600,
		SameSite: http.SameSiteLaxMode,
	}

	// use Write to sign and set the cookie so Read can verify it
	if err := Write(w, cookie); err != nil {
		log.Println(err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
}

func Write(w http.ResponseWriter, cookie http.Cookie) error {
	// 1. On encode la valeur d'origine en base64
	b64Value := base64.URLEncoding.EncodeToString([]byte(cookie.Value))

	// 2. On crée une signature HMAC-SHA256 avec notre clé secrète
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(cookie.Name + b64Value)) // On signe le nom + la valeur
	signature := mac.Sum(nil)

	// 3. On attache la signature au cookie (ValeurOriginale.Signature)
	cookie.Value = b64Value + "." + base64.URLEncoding.EncodeToString(signature)

	if len(cookie.String()) > 4096 {
		return errors.New("cookie too large")
	}
	http.SetCookie(w, &cookie)
	return nil
}

func Read(r *http.Request, name string) (string, error) {
	cookie, err := r.Cookie(name)
	if err != nil {
		return "", err
	}

	// 1. On sépare la valeur de la signature (on cherche le point ".")
	parts := bytes.SplitN([]byte(cookie.Value), []byte("."), 2)
	if len(parts) != 2 {
		return "", errors.New("invalid cookie format")
	}

	b64Value := parts[0]
	receivedSignature, err := base64.URLEncoding.DecodeString(string(parts[1]))
	if err != nil {
		return "", err
	}

	// 2. On recalcule la signature pour vérifier si quelqu't'as triché
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(cookie.Name + string(b64Value)))
	expectedSignature := mac.Sum(nil)

	// 3. Comparaison sécurisée contre les attaques temporelles (Time Attacks)
	if !hmac.Equal(receivedSignature, expectedSignature) {
		return "", errors.New("cookie signature invalid (tampered!)")
	}

	// 4. Si c'est bon, on décode la vraie valeur
	value, err := base64.URLEncoding.DecodeString(string(b64Value))
	if err != nil {
		return "", err
	}

	return string(value), nil
}

func ValidateAuth(r *http.Request) (User, bool) {
	var u User
	payload, err := Read(r, "user_session")
	if err != nil || payload == "" {
		return u, false
	}
	buf := bytes.NewBufferString(payload)
	if err := gob.NewDecoder(buf).Decode(&u); err != nil || u.Uuid == "" {
		return u, false
	}
	
	reqTabID := r.Header.Get("X-Tab-Id")
	if reqTabID == "" {
		reqTabID = r.FormValue("tab_id")
	}
	
	if u.TabId != reqTabID {
		return u, false
	}
	return u, true
}
