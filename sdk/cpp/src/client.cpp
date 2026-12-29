#include "arbeiter_auth/client.hpp"

#include <algorithm>
#include <cctype>

namespace arbeiter::auth {
namespace {

std::string encode_segment(const std::string& value) {
    static const char hex[] = "0123456789ABCDEF";
    std::string out;
    for (unsigned char byte : value) {
        if (std::isalnum(byte) || byte == '-' || byte == '_' || byte == '.' || byte == '~') out += static_cast<char>(byte);
        else { out += '%'; out += hex[byte >> 4]; out += hex[byte & 15]; }
    }
    return out;
}

} // namespace

AuthError::AuthError(long status, std::string message) : std::runtime_error(std::move(message)), status_(status) {}

AuthClient::AuthClient(std::string base_url, std::shared_ptr<Transport> transport)
    : base_url_(std::move(base_url)), transport_(std::move(transport)) {
    while (!base_url_.empty() && base_url_.back() == '/') base_url_.pop_back();
    if (base_url_.empty() || !transport_) throw std::invalid_argument("base URL and transport are required");
}

nlohmann::json AuthClient::request(const std::string& method, const std::string& path, const nlohmann::json* body) {
    const auto response = transport_->send(method, base_url_ + path, body ? body->dump() : "", session_cookie_);
    for (const auto& [key, value] : response.headers) {
        std::string lowered = key; std::transform(lowered.begin(), lowered.end(), lowered.begin(), [](unsigned char c){return static_cast<char>(std::tolower(c));});
        if (lowered == "set-cookie" && value.rfind("session=", 0) == 0) session_cookie_ = value.substr(0, value.find(';'));
    }
    if (response.status == 204) return nullptr;
    nlohmann::json payload = nullptr;
    try { if (!response.body.empty()) payload = nlohmann::json::parse(response.body); }
    catch (...) { payload = nlohmann::json{{"message", response.body}}; }
    if (response.status < 200 || response.status >= 300) {
        const auto message = payload.is_object() ? payload.value("message", std::string("request failed")) : std::string("request failed");
        throw AuthError(response.status, message);
    }
    return payload;
}

// BEGIN GENERATED ENDPOINTS: do not edit; run `go run ./cmd/sdkgen` in apps/backend
nlohmann::json AuthClient::sign_up(const std::string& email, const std::string& password, const std::string& name) {
    auto body = nlohmann::json::object();
    body["email"] = email;
    body["password"] = password;
    if (!name.empty()) body["name"] = name;
    return request("POST", "/v1/sign-up", &body);
}

nlohmann::json AuthClient::sign_in(const std::string& email, const std::string& password) {
    auto body = nlohmann::json::object();
    body["email"] = email;
    body["password"] = password;
    return request("POST", "/v1/sign-in", &body);
}

nlohmann::json AuthClient::list_auth_methods() {
    return request("GET", "/v1/auth/methods");
}

nlohmann::json AuthClient::sign_up_with_username(const std::string& username, const std::string& password, const std::string& name) {
    auto body = nlohmann::json::object();
    body["username"] = username;
    body["password"] = password;
    if (!name.empty()) body["name"] = name;
    return request("POST", "/v1/username/sign-up", &body);
}

nlohmann::json AuthClient::sign_in_with_username(const std::string& username, const std::string& password) {
    auto body = nlohmann::json::object();
    body["username"] = username;
    body["password"] = password;
    return request("POST", "/v1/username/sign-in", &body);
}

nlohmann::json AuthClient::request_phone_code(const std::string& phone) {
    auto body = nlohmann::json::object();
    body["phone"] = phone;
    return request("POST", "/v1/phone/code", &body);
}

nlohmann::json AuthClient::verify_phone_code(const std::string& phone, const std::string& code, const std::string& name) {
    auto body = nlohmann::json::object();
    body["phone"] = phone;
    body["code"] = code;
    if (!name.empty()) body["name"] = name;
    return request("POST", "/v1/phone/verify", &body);
}

nlohmann::json AuthClient::start_oauth(const std::string& provider, const std::string& platform) {
    auto body = nlohmann::json::object();
    if (!platform.empty()) body["platform"] = platform;
    return request("POST", "/v1/oauth/" + encode_segment(provider) + "/start", &body);
}

nlohmann::json AuthClient::complete_oauth(const std::string& code, const std::string& verifier) {
    auto body = nlohmann::json::object();
    body["code"] = code;
    body["verifier"] = verifier;
    return request("POST", "/v1/oauth/complete", &body);
}

nlohmann::json AuthClient::create_wallet_challenge(const std::string& wallet, const std::string& address) {
    auto body = nlohmann::json::object();
    body["wallet"] = wallet;
    body["address"] = address;
    return request("POST", "/v1/wallet/challenge", &body);
}

nlohmann::json AuthClient::verify_wallet(const std::string& challenge_id, const std::string& signature) {
    auto body = nlohmann::json::object();
    body["challenge_id"] = challenge_id;
    body["signature"] = signature;
    return request("POST", "/v1/wallet/verify", &body);
}

nlohmann::json AuthClient::sign_out() {
    auto body = nlohmann::json::object();
    return request("POST", "/v1/sign-out", &body);
}

nlohmann::json AuthClient::me() {
    return request("GET", "/v1/me");
}

nlohmann::json AuthClient::update_me(const std::string& name) {
    auto body = nlohmann::json::object();
    body["name"] = name;
    return request("PATCH", "/v1/me", &body);
}

nlohmann::json AuthClient::delete_account(const std::string& password) {
    auto body = nlohmann::json::object();
    body["password"] = password;
    return request("DELETE", "/v1/me", &body);
}

nlohmann::json AuthClient::set_email(const std::string& email, const std::string& password) {
    auto body = nlohmann::json::object();
    body["email"] = email;
    if (!password.empty()) body["password"] = password;
    return request("POST", "/v1/me/email", &body);
}

nlohmann::json AuthClient::list_sessions() {
    return request("GET", "/v1/sessions");
}

nlohmann::json AuthClient::revoke_session(const std::string& session_id) {
    return request("DELETE", "/v1/sessions/" + encode_segment(session_id));
}

nlohmann::json AuthClient::request_email_verification() {
    auto body = nlohmann::json::object();
    return request("POST", "/v1/email/verification", &body);
}

nlohmann::json AuthClient::verify_email(const std::string& token) {
    auto body = nlohmann::json::object();
    body["token"] = token;
    return request("POST", "/v1/email/verification/consume", &body);
}

nlohmann::json AuthClient::request_password_reset(const std::string& email) {
    auto body = nlohmann::json::object();
    body["email"] = email;
    return request("POST", "/v1/password/reset", &body);
}

nlohmann::json AuthClient::reset_password(const std::string& token, const std::string& password) {
    auto body = nlohmann::json::object();
    body["token"] = token;
    body["password"] = password;
    return request("POST", "/v1/password/reset/consume", &body);
}

nlohmann::json AuthClient::list_organizations() {
    return request("GET", "/v1/organizations");
}

nlohmann::json AuthClient::create_organization(const std::string& name, const std::string& slug) {
    auto body = nlohmann::json::object();
    body["name"] = name;
    body["slug"] = slug;
    return request("POST", "/v1/organizations", &body);
}

nlohmann::json AuthClient::delete_organization(const std::string& organization_id) {
    return request("DELETE", "/v1/organizations/" + encode_segment(organization_id));
}

nlohmann::json AuthClient::list_members(const std::string& organization_id) {
    return request("GET", "/v1/organizations/" + encode_segment(organization_id) + "/members");
}

nlohmann::json AuthClient::upsert_member(const std::string& organization_id, const std::string& user_id, const std::string& role) {
    auto body = nlohmann::json::object();
    body["role"] = role;
    return request("PUT", "/v1/organizations/" + encode_segment(organization_id) + "/members/" + encode_segment(user_id), &body);
}

nlohmann::json AuthClient::delete_member(const std::string& organization_id, const std::string& user_id) {
    return request("DELETE", "/v1/organizations/" + encode_segment(organization_id) + "/members/" + encode_segment(user_id));
}

nlohmann::json AuthClient::transfer_organization(const std::string& organization_id, const std::string& user_id, const std::string& password) {
    auto body = nlohmann::json::object();
    body["user_id"] = user_id;
    body["password"] = password;
    return request("POST", "/v1/organizations/" + encode_segment(organization_id) + "/transfer", &body);
}

nlohmann::json AuthClient::list_organization_invitations(const std::string& organization_id) {
    return request("GET", "/v1/organizations/" + encode_segment(organization_id) + "/invitations");
}

nlohmann::json AuthClient::cancel_invitation(const std::string& organization_id, const std::string& user_id) {
    return request("DELETE", "/v1/organizations/" + encode_segment(organization_id) + "/invitations/" + encode_segment(user_id));
}

nlohmann::json AuthClient::list_invitations() {
    return request("GET", "/v1/invitations");
}

nlohmann::json AuthClient::accept_invitation(const std::string& organization_id) {
    auto body = nlohmann::json::object();
    return request("POST", "/v1/invitations/" + encode_segment(organization_id) + "/accept", &body);
}

nlohmann::json AuthClient::decline_invitation(const std::string& organization_id) {
    return request("DELETE", "/v1/invitations/" + encode_segment(organization_id));
}
// END GENERATED ENDPOINTS

} // namespace arbeiter::auth
