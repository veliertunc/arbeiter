#ifndef ARBEITER_AUTH_CLIENT_H
#define ARBEITER_AUTH_CLIENT_H

#ifdef __cplusplus
extern "C" {
#endif

/*
 * Signs in with the C++ SDK if there is no session yet, then reads the current user.
 * Returns 0 on success. Call it from one task only.
 */
int auth_client_sign_in_and_check(void);

#ifdef __cplusplus
}
#endif

#endif
