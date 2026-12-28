#ifndef ARBEITER_ACCOUNT_SERVICE_H
#define ARBEITER_ACCOUNT_SERVICE_H

#include <stdbool.h>

#include "esp_err.h"

#ifdef __cplusplus
extern "C" {
#endif

typedef enum {
    ACCOUNT_SIGNED_OUT,
    ACCOUNT_BUSY,
    ACCOUNT_SIGNED_IN,
} account_status_t;

typedef struct {
    account_status_t status;
    char error[96]; /* Empty unless the last operation failed. */
    char name[128];
    char email[255];
    bool email_verified;
    char organizations[256]; /* One "name (role)" per line. */
} account_state_t;

/* Called from the account task after every state change. */
typedef void (*account_changed_cb_t)(void);

/* Requests run one at a time on their own task, so none of these functions wait for the network. */
esp_err_t account_service_start(account_changed_cb_t on_changed);
void account_service_get(account_state_t *state);
esp_err_t account_service_sign_in(const char *email, const char *password);
esp_err_t account_service_sign_out(void);

#ifdef __cplusplus
}
#endif

#endif
