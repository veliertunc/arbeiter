package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

func (a *App) signUp(w http.ResponseWriter, r *http.Request) {
	var in signUpRequest
	if !decode(w, r, &in) {
		return
	}
	email, e := NormalizeEmail(in.Email)
	if e != nil || !ValidPassword(in.Password) || utf8.RuneCountInString(in.Name) > 100 {
		writeJSON(w, 400, message{"valid email, password (12–72 bytes), and name are required"})
		return
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if e != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	id := newID()
	_, e = a.db.ExecContext(r.Context(), `INSERT INTO users(id,email,password_hash,name) VALUES($1,$2,$3,$4)`, id, email, string(hash), strings.TrimSpace(in.Name))
	if e != nil {
		writeJSON(w, 409, message{"account could not be created"})
		return
	}
	a.audit(r.Context(), id, id, "", "account.created")
	a.log.Info("account created", "user_id", id)
	writeJSON(w, 201, identity{ID: id, Email: email, Name: strings.TrimSpace(in.Name), HasPassword: true})
}

func (a *App) signIn(w http.ResponseWriter, r *http.Request) {
	var in signInRequest
	if !decode(w, r, &in) {
		return
	}
	email, e := NormalizeEmail(in.Email)
	if e != nil || len(in.Password) > 72 {
		writeJSON(w, 401, message{"invalid email or password"})
		return
	}
	a.passwordSignIn(w, r, `SELECT id::text,password_hash FROM users WHERE email=$1 AND disabled_at IS NULL`, email, a.passwordBucket(email), in.Password, "invalid email or password")
}

// passwordSignIn checks a password for the account that query finds by login. A missing account
// and one without a password answer exactly like a wrong password.
func (a *App) passwordSignIn(w http.ResponseWriter, r *http.Request, query, login, bucket, password, failure string) {
	if limited, retry := a.countAttempt(r.Context(), bucket, passwordAttemptLimit, passwordAttemptWindow); limited {
		tooManyRequests(w, retry)
		return
	}
	var id string
	var stored sql.NullString
	e := a.db.QueryRowContext(r.Context(), query, login).Scan(&id, &stored)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		a.log.Error("look up account", "error", e)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	hash := a.decoyHash
	if stored.Valid {
		hash = []byte(stored.String)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil || !stored.Valid {
		writeJSON(w, 401, message{failure})
		return
	}
	a.clearAttempts(r.Context(), bucket)
	a.openSession(w, r, id, false)
}

// recentSignIn is how long after signing in an account without a password may confirm sensitive actions.
const recentSignIn = 10 * time.Minute

// confirmIdentity re-checks the signed-in user before a sensitive action: by password, or by a
// recent sign-in when the account has none.
func (a *App) confirmIdentity(w http.ResponseWriter, r *http.Request, password string) bool {
	u := current(r)
	if !u.HasPassword {
		var recent bool
		e := a.db.QueryRowContext(r.Context(), `SELECT created_at>now()-make_interval(secs=>$2) FROM sessions WHERE id=$1`, r.Context().Value(sessionKey), recentSignIn.Seconds()).Scan(&recent)
		if e != nil {
			writeJSON(w, 500, message{"internal error"})
			return false
		}
		if !recent {
			writeJSON(w, 403, message{"sign out and in again, then retry within 10 minutes"})
		}
		return recent
	}
	login := u.Email
	if login == "" {
		login = "@" + u.Username
	}
	bucket := a.passwordBucket(login)
	if limited, retry := a.countAttempt(r.Context(), bucket, passwordAttemptLimit, passwordAttemptWindow); limited {
		tooManyRequests(w, retry)
		return false
	}
	var hash string
	if a.db.QueryRowContext(r.Context(), `SELECT password_hash FROM users WHERE id=$1`, u.ID).Scan(&hash) != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		writeJSON(w, 401, message{"invalid password"})
		return false
	}
	a.clearAttempts(r.Context(), bucket)
	return true
}
