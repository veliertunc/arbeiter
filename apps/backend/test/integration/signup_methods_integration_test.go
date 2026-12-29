package integration

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
}

func sessionCookie(t *testing.T, res apiResponse) *http.Cookie {
	t.Helper()
	for _, cookie := range res.cookies {
		if cookie.Name == "session" && cookie.Value != "" {
			return cookie
		}
	}
	t.Fatalf("no session cookie: %d %s", res.status, res.body)
	return nil
}

func jsonBody(values ...string) string {
	fields := map[string]string{}
	for i := 0; i < len(values); i += 2 {
		fields[values[i]] = values[i+1]
	}
	out, _ := json.Marshal(fields)
	return string(out)
}

func TestOptionalMethodsAreOffByDefault(t *testing.T) {
	withTestApp(t, func(t *testing.T, _ *sql.DB, server *httptest.Server) {
		res := call(t, server, "GET", "/v1/auth/methods", "")
		if res.status != 200 || strings.TrimSpace(string(res.body)) != `{"username":false,"phone":false,"oauth":[],"wallets":[]}` {
			t.Fatalf("methods: %d %s", res.status, res.body)
		}
		expect(t, "username", call(t, server, "POST", "/v1/username/sign-up", jsonBody("username", "person", "password", memberPassword)), 404)
		expect(t, "phone", call(t, server, "POST", "/v1/phone/code", jsonBody("phone", "+14155550123")), 404)
		expect(t, "phone code", call(t, server, "POST", "/v1/phone/verify", jsonBody("phone", "+14155550123", "code", "123456")), 404)
		expect(t, "oauth", call(t, server, "POST", "/v1/oauth/google/start", `{}`), 404)
		expect(t, "oauth callback", call(t, server, "GET", "/v1/oauth/google/callback?state=x&code=y", ""), 404)
		expect(t, "wallet", call(t, server, "POST", "/v1/wallet/challenge", jsonBody("wallet", "metamask", "address", "0x0000000000000000000000000000000000000001")), 404)
	})
}

func TestUsernameAccounts(t *testing.T) {
	withConfiguredApp(t, map[string]string{"USERNAME_SIGN_UP": "true"}, nil, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		for _, bad := range []string{"ab", "1person", "per son", "person@example.test", strings.Repeat("a", 31)} {
			expect(t, bad, callFromIP(t, server, "POST", "/v1/username/sign-up", jsonBody("username", bad, "password", memberPassword), "192.0.2.1"), 400)
		}
		res := call(t, server, "POST", "/v1/username/sign-up", jsonBody("username", " Ada_L ", "password", memberPassword, "name", "Ada"))
		expect(t, "sign up", res, 201)
		cookie := sessionCookie(t, res)
		me := object(t, call(t, server, "GET", "/v1/me", "", cookie))
		if me["username"] != "ada_l" || me["email"] != "" || me["has_password"] != true || me["email_verified"] != false {
			t.Fatalf("me=%v", me)
		}
		expect(t, "taken", call(t, server, "POST", "/v1/username/sign-up", jsonBody("username", "ADA_L", "password", memberPassword)), 409)
		expect(t, "sign in", call(t, server, "POST", "/v1/username/sign-in", jsonBody("username", "Ada_L", "password", memberPassword)), 200)
		wrong := call(t, server, "POST", "/v1/username/sign-in", jsonBody("username", "ada_l", "password", "wrong"))
		missing := call(t, server, "POST", "/v1/username/sign-in", jsonBody("username", "nobody", "password", "wrong"))
		expect(t, "wrong password", wrong, 401)
		if missing.status != wrong.status || string(missing.body) != string(wrong.body) {
			t.Fatal("a missing username is distinguishable from a wrong password")
		}

		expect(t, "verify without email", call(t, server, "POST", "/v1/email/verification", `{}`, cookie), 400)
		expect(t, "organization without email", call(t, server, "POST", "/v1/organizations", `{"name":"Org","slug":"org-one"}`, cookie), 403)
		expect(t, "set email without password", call(t, server, "POST", "/v1/me/email", jsonBody("email", "first@example.test"), cookie), 401)
		signUp(t, server, "taken@example.test", memberPassword)
		expect(t, "set used email", call(t, server, "POST", "/v1/me/email", jsonBody("email", "taken@example.test", "password", memberPassword), cookie), 409)
		res = call(t, server, "POST", "/v1/me/email", jsonBody("email", "First@example.test", "password", memberPassword), cookie)
		expect(t, "set email", res, 200)
		id := object(t, res)["id"].(string)

		// A link sent to the first address must not verify the second one.
		insertActionToken(t, db, id, "token-for-first", "verify", time.Now().Add(time.Hour))
		expect(t, "correct email", callFromIP(t, server, "POST", "/v1/me/email", jsonBody("email", "second@example.test", "password", memberPassword), "192.0.2.9", cookie), 200)
		expect(t, "old link", call(t, server, "POST", "/v1/email/verification/consume", jsonBody("token", "token-for-first")), 400)
		insertActionToken(t, db, id, "token-for-second", "verify", time.Now().Add(time.Hour))
		expect(t, "new link", call(t, server, "POST", "/v1/email/verification/consume", jsonBody("token", "token-for-second")), 200)
		expect(t, "change verified email", callFromIP(t, server, "POST", "/v1/me/email", jsonBody("email", "third@example.test", "password", memberPassword), "192.0.2.9", cookie), 409)
		expect(t, "sign in with email", call(t, server, "POST", "/v1/sign-in", jsonBody("email", "second@example.test", "password", memberPassword)), 200)

		expect(t, "delete", call(t, server, "DELETE", "/v1/me", jsonBody("password", memberPassword), cookie), 204)
		expect(t, "name is free again", callFromIP(t, server, "POST", "/v1/username/sign-up", jsonBody("username", "ada_l", "password", memberPassword), "192.0.2.10"), 201)
	})
}

