#pragma once

#include <arbeiter_auth/client.hpp>

/// Sends the SDK's requests with esp_http_client, verifying servers against ESP-IDF's
/// certificate bundle.
class EspTransport final : public arbeiter::auth::Transport {
public:
    arbeiter::auth::HttpResponse send(const std::string& method, const std::string& url,
                                      const std::string& body, const std::string& cookie) override;
};
