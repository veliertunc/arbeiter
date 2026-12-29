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

    def list_auth_methods(self):
        """List the optional sign-up methods this server has enabled."""
        return self._request("GET", "/v1/auth/methods")

    def sign_up_with_username(self, username: str, password: str, name: str | None = None):
        """Create an account with a username and sign in."""
        body = {"username": username, "password": password}
        if name is not None:
            body["name"] = name
        return self._request("POST", "/v1/username/sign-up", body)

    def sign_in_with_username(self, username: str, password: str):
        """Sign in with a username."""
        return self._request("POST", "/v1/username/sign-in", {"username": username, "password": password})

    def request_phone_code(self, phone: str):
        """Text a sign-in code to a phone number."""
        return self._request("POST", "/v1/phone/code", {"phone": phone})

    def verify_phone_code(self, phone: str, code: str, name: str | None = None):
        """Sign in with a texted code, creating the account the first time."""
        body = {"phone": phone, "code": code}
        if name is not None:
            body["name"] = name
        return self._request("POST", "/v1/phone/verify", body)

    def start_oauth(self, provider: str, platform: str | None = None):
        """Start a social sign-in and get the address to open."""
        body = {}
        if platform is not None:
            body["platform"] = platform
        return self._request("POST", f"/v1/oauth/{_segment(provider)}/start", body)

    def complete_oauth(self, code: str, verifier: str):
        """Finish a social sign-in, creating the account the first time."""
        return self._request("POST", "/v1/oauth/complete", {"code": code, "verifier": verifier})

    def create_wallet_challenge(self, wallet: str, address: str):
        """Get the message a wallet must sign."""
        return self._request("POST", "/v1/wallet/challenge", {"wallet": wallet, "address": address})

    def verify_wallet(self, challenge_id: str, signature: str):
        """Sign in with a signed wallet message, creating the account the first time."""
        return self._request("POST", "/v1/wallet/verify", {"challenge_id": challenge_id, "signature": signature})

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
        """Delete the account after confirming the password, which is empty for accounts without one."""
        return self._request("DELETE", "/v1/me", {"password": password})

    def set_email(self, email: str, password: str | None = None):
        """Set the email address of an account that has not verified one, and send a verification email."""
        body = {"email": email}
        if password is not None:
            body["password"] = password
        return self._request("POST", "/v1/me/email", body)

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
