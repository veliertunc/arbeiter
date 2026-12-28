#ifndef ARBEITER_AUTH_C_API_H
#define ARBEITER_AUTH_C_API_H

#ifdef __cplusplus
extern "C" {
#endif

typedef struct arbeiter_auth_client arbeiter_auth_client;

arbeiter_auth_client *arbeiter_auth_client_new(const char *base_url);
void arbeiter_auth_client_free(arbeiter_auth_client *client);
const char *arbeiter_auth_client_error(const arbeiter_auth_client *client);
void arbeiter_auth_string_free(char *value);

/* BEGIN GENERATED ENDPOINTS: do not edit; run `go run ./cmd/sdkgen` in apps/backend */
/* Create an account. A NULL or empty name is omitted. */
char *arbeiter_auth_sign_up(arbeiter_auth_client *client, const char *email, const char *password, const char *name);
/* Authenticate and create a session. */
char *arbeiter_auth_sign_in(arbeiter_auth_client *client, const char *email, const char *password);
/* Revoke the current session. */
char *arbeiter_auth_sign_out(arbeiter_auth_client *client);
/* Read the current user. */
char *arbeiter_auth_me(arbeiter_auth_client *client);
/* Update the current profile. */
char *arbeiter_auth_update_me(arbeiter_auth_client *client, const char *name);
/* Delete the account after password confirmation. */
char *arbeiter_auth_delete_account(arbeiter_auth_client *client, const char *password);
/* List the current user's sessions. */
char *arbeiter_auth_list_sessions(arbeiter_auth_client *client);
/* Revoke a session. */
char *arbeiter_auth_revoke_session(arbeiter_auth_client *client, const char *session_id);
/* Send a verification email. */
char *arbeiter_auth_request_email_verification(arbeiter_auth_client *client);
/* Verify an email address with the emailed token. */
char *arbeiter_auth_verify_email(arbeiter_auth_client *client, const char *token);
/* Send a password reset email. */
char *arbeiter_auth_request_password_reset(arbeiter_auth_client *client, const char *email);
/* Set a new password with the emailed token. */
char *arbeiter_auth_reset_password(arbeiter_auth_client *client, const char *token, const char *password);
/* List the current user's organizations. */
char *arbeiter_auth_list_organizations(arbeiter_auth_client *client);
/* Create an organization owned by the current user. */
char *arbeiter_auth_create_organization(arbeiter_auth_client *client, const char *name, const char *slug);
/* Delete an organization (owner only). */
char *arbeiter_auth_delete_organization(arbeiter_auth_client *client, const char *organization_id);
/* List an organization's members. */
char *arbeiter_auth_list_members(arbeiter_auth_client *client, const char *organization_id);
/* Change a member's role (200), or invite a user who is not a member yet (202). */
char *arbeiter_auth_upsert_member(arbeiter_auth_client *client, const char *organization_id, const char *user_id, const char *role);
/* Remove a member. Pass the current user's ID to leave. */
char *arbeiter_auth_delete_member(arbeiter_auth_client *client, const char *organization_id, const char *user_id);
/* Make another member the owner (owner only, password required). */
char *arbeiter_auth_transfer_organization(arbeiter_auth_client *client, const char *organization_id, const char *user_id, const char *password);
/* List an organization's pending invitations (admin or owner). */
char *arbeiter_auth_list_organization_invitations(arbeiter_auth_client *client, const char *organization_id);
/* Cancel a pending invitation. */
char *arbeiter_auth_cancel_invitation(arbeiter_auth_client *client, const char *organization_id, const char *user_id);
/* List invitations addressed to the current user. */
char *arbeiter_auth_list_invitations(arbeiter_auth_client *client);
/* Accept an invitation. */
char *arbeiter_auth_accept_invitation(arbeiter_auth_client *client, const char *organization_id);
/* Decline an invitation. */
char *arbeiter_auth_decline_invitation(arbeiter_auth_client *client, const char *organization_id);
/* END GENERATED ENDPOINTS */

#ifdef __cplusplus
}
#endif
#endif
