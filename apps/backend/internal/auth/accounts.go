package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

// identityColumns selects an identity from users u, in the order scanIdentity reads it.
const identityColumns = `u.id::text,COALESCE(u.email,''),u.name,u.email_verified,COALESCE(u.username,''),COALESCE(u.phone,''),u.password_hash IS NOT NULL`

func scanIdentity(u *identity) []any {
	return []any{&u.ID, &u.Email, &u.Name, &u.Verified, &u.Username, &u.Phone, &u.HasPassword}
}

// openSession signs a user in and answers with their profile: 201 for a new account, 200 otherwise.
func (a *App) openSession(w http.ResponseWriter, r *http.Request, userID string, created bool) {
	var u identity
	err := a.db.QueryRowContext(r.Context(), `SELECT `+identityColumns+` FROM users u WHERE u.id=$1 AND u.disabled_at IS NULL`, userID).Scan(scanIdentity(&u)...)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, 401, message{"account is not available"})
		return
	}
	var token string
	if err == nil {
		token, err = a.newSession(r.Context(), userID)
	}
	if err != nil {
		a.log.Error("create session", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	status := 200
	if created {
		status = 201
		a.audit(r.Context(), userID, userID, "", "account.created")
		a.log.Info("account created", "user_id", userID)
	}
	setCookie(w, token, a.secure)
	a.audit(r.Context(), userID, userID, "", "session.created")
	writeJSON(w, status, u)
}

// externalProfile is what a social provider or wallet proved about a person.
type externalProfile struct {
	subject string
	// email is set only when the provider states that the address is verified.
	email string
	name  string
}

// signInExternal signs in the owner of a social account or wallet, creating the user the first time.
//
// It never attaches the identity to an existing user with the same email: either side could
// have been registered by someone who does not control the address.
func (a *App) signInExternal(w http.ResponseWriter, r *http.Request, provider string, p externalProfile) {
	ctx := r.Context()
	var userID string
	err := a.db.QueryRowContext(ctx, `SELECT user_id::text FROM user_identities WHERE provider=$1 AND subject=$2`, provider, p.subject).Scan(&userID)
	if err == nil {
		a.openSession(w, r, userID, false)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		a.log.Error("look up identity", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	userID = newID()
	err = a.createExternal(ctx, userID, provider, p)
	if constraint := uniqueViolation(err); constraint == "users_email_key" {
		writeJSON(w, 409, message{"an account with this email already exists; sign in the way you did before"})
		return
	} else if constraint != "" {
		writeJSON(w, 409, message{"account could not be created"})
		return
	}
	if err != nil {
		a.log.Error("create account", "provider", provider, "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	a.openSession(w, r, userID, true)
}

func (a *App) createExternal(ctx context.Context, userID, provider string, p externalProfile) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO users(id,email,email_verified,name) VALUES($1,NULLIF($2,''),$2<>'',$3)`, userID, p.email, p.name); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO user_identities(provider,subject,user_id) VALUES($1,$2,$3)`, provider, p.subject, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// uniqueViolation returns the violated constraint, or "" for any other error.
func uniqueViolation(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return pg.ConstraintName
	}
	return ""
}

// displayName makes a name received from a provider safe to store.
func displayName(name string) string {
	name = strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(name, ""), "\x00", ""))
	if utf8.RuneCountInString(name) > 100 {
		name = strings.TrimSpace(string([]rune(name)[:100]))
	}
	return name
}

type setEmailRequest struct {
	Email string `json:"email"`
	// Required when the account has a password.
	Password string `json:"password,omitempty"`
}

// setEmail adds or corrects the address of an account that has not verified one yet.
func (a *App) setEmail(w http.ResponseWriter, r *http.Request) {
	var in setEmailRequest
	if !decode(w, r, &in) {
		return
	}
	email, err := NormalizeEmail(in.Email)
	if err != nil {
		writeJSON(w, 400, message{"valid email required"})
		return
	}
	u := current(r)
	if u.Verified {
		writeJSON(w, 409, message{"a verified email address cannot be changed"})
		return
	}
	if !a.confirmIdentity(w, r, in.Password) {
		return
	}
	changed, err := a.replaceEmail(r.Context(), u.ID, email)
	if uniqueViolation(err) != "" || err == nil && !changed {
		writeJSON(w, 409, message{"email address could not be used"})
		return
	}
	if err != nil {
		a.log.Error("set email", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	a.audit(r.Context(), u.ID, u.ID, "", "account.email.changed")
	u.Email = email
	// The address is saved either way; the client can ask for another email if this one fails.
	if err = a.issueActionToken(r.Context(), u.ID, "verify"); err != nil {
		a.log.Error("verification delivery failed", "user_id", u.ID, "error", err)
	}
	writeJSON(w, 200, u)
}

func (a *App) replaceEmail(ctx context.Context, userID, email string) (bool, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE users SET email=$1,updated_at=now() WHERE id=$2 AND NOT email_verified`, email, userID)
	if err != nil {
		return false, err
	}
	// Tokens sent to the previous address must not verify the new one.
	if _, err = tx.ExecContext(ctx, `UPDATE action_tokens SET consumed_at=now() WHERE user_id=$1 AND consumed_at IS NULL`, userID); err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, tx.Commit()
}
