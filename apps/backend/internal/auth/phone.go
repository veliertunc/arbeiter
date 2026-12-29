package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	phoneCodeLifetime = 10 * time.Minute
	phoneCodeAttempts = 5
	// Text messages cost money, so they are limited per number and per client address.
	phoneSendLimit    = 3
	phoneSendWindow   = 15 * time.Minute
	phoneSendIPLimit  = 20
	phoneSendIPWindow = 24 * time.Hour
)

var (
	phonePattern     = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
	phoneSeparators  = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
	countryCode      = regexp.MustCompile(`^\+[1-9][0-9]{0,3}$`)
	phoneCodePattern = regexp.MustCompile(`^[0-9]{6}$`)
)

// NormalizePhone validates an international phone number and returns it in E.164 form.
func NormalizePhone(v string) (string, error) {
	v = phoneSeparators.Replace(strings.TrimSpace(v))
	if !phonePattern.MatchString(v) {
		return "", errors.New("invalid phone number")
	}
	return v, nil
}

// smsSender delivers text messages through Twilio.
type smsSender struct {
	accountSID, authToken, from string
	countries                   []string // allowed prefixes such as +1; empty allows all
}

func loadSMS() (*smsSender, error) {
	s := &smsSender{accountSID: env("TWILIO_ACCOUNT_SID"), authToken: env("TWILIO_AUTH_TOKEN"), from: env("TWILIO_FROM")}
	if s.accountSID == "" && s.authToken == "" && s.from == "" {
		return nil, nil
	}
	if s.accountSID == "" || s.authToken == "" || s.from == "" {
		return nil, fmt.Errorf("TWILIO_ACCOUNT_SID, TWILIO_AUTH_TOKEN, and TWILIO_FROM must be set together")
	}
	for _, code := range strings.Split(env("PHONE_COUNTRY_CODES"), ",") {
		if code = strings.TrimSpace(code); code == "" {
			continue
		}
		if !countryCode.MatchString(code) {
			return nil, fmt.Errorf("PHONE_COUNTRY_CODES must list codes such as +1,+90")
		}
		s.countries = append(s.countries, code)
	}
	return s, nil
}

func (s *smsSender) allows(phone string) bool {
	for _, code := range s.countries {
		if strings.HasPrefix(phone, code) {
			return true
		}
	}
	return len(s.countries) == 0
}

func (s *smsSender) send(ctx context.Context, client *http.Client, to, body string) error {
	form := url.Values{"To": {to}, "Body": {body}}
	if strings.HasPrefix(s.from, "MG") {
		form.Set("MessagingServiceSid", s.from)
	} else {
		form.Set("From", s.from)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.twilio.com/2010-04-01/Accounts/"+url.PathEscape(s.accountSID)+"/Messages.json", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(s.accountSID, s.authToken)
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("SMS provider returned HTTP %d", res.StatusCode)
	}
	return nil
}

type phoneRequest struct {
	Phone string `json:"phone"`
}

type phoneCodeRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
	Name  string `json:"name,omitempty"`
}

func (a *App) requestPhoneCode(w http.ResponseWriter, r *http.Request) {
	if a.methods.sms == nil {
		writeJSON(w, 404, message{"phone sign-in is not enabled"})
		return
	}
	var in phoneRequest
	if !decode(w, r, &in) {
		return
	}
	phone, err := NormalizePhone(in.Phone)
	if err != nil {
		writeJSON(w, 400, message{"phone number with country code required, such as +14155550123"})
		return
	}
	if !a.methods.sms.allows(phone) {
		writeJSON(w, 400, message{"phone numbers from this country are not supported"})
		return
	}
	for _, limit := range []struct {
		bucket string
		count  int
		window time.Duration
	}{
		{"phone-codes-ip|" + rateClientIP(r), phoneSendIPLimit, phoneSendIPWindow},
		{"phone-codes|" + phone, phoneSendLimit, phoneSendWindow},
	} {
		if limited, retry := a.countAttempt(r.Context(), a.hash(limit.bucket), limit.count, limit.window); limited {
			tooManyRequests(w, retry)
			return
		}
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	code := fmt.Sprintf("%06d", n)
	_, err = a.db.ExecContext(r.Context(), `INSERT INTO phone_codes(phone,code_hash,expires_at) VALUES($1,$2,$3) ON CONFLICT(phone) DO UPDATE SET code_hash=EXCLUDED.code_hash,expires_at=EXCLUDED.expires_at,attempts=0`, phone, a.phoneCodeHash(phone, code), time.Now().Add(phoneCodeLifetime))
	if err != nil {
		a.log.Error("store phone code", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	if err = a.methods.sms.send(r.Context(), a.http, phone, code+" is your sign-in code. It expires in 10 minutes. Don't share it with anyone."); err != nil {
		a.log.Error("phone code delivery failed", "error", err)
		writeJSON(w, 503, message{"text message delivery unavailable"})
		return
	}
	writeJSON(w, 202, message{"code sent"})
}

func (a *App) phoneCodeHash(phone, code string) string {
	return a.hash("phone-code|" + phone + "|" + code)
}

// verifyPhoneCode signs in the owner of a phone number, creating the account the first time.
func (a *App) verifyPhoneCode(w http.ResponseWriter, r *http.Request) {
	if a.methods.sms == nil {
		writeJSON(w, 404, message{"phone sign-in is not enabled"})
		return
	}
	var in phoneCodeRequest
	if !decode(w, r, &in) {
		return
	}
	phone, err := NormalizePhone(in.Phone)
	code := strings.TrimSpace(in.Code)
	if err != nil || !phoneCodePattern.MatchString(code) || utf8.RuneCountInString(in.Name) > 100 {
		writeJSON(w, 400, message{"invalid or expired code"})
		return
	}
	// The attempt is counted before the comparison, so parallel guesses cannot exceed the limit.
	var want string
	err = a.db.QueryRowContext(r.Context(), `UPDATE phone_codes SET attempts=attempts+1 WHERE phone=$1 AND attempts<$2 AND expires_at>now() RETURNING code_hash`, phone, phoneCodeAttempts).Scan(&want)
	got := a.phoneCodeHash(phone, code)
	if err != nil || subtle.ConstantTimeCompare([]byte(want), []byte(got)) != 1 {
		writeJSON(w, 400, message{"invalid or expired code"})
		return
	}
	res, err := a.db.ExecContext(r.Context(), `DELETE FROM phone_codes WHERE phone=$1 AND code_hash=$2`, phone, got)
	if err != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	if n, _ := res.RowsAffected(); n != 1 {
		writeJSON(w, 400, message{"invalid or expired code"})
		return
	}
	id := newID()
	res, err = a.db.ExecContext(r.Context(), `INSERT INTO users(id,phone,name) VALUES($1,$2,$3) ON CONFLICT(phone) DO NOTHING`, id, phone, strings.TrimSpace(in.Name))
	if err != nil {
		a.log.Error("create account", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if err = a.db.QueryRowContext(r.Context(), `SELECT id::text FROM users WHERE phone=$1`, phone).Scan(&id); err != nil {
			writeJSON(w, 500, message{"internal error"})
			return
		}
	}
	a.openSession(w, r, id, n == 1)
}
