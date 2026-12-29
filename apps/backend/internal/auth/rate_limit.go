package auth

import (
	"context"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func (a *App) rateLimited(r *http.Request) (bool, int) {
	limit := 120
	scope := r.URL.Path
	switch r.URL.Path {
	case "/v1/sign-in", "/v1/username/sign-in":
		scope = "sign-in"
		limit = 10
	case "/v1/sign-up", "/v1/username/sign-up":
		scope = "sign-up"
		limit = 5
	case "/v1/password/reset":
		scope = "password-reset"
		limit = 5
	case "/v1/phone/code":
		scope = "phone-code"
		limit = 5
	case "/v1/phone/verify":
		scope = "phone-verify"
		limit = 10
	case "/v1/email/verification", "/v1/me/email":
		scope = "verification"
		limit = 5
	case "/v1/password/reset/consume":
		scope = "password-reset-consume"
		limit = 10
	case "/v1/email/verification/consume":
		scope = "verification-consume"
		limit = 10
	default:
		if strings.HasPrefix(r.URL.Path, "/v1/organizations/") {
			scope = "organization-management"
		} else if strings.HasPrefix(r.URL.Path, "/v1/oauth/") {
			scope = "oauth"
			limit = 30
		} else if strings.HasPrefix(r.URL.Path, "/v1/wallet/") {
			scope = "wallet"
			limit = 30
		} else if r.URL.Path == "/v1/auth/methods" {
			scope = "auth-methods"
		} else if strings.HasPrefix(r.URL.Path, "/v1/invitations/") {
			scope = "invitation-management"
		} else if strings.HasPrefix(r.URL.Path, "/v1/sessions/") {
			scope = "session-management"
		} else if r.URL.Path == "/v1/me" || r.URL.Path == "/v1/sessions" || r.URL.Path == "/v1/organizations" || r.URL.Path == "/v1/invitations" {
			scope = "authenticated-api"
		} else {
			return false, 0
		}
	}
	ip := rateClientIP(r)
	return a.countAttempt(r.Context(), a.hash(ip+"|"+scope), limit, time.Minute)
}

const (
	passwordAttemptLimit  = 20
	passwordAttemptWindow = 15 * time.Minute
	resetEmailLimit       = 3
	resetEmailWindow      = 15 * time.Minute
)

// passwordBucket counts password attempts against one email from every address. Unknown
// emails are counted too, so being limited does not reveal whether an account exists.
func (a *App) passwordBucket(email string) string { return a.hash("password-attempts|" + email) }

func (a *App) clearAttempts(ctx context.Context, bucket string) {
	if _, err := a.db.ExecContext(ctx, `DELETE FROM rate_limits WHERE bucket=$1`, bucket); err != nil {
		a.log.Error("clear attempts", "error", err)
	}
}

func tooManyRequests(w http.ResponseWriter, retry int) {
	w.Header().Set("Retry-After", strconv.Itoa(retry))
	writeJSON(w, 429, message{"too many requests"})
}

// countAttempt records an attempt and reports whether the bucket is over its limit, and for how many seconds.
func (a *App) countAttempt(ctx context.Context, bucket string, limit int, window time.Duration) (bool, int) {
	var attempts int
	var start time.Time
	err := a.db.QueryRowContext(ctx, `INSERT INTO rate_limits(bucket,window_start,attempts) VALUES($1,now(),1) ON CONFLICT(bucket) DO UPDATE SET window_start=CASE WHEN rate_limits.window_start<=now()-make_interval(secs=>$2) THEN now() ELSE rate_limits.window_start END,attempts=CASE WHEN rate_limits.window_start<=now()-make_interval(secs=>$2) THEN 1 ELSE rate_limits.attempts+1 END RETURNING attempts,window_start`, bucket, window.Seconds()).Scan(&attempts, &start)
	if err != nil {
		a.log.Error("rate limit store unavailable", "error", err)
		return true, 60
	}
	if attempts <= limit {
		return false, 0
	}
	retry := int(time.Until(start.Add(window)).Seconds())
	if retry < 1 {
		retry = 1
	}
	return true, retry
}

func rateClientIP(r *http.Request) string {
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	peerIP := net.ParseIP(peer)
	if peerIP == nil {
		return peer
	}
	var trusted []*net.IPNet
	for _, raw := range strings.Split(os.Getenv("TRUSTED_PROXY_CIDRS"), ",") {
		_, subnet, e := net.ParseCIDR(strings.TrimSpace(raw))
		if e == nil {
			trusted = append(trusted, subnet)
		}
	}
	isTrusted := func(ip net.IP) bool {
		for _, subnet := range trusted {
			if subnet.Contains(ip) {
				return true
			}
		}
		return false
	}
	if !isTrusted(peerIP) {
		return peerIP.String()
	}
	forwarded := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	current := peerIP
	for i := len(forwarded) - 1; i >= 0; i-- {
		if !isTrusted(current) {
			break
		}
		candidate := net.ParseIP(strings.TrimSpace(forwarded[i]))
		if candidate == nil {
			return peerIP.String()
		}
		current = candidate
	}
	return current.String()
}
