#ifndef ARBEITER_TLS_CONNECTION_H
#define ARBEITER_TLS_CONNECTION_H

#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

/*
 * A verified TLS connection to AUTH_API_HOST over lwIP sockets. This stays in C because lwIP
 * defines macros such as send() and connect() that would rewrite C++ methods of the same name.
 */
typedef struct tls_connection tls_connection_t;

/* Returns NULL if the host cannot be reached or its certificate does not verify. */
tls_connection_t *tls_connection_open(void);
/* Writes everything; returns 0 on success. */
int tls_connection_write(tls_connection_t *connection, const void *data, size_t length);
/* Returns the number of bytes read, 0 at the end of the stream, or -1 on failure. */
int tls_connection_read(tls_connection_t *connection, void *data, size_t capacity);
void tls_connection_close(tls_connection_t *connection);

#ifdef __cplusplus
}
#endif

#endif
