package integration

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	authsvc "github.com/arbeiter/auth-platform/internal/auth"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const testPepper = "integration-test-token-pepper-0123456789"

type apiResponse struct {
	status  int
	headers http.Header
	cookies []*http.Cookie
	body    []byte
}

func withTestApp(t *testing.T, run func(*testing.T, *sql.DB, *httptest.Server)) {
	t.Helper()
	withConfiguredApp(t, nil, nil, run)
}

// withConfiguredApp starts the API with extra settings. Requests to outside services go to
// outside instead of the network.
func withConfiguredApp(t *testing.T, settings map[string]string, outside http.RoundTripper, run func(*testing.T, *sql.DB, *httptest.Server)) {
	t.Helper()
	baseURL := os.Getenv("AUTH_TEST_DATABASE_URL")
	if baseURL == "" {
		t.Skip("set AUTH_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	admin, err := sql.Open("pgx", baseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	schema := fmt.Sprintf("test_%d_%x", os.Getpid(), time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.ExecContext(ctx, `DROP SCHEMA `+schema+` CASCADE`) })
	parsed, err := url.Parse(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	db, err := sql.Open("pgx", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, name := range []string{"001_init.sql", "002_operations.sql", "003_membership_security.sql", "004_sign_up_methods.sql"} {
		contents, e := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		if e != nil {
			t.Fatal(e)
		}
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		for _, statement := range strings.Split(string(contents), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" || strings.EqualFold(statement, "BEGIN") || strings.EqualFold(statement, "COMMIT") {
				continue
			}
			if _, e = tx.ExecContext(ctx, statement); e != nil {
				_ = tx.Rollback()
				t.Fatalf("migration %s: %v", name, e)
			}
		}
		if e = tx.Commit(); e != nil {
			t.Fatalf("migration %s commit: %v", name, e)
		}
	}
	t.Setenv("APP_ENV", "development")
	t.Setenv("TOKEN_PEPPER", testPepper)
	t.Setenv("APP_ORIGIN", "http://localhost:3000")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("TRUSTED_PROXY_CIDRS", "127.0.0.0/8,::1/128")
	t.Setenv("SMTP_HOST", "127.0.0.1")
	t.Setenv("SMTP_PORT", "1")
	t.Setenv("SMTP_FROM", "security@example.test")
	t.Setenv("SMTP_USERNAME", "")
	t.Setenv("SMTP_PASSWORD", "")
	for key, value := range settings {
		t.Setenv(key, value)
	}
	app, err := authsvc.New(db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if outside != nil {
		app.SetHTTPClient(&http.Client{Transport: outside})
	}
	t.Cleanup(app.Wait)
	server := httptest.NewServer(app.Handler())
	t.Cleanup(server.Close)
	run(t, db, server)
}

func call(t *testing.T, server *httptest.Server, method, path, body string, cookies ...*http.Cookie) apiResponse {
	return callFromIP(t, server, method, path, body, "", cookies...)
}

func callFromIP(t *testing.T, server *httptest.Server, method, path, body, forwardedIP string, cookies ...*http.Cookie) apiResponse {
	t.Helper()
	req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if forwardedIP != "" {
		req.Header.Set("X-Forwarded-For", forwardedIP)
	}
	for _, cookie := range cookies {
		if cookie != nil {
			req.AddCookie(cookie)
		}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return apiResponse{status: res.StatusCode, headers: res.Header.Clone(), cookies: res.Cookies(), body: content}
}

func object(t *testing.T, res apiResponse) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(res.body, &value); err != nil {
		t.Fatalf("decode response %q: %v", res.body, err)
	}
	return value
}

func signUp(t *testing.T, server *httptest.Server, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	res := call(t, server, http.MethodPost, "/v1/sign-up", string(body))
	if res.status != http.StatusCreated {
		t.Fatalf("sign-up %s: status=%d body=%s", email, res.status, res.body)
	}
	return object(t, res)["id"].(string)
}

func signIn(t *testing.T, server *httptest.Server, email, password string) *http.Cookie {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	res := call(t, server, http.MethodPost, "/v1/sign-in", string(body))
	if res.status != http.StatusOK {
		t.Fatalf("sign-in %s: status=%d body=%s", email, res.status, res.body)
	}
	for _, cookie := range res.cookies {
		if cookie.Name == "session" {
			return cookie
		}
	}
	t.Fatal("sign-in did not set session cookie")
	return nil
}

func verifyEmail(t *testing.T, db *sql.DB, userIDs ...string) {
	t.Helper()
	for _, id := range userIDs {
		if _, err := db.Exec(`UPDATE users SET email_verified=true WHERE id=$1`, id); err != nil {
			t.Fatal(err)
		}
	}
}

// member is a verified, signed-in user.
type member struct {
	id     string
	cookie *http.Cookie
}

const memberPassword = "a sufficiently long password"

func newMember(t *testing.T, db *sql.DB, server *httptest.Server, name string) member {
	t.Helper()
	id := signUp(t, server, name+"@example.test", memberPassword)
	verifyEmail(t, db, id)
	return member{id, signIn(t, server, name+"@example.test", memberPassword)}
}

func newOrganization(t *testing.T, server *httptest.Server, owner member) string {
	t.Helper()
	res := call(t, server, http.MethodPost, "/v1/organizations", `{"name":"Example Org","slug":"example-org"}`, owner.cookie)
	expect(t, "create organization", res, http.StatusCreated)
	return "/v1/organizations/" + object(t, res)["id"].(string)
}

// join invites a user as the owner and accepts on their behalf.
func join(t *testing.T, server *httptest.Server, org string, owner, user member, role string) {
	t.Helper()
	expect(t, "invite", call(t, server, http.MethodPut, org+"/members/"+user.id, `{"role":"`+role+`"}`, owner.cookie), http.StatusAccepted)
	expect(t, "accept", call(t, server, http.MethodPost, strings.Replace(org, "organizations", "invitations", 1)+"/accept", "", user.cookie), http.StatusOK)
}

func roleOf(t *testing.T, db *sql.DB, org, userID string) string {
	t.Helper()
	var role string
	err := db.QueryRow(`SELECT role FROM memberships WHERE org_id=$1 AND user_id=$2`, strings.TrimPrefix(org, "/v1/organizations/"), userID).Scan(&role)
	if err != nil && err != sql.ErrNoRows {
		t.Fatal(err)
	}
	return role
}

func expect(t *testing.T, step string, res apiResponse, status int) {
	t.Helper()
	if res.status != status {
		t.Fatalf("%s: status=%d want=%d body=%s", step, res.status, status, res.body)
	}
}

func insertActionToken(t *testing.T, db *sql.DB, userID, token, purpose string, expires time.Time) {
	t.Helper()
	digest := sha256.New()
	digest.Write([]byte(testPepper))
	digest.Write([]byte{0})
	digest.Write([]byte(token))
	tokenHash := hex.EncodeToString(digest.Sum(nil))
	_, err := db.Exec(`INSERT INTO action_tokens(id,user_id,token_hash,purpose,expires_at) VALUES($1,$2,$3,$4,$5)`, fmt.Sprintf("00000000-0000-4000-8000-%012d", time.Now().UnixNano()%1_000_000_000_000), userID, tokenHash, purpose, expires)
	if err != nil {
		t.Fatal(err)
	}
}
