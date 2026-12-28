#ifndef ARBEITER_WIDGETS_H
#define ARBEITER_WIDGETS_H

#include "lvgl.h"

#define COLOR_BG 0xF3F6FB
#define COLOR_INK 0x172033
#define COLOR_MUTED 0x667085
#define COLOR_ACCENT 0x2563EB
#define COLOR_CARD 0xFFFFFF
#define COLOR_NEUTRAL 0x475467
#define COLOR_ERROR 0xB42318
#define COLOR_SUCCESS 0x16803C

lv_obj_t *make_button(lv_obj_t *parent, const char *text,
                      int x, int y, int width, int height,
                      lv_event_cb_t callback, void *user_data);

#endif
