#include "arbeiter_auth/client.hpp"

#include <cassert>
#include <memory>

using namespace arbeiter::auth;
extern "C" int c_api_smoke(void);

class FakeTransport final : public Transport {
public:
    int calls = 0;
    std::string last_cookie;
    HttpResponse send(const std::string&, const std::string& url, const std::string&, const std::string& cookie) override {
        ++calls; last_cookie = cookie;
        const std::string sign_in_path = "/v1/sign-in";
        const std::string me_path = "/v1/me";
        if (url.size() >= sign_in_path.size() && url.compare(url.size()-sign_in_path.size(),sign_in_path.size(),sign_in_path)==0) return {200, R"({"id":"u1"})", {{"Set-Cookie","session=cpp-session; Path=/; HttpOnly"}}};
        if (url.size() >= me_path.size() && url.compare(url.size()-me_path.size(),me_path.size(),me_path)==0) return {200, R"({"email":"user@example.test"})", {}};
        return {401, R"({"message":"authentication required"})", {}};
    }
};

class RecordingTransport final : public Transport {
public:
    std::vector<std::string> calls;
    HttpResponse send(const std::string& method, const std::string& url, const std::string& body, const std::string&) override {
        calls.push_back(method + " " + url.substr(std::string("https://auth.example.test").size()) + (body.empty() ? "" : " " + body));
        return {204, "", {}};
    }
};

static void calls_invitation_and_transfer_endpoints() {
    auto transport = std::make_shared<RecordingTransport>();
    AuthClient client("https://auth.example.test", transport);
    client.transfer_organization("o/1", "u1", "secret");
    client.list_organization_invitations("o1");
    client.cancel_invitation("o1", "u1");
    client.list_invitations();
    client.accept_invitation("o1");
    client.decline_invitation("o1");
    client.sign_up("a@example.test", "secret");
    const std::vector<std::string> expected{
        R"(POST /v1/organizations/o%2F1/transfer {"password":"secret","user_id":"u1"})",
        "GET /v1/organizations/o1/invitations",
        "DELETE /v1/organizations/o1/invitations/u1",
        "GET /v1/invitations",
        "POST /v1/invitations/o1/accept {}",
        "DELETE /v1/invitations/o1",
        R"(POST /v1/sign-up {"email":"a@example.test","password":"secret"})",
    };
    assert(transport->calls == expected);
}

int main() {
    calls_invitation_and_transfer_endpoints();
    auto transport = std::make_shared<FakeTransport>();
    AuthClient client("https://auth.example.test/", transport);
    client.sign_in("user@example.test", "password");
    auto user = client.me();
    assert(user.at("email") == "user@example.test");
    assert(transport->last_cookie == "session=cpp-session");
    try { client.list_sessions(); assert(false); }
    catch (const AuthError& error) { assert(error.status() == 401); }
    assert(c_api_smoke() == 0);
    return 0;
}
