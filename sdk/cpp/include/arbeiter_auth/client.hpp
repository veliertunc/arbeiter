#pragma once

#include <memory>
#include <stdexcept>
#include <string>
#include <utility>
#include <vector>

#include <nlohmann/json.hpp>

namespace arbeiter::auth {

struct HttpResponse {
    long status{};
    std::string body;
    std::vector<std::pair<std::string, std::string>> headers;
};

/// Performs one HTTP request. Implement this to use the SDK without libcurl, for example on a
/// microcontroller. Verify TLS certificates, do not follow redirects, and throw a
/// std::exception when no HTTP response was received. `body` and `cookie` may be empty; send
/// `Content-Type: application/json` only with a body.
class Transport {
public:
    virtual ~Transport() = default;
    virtual HttpResponse send(const std::string& method, const std::string& url,
                              const std::string& body, const std::string& cookie) = 0;
};

class AuthError : public std::runtime_error {
public:
    AuthError(long status, std::string message);
    long status() const noexcept { return status_; }
private:
    long status_;
};

class AuthClient {
public:
    /// Uses libcurl. Not available in builds without curl_transport.cpp.
    explicit AuthClient(std::string base_url);
    AuthClient(std::string base_url, std::shared_ptr<Transport> transport);

    // BEGIN GENERATED ENDPOINTS: do not edit; run `go run ./cmd/sdkgen` in apps/backend
    /// Create an account. An empty name is omitted.
    nlohmann::json sign_up(const std::string& email, const std::string& password, const std::string& name = {});
    /// Authenticate and create a session.
    nlohmann::json sign_in(const std::string& email, const std::string& password);
    /// Revoke the current session.
    nlohmann::json sign_out();
    /// Read the current user.
    nlohmann::json me();
    /// Update the current profile.
    nlohmann::json update_me(const std::string& name);
    /// Delete the account after password confirmation.
    nlohmann::json delete_account(const std::string& password);
    /// List the current user's sessions.
    nlohmann::json list_sessions();
    /// Revoke a session.
    nlohmann::json revoke_session(const std::string& session_id);
    /// Send a verification email.
    nlohmann::json request_email_verification();
    /// Verify an email address with the emailed token.
    nlohmann::json verify_email(const std::string& token);
    /// Send a password reset email.
    nlohmann::json request_password_reset(const std::string& email);
    /// Set a new password with the emailed token.
    nlohmann::json reset_password(const std::string& token, const std::string& password);
    /// List the current user's organizations.
    nlohmann::json list_organizations();
    /// Create an organization owned by the current user.
    nlohmann::json create_organization(const std::string& name, const std::string& slug);
    /// Delete an organization (owner only).
    nlohmann::json delete_organization(const std::string& organization_id);
    /// List an organization's members.
    nlohmann::json list_members(const std::string& organization_id);
    /// Change a member's role (200), or invite a user who is not a member yet (202).
    nlohmann::json upsert_member(const std::string& organization_id, const std::string& user_id, const std::string& role);
    /// Remove a member. Pass the current user's ID to leave.
    nlohmann::json delete_member(const std::string& organization_id, const std::string& user_id);
    /// Make another member the owner (owner only, password required).
    nlohmann::json transfer_organization(const std::string& organization_id, const std::string& user_id, const std::string& password);
    /// List an organization's pending invitations (admin or owner).
    nlohmann::json list_organization_invitations(const std::string& organization_id);
    /// Cancel a pending invitation.
    nlohmann::json cancel_invitation(const std::string& organization_id, const std::string& user_id);
    /// List invitations addressed to the current user.
    nlohmann::json list_invitations();
    /// Accept an invitation.
    nlohmann::json accept_invitation(const std::string& organization_id);
    /// Decline an invitation.
    nlohmann::json decline_invitation(const std::string& organization_id);
    // END GENERATED ENDPOINTS

private:
    nlohmann::json request(const std::string& method, const std::string& path, const nlohmann::json* body = nullptr);
    std::string base_url_;
    std::shared_ptr<Transport> transport_;
    std::string session_cookie_;
};

} // namespace arbeiter::auth
