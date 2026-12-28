#include "wifi.h"

#include <stdatomic.h>

#include "esp_check.h"
#include "esp_event.h"
#include "esp_log.h"
#include "esp_netif.h"
#include "esp_timer.h"
#include "esp_wifi.h"
#include "nvs_flash.h"

#define RECONNECT_DELAY_US (5 * 1000 * 1000)

static const char *TAG = "wifi";
static atomic_bool s_connected;
static esp_timer_handle_t s_reconnect_timer;

static void reconnect(void *argument)
{
    (void)argument;
    (void)esp_wifi_connect();
}

static void on_event(void *argument, esp_event_base_t base, int32_t id, void *data)
{
    (void)argument;
    (void)data;
    if (base == WIFI_EVENT && id == WIFI_EVENT_STA_START) {
        (void)esp_wifi_connect();
    } else if (base == WIFI_EVENT && id == WIFI_EVENT_STA_DISCONNECTED) {
        s_connected = false;
        (void)esp_timer_start_once(s_reconnect_timer, RECONNECT_DELAY_US);
    } else if (base == IP_EVENT && id == IP_EVENT_STA_GOT_IP) {
        s_connected = true;
        ESP_LOGI(TAG, "Connected");
    }
}

/* Both settings may legitimately fill their field, without a terminator. */
static void copy_setting(uint8_t *field, size_t capacity, const char *value)
{
    for (size_t i = 0U; i < capacity && value[i] != '\0'; ++i) field[i] = (uint8_t)value[i];
}

bool wifi_is_configured(void)
{
    return CONFIG_APP_WIFI_SSID[0] != '\0';
}

bool wifi_is_connected(void)
{
    return s_connected;
}

esp_err_t wifi_start(void)
{
    if (!wifi_is_configured()) return ESP_ERR_INVALID_STATE;

    /* The Wi-Fi driver keeps its calibration data in NVS. */
    esp_err_t err = nvs_flash_init();
    if (err == ESP_ERR_NVS_NO_FREE_PAGES || err == ESP_ERR_NVS_NEW_VERSION_FOUND) {
        ESP_RETURN_ON_ERROR(nvs_flash_erase(), TAG, "NVS erase failed");
        err = nvs_flash_init();
    }
    ESP_RETURN_ON_ERROR(err, TAG, "NVS initialization failed");
    ESP_RETURN_ON_ERROR(esp_netif_init(), TAG, "Network interface initialization failed");
    ESP_RETURN_ON_ERROR(esp_event_loop_create_default(), TAG, "Event loop creation failed");
    if (!esp_netif_create_default_wifi_sta()) return ESP_ERR_NO_MEM;

    const esp_timer_create_args_t timer = { .callback = reconnect, .name = "wifi-reconnect" };
    ESP_RETURN_ON_ERROR(esp_timer_create(&timer, &s_reconnect_timer), TAG, "Timer creation failed");

    const wifi_init_config_t init = WIFI_INIT_CONFIG_DEFAULT();
    ESP_RETURN_ON_ERROR(esp_wifi_init(&init), TAG, "Wi-Fi initialization failed");
    ESP_RETURN_ON_ERROR(esp_event_handler_register(WIFI_EVENT, ESP_EVENT_ANY_ID, on_event, NULL), TAG, "Event registration failed");
    ESP_RETURN_ON_ERROR(esp_event_handler_register(IP_EVENT, IP_EVENT_STA_GOT_IP, on_event, NULL), TAG, "Event registration failed");

    wifi_config_t config = { 0 };
    copy_setting(config.sta.ssid, sizeof(config.sta.ssid), CONFIG_APP_WIFI_SSID);
    copy_setting(config.sta.password, sizeof(config.sta.password), CONFIG_APP_WIFI_PASSWORD);
    config.sta.threshold.authmode = CONFIG_APP_WIFI_PASSWORD[0] ? WIFI_AUTH_WPA2_PSK : WIFI_AUTH_OPEN;
    ESP_RETURN_ON_ERROR(esp_wifi_set_storage(WIFI_STORAGE_RAM), TAG, "Wi-Fi storage setup failed");
    ESP_RETURN_ON_ERROR(esp_wifi_set_mode(WIFI_MODE_STA), TAG, "Wi-Fi mode setup failed");
    ESP_RETURN_ON_ERROR(esp_wifi_set_config(WIFI_IF_STA, &config), TAG, "Wi-Fi configuration failed");
    return esp_wifi_start();
}
