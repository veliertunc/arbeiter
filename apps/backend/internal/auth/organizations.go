package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

type orgInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type membershipInput struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// changeOrg runs fn in a transaction that holds the organization's row lock, so roles read
// inside it cannot change before the commit. fn returns the response; errors roll back.
func (a *App) changeOrg(w http.ResponseWriter, r *http.Request, fn func(tx *sql.Tx, org, role string) (int, string)) bool {
	org := r.PathValue("org")
	if !validID(org) {
		writeJSON(w, 404, message{"organization not found"})
		return false
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSON(w, 500, message{"internal error"})
		return false
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(r.Context(), `SELECT id::text FROM organizations WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, org).Scan(&org)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, 404, message{"organization not found"})
		return false
	}
	if err != nil {
		writeJSON(w, 500, message{"internal error"})
		return false
	}
	role, err := memberRole(r.Context(), tx, org, current(r).ID)
	if err != nil {
		writeJSON(w, 500, message{"internal error"})
		return false
	}
	status, text := fn(tx, org, role)
	if status < 400 {
		if err = tx.Commit(); err != nil {
			status, text = 500, "internal error"
		}
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
	} else {
		writeJSON(w, status, message{text})
	}
	return status < 400
}

// memberRole returns an empty role when the user is not a member.
func memberRole(ctx context.Context, tx *sql.Tx, org, user string) (string, error) {
	var role string
	err := tx.QueryRowContext(ctx, `SELECT role FROM memberships WHERE org_id=$1 AND user_id=$2`, org, user).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return role, err
}

func canManage(role string) bool { return role == "owner" || role == "admin" }

func (a *App) deleteOrg(w http.ResponseWriter, r *http.Request) {
	ok := a.changeOrg(w, r, func(tx *sql.Tx, org, role string) (int, string) {
		if role != "owner" {
			return 404, "organization not found"
		}
		for _, query := range []string{
			`UPDATE organizations SET deleted_at=now() WHERE id=$1`,
			`DELETE FROM memberships WHERE org_id=$1`,
			`DELETE FROM invitations WHERE org_id=$1`,
		} {
			if _, err := tx.ExecContext(r.Context(), query, org); err != nil {
				return 500, "internal error"
			}
		}
		return http.StatusNoContent, ""
	})
	if ok {
		a.audit(r.Context(), current(r).ID, "", r.PathValue("org"), "organization.deleted")
	}
}

func (a *App) listOrgs(w http.ResponseWriter, r *http.Request) {
	u := current(r)
	rows, e := a.db.QueryContext(r.Context(), `SELECT o.id::text,o.name,o.slug,m.role FROM organizations o JOIN memberships m ON m.org_id=o.id WHERE m.user_id=$1 AND o.deleted_at IS NULL ORDER BY o.created_at`, u.ID)
	if e != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	defer rows.Close()
	out := make([]map[string]string, 0)
	for rows.Next() {
		var id, name, slug, role string
		if rows.Scan(&id, &name, &slug, &role) != nil {
			continue
		}
		out = append(out, map[string]string{"id": id, "name": name, "slug": slug, "role": role})
	}
	writeJSON(w, 200, out)
}

func (a *App) createOrg(w http.ResponseWriter, r *http.Request) {
	var in orgInput
	if !decode(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if len(in.Name) < 1 || len(in.Name) > 120 || !ValidOrganizationSlug(in.Slug) {
		writeJSON(w, 400, message{"name and a valid slug (lowercase letters, numbers, hyphens) are required"})
		return
	}
	id := newID()
	tx, e := a.db.BeginTx(r.Context(), nil)
	if e != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(r.Context(), `INSERT INTO organizations(id,name,slug) VALUES($1,$2,$3)`, id, in.Name, in.Slug); e != nil {
		writeJSON(w, 409, message{"organization could not be created"})
		return
	}
	if _, e = tx.ExecContext(r.Context(), `INSERT INTO memberships(org_id,user_id,role) VALUES($1,$2,'owner')`, id, current(r).ID); e != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	if e = tx.Commit(); e != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	a.audit(r.Context(), current(r).ID, "", id, "organization.created")
	writeJSON(w, 201, map[string]string{"id": id, "name": in.Name, "slug": in.Slug, "role": "owner"})
}

func (a *App) listMembers(w http.ResponseWriter, r *http.Request) {
	u := current(r)
	org := r.PathValue("org")
	if !a.isMember(r.Context(), org, u.ID) {
		writeJSON(w, 404, message{"organization not found"})
		return
	}
	rows, e := a.db.QueryContext(r.Context(), `SELECT u.id::text,u.email,u.name,m.role,u.email_verified FROM memberships m JOIN users u ON u.id=m.user_id WHERE m.org_id=$1 AND u.disabled_at IS NULL ORDER BY u.created_at`, org)
	if e != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	defer rows.Close()
	type member struct {
		ID       string `json:"id"`
		Email    string `json:"email"`
		Name     string `json:"name"`
		Role     string `json:"role"`
		Verified bool   `json:"email_verified"`
	}
	out := make([]member, 0)
	for rows.Next() {
		var x member
		if rows.Scan(&x.ID, &x.Email, &x.Name, &x.Role, &x.Verified) == nil {
			out = append(out, x)
		}
	}
	writeJSON(w, 200, out)
}

// putMember changes an existing member's role, or invites a user who is not a member yet.
func (a *App) putMember(w http.ResponseWriter, r *http.Request) {
	actor, target := current(r), r.PathValue("user")
	var in membershipInput
	if !decode(w, r, &in) {
		return
	}
	if in.UserID != "" && in.UserID != target {
		writeJSON(w, 400, message{"user_id does not match path"})
		return
	}
	if in.Role != "admin" && in.Role != "member" {
		writeJSON(w, 400, message{"role must be admin or member"})
		return
	}
	event := "organization.member.updated"
	ok := a.changeOrg(w, r, func(tx *sql.Tx, org, role string) (int, string) {
		if !canManage(role) {
			return 403, "organization admin access required"
		}
		if role != "owner" && in.Role != "member" {
			return 403, "only owners can grant admin role"
		}
		if !validID(target) {
			return 404, "user not found"
		}
		targetRole, err := memberRole(r.Context(), tx, org, target)
		if err != nil {
			return 500, "internal error"
		}
		switch {
		case targetRole == "owner":
			return 409, "owner membership cannot be changed"
		case targetRole == "admin" && role != "owner":
			return 403, "only owners can manage admins"
		case targetRole != "":
			if _, err = tx.ExecContext(r.Context(), `UPDATE memberships SET role=$3 WHERE org_id=$1 AND user_id=$2`, org, target, in.Role); err != nil {
				return 500, "internal error"
			}
			return 200, "member role updated"
		}
		event = "organization.invitation.created"
		var exists bool
		if err = tx.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND disabled_at IS NULL)`, target).Scan(&exists); err != nil {
			return 500, "internal error"
		}
		if !exists {
			return 404, "user not found"
		}
		res, err := tx.ExecContext(r.Context(), `INSERT INTO invitations(org_id,user_id,role,expires_at) VALUES($1,$2,$3,now()+interval '7 days') ON CONFLICT(org_id,user_id) DO UPDATE SET role=EXCLUDED.role,created_at=now(),expires_at=EXCLUDED.expires_at WHERE $4 OR invitations.role='member' OR invitations.expires_at<=now()`, org, target, in.Role, role == "owner")
		if err != nil {
			return 500, "internal error"
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return 403, "only owners can manage admins"
		}
		return 202, "invitation created; the user must accept it"
	})
	if ok {
		a.audit(r.Context(), actor.ID, target, r.PathValue("org"), event)
	}
}

