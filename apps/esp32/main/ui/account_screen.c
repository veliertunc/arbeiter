#include "account_screen.h"

#include <stdbool.h>
#include <stdio.h>

#include "account_service.h"
#include "esp_lvgl_port.h"
#include "widgets.h"

static lv_obj_t *s_home;
static lv_obj_t *s_screen;
static lv_obj_t *s_content;
static lv_obj_t *s_email_field;
static lv_obj_t *s_password_field;
static lv_obj_t *s_keyboard;
static char s_email[255]; /* Kept so that a failed sign-in does not clear it. */

static void show_account(void);

static void go_back(lv_event_t *event)
{
    (void)event;
    lv_screen_load(s_home);
    lv_obj_delete(s_screen);
    s_screen = NULL;
}

static void keyboard_focus(lv_event_t *event)
{
    lv_keyboard_set_textarea(s_keyboard, lv_event_get_target(event));
    lv_obj_clear_flag(s_keyboard, LV_OBJ_FLAG_HIDDEN);
}

static void keyboard_ready(lv_event_t *event)
{
    (void)event;
    lv_obj_add_flag(s_keyboard, LV_OBJ_FLAG_HIDDEN);
}

static lv_obj_t *add_text(const char *text, int y, uint32_t color)
{
    lv_obj_t *label = lv_label_create(s_content);
    lv_label_set_text(label, text);
    lv_obj_set_pos(label, 8, y);
    lv_obj_set_width(label, 224);
    lv_obj_set_style_text_color(label, lv_color_hex(color), 0);
    lv_obj_set_style_text_font(label, &lv_font_montserrat_12, 0);
    return label;
}

static void sign_in(lv_event_t *event)
{
    (void)event;
    (void)snprintf(s_email, sizeof(s_email), "%s", lv_textarea_get_text(s_email_field));
    esp_err_t err = account_service_sign_in(s_email, lv_textarea_get_text(s_password_field));
    lv_textarea_set_text(s_password_field, "");
    if (err != ESP_OK) (void)add_text("Check the email and password", 140, COLOR_ERROR);
}

static void sign_out(lv_event_t *event)
{
    (void)event;
    (void)account_service_sign_out();
}

static lv_obj_t *add_field(const char *placeholder, int y, uint32_t max_length)
{
    lv_obj_t *field = lv_textarea_create(s_content);
    lv_obj_set_pos(field, 8, y);
    lv_obj_set_size(field, 224, 36);
    lv_textarea_set_one_line(field, true);
    lv_textarea_set_placeholder_text(field, placeholder);
    lv_textarea_set_max_length(field, max_length);
    lv_obj_add_event_cb(field, keyboard_focus, LV_EVENT_FOCUSED, NULL);
    return field;
}

static void show_sign_in(const account_state_t *state)
{
    s_email_field = add_field("Email address", 0, 254);
    lv_textarea_set_text(s_email_field, s_email);
    s_password_field = add_field("Password", 44, 72);
    lv_textarea_set_password_mode(s_password_field, true);
    make_button(s_content, "Sign in", 8, 92, 224, 36, sign_in, NULL);
    if (state->error[0]) (void)add_text(state->error, 140, COLOR_ERROR);

    s_keyboard = lv_keyboard_create(s_content);
    lv_obj_set_size(s_keyboard, 240, 132);
    lv_obj_align(s_keyboard, LV_ALIGN_BOTTOM_MID, 0, 0);
    lv_obj_add_flag(s_keyboard, LV_OBJ_FLAG_HIDDEN);
    lv_obj_add_event_cb(s_keyboard, keyboard_ready, LV_EVENT_READY, NULL);
}

static void show_profile(const account_state_t *state)
{
    lv_obj_t *name = add_text(state->name[0] ? state->name : state->email, 0, COLOR_INK);
    lv_obj_set_style_text_font(name, &lv_font_montserrat_16, 0);
    lv_label_set_long_mode(name, LV_LABEL_LONG_DOT);
    lv_obj_set_height(name, 20);
    lv_obj_t *email = add_text(state->email, 24, COLOR_MUTED);
    lv_label_set_long_mode(email, LV_LABEL_LONG_DOT);
    lv_obj_set_height(email, 16);
    (void)add_text(state->email_verified ? "Email verified" : "Email not verified", 44,
                   state->email_verified ? COLOR_SUCCESS : COLOR_ERROR);
    (void)add_text("Organizations", 72, COLOR_INK);
    lv_obj_t *organizations = add_text(state->organizations[0] ? state->organizations : "None yet", 90, COLOR_MUTED);
    lv_label_set_long_mode(organizations, LV_LABEL_LONG_DOT);
    lv_obj_set_height(organizations, 90);
    if (state->error[0]) (void)add_text(state->error, 184, COLOR_ERROR);
    make_button(s_content, "Sign out", 8, 222, 224, 36, sign_out, NULL);
}

static void show_account(void)
{
    account_state_t state;
    account_service_get(&state);
    lv_obj_clean(s_content);
    switch (state.status) {
    case ACCOUNT_BUSY: (void)add_text("Contacting the server...", 0, COLOR_MUTED); break;
    case ACCOUNT_SIGNED_IN: show_profile(&state); break;
    default: show_sign_in(&state); break;
    }
}

void account_screen_open(lv_obj_t *home)
{
    s_home = home;
    s_screen = lv_obj_create(NULL);
    lv_obj_set_style_bg_color(s_screen, lv_color_hex(COLOR_BG), 0);
    lv_obj_clear_flag(s_screen, LV_OBJ_FLAG_SCROLLABLE);

    lv_obj_t *back = make_button(s_screen, "Back", 8, 8, 56, 32, go_back, NULL);
    lv_obj_set_style_bg_color(back, lv_color_hex(COLOR_NEUTRAL), 0);
    lv_obj_t *title = lv_label_create(s_screen);
    lv_label_set_text(title, "Account");
    lv_obj_align(title, LV_ALIGN_TOP_MID, 0, 17);
    lv_obj_set_style_text_color(title, lv_color_hex(COLOR_INK), 0);
    lv_obj_set_style_text_font(title, &lv_font_montserrat_16, 0);

    s_content = lv_obj_create(s_screen);
    lv_obj_set_pos(s_content, 0, 54);
    lv_obj_set_size(s_content, 240, 266);
    lv_obj_set_style_bg_opa(s_content, LV_OPA_TRANSP, 0);
    lv_obj_set_style_border_width(s_content, 0, 0);
    lv_obj_set_style_pad_all(s_content, 0, 0);
    lv_obj_clear_flag(s_content, LV_OBJ_FLAG_SCROLLABLE);
    show_account();
    lv_screen_load(s_screen);
}

void account_screen_changed(void)
{
    if (!lvgl_port_lock(0)) return;
    if (s_screen) show_account();
    lvgl_port_unlock();
}
