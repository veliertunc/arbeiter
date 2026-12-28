#ifndef ARBEITER_ACCOUNT_SCREEN_H
#define ARBEITER_ACCOUNT_SCREEN_H

#include "lvgl.h"

/* Opens the account screen; Back returns to home. Call with the LVGL lock held. */
void account_screen_open(lv_obj_t *home);
/* Redraws the screen, if it is open, after the account changed. Takes the LVGL lock. */
void account_screen_changed(void);

#endif
