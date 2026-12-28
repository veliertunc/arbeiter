#include "device_transport.hpp"

#include "auth_config.h"
#include "tls_connection.h"

#include <cstdlib>
#include <cstring>
#include <memory>
#include <stdexcept>
#include <strings.h>

using arbeiter::auth::HttpResponse;

namespace {

constexpr size_t kMaxResponseBytes = 16U * 1024U;

struct ConnectionDeleter {
    void operator()(tls_connection_t* connection) const { tls_connection_close(connection); }
};

[[noreturn]] void malformed() { throw std::runtime_error("malformed HTTP response"); }

std::string trim(const std::string& value) {
    const auto first = value.find_first_not_of(" \t");
    if (first == std::string::npos) return {};
    return value.substr(first, value.find_last_not_of(" \t") - first + 1);
}

unsigned long parse_number(const std::string& text, int base) {
    char* end = nullptr;
    const unsigned long value = std::strtoul(text.c_str(), &end, base);
    // A chunk size may be followed by an extension.
    if (end == text.c_str() || (*end != '\0' && *end != ';' && *end != ' ') || value > kMaxResponseBytes) malformed();
    return value;
}

std::string decode_chunks(const std::string& data) {
    std::string out;
    for (size_t position = 0;;) {
        const auto line_end = data.find("\r\n", position);
        if (line_end == std::string::npos) malformed();
        const size_t length = parse_number(data.substr(position, line_end - position), 16);
        if (length == 0) return out;
        position = line_end + 2;
        if (data.size() < position + length + 2) malformed();
        out.append(data, position, length);
        position += length + 2;
    }
}

HttpResponse parse_response(const std::string& raw) {
    const auto head_end = raw.find("\r\n\r\n");
    if (head_end == std::string::npos || raw.compare(0, 7, "HTTP/1.") != 0) malformed();
    HttpResponse response;
    const auto status = raw.find(' ');
    if (status == std::string::npos || status > head_end) malformed();
    response.status = std::strtol(raw.c_str() + status, nullptr, 10);
    if (response.status < 200 || response.status > 599) malformed();

    bool chunked = false, sized = false;
    size_t length = 0;
    for (size_t line = raw.find("\r\n") + 2; line < head_end + 2;) {
        const auto line_end = raw.find("\r\n", line);
        const auto colon = raw.find(':', line);
        if (colon != std::string::npos && colon < line_end) {
            const std::string key = raw.substr(line, colon - line);
            const std::string value = trim(raw.substr(colon + 1, line_end - colon - 1));
            if (strcasecmp(key.c_str(), "Transfer-Encoding") == 0) chunked = strcasecmp(value.c_str(), "chunked") == 0;
            if (strcasecmp(key.c_str(), "Content-Length") == 0) { sized = true; length = parse_number(value, 10); }
            response.headers.emplace_back(key, value);
        }
        line = line_end + 2;
    }
    if (response.status == 204) return response;
    const size_t body = head_end + 4;
    if (chunked) response.body = decode_chunks(raw.substr(body));
    else if (sized && raw.size() - body < length) malformed();
    else response.body = raw.substr(body, sized ? length : std::string::npos);
    return response;
}

} // namespace

HttpResponse DeviceTransport::send(const std::string& method, const std::string& url,
                                   const std::string& body, const std::string& cookie) {
    const auto scheme = url.find("://");
    const auto path = scheme == std::string::npos ? std::string::npos : url.find('/', scheme + 3);
    if (path == std::string::npos) throw std::invalid_argument("the request URL has no path");

    std::string request = method + " " + url.substr(path) + " HTTP/1.1\r\nHost: " AUTH_API_HOST;
    if (std::strcmp(AUTH_API_PORT, "443") != 0) request += ":" AUTH_API_PORT;
    request += "\r\nAccept: application/json\r\nConnection: close\r\n";
    if (!cookie.empty()) request += "Cookie: " + cookie + "\r\n";
    if (!body.empty()) request += "Content-Type: application/json\r\nContent-Length: " + std::to_string(body.size()) + "\r\n";
    request += "\r\n";

    const std::unique_ptr<tls_connection_t, ConnectionDeleter> connection(tls_connection_open());
    if (!connection) throw std::runtime_error("could not open a verified TLS connection");
    if (tls_connection_write(connection.get(), request.data(), request.size()) != 0 ||
        tls_connection_write(connection.get(), body.data(), body.size()) != 0) {
        throw std::runtime_error("could not send the request");
    }

    std::string raw;
    char chunk[512];
    int received;
    while ((received = tls_connection_read(connection.get(), chunk, sizeof(chunk))) > 0) {
        if (raw.size() + static_cast<size_t>(received) > kMaxResponseBytes) throw std::runtime_error("the response is too large");
        raw.append(chunk, static_cast<size_t>(received));
    }
    if (received < 0) throw std::runtime_error("could not read the response");
    return parse_response(raw);
}
