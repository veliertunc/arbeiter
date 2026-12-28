package integration

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestOnlyOwnersManageAdmins(t *testing.T) {
	withTestApp(t, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		owner, admin, peer, invited := newMember(t, db, server, "owner"), newMember(t, db, server, "admin"), newMember(t, db, server, "peer"), newMember(t, db, server, "invited")
		org := newOrganization(t, server, owner)
		join(t, server, org, owner, admin, "admin")
		join(t, server, org, owner, peer, "admin")
		expect(t, "admin demotes admin", call(t, server, http.MethodPut, org+"/members/"+peer.id, `{"role":"member"}`, admin.cookie), http.StatusForbidden)
		expect(t, "admin removes admin", call(t, server, http.MethodDelete, org+"/members/"+peer.id, "", admin.cookie), http.StatusForbidden)
		if role := roleOf(t, db, org, peer.id); role != "admin" {
			t.Fatalf("peer role=%q", role)
		}
		expect(t, "owner invites admin", call(t, server, http.MethodPut, org+"/members/"+invited.id, `{"role":"admin"}`, owner.cookie), http.StatusAccepted)
		expect(t, "admin downgrades admin invitation", call(t, server, http.MethodPut, org+"/members/"+invited.id, `{"role":"member"}`, admin.cookie), http.StatusForbidden)
		expect(t, "admin cancels admin invitation", call(t, server, http.MethodDelete, org+"/invitations/"+invited.id, "", admin.cookie), http.StatusForbidden)
		expect(t, "admin invitation survives", call(t, server, http.MethodDelete, org+"/invitations/"+invited.id, "", owner.cookie), http.StatusOK)
		expect(t, "owner demotes admin", call(t, server, http.MethodPut, org+"/members/"+peer.id, `{"role":"member"}`, owner.cookie), http.StatusOK)
		expect(t, "admin removes member", call(t, server, http.MethodDelete, org+"/members/"+peer.id, "", admin.cookie), http.StatusOK)
	})
}

func TestMembershipRequiresConsent(t *testing.T) {
	withTestApp(t, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		owner, user, outsider := newMember(t, db, server, "owner"), newMember(t, db, server, "user"), newMember(t, db, server, "outsider")
		org := newOrganization(t, server, owner)
		mine := strings.Replace(org, "organizations", "invitations", 1)
		invite := func() {
			t.Helper()
			expect(t, "invite", call(t, server, http.MethodPut, org+"/members/"+user.id, `{"role":"member"}`, owner.cookie), http.StatusAccepted)
		}
		invite()
		if role := roleOf(t, db, org, user.id); role != "" {
			t.Fatalf("invited user already has role %q", role)
		}
		expect(t, "invited user reads members", call(t, server, http.MethodGet, org+"/members", "", user.cookie), http.StatusNotFound)
		if res := call(t, server, http.MethodGet, org+"/invitations", "", owner.cookie); !strings.Contains(string(res.body), user.id) || strings.Contains(string(res.body), "user@example.test") {
			t.Fatalf("invitation list must show the user ID and hide the email: %s", res.body)
		}
		if res := call(t, server, http.MethodGet, "/v1/invitations", "", user.cookie); !strings.Contains(string(res.body), "example-org") {
			t.Fatalf("invitation missing from the user's list: %s", res.body)
		}
		expect(t, "outsider accepts", call(t, server, http.MethodPost, mine+"/accept", "", outsider.cookie), http.StatusNotFound)
		expect(t, "outsider lists invitations", call(t, server, http.MethodGet, org+"/invitations", "", outsider.cookie), http.StatusForbidden)
		expect(t, "outsider invites", call(t, server, http.MethodPut, org+"/members/"+outsider.id, `{"role":"member"}`, outsider.cookie), http.StatusForbidden)
		expect(t, "decline", call(t, server, http.MethodDelete, mine, "", user.cookie), http.StatusOK)
		expect(t, "accept declined", call(t, server, http.MethodPost, mine+"/accept", "", user.cookie), http.StatusNotFound)

		invite()
		if _, err := db.Exec(`UPDATE invitations SET expires_at=now()-interval '1 second'`); err != nil {
			t.Fatal(err)
		}
		expect(t, "accept expired", call(t, server, http.MethodPost, mine+"/accept", "", user.cookie), http.StatusNotFound)
		invite()
		expect(t, "accept", call(t, server, http.MethodPost, mine+"/accept", "", user.cookie), http.StatusOK)
		expect(t, "accept twice", call(t, server, http.MethodPost, mine+"/accept", "", user.cookie), http.StatusNotFound)
		expect(t, "member leaves", call(t, server, http.MethodDelete, org+"/members/"+user.id, "", user.cookie), http.StatusOK)
		if role := roleOf(t, db, org, user.id); role != "" {
			t.Fatalf("role after leaving=%q", role)
		}
		expect(t, "owner leaves", call(t, server, http.MethodDelete, org+"/members/"+owner.id, "", owner.cookie), http.StatusConflict)
		expect(t, "unknown user", call(t, server, http.MethodPut, org+"/members/00000000-0000-4000-8000-000000000000", `{"role":"member"}`, owner.cookie), http.StatusNotFound)
		expect(t, "malformed user", call(t, server, http.MethodPut, org+"/members/nope", `{"role":"member"}`, owner.cookie), http.StatusNotFound)
		invite()
		expect(t, "delete organization", call(t, server, http.MethodDelete, org, "", owner.cookie), http.StatusNoContent)
		expect(t, "accept into deleted organization", call(t, server, http.MethodPost, mine+"/accept", "", user.cookie), http.StatusNotFound)
	})
}

