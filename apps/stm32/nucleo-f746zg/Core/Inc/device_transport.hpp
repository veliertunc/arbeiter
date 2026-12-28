#pragma once

#include <arbeiter_auth/client.hpp>

/// Sends the SDK's requests as HTTP/1.1 over tls_connection. Every request goes to
/// AUTH_API_HOST, whatever host its URL names.
class DeviceTransport final : public arbeiter::auth::Transport {
public:
    arbeiter::auth::HttpResponse send(const std::string& method, const std::string& url,
                                      const std::string& body, const std::string& cookie) override;
};
