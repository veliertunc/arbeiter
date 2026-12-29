#include "arbeiter_auth/c_api.h"
#include "arbeiter_auth/client.hpp"

#include <cstdlib>
#include <cstring>
#include <functional>
#include <memory>
#include <string>

struct arbeiter_auth_client {
    explicit arbeiter_auth_client(const char* base) : sdk(base ? base : "") {}
    arbeiter::auth::AuthClient sdk;
    std::string error;
};

namespace {
char* copy_string(const std::string& value) {
    auto* result = static_cast<char*>(std::malloc(value.size() + 1));
    if (!result) return nullptr;
    std::memcpy(result, value.c_str(), value.size() + 1);
    return result;
}
std::string text(const char* value) { return value ? value : ""; }
char* invoke(arbeiter_auth_client* client, const std::function<nlohmann::json()>& operation) {
    if (!client) return nullptr;
    try { auto result = operation(); client->error.clear(); return copy_string(result.dump()); }
    catch (const std::exception& error) { client->error = error.what(); return nullptr; }
}
}

extern "C" {
arbeiter_auth_client* arbeiter_auth_client_new(const char* base_url) {
    if (!base_url) return nullptr;
    try { return new arbeiter_auth_client(base_url); } catch (...) { return nullptr; }
}
void arbeiter_auth_client_free(arbeiter_auth_client* client) { delete client; }
const char* arbeiter_auth_client_error(const arbeiter_auth_client* client) { return client ? client->error.c_str() : "client is null"; }
void arbeiter_auth_string_free(char* value) { std::free(value); }

// BEGIN GENERATED ENDPOINTS: do not edit; run `go run ./cmd/sdkgen` in apps/backend
char *arbeiter_auth_sign_up(arbeiter_auth_client *client, const char *email, const char *password, const char *name) {
    return invoke(client, [&] { return client->sdk.sign_up(text(email), text(password), text(name)); });
}
char *arbeiter_auth_sign_in(arbeiter_auth_client *client, const char *email, const char *password) {
    return invoke(client, [&] { return client->sdk.sign_in(text(email), text(password)); });
}
char *arbeiter_auth_list_auth_methods(arbeiter_auth_client *client) {
    return invoke(client, [&] { return client->sdk.list_auth_methods(); });
}
char *arbeiter_auth_sign_up_with_username(arbeiter_auth_client *client, const char *username, const char *password, const char *name) {
    return invoke(client, [&] { return client->sdk.sign_up_with_username(text(username), text(password), text(name)); });
}
char *arbeiter_auth_sign_in_with_username(arbeiter_auth_client *client, const char *username, const char *password) {
    return invoke(client, [&] { return client->sdk.sign_in_with_username(text(username), text(password)); });
}
char *arbeiter_auth_request_phone_code(arbeiter_auth_client *client, const char *phone) {
    return invoke(client, [&] { return client->sdk.request_phone_code(text(phone)); });
}
char *arbeiter_auth_verify_phone_code(arbeiter_auth_client *client, const char *phone, const char *code, const char *name) {
    return invoke(client, [&] { return client->sdk.verify_phone_code(text(phone), text(code), text(name)); });
}
char *arbeiter_auth_start_oauth(arbeiter_auth_client *client, const char *provider, const char *platform) {
    return invoke(client, [&] { return client->sdk.start_oauth(text(provider), text(platform)); });
}
char *arbeiter_auth_complete_oauth(arbeiter_auth_client *client, const char *code, const char *verifier) {
    return invoke(client, [&] { return client->sdk.complete_oauth(text(code), text(verifier)); });
}
char *arbeiter_auth_create_wallet_challenge(arbeiter_auth_client *client, const char *wallet, const char *address) {
    return invoke(client, [&] { return client->sdk.create_wallet_challenge(text(wallet), text(address)); });
}
char *arbeiter_auth_verify_wallet(arbeiter_auth_client *client, const char *challenge_id, const char *signature) {
    return invoke(client, [&] { return client->sdk.verify_wallet(text(challenge_id), text(signature)); });
}
char *arbeiter_auth_sign_out(arbeiter_auth_client *client) {
    return invoke(client, [&] { return client->sdk.sign_out(); });
}
char *arbeiter_auth_me(arbeiter_auth_client *client) {
    return invoke(client, [&] { return client->sdk.me(); });
}
char *arbeiter_auth_update_me(arbeiter_auth_client *client, const char *name) {
    return invoke(client, [&] { return client->sdk.update_me(text(name)); });
}
char *arbeiter_auth_delete_account(arbeiter_auth_client *client, const char *password) {
    return invoke(client, [&] { return client->sdk.delete_account(text(password)); });
}
char *arbeiter_auth_set_email(arbeiter_auth_client *client, const char *email, const char *password) {
    return invoke(client, [&] { return client->sdk.set_email(text(email), text(password)); });
}
char *arbeiter_auth_list_sessions(arbeiter_auth_client *client) {
    return invoke(client, [&] { return client->sdk.list_sessions(); });
}
char *arbeiter_auth_revoke_session(arbeiter_auth_client *client, const char *session_id) {
    return invoke(client, [&] { return client->sdk.revoke_session(text(session_id)); });
}
char *arbeiter_auth_request_email_verification(arbeiter_auth_client *client) {
    return invoke(client, [&] { return client->sdk.request_email_verification(); });
}
char *arbeiter_auth_verify_email(arbeiter_auth_client *client, const char *token) {
    return invoke(client, [&] { return client->sdk.verify_email(text(token)); });
}
char *arbeiter_auth_request_password_reset(arbeiter_auth_client *client, const char *email) {
    return invoke(client, [&] { return client->sdk.request_password_reset(text(email)); });
}
char *arbeiter_auth_reset_password(arbeiter_auth_client *client, const char *token, const char *password) {
    return invoke(client, [&] { return client->sdk.reset_password(text(token), text(password)); });
}
char *arbeiter_auth_list_organizations(arbeiter_auth_client *client) {
    return invoke(client, [&] { return client->sdk.list_organizations(); });
}
char *arbeiter_auth_create_organization(arbeiter_auth_client *client, const char *name, const char *slug) {
    return invoke(client, [&] { return client->sdk.create_organization(text(name), text(slug)); });
}
char *arbeiter_auth_delete_organization(arbeiter_auth_client *client, const char *organization_id) {
    return invoke(client, [&] { return client->sdk.delete_organization(text(organization_id)); });
}
char *arbeiter_auth_list_members(arbeiter_auth_client *client, const char *organization_id) {
    return invoke(client, [&] { return client->sdk.list_members(text(organization_id)); });
}
char *arbeiter_auth_upsert_member(arbeiter_auth_client *client, const char *organization_id, const char *user_id, const char *role) {
    return invoke(client, [&] { return client->sdk.upsert_member(text(organization_id), text(user_id), text(role)); });
}
char *arbeiter_auth_delete_member(arbeiter_auth_client *client, const char *organization_id, const char *user_id) {
    return invoke(client, [&] { return client->sdk.delete_member(text(organization_id), text(user_id)); });
}
char *arbeiter_auth_transfer_organization(arbeiter_auth_client *client, const char *organization_id, const char *user_id, const char *password) {
    return invoke(client, [&] { return client->sdk.transfer_organization(text(organization_id), text(user_id), text(password)); });
}
char *arbeiter_auth_list_organization_invitations(arbeiter_auth_client *client, const char *organization_id) {
    return invoke(client, [&] { return client->sdk.list_organization_invitations(text(organization_id)); });
}
char *arbeiter_auth_cancel_invitation(arbeiter_auth_client *client, const char *organization_id, const char *user_id) {
    return invoke(client, [&] { return client->sdk.cancel_invitation(text(organization_id), text(user_id)); });
}
char *arbeiter_auth_list_invitations(arbeiter_auth_client *client) {
    return invoke(client, [&] { return client->sdk.list_invitations(); });
}
char *arbeiter_auth_accept_invitation(arbeiter_auth_client *client, const char *organization_id) {
    return invoke(client, [&] { return client->sdk.accept_invitation(text(organization_id)); });
}
char *arbeiter_auth_decline_invitation(arbeiter_auth_client *client, const char *organization_id) {
    return invoke(client, [&] { return client->sdk.decline_invitation(text(organization_id)); });
}
// END GENERATED ENDPOINTS
}
