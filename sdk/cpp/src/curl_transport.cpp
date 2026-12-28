// The default transport. Leave this file and c_api.cpp out of the build on platforms without
// libcurl, and pass your own Transport to AuthClient instead.
#include "arbeiter_auth/client.hpp"

#include <curl/curl.h>

#include <algorithm>
#include <cctype>
#include <mutex>

namespace arbeiter::auth {
namespace {

class CurlTransport final : public Transport {
public:
    CurlTransport() {
        static std::once_flag initialized;
        std::call_once(initialized, [] { if (curl_global_init(CURL_GLOBAL_DEFAULT) != CURLE_OK) throw std::runtime_error("curl initialization failed"); });
    }

    HttpResponse send(const std::string& method, const std::string& url, const std::string& body, const std::string& cookie) override {
        CURL* handle = curl_easy_init();
        if (!handle) throw std::runtime_error("could not create HTTP request");
        HttpResponse response;
        curl_slist* headers = nullptr;
        headers = curl_slist_append(headers, "Accept: application/json");
        if (!body.empty()) headers = curl_slist_append(headers, "Content-Type: application/json");
        if (!cookie.empty()) headers = curl_slist_append(headers, ("Cookie: " + cookie).c_str());
        curl_easy_setopt(handle, CURLOPT_URL, url.c_str());
        curl_easy_setopt(handle, CURLOPT_CUSTOMREQUEST, method.c_str());
        curl_easy_setopt(handle, CURLOPT_HTTPHEADER, headers);
        curl_easy_setopt(handle, CURLOPT_FOLLOWLOCATION, 0L);
        curl_easy_setopt(handle, CURLOPT_CONNECTTIMEOUT, 10L);
        curl_easy_setopt(handle, CURLOPT_TIMEOUT, 20L);
        curl_easy_setopt(handle, CURLOPT_SSL_VERIFYPEER, 1L);
        curl_easy_setopt(handle, CURLOPT_SSL_VERIFYHOST, 2L);
        curl_easy_setopt(handle, CURLOPT_WRITEFUNCTION, +[](char* data, size_t size, size_t count, void* context) -> size_t {
            auto* output = static_cast<std::string*>(context); output->append(data, size * count); return size * count;
        });
        curl_easy_setopt(handle, CURLOPT_WRITEDATA, &response.body);
        curl_easy_setopt(handle, CURLOPT_HEADERFUNCTION, +[](char* data, size_t size, size_t count, void* context) -> size_t {
            auto* output = static_cast<HttpResponse*>(context); const size_t bytes = size * count;
            std::string line(data, bytes); const auto colon = line.find(':');
            if (colon != std::string::npos) {
                std::string key = line.substr(0, colon); std::transform(key.begin(), key.end(), key.begin(), [](unsigned char c){return static_cast<char>(std::tolower(c));});
                auto value = line.substr(colon + 1); const auto first = value.find_first_not_of(" \t\r\n"); const auto last = value.find_last_not_of(" \t\r\n");
                value = first == std::string::npos ? "" : value.substr(first, last - first + 1);
                output->headers.emplace_back(std::move(key), std::move(value));
            }
            return bytes;
        });
        curl_easy_setopt(handle, CURLOPT_HEADERDATA, &response);
        if (!body.empty()) curl_easy_setopt(handle, CURLOPT_POSTFIELDS, body.c_str());
        const CURLcode result = curl_easy_perform(handle);
        if (result != CURLE_OK) {
            const std::string error = curl_easy_strerror(result); curl_slist_free_all(headers); curl_easy_cleanup(handle); throw std::runtime_error(error);
        }
        curl_easy_getinfo(handle, CURLINFO_RESPONSE_CODE, &response.status);
        curl_slist_free_all(headers); curl_easy_cleanup(handle);
        return response;
    }
};

} // namespace

AuthClient::AuthClient(std::string base_url) : AuthClient(std::move(base_url), std::make_shared<CurlTransport>()) {}

} // namespace arbeiter::auth