func TestPhoneAccounts(t *testing.T) {
	var texts []url.Values
	fail := false
	twilio := roundTrip(func(r *http.Request) (*http.Response, error) {
		if user, password, _ := r.BasicAuth(); r.URL.String() != "https://api.twilio.com/2010-04-01/Accounts/AC1/Messages.json" || user != "AC1" || password != "secret" {
			t.Errorf("unexpected SMS request to %s", r.URL)
		}
		if fail {
			return reply(500, `{}`), nil
		}
		body, _ := io.ReadAll(r.Body)
		form, _ := url.ParseQuery(string(body))
		texts = append(texts, form)
		return reply(201, `{}`), nil
	})
	settings := map[string]string{"TWILIO_ACCOUNT_SID": "AC1", "TWILIO_AUTH_TOKEN": "secret", "TWILIO_FROM": "+15005550006", "PHONE_COUNTRY_CODES": "+1, +90"}
	withConfiguredApp(t, settings, twilio, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		send := func(phone, ip string) string {
			t.Helper()
			expect(t, "send code", callFromIP(t, server, "POST", "/v1/phone/code", jsonBody("phone", phone), ip), 202)
			return regexp.MustCompile(`^\d{6}`).FindString(texts[len(texts)-1].Get("Body"))
		}
		verify := func(phone, code, ip string) apiResponse {
			return callFromIP(t, server, "POST", "/v1/phone/verify", jsonBody("phone", phone, "code", code, "name", "Ada"), ip)
		}
		other := func(code string) string {
			if code == "000000" {
				return "000001"
			}
			return "000000"
		}
		expect(t, "no country code", call(t, server, "POST", "/v1/phone/code", jsonBody("phone", "4155550123")), 400)
		expect(t, "country not allowed", call(t, server, "POST", "/v1/phone/code", jsonBody("phone", "+442071838750")), 400)

		code := send("+1 (415) 555-0123", "192.0.2.1")
		if texts[0].Get("To") != "+14155550123" || texts[0].Get("From") != "+15005550006" {
			t.Fatalf("text=%v", texts[0])
		}
		expect(t, "wrong code", verify("+14155550123", other(code), "192.0.2.1"), 400)
		res := verify("+14155550123", code, "192.0.2.1")
		expect(t, "sign up", res, 201)
		first := object(t, res)
		if first["phone"] != "+14155550123" || first["name"] != "Ada" || first["has_password"] != false {
			t.Fatalf("user=%v", first)
		}
		expect(t, "code reuse", verify("+14155550123", code, "192.0.2.1"), 400)
		res = verify("+14155550123", send("+14155550123", "192.0.2.1"), "192.0.2.1")
		expect(t, "sign in", res, 200)
		if object(t, res)["id"] != first["id"] {
			t.Fatal("the same number opened another account")
		}
		cookie := sessionCookie(t, res)

		code = send("+905321234567", "192.0.2.2")
		for range 5 {
			expect(t, "guess", verify("+905321234567", other(code), "192.0.2.2"), 400)
		}
		expect(t, "right code after too many guesses", verify("+905321234567", code, "192.0.2.2"), 400)

		send("+14155550123", "192.0.2.3")
		expect(t, "fourth code for one number", callFromIP(t, server, "POST", "/v1/phone/code", jsonBody("phone", "+14155550123"), "192.0.2.4"), 429)
		fail = true
		expect(t, "delivery failure", callFromIP(t, server, "POST", "/v1/phone/code", jsonBody("phone", "+14155550199"), "192.0.2.5"), 503)

		// Without a password, a recent sign-in confirms sensitive actions.
		if _, err := db.Exec(`UPDATE sessions SET created_at=now()-interval '11 minutes'`); err != nil {
			t.Fatal(err)
		}
		expect(t, "delete with an old session", call(t, server, "DELETE", "/v1/me", `{"password":""}`, cookie), 403)
		if _, err := db.Exec(`UPDATE sessions SET created_at=now()`); err != nil {
			t.Fatal(err)
		}
		expect(t, "delete", call(t, server, "DELETE", "/v1/me", `{"password":""}`, cookie), 204)
		var left int
		if err := db.QueryRow(`SELECT count(*) FROM users WHERE phone='+14155550123'`).Scan(&left); err != nil || left != 0 {
			t.Fatalf("phone kept after deletion: %d %v", left, err)
		}
	})
}
