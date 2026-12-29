package com.arbeiter.auth;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;

import java.io.IOException;
import java.net.CookieManager;
import java.net.CookiePolicy;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;

/** HTTP client for the cookie-session Arbeiter authentication API. */
public final class AuthClient {
    private final String baseUrl;
    private final ObjectMapper json = new ObjectMapper();
    private final HttpClient http;

    public AuthClient(String baseUrl) {
        if (baseUrl == null || baseUrl.isBlank()) throw new IllegalArgumentException("baseUrl is required");
        this.baseUrl = baseUrl.replaceAll("/+$", "");
        CookieManager cookies = new CookieManager(null, CookiePolicy.ACCEPT_ORIGINAL_SERVER);
        this.http = HttpClient.newBuilder().cookieHandler(cookies).connectTimeout(Duration.ofSeconds(10)).build();
    }

    private JsonNode request(String method, String path, JsonNode body) {
        HttpRequest.Builder builder = HttpRequest.newBuilder(URI.create(baseUrl + path))
                .timeout(Duration.ofSeconds(20)).header("Accept", "application/json");
        if (body != null) builder.header("Content-Type", "application/json");
        HttpRequest.BodyPublisher publisher;
        try { publisher = body == null ? HttpRequest.BodyPublishers.noBody() : HttpRequest.BodyPublishers.ofString(json.writeValueAsString(body)); }
        catch (IOException e) { throw new IllegalStateException("Could not encode request JSON", e); }
        HttpResponse<String> response;
        try { response = http.send(builder.method(method, publisher).build(), HttpResponse.BodyHandlers.ofString()); }
        catch (IOException e) { throw new IllegalStateException("Authentication API request failed", e); }
        catch (InterruptedException e) { Thread.currentThread().interrupt(); throw new IllegalStateException("Authentication API request interrupted", e); }
        if (response.statusCode() == 204) return null;
        JsonNode payload;
        try { payload = response.body().isBlank() ? null : json.readTree(response.body()); }
        catch (IOException e) { payload = json.createObjectNode().put("message", response.body()); }
        if (response.statusCode() < 200 || response.statusCode() >= 300) {
            String message = payload == null ? "Authentication API request failed" : payload.path("message").asText("Authentication API request failed");
            throw new AuthException(response.statusCode(), message);
        }
        return payload;
    }

    private ObjectNode object() { return json.createObjectNode(); }

    // BEGIN GENERATED ENDPOINTS: do not edit; run `go run ./cmd/sdkgen` in apps/backend
    /** Create an account. Pass null to omit name. */
    public JsonNode signUp(String email, String password, String name) {
        ObjectNode body = object().put("email", email).put("password", password);
        if (name != null) body.put("name", name);
        return request("POST", "/v1/sign-up", body);
    }

    /** Authenticate and create a session. */
    public JsonNode signIn(String email, String password) {
        return request("POST", "/v1/sign-in", object().put("email", email).put("password", password));
    }

    /** List the optional sign-up methods this server has enabled. */
    public JsonNode listAuthMethods() {
        return request("GET", "/v1/auth/methods", null);
    }

    /** Create an account with a username and sign in. Pass null to omit name. */
    public JsonNode signUpWithUsername(String username, String password, String name) {
        ObjectNode body = object().put("username", username).put("password", password);
        if (name != null) body.put("name", name);
        return request("POST", "/v1/username/sign-up", body);
    }

    /** Sign in with a username. */
    public JsonNode signInWithUsername(String username, String password) {
        return request("POST", "/v1/username/sign-in", object().put("username", username).put("password", password));
    }

    /** Text a sign-in code to a phone number. */
    public JsonNode requestPhoneCode(String phone) {
        return request("POST", "/v1/phone/code", object().put("phone", phone));
    }

    /** Sign in with a texted code, creating the account the first time. Pass null to omit name. */
    public JsonNode verifyPhoneCode(String phone, String code, String name) {
        ObjectNode body = object().put("phone", phone).put("code", code);
        if (name != null) body.put("name", name);
        return request("POST", "/v1/phone/verify", body);
    }

    /** Start a social sign-in and get the address to open. Pass null to omit platform. */
    public JsonNode startOauth(String provider, String platform) {
        ObjectNode body = object();
        if (platform != null) body.put("platform", platform);
        return request("POST", "/v1/oauth/" + segment(provider) + "/start", body);
    }

    /** Finish a social sign-in, creating the account the first time. */
    public JsonNode completeOauth(String code, String verifier) {
        return request("POST", "/v1/oauth/complete", object().put("code", code).put("verifier", verifier));
    }

    /** Get the message a wallet must sign. */
    public JsonNode createWalletChallenge(String wallet, String address) {
        return request("POST", "/v1/wallet/challenge", object().put("wallet", wallet).put("address", address));
    }

