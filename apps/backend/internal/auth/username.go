package auth

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var usernamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{2,29}$`)

// NormalizeUsername validates a username and returns its trimmed lowercase form.
func NormalizeUsername(v string) (string, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if !usernamePattern.MatchString(v) {
		return "", errors.New("invalid username")
	}
	return v, nil
}

type usernameSignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name,omitempty"`
}

type usernameSignInRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *App) signUpWithUsername(w http.ResponseWriter, r *http.Request) {
	if !a.methods.username {
		writeJSON(w, 404, message{"username sign-up is not enabled"})
		return
	}
	var in usernameSignUpRequest
	if !decode(w, r, &in) {
		return
	}
	username, e := NormalizeUsername(in.Username)
	if e != nil || !ValidPassword(in.Password) || utf8.RuneCountInString(in.Name) > 100 {
		writeJSON(w, 400, message{"username (3–30 letters, digits, or underscores, starting with a letter) and password (12–72 bytes) are required"})
		return
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if e != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	id := newID()
	_, e = a.db.ExecContext(r.Context(), `INSERT INTO users(id,username,password_hash,name) VALUES($1,$2,$3,$4)`, id, username, string(hash), strings.TrimSpace(in.Name))
	if uniqueViolation(e) != "" {
		writeJSON(w, 409, message{"username is taken"})
		return
	}
	if e != nil {
		a.log.Error("create account", "error", e)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	a.openSession(w, r, id, true)
}

func (a *App) signInWithUsername(w http.ResponseWriter, r *http.Request) {
	var in usernameSignInRequest
	if !decode(w, r, &in) {
		return
	}
	username, e := NormalizeUsername(in.Username)
	if e != nil || len(in.Password) > 72 {
		writeJSON(w, 401, message{"invalid username or password"})
		return
	}
	a.passwordSignIn(w, r, `SELECT id::text,password_hash FROM users WHERE username=$1 AND disabled_at IS NULL`, username, a.passwordBucket("@"+username), in.Password, "invalid username or password")
}
