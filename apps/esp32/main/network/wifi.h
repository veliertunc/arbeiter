#ifndef ARBEITER_WIFI_H
#define ARBEITER_WIFI_H

#include <stdbool.h>

#include "esp_err.h"

#ifdef __cplusplus
extern "C" {
#endif

/* Starts joining the network set in menuconfig and keeps reconnecting in the background. */
esp_err_t wifi_start(void);
bool wifi_is_configured(void);
bool wifi_is_connected(void);

#ifdef __cplusplus
}
#endif

#endif
