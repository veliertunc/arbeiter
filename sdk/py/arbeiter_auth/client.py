"""Small standard-library client for the Arbeiter authentication API."""

from __future__ import annotations

import http.cookiejar
import json
from urllib.error import HTTPError, URLError
from urllib.request import HTTPCookieProcessor, Request, build_opener


class AuthError(Exception):
    def __init__(self, status: int, message: str, payload=None):
        super().__init__(message or f"Authentication API returned HTTP {status}")
        self.status = status
        self.payload = payload


class AuthClient:
    """Cookie-session API client. Reuse one instance to retain the session cookie."""

    def __init__(self, base_url: str, *, opener=None, timeout: float = 15.0):
        if not base_url:
            raise ValueError("base_url is required")
        self.base_url = base_url.rstrip("/")
        self.timeout = timeout
        self.opener = opener or build_opener(HTTPCookieProcessor(http.cookiejar.CookieJar()))

    def _request(self, method: str, path: str, body=None):
        data = None if body is None else json.dumps(body).encode("utf-8")
        headers = {"Accept": "application/json"}
        if data is not None:
            headers["Content-Type"] = "application/json"
        request = Request(self.base_url + path, data=data, headers=headers, method=method)
        try:
            with self.opener.open(request, timeout=self.timeout) as response:
                if response.status == 204:
                    return None
                raw = response.read()
                return json.loads(raw) if raw else None
        except HTTPError as error:
            raw = error.read()
            try:
                payload = json.loads(raw) if raw else None
            except json.JSONDecodeError:
                payload = {"message": raw.decode("utf-8", errors="replace")}
            raise AuthError(error.code, (payload or {}).get("message", ""), payload) from error
        except URLError as error:
            raise ConnectionError(f"authentication API request failed: {error.reason}") from error

    # BEGIN GENERATED ENDPOINTS: do not edit; run `go run ./cmd/sdkgen` in apps/backend
    def sign_up(self, email: str, password: str, name: str | None = None):
        """Create an account."""
        body = {"email": email, "password": password}
        if name is not None:
            body["name"] = name
        return self._request("POST", "/v1/sign-up", body)

    def sign_in(self, email: str, password: str):
        """Authenticate and create a session."""
        return self._request("POST", "/v1/sign-in", {"email": email, "password": password})

    def sign_out(self):
        """Revoke the current session."""
        return self._request("POST", "/v1/sign-out", {})

    def me(self):
        """Read the current user."""
        return self._request("GET", "/v1/me")

    def update_me(self, name: str):
        """Update the current profile."""
        return self._request("PATCH", "/v1/me", {"name": name})

    def delete_account(self, password: str):
        """Delete the account after password confirmation."""
        return self._request("DELETE", "/v1/me", {"password": password})

    def list_sessions(self):
        """List the current user's sessions."""
        return self._request("GET", "/v1/sessions")

    def revoke_session(self, session_id: str):
        """Revoke a session."""
        return self._request("DELETE", f"/v1/sessions/{_segment(session_id)}")

    def request_email_verification(self):
        """Send a verification email."""
        return self._request("POST", "/v1/email/verification", {})

    def verify_email(self, token: str):
        """Verify an email address with the emailed token."""
        return self._request("POST", "/v1/email/verification/consume", {"token": token})

    def request_password_reset(self, email: str):
        """Send a password reset email."""
        return self._request("POST", "/v1/password/reset", {"email": email})

    def reset_password(self, token: str, password: str):
        """Set a new password with the emailed token."""
        return self._request("POST", "/v1/password/reset/consume", {"token": token, "password": password})

    def list_organizations(self):
        """List the current user's organizations."""
        return self._request("GET", "/v1/organizations")

    def create_organization(self, name: str, slug: str):
        """Create an organization owned by the current user."""
        return self._request("POST", "/v1/organizations", {"name": name, "slug": slug})

    def delete_organization(self, organization_id: str):
        """Delete an organization (owner only)."""
        return self._request("DELETE", f"/v1/organizations/{_segment(organization_id)}")

    def list_members(self, organization_id: str):
        """List an organization's members."""
        return self._request("GET", f"/v1/organizations/{_segment(organization_id)}/members")

    def upsert_member(self, organization_id: str, user_id: str, role: str):
        """Change a member's role (200), or invite a user who is not a member yet (202)."""
        return self._request("PUT", f"/v1/organizations/{_segment(organization_id)}/members/{_segment(user_id)}", {"role": role})

    def delete_member(self, organization_id: str, user_id: str):
        """Remove a member. Pass the current user's ID to leave."""
        return self._request("DELETE", f"/v1/organizations/{_segment(organization_id)}/members/{_segment(user_id)}")

    def transfer_organization(self, organization_id: str, user_id: str, password: str):
        """Make another member the owner (owner only, password required)."""
        return self._request("POST", f"/v1/organizations/{_segment(organization_id)}/transfer", {"user_id": user_id, "password": password})

    def list_organization_invitations(self, organization_id: str):
        """List an organization's pending invitations (admin or owner)."""
        return self._request("GET", f"/v1/organizations/{_segment(organization_id)}/invitations")

    def cancel_invitation(self, organization_id: str, user_id: str):
        """Cancel a pending invitation."""
        return self._request("DELETE", f"/v1/organizations/{_segment(organization_id)}/invitations/{_segment(user_id)}")

    def list_invitations(self):
        """List invitations addressed to the current user."""
        return self._request("GET", "/v1/invitations")

    def accept_invitation(self, organization_id: str):
        """Accept an invitation."""
        return self._request("POST", f"/v1/invitations/{_segment(organization_id)}/accept", {})

    def decline_invitation(self, organization_id: str):
        """Decline an invitation."""
        return self._request("DELETE", f"/v1/invitations/{_segment(organization_id)}")
    # END GENERATED ENDPOINTS


def _segment(value: str) -> str:
    from urllib.parse import quote

    return quote(value, safe="")