    /** Sign in with a signed wallet message, creating the account the first time. */
    public JsonNode verifyWallet(String challengeId, String signature) {
        return request("POST", "/v1/wallet/verify", object().put("challenge_id", challengeId).put("signature", signature));
    }

    /** Revoke the current session. */
    public JsonNode signOut() {
        return request("POST", "/v1/sign-out", object());
    }

    /** Read the current user. */
    public JsonNode me() {
        return request("GET", "/v1/me", null);
    }

    /** Update the current profile. */
    public JsonNode updateMe(String name) {
        return request("PATCH", "/v1/me", object().put("name", name));
    }

    /** Delete the account after confirming the password, which is empty for accounts without one. */
    public JsonNode deleteAccount(String password) {
        return request("DELETE", "/v1/me", object().put("password", password));
    }

    /** Set the email address of an account that has not verified one, and send a verification email. Pass null to omit password. */
    public JsonNode setEmail(String email, String password) {
        ObjectNode body = object().put("email", email);
        if (password != null) body.put("password", password);
        return request("POST", "/v1/me/email", body);
    }

    /** List the current user's sessions. */
    public JsonNode listSessions() {
        return request("GET", "/v1/sessions", null);
    }

    /** Revoke a session. */
    public JsonNode revokeSession(String sessionId) {
        return request("DELETE", "/v1/sessions/" + segment(sessionId), null);
    }

    /** Send a verification email. */
    public JsonNode requestEmailVerification() {
        return request("POST", "/v1/email/verification", object());
    }

    /** Verify an email address with the emailed token. */
    public JsonNode verifyEmail(String token) {
        return request("POST", "/v1/email/verification/consume", object().put("token", token));
    }

    /** Send a password reset email. */
    public JsonNode requestPasswordReset(String email) {
        return request("POST", "/v1/password/reset", object().put("email", email));
    }

    /** Set a new password with the emailed token. */
    public JsonNode resetPassword(String token, String password) {
        return request("POST", "/v1/password/reset/consume", object().put("token", token).put("password", password));
    }

    /** List the current user's organizations. */
    public JsonNode listOrganizations() {
        return request("GET", "/v1/organizations", null);
    }

    /** Create an organization owned by the current user. */
    public JsonNode createOrganization(String name, String slug) {
        return request("POST", "/v1/organizations", object().put("name", name).put("slug", slug));
    }

    /** Delete an organization (owner only). */
    public JsonNode deleteOrganization(String organizationId) {
        return request("DELETE", "/v1/organizations/" + segment(organizationId), null);
    }

    /** List an organization's members. */
    public JsonNode listMembers(String organizationId) {
        return request("GET", "/v1/organizations/" + segment(organizationId) + "/members", null);
    }

    /** Change a member's role (200), or invite a user who is not a member yet (202). */
    public JsonNode upsertMember(String organizationId, String userId, String role) {
        return request("PUT", "/v1/organizations/" + segment(organizationId) + "/members/" + segment(userId), object().put("role", role));
    }

    /** Remove a member. Pass the current user's ID to leave. */
    public JsonNode deleteMember(String organizationId, String userId) {
        return request("DELETE", "/v1/organizations/" + segment(organizationId) + "/members/" + segment(userId), null);
    }

    /** Make another member the owner (owner only, password required). */
    public JsonNode transferOrganization(String organizationId, String userId, String password) {
        return request("POST", "/v1/organizations/" + segment(organizationId) + "/transfer", object().put("user_id", userId).put("password", password));
    }

    /** List an organization's pending invitations (admin or owner). */
    public JsonNode listOrganizationInvitations(String organizationId) {
        return request("GET", "/v1/organizations/" + segment(organizationId) + "/invitations", null);
    }

    /** Cancel a pending invitation. */
    public JsonNode cancelInvitation(String organizationId, String userId) {
        return request("DELETE", "/v1/organizations/" + segment(organizationId) + "/invitations/" + segment(userId), null);
    }

    /** List invitations addressed to the current user. */
    public JsonNode listInvitations() {
        return request("GET", "/v1/invitations", null);
    }

    /** Accept an invitation. */
    public JsonNode acceptInvitation(String organizationId) {
        return request("POST", "/v1/invitations/" + segment(organizationId) + "/accept", object());
    }

    /** Decline an invitation. */
    public JsonNode declineInvitation(String organizationId) {
        return request("DELETE", "/v1/invitations/" + segment(organizationId), null);
    }
    // END GENERATED ENDPOINTS

    private static String segment(String value) { return URLEncoder.encode(value, StandardCharsets.UTF_8).replace("+", "%20"); }
}