// deleteMember removes a member. Anyone except the owner can also remove themselves.
func (a *App) deleteMember(w http.ResponseWriter, r *http.Request) {
	actor, target := current(r), r.PathValue("user")
	leaving := target == actor.ID
	if !leaving && !actor.Verified {
		writeJSON(w, 403, message{"verify your email address first"})
		return
	}
	event, done := "organization.member.removed", "member removed"
	if leaving {
		event, done = "organization.member.left", "you left the organization"
	}
	ok := a.changeOrg(w, r, func(tx *sql.Tx, org, role string) (int, string) {
		if leaving {
			switch role {
			case "":
				return 404, "organization not found"
			case "owner":
				return 409, "transfer ownership or delete the organization first"
			}
		} else {
			if !canManage(role) {
				return 403, "organization admin access required"
			}
			targetRole := ""
			if validID(target) {
				var err error
				if targetRole, err = memberRole(r.Context(), tx, org, target); err != nil {
					return 500, "internal error"
				}
			}
			if targetRole == "" || targetRole == "owner" {
				return 404, "member not found or cannot be removed"
			}
			if targetRole == "admin" && role != "owner" {
				return 403, "only owners can manage admins"
			}
		}
		if _, err := tx.ExecContext(r.Context(), `DELETE FROM memberships WHERE org_id=$1 AND user_id=$2`, org, target); err != nil {
			return 500, "internal error"
		}
		return 200, done
	})
	if ok {
		a.audit(r.Context(), actor.ID, target, r.PathValue("org"), event)
	}
}

// transferOrg makes another member the owner. The previous owner stays on as an admin.
func (a *App) transferOrg(w http.ResponseWriter, r *http.Request) {
	var in struct {
		UserID   string `json:"user_id"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	actor := current(r)
	if !validID(in.UserID) || in.UserID == actor.ID {
		writeJSON(w, 400, message{"user_id must identify another member"})
		return
	}
	if !a.confirmPassword(w, r, in.Password) {
		return
	}
	ok := a.changeOrg(w, r, func(tx *sql.Tx, org, role string) (int, string) {
		if role != "owner" {
			return 403, "only the owner can transfer ownership"
		}
		// Locking the user keeps their account from being deleted while they become the owner.
		var id string
		err := tx.QueryRowContext(r.Context(), `SELECT id::text FROM users WHERE id=$1 AND disabled_at IS NULL AND email_verified FOR SHARE`, in.UserID).Scan(&id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 500, "internal error"
		}
		targetRole, roleErr := memberRole(r.Context(), tx, org, in.UserID)
		if roleErr != nil {
			return 500, "internal error"
		}
		if err != nil || targetRole == "" {
			return 409, "the new owner must be a member with a verified email address"
		}
		if _, err = tx.ExecContext(r.Context(), `UPDATE memberships SET role='admin' WHERE org_id=$1 AND user_id=$2`, org, actor.ID); err != nil {
			return 500, "internal error"
		}
		if _, err = tx.ExecContext(r.Context(), `UPDATE memberships SET role='owner' WHERE org_id=$1 AND user_id=$2`, org, in.UserID); err != nil {
			return 500, "internal error"
		}
		return 200, "ownership transferred"
	})
	if ok {
		a.audit(r.Context(), actor.ID, in.UserID, r.PathValue("org"), "organization.ownership.transferred")
	}
}

func (a *App) isMember(ctx context.Context, org, user string) bool {
	var yes bool
	e := a.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM memberships WHERE org_id=$1 AND user_id=$2)`, org, user).Scan(&yes)
	return e == nil && yes
}
