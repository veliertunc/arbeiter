#include "esp_transport.hpp"

#include <memory>
#include <stdexcept>

#include "esp_crt_bundle.h"
#include "esp_http_client.h"
#include "sdkconfig.h"

using arbeiter::auth::HttpResponse;

namespace {

constexpr size_t kMaxResponseBytes = 16 * 1024;

struct ClientDeleter {
    void operator()(esp_http_client_handle_t client) const { esp_http_client_cleanup(client); }
};
using Client = std::unique_ptr<esp_http_client, ClientDeleter>;

esp_http_client_method_t parse_method(const std::string& method) {
    if (method == "GET") return HTTP_METHOD_GET;
    if (method == "POST") return HTTP_METHOD_POST;
    if (method == "PUT") return HTTP_METHOD_PUT;
    if (method == "PATCH") return HTTP_METHOD_PATCH;
    if (method == "DELETE") return HTTP_METHOD_DELETE;
    throw std::invalid_argument("unsupported HTTP method");
}

// Called from C, so exceptions must not leave this function.
esp_err_t collect_header(esp_http_client_event_t* event) {
    if (event->event_id != HTTP_EVENT_ON_HEADER) return ESP_OK;
    try {
        static_cast<HttpResponse*>(event->user_data)->headers.emplace_back(event->header_key, event->header_value);
        return ESP_OK;
    } catch (...) {
        return ESP_FAIL;
    }
}

void check(esp_err_t result, const char* message) {
    if (result != ESP_OK) throw std::runtime_error(message);
}

} // namespace

HttpResponse EspTransport::send(const std::string& method, const std::string& url,
                                const std::string& body, const std::string& cookie) {
#if !CONFIG_APP_AUTH_ALLOW_HTTP
    if (url.rfind("https://", 0) != 0) throw std::runtime_error("The API URL must use https");
#endif
    HttpResponse response;
    esp_http_client_config_t config = {};
    config.url = url.c_str();
    config.method = parse_method(method);
    config.timeout_ms = 15000;
    config.disable_auto_redirect = true;
    config.event_handler = collect_header;
    config.user_data = &response;
    config.buffer_size = 1024;
    config.buffer_size_tx = 1024;
    config.crt_bundle_attach = esp_crt_bundle_attach;

    const Client client(esp_http_client_init(&config));
    if (!client) throw std::runtime_error("Could not create the HTTP request");
    check(esp_http_client_set_header(client.get(), "Accept", "application/json"), "Could not set headers");
    if (!body.empty()) check(esp_http_client_set_header(client.get(), "Content-Type", "application/json"), "Could not set headers");
    if (!cookie.empty()) check(esp_http_client_set_header(client.get(), "Cookie", cookie.c_str()), "Could not set headers");

    check(esp_http_client_open(client.get(), static_cast<int>(body.size())), "Could not reach the server");
    for (size_t sent = 0; sent < body.size();) {
        const int written = esp_http_client_write(client.get(), body.data() + sent, static_cast<int>(body.size() - sent));
        if (written <= 0) throw std::runtime_error("Could not send the request");
        sent += static_cast<size_t>(written);
    }
    if (esp_http_client_fetch_headers(client.get()) < 0) throw std::runtime_error("No response from the server");
    response.status = esp_http_client_get_status_code(client.get());

    char chunk[512];
    int received;
    while ((received = esp_http_client_read(client.get(), chunk, sizeof(chunk))) > 0) {
        if (response.body.size() + static_cast<size_t>(received) > kMaxResponseBytes) throw std::runtime_error("The response is too large");
        response.body.append(chunk, static_cast<size_t>(received));
    }
    // A 204 response has no body to complete.
    if (received < 0 || (response.status != 204 && !esp_http_client_is_complete_data_received(client.get()))) {
        throw std::runtime_error("The response was cut off");
    }
    return response;
}