func TestOwnershipTransfer(t *testing.T) {
	withTestApp(t, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		owner, admin, outsider := newMember(t, db, server, "owner"), newMember(t, db, server, "admin"), newMember(t, db, server, "outsider")
		org := newOrganization(t, server, owner)
		join(t, server, org, owner, admin, "admin")
		transfer := func(from member, to, password string) apiResponse {
			return call(t, server, http.MethodPost, org+"/transfer", fmt.Sprintf(`{"user_id":%q,"password":%q}`, to, password), from.cookie)
		}
		expect(t, "wrong password", transfer(owner, admin.id, "wrong password"), http.StatusUnauthorized)
		expect(t, "admin seizes ownership", transfer(admin, outsider.id, memberPassword), http.StatusForbidden)
		expect(t, "to outsider", transfer(owner, outsider.id, memberPassword), http.StatusConflict)
		expect(t, "to self", transfer(owner, owner.id, memberPassword), http.StatusBadRequest)
		if _, err := db.Exec(`UPDATE users SET email_verified=false WHERE id=$1`, admin.id); err != nil {
			t.Fatal(err)
		}
		expect(t, "to unverified", transfer(owner, admin.id, memberPassword), http.StatusConflict)
		verifyEmail(t, db, admin.id)
		expect(t, "transfer", transfer(owner, admin.id, memberPassword), http.StatusOK)
		if a, b := roleOf(t, db, org, owner.id), roleOf(t, db, org, admin.id); a != "admin" || b != "owner" {
			t.Fatalf("roles after transfer: old owner=%q new owner=%q", a, b)
		}
		expect(t, "former owner deletes organization", call(t, server, http.MethodDelete, org, "", owner.cookie), http.StatusNotFound)
		expect(t, "former owner deletes account", call(t, server, http.MethodDelete, "/v1/me", `{"password":"`+memberPassword+`"}`, owner.cookie), http.StatusNoContent)
	})
}

// An organization must never end up owned by a deleted account, whichever request wins.
func TestTransferRacesAccountDeletion(t *testing.T) {
	withTestApp(t, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		owner := newMember(t, db, server, "owner")
		for i := range 4 {
			target := newMember(t, db, server, fmt.Sprintf("target%d", i))
			res := call(t, server, http.MethodPost, "/v1/organizations", fmt.Sprintf(`{"name":"Race","slug":"race-%d"}`, i), owner.cookie)
			expect(t, "create organization", res, http.StatusCreated)
			org := "/v1/organizations/" + object(t, res)["id"].(string)
			join(t, server, org, owner, target, "admin")
			var transferred, deleted apiResponse
			var wg sync.WaitGroup
			wg.Go(func() {
				transferred = call(t, server, http.MethodPost, org+"/transfer", fmt.Sprintf(`{"user_id":%q,"password":%q}`, target.id, memberPassword), owner.cookie)
			})
			wg.Go(func() {
				// Deletion hashes a password first; vary the start so both orders occur.
				time.Sleep(time.Duration(i-2) * 20 * time.Millisecond)
				deleted = call(t, server, http.MethodDelete, "/v1/me", `{"password":"`+memberPassword+`"}`, target.cookie)
			})
			wg.Wait()
			if (transferred.status == http.StatusOK) == (deleted.status == http.StatusNoContent) {
				t.Fatalf("exactly one must succeed: transfer=%d %s delete=%d %s", transferred.status, transferred.body, deleted.status, deleted.body)
			}
			var owners int
			if err := db.QueryRow(`SELECT count(*) FROM memberships m JOIN users u ON u.id=m.user_id WHERE m.org_id=$1 AND m.role='owner' AND u.disabled_at IS NULL`, strings.TrimPrefix(org, "/v1/organizations/")).Scan(&owners); err != nil || owners != 1 {
				t.Fatalf("active owners=%d err=%v", owners, err)
			}
		}
	})
}

