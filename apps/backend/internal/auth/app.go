package auth

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type App struct {
	db       *sql.DB
	log      *slog.Logger
	secure   bool
	origin   string
	tokenKey []byte
	// decoyHash is compared when an account does not exist, so both cases take equally long.
	decoyHash  []byte
	methods    signUpMethods
	http       *http.Client
	background sync.WaitGroup
}

// SetHTTPClient replaces the client used to reach OAuth providers, Twilio, and the Base RPC.
func (a *App) SetHTTPClient(client *http.Client) { a.http = client }

// Wait blocks until background work, such as sending password-reset emails, has finished.
func (a *App) Wait() { a.background.Wait() }

type ctxKey string

const identityKey ctxKey = "identity"
const sessionKey ctxKey = "session_id"

type message struct {
	Message string `json:"message"`
}

func New(db *sql.DB, logger *slog.Logger) (*App, error) {
	secret := strings.TrimSpace(os.Getenv("TOKEN_PEPPER"))
	if len(secret) < 32 {
		return nil, fmt.Errorf("TOKEN_PEPPER must contain at least 32 characters")
	}
	if logger == nil {
		logger = slog.Default()
	}
	secure := strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true")
	origin := strings.TrimRight(os.Getenv("APP_ORIGIN"), "/")
	if os.Getenv("APP_ENV") != "development" {
		if !secure {
			return nil, fmt.Errorf("COOKIE_SECURE=true is required outside development")
		}
		u, err := url.Parse(origin)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			return nil, fmt.Errorf("APP_ORIGIN must be an https origin")
		}
		for _, key := range []string{"SMTP_HOST", "SMTP_PORT", "SMTP_FROM"} {
			if strings.TrimSpace(os.Getenv(key)) == "" {
				return nil, fmt.Errorf("%s is required outside development", key)
			}
		}
		if _, err := mail.ParseAddress(os.Getenv("SMTP_FROM")); err != nil {
			return nil, fmt.Errorf("SMTP_FROM must be a valid email address")
		}
	}
	for _, raw := range strings.Split(os.Getenv("TRUSTED_PROXY_CIDRS"), ",") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(strings.TrimSpace(raw)); err != nil {
			return nil, fmt.Errorf("invalid TRUSTED_PROXY_CIDRS entry")
		}
	}
	if port := strings.TrimSpace(os.Getenv("SMTP_PORT")); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 {
			return nil, fmt.Errorf("SMTP_PORT must be between 1 and 65535")
		}
	}
	methods, err := loadSignUpMethods(origin, os.Getenv("APP_ENV") == "development")
	if err != nil {
		return nil, err
	}
	// Provider endpoints are fixed, so a redirect is never expected and could leak credentials.
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	decoyHash, err := bcrypt.GenerateFromPassword([]byte(newID()), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("prepare password hashing: %w", err)
	}
	return &App{db: db, log: logger, secure: secure, origin: origin, tokenKey: []byte(secret), decoyHash: decoyHash, methods: methods, http: client}, nil
}

func (a *App) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		// Providers send browsers here from their own origin, and the flow's state protects it.
		callback := isOAuthCallback(r.URL.Path)
		if a.origin != "" && !callback {
			if r.Header.Get("Origin") == a.origin {
				w.Header().Set("Access-Control-Allow-Origin", a.origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			} else if r.Header.Get("Origin") != "" {
				writeJSON(w, 403, message{"origin not allowed"})
				return
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		if r.URL.Path != "/health/live" && r.URL.Path != "/health/ready" {
			if limited, retry := a.rateLimited(r); limited {
				tooManyRequests(w, retry)
				return
			}
			if !callback && r.Header.Get("Content-Type") != "" && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				writeJSON(w, 415, message{"application/json required"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) authenticated(fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, e := r.Cookie("session")
		if e != nil {
			writeJSON(w, 401, message{"authentication required"})
			return
		}
		hash := a.hash(cookie.Value)
		var u identity
		var sessionID string
		var expires time.Time
		e = a.db.QueryRowContext(r.Context(), `SELECT `+identityColumns+`,s.expires_at,s.id::text FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND u.disabled_at IS NULL`, hash).Scan(append(scanIdentity(&u), &expires, &sessionID)...)
		if e != nil || time.Now().After(expires) {
			clearCookie(w, a.secure)
			writeJSON(w, 401, message{"authentication required"})
			return
		}
		ctx := context.WithValue(r.Context(), identityKey, u)
		ctx = context.WithValue(ctx, sessionKey, sessionID)
		fn(w, r.WithContext(ctx))
	}
}

// verified admits signed-in users who have proved that they control their email address.
func (a *App) verified(fn http.HandlerFunc) http.HandlerFunc {
	return a.authenticated(func(w http.ResponseWriter, r *http.Request) {
		if !current(r).Verified {
			writeJSON(w, 403, message{"verify your email address first"})
			return
		}
		fn(w, r)
	})
}

func current(r *http.Request) identity {
	v, _ := r.Context().Value(identityKey).(identity)
	return v
}
