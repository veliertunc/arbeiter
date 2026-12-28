#include "auth_client.h"

#include "auth_config.h"
#include "device_transport.hpp"

#include <memory>

using arbeiter::auth::AuthClient;
using arbeiter::auth::AuthError;

// The SDK reports errors with exceptions. Callers are C tasks, so none may leave this function.
int auth_client_sign_in_and_check(void) {
    if (AUTH_EMAIL[0] == '\0' || AUTH_PASSWORD[0] == '\0') return -1;
    // The client keeps the session cookie in RAM between calls.
    static std::unique_ptr<AuthClient> client;
    try {
        if (!client) {
            auto fresh = std::make_unique<AuthClient>("https://" AUTH_API_HOST ":" AUTH_API_PORT, std::make_shared<DeviceTransport>());
            fresh->sign_in(AUTH_EMAIL, AUTH_PASSWORD);
            client = std::move(fresh);
        }
        // The profile stays in RAM and is deliberately never logged.
        (void)client->me();
        return 0;
    } catch (const AuthError& error) {
        if (error.status() == 401) client.reset(); // The session ended; sign in again next time.
        return -1;
    } catch (...) {
        return -1;
    }
}