func TestUnverifiedAccountsCannotUseOrganizations(t *testing.T) {
	withTestApp(t, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		owner := newMember(t, db, server, "owner")
		org := newOrganization(t, server, owner)
		id := signUp(t, server, "squatter@example.test", memberPassword)
		cookie := signIn(t, server, "squatter@example.test", memberPassword)
		expect(t, "create", call(t, server, http.MethodPost, "/v1/organizations", `{"name":"Squat","slug":"squat"}`, cookie), http.StatusForbidden)
		expect(t, "invite unverified", call(t, server, http.MethodPut, org+"/members/"+id, `{"role":"member"}`, owner.cookie), http.StatusAccepted)
		accept := strings.Replace(org, "organizations", "invitations", 1) + "/accept"
		expect(t, "accept", call(t, server, http.MethodPost, accept, "", cookie), http.StatusForbidden)
		expect(t, "profile stays available", call(t, server, http.MethodGet, "/v1/me", "", cookie), http.StatusOK)
		expect(t, "own list stays available", call(t, server, http.MethodGet, "/v1/organizations", "", cookie), http.StatusOK)

		// The address's real holder recovers the account by email, which locks the squatter out.
		insertActionToken(t, db, id, "recovery-token", "reset", time.Now().Add(time.Hour))
		expect(t, "reset", call(t, server, http.MethodPost, "/v1/password/reset/consume", `{"token":"recovery-token","password":"the real holder's password"}`), http.StatusOK)
		expect(t, "squatter session", call(t, server, http.MethodGet, "/v1/me", "", cookie), http.StatusUnauthorized)
		holder := signIn(t, server, "squatter@example.test", "the real holder's password")
		expect(t, "accept after recovery", call(t, server, http.MethodPost, accept, "", holder), http.StatusOK)
	})
}

func TestPasswordAttemptsAreLimitedPerAccount(t *testing.T) {
	withTestApp(t, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		id := signUp(t, server, "target@example.test", memberPassword)
		attempt := func(n int, email, password string) apiResponse {
			return callFromIP(t, server, http.MethodPost, "/v1/sign-in", fmt.Sprintf(`{"email":%q,"password":%q}`, email, password), fmt.Sprintf("198.51.100.%d", n+1))
		}
		for _, email := range []string{"target@example.test", "absent@example.test"} {
			for i := range 20 {
				expect(t, email, attempt(i, email, "wrong"), http.StatusUnauthorized)
			}
			res := attempt(50, email, memberPassword)
			expect(t, "limited "+email, res, http.StatusTooManyRequests)
			if res.headers.Get("Retry-After") == "" {
				t.Fatal("missing Retry-After")
			}
		}
		insertActionToken(t, db, id, "unlock-token", "reset", time.Now().Add(time.Hour))
		expect(t, "reset", call(t, server, http.MethodPost, "/v1/password/reset/consume", `{"token":"unlock-token","password":"replacement password"}`), http.StatusOK)
		expect(t, "reset lifts the limit", attempt(51, "target@example.test", "replacement password"), http.StatusOK)
	})
}

func TestSuccessfulSignInClearsAttempts(t *testing.T) {
	withTestApp(t, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		signUp(t, server, "user@example.test", memberPassword)
		for i := range 25 {
			ip := fmt.Sprintf("198.51.100.%d", i+1)
			if i == 15 {
				expect(t, "sign in", callFromIP(t, server, http.MethodPost, "/v1/sign-in", `{"email":"user@example.test","password":"`+memberPassword+`"}`, ip), http.StatusOK)
				continue
			}
			expect(t, "typo", callFromIP(t, server, http.MethodPost, "/v1/sign-in", `{"email":"user@example.test","password":"wrong"}`, ip), http.StatusUnauthorized)
		}
	})
}

// Compares medians, so a missing decoy hash (about a full bcrypt run of difference) is caught without flaking.
func TestSignInTimingHidesAccounts(t *testing.T) {
	withTestApp(t, func(t *testing.T, _ *sql.DB, server *httptest.Server) {
		signUp(t, server, "known@example.test", memberPassword)
		median := func(email string) time.Duration {
			var samples []time.Duration
			for i := range 9 {
				start := time.Now()
				expect(t, email, callFromIP(t, server, http.MethodPost, "/v1/sign-in", `{"email":"`+email+`","password":"wrong"}`, fmt.Sprintf("198.51.100.%d", i+1)), http.StatusUnauthorized)
				samples = append(samples, time.Since(start))
			}
			for i := range samples {
				for j := i; j > 0 && samples[j] < samples[j-1]; j-- {
					samples[j], samples[j-1] = samples[j-1], samples[j]
				}
			}
			return samples[len(samples)/2]
		}
		known, unknown := median("known@example.test"), median("unknown@example.test")
		t.Logf("known=%v unknown=%v", known, unknown)
		if unknown < known/2 {
			t.Fatalf("unknown accounts answer faster: known=%v unknown=%v", known, unknown)
		}
	})
}
