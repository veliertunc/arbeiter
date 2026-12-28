#include "account_service.h"

#include <cstdio>
#include <memory>
#include <mutex>
#include <new>
#include <string>

#include <arbeiter_auth/client.hpp>

#include "esp_log.h"
#include "esp_transport.hpp"
#include "freertos/FreeRTOS.h"
#include "freertos/queue.h"
#include "freertos/task.h"
#include "mbedtls/platform_util.h"
#include "sdkconfig.h"
#include "wifi.h"

using arbeiter::auth::AuthClient;
using arbeiter::auth::AuthError;

namespace {

constexpr const char* kTag = "account";
// The TLS handshake and JSON parsing both run on this stack.
constexpr uint32_t kTaskStackBytes = 10 * 1024;

struct Command {
    bool sign_in = false;
    char email[255] = {};
    char password[73] = {}; // The API accepts at most 72 bytes.
    ~Command() { mbedtls_platform_zeroize(password, sizeof(password)); }
};

QueueHandle_t s_commands;
std::mutex s_state_mutex;
account_state_t s_state;
account_changed_cb_t s_on_changed;

template <size_t Size>
void copy_text(char (&destination)[Size], const std::string& source) {
    (void)snprintf(destination, Size, "%s", source.c_str());
}

void publish(const account_state_t& state) {
    {
        const std::lock_guard<std::mutex> lock(s_state_mutex);
        s_state = state;
    }
    s_on_changed();
}

account_state_t load_account(AuthClient& client) {
    account_state_t state = {};
    const auto user = client.me();
    state.status = ACCOUNT_SIGNED_IN;
    copy_text(state.name, user.value("name", std::string()));
    copy_text(state.email, user.value("email", std::string()));
    state.email_verified = user.value("email_verified", false);

    std::string organizations;
    for (const auto& organization : client.list_organizations()) {
        organizations += organization.value("name", std::string()) + " (" + organization.value("role", std::string()) + ")\n";
    }
    copy_text(state.organizations, organizations);
    return state;
}

account_state_t failed(account_status_t status, const std::string& message) {
    account_state_t state = {};
    state.status = status;
    copy_text(state.error, message);
    return state;
}

account_state_t run(AuthClient& client, const Command& command) {
    if (!wifi_is_configured()) return failed(ACCOUNT_SIGNED_OUT, "Set up Wi-Fi in menuconfig first");
    if (!wifi_is_connected()) return failed(ACCOUNT_SIGNED_OUT, "Wi-Fi is not connected yet");
    try {
        if (command.sign_in) {
            client.sign_in(command.email, command.password);
            return load_account(client);
        }
        client.sign_out();
        return {};
    } catch (const AuthError& error) {
        ESP_LOGW(kTag, "The API answered with HTTP %ld", error.status());
        // Signing out with a session that has already ended is still a sign-out.
        if (!command.sign_in && error.status() == 401) return {};
        return failed(ACCOUNT_SIGNED_OUT, error.what());
    } catch (const std::exception& error) {
        ESP_LOGW(kTag, "Request failed: %s", error.what());
        return failed(ACCOUNT_SIGNED_OUT, error.what());
    }
}

void account_task(void*) {
    std::unique_ptr<AuthClient> client;
    for (;;) {
        Command* received = nullptr;
        if (xQueueReceive(s_commands, &received, portMAX_DELAY) != pdTRUE) continue;
        const std::unique_ptr<Command> command(received);
        account_state_t before;
        account_service_get(&before);
        account_state_t busy = before;
        busy.status = ACCOUNT_BUSY;
        busy.error[0] = '\0';
        publish(busy);

        account_state_t result;
        try {
            // A new client for each sign-in, so sessions of different users never mix.
            if (command->sign_in || !client) {
                client = std::make_unique<AuthClient>(CONFIG_APP_AUTH_API_URL, std::make_shared<EspTransport>());
            }
            result = run(*client, *command);
        } catch (const std::exception& error) {
            result = failed(ACCOUNT_SIGNED_OUT, error.what());
        }
        if (!command->sign_in && result.error[0] != '\0') {
            // The session still exists on the server, so keep showing the account.
            account_state_t kept = before;
            copy_text(kept.error, result.error);
            result = kept;
        }
        if (result.status == ACCOUNT_SIGNED_OUT) client.reset();
        publish(result);
    }
}

esp_err_t submit(std::unique_ptr<Command> command) {
    if (!s_commands) return ESP_ERR_INVALID_STATE;
    Command* raw = command.get();
    if (xQueueSend(s_commands, &raw, 0) != pdTRUE) return ESP_ERR_INVALID_STATE;
    (void)command.release();
    return ESP_OK;
}

} // namespace

esp_err_t account_service_start(account_changed_cb_t on_changed) {
    if (!on_changed || s_commands) return ESP_ERR_INVALID_ARG;
    s_on_changed = on_changed;
    s_commands = xQueueCreate(1, sizeof(Command*));
    if (!s_commands) return ESP_ERR_NO_MEM;
    if (xTaskCreate(account_task, "account", kTaskStackBytes, nullptr, tskIDLE_PRIORITY + 2, nullptr) != pdPASS) {
        vQueueDelete(s_commands);
        s_commands = nullptr;
        return ESP_ERR_NO_MEM;
    }
    return ESP_OK;
}

void account_service_get(account_state_t* state) {
    const std::lock_guard<std::mutex> lock(s_state_mutex);
    *state = s_state;
}

esp_err_t account_service_sign_in(const char* email, const char* password) {
    if (!email || !password) return ESP_ERR_INVALID_ARG;
    std::unique_ptr<Command> command(new (std::nothrow) Command);
    if (!command) return ESP_ERR_NO_MEM;
    command->sign_in = true;
    if (snprintf(command->email, sizeof(command->email), "%s", email) >= static_cast<int>(sizeof(command->email)) ||
        snprintf(command->password, sizeof(command->password), "%s", password) >= static_cast<int>(sizeof(command->password))) {
        return ESP_ERR_INVALID_ARG;
    }
    return submit(std::move(command));
}

esp_err_t account_service_sign_out(void) {
    std::unique_ptr<Command> command(new (std::nothrow) Command);
    if (!command) return ESP_ERR_NO_MEM;
    return submit(std::move(command));
}
