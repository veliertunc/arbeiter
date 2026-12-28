package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"time"
)

// listInvitations returns the pending invitations addressed to the current user.
func (a *App) listInvitations(w http.ResponseWriter, r *http.Request) {
	type invitation struct {
		OrgID     string    `json:"organization_id"`
		Name      string    `json:"name"`
		Slug      string    `json:"slug"`
		Role      string    `json:"role"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	rows, err := a.db.QueryContext(r.Context(), `SELECT o.id::text,o.name,o.slug,i.role,i.expires_at FROM invitations i JOIN organizations o ON o.id=i.org_id WHERE i.user_id=$1 AND i.expires_at>now() AND o.deleted_at IS NULL ORDER BY i.created_at`, current(r).ID)
	if err != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	defer rows.Close()
	out := make([]invitation, 0)
	for rows.Next() {
		var x invitation
		if rows.Scan(&x.OrgID, &x.Name, &x.Slug, &x.Role, &x.ExpiresAt) != nil {
			writeJSON(w, 500, message{"internal error"})
			return
		}
		out = append(out, x)
	}
	if rows.Err() != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	writeJSON(w, 200, out)
}

func (a *App) acceptInvitation(w http.ResponseWriter, r *http.Request) {
	u := current(r)
	ok := a.changeOrg(w, r, func(tx *sql.Tx, org, _ string) (int, string) {
		var role string
		err := tx.QueryRowContext(r.Context(), `DELETE FROM invitations WHERE org_id=$1 AND user_id=$2 AND expires_at>now() RETURNING role`, org, u.ID).Scan(&role)
		if errors.Is(err, sql.ErrNoRows) {
			return 404, "invitation not found"
		}
		if err != nil {
			return 500, "internal error"
		}
		if _, err = tx.ExecContext(r.Context(), `INSERT INTO memberships(org_id,user_id,role) VALUES($1,$2,$3)`, org, u.ID, role); err != nil {
			return 500, "internal error"
		}
		return 200, "invitation accepted"
	})
	if ok {
		a.audit(r.Context(), u.ID, u.ID, r.PathValue("org"), "organization.invitation.accepted")
	}
}

func (a *App) declineInvitation(w http.ResponseWriter, r *http.Request) {
	u := current(r)
	ok := a.changeOrg(w, r, func(tx *sql.Tx, org, _ string) (int, string) {
		res, err := tx.ExecContext(r.Context(), `DELETE FROM invitations WHERE org_id=$1 AND user_id=$2`, org, u.ID)
		if err != nil {
			return 500, "internal error"
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return 404, "invitation not found"
		}
		return 200, "invitation declined"
	})
	if ok {
		a.audit(r.Context(), u.ID, u.ID, r.PathValue("org"), "organization.invitation.declined")
	}
}

// listOrgInvitations shows user IDs only: an invited person's email and name stay private until they accept.
func (a *App) listOrgInvitations(w http.ResponseWriter, r *http.Request) {
	org := r.PathValue("org")
	var role string
	if !validID(org) || a.db.QueryRowContext(r.Context(), `SELECT role FROM memberships WHERE org_id=$1 AND user_id=$2`, org, current(r).ID).Scan(&role) != nil || !canManage(role) {
		writeJSON(w, 403, message{"organization admin access required"})
		return
	}
	type invitation struct {
		UserID    string    `json:"user_id"`
		Role      string    `json:"role"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	rows, err := a.db.QueryContext(r.Context(), `SELECT user_id::text,role,expires_at FROM invitations WHERE org_id=$1 AND expires_at>now() ORDER BY created_at`, org)
	if err != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	defer rows.Close()
	out := make([]invitation, 0)
	for rows.Next() {
		var x invitation
		if rows.Scan(&x.UserID, &x.Role, &x.ExpiresAt) != nil {
			writeJSON(w, 500, message{"internal error"})
			return
		}
		out = append(out, x)
	}
	if rows.Err() != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	writeJSON(w, 200, out)
}

func (a *App) cancelInvitation(w http.ResponseWriter, r *http.Request) {
	target := r.PathValue("user")
	ok := a.changeOrg(w, r, func(tx *sql.Tx, org, role string) (int, string) {
		if !canManage(role) {
			return 403, "organization admin access required"
		}
		if !validID(target) {
			return 404, "invitation not found"
		}
		var invited string
		err := tx.QueryRowContext(r.Context(), `DELETE FROM invitations WHERE org_id=$1 AND user_id=$2 RETURNING role`, org, target).Scan(&invited)
		if errors.Is(err, sql.ErrNoRows) {
			return 404, "invitation not found"
		}
		if err != nil {
			return 500, "internal error"
		}
		if invited == "admin" && role != "owner" {
			return 403, "only owners can manage admins"
		}
		return 200, "invitation canceled"
	})
	if ok {
		a.audit(r.Context(), current(r).ID, target, r.PathValue("org"), "organization.invitation.canceled")
	}
}
