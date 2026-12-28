#include "tls_connection.h"

#include "auth_config.h"
#include "stm32f7xx.h"
#include "lwip/inet.h"
#include "lwip/netdb.h"
#include "lwip/sockets.h"
#include "mbedtls/ctr_drbg.h"
#include "mbedtls/entropy.h"
#include "mbedtls/net_sockets.h"
#include "mbedtls/ssl.h"
#include "mbedtls/x509_crt.h"

#include <stdbool.h>
#include <stdlib.h>
#include <string.h>
#include <sys/time.h>

struct tls_connection {
    mbedtls_ssl_context ssl;
    mbedtls_ssl_config config;
    mbedtls_entropy_context entropy;
    mbedtls_ctr_drbg_context random;
    mbedtls_x509_crt ca;
    int socket_fd;
    bool handshake_complete;
};

/* mbedTLS strong entropy callback backed by the STM32F746 hardware RNG. */
static int stm32_rng_poll(void *context, unsigned char *output, size_t length, size_t *produced)
{
    (void)context;
    *produced = 0U;
    RCC->AHB2ENR |= RCC_AHB2ENR_RNGEN;
    (void)RCC->AHB2ENR;
    RNG->CR |= RNG_CR_RNGEN;

    while (*produced < length) {
        uint32_t timeout = 1000000U;
        while ((RNG->SR & RNG_SR_DRDY) == 0U) {
            if ((RNG->SR & (RNG_SR_CECS | RNG_SR_SECS)) != 0U || timeout-- == 0U) return -1;
        }
        uint32_t word = RNG->DR;
        size_t amount = length - *produced;
        if (amount > sizeof(word)) amount = sizeof(word);
        memcpy(output + *produced, &word, amount);
        *produced += amount;
    }
    return 0;
}

static int socket_send(void *context, const unsigned char *data, size_t length)
{
    int fd = *(int *)context;
    int sent = lwip_send(fd, data, length, 0);
    return sent > 0 ? sent : MBEDTLS_ERR_NET_SEND_FAILED;
}

static int socket_receive(void *context, unsigned char *data, size_t length)
{
    int fd = *(int *)context;
    int received = lwip_recv(fd, data, length, 0);
    return received >= 0 ? received : MBEDTLS_ERR_NET_RECV_FAILED;
}

void tls_connection_close(tls_connection_t *connection)
{
    if (connection->handshake_complete) {
        (void)mbedtls_ssl_close_notify(&connection->ssl);
    }
    if (connection->socket_fd >= 0) {
        lwip_close(connection->socket_fd);
        connection->socket_fd = -1;
    }
    mbedtls_x509_crt_free(&connection->ca);
    mbedtls_ctr_drbg_free(&connection->random);
    mbedtls_entropy_free(&connection->entropy);
    mbedtls_ssl_config_free(&connection->config);
    mbedtls_ssl_free(&connection->ssl);
    free(connection);
}

static int open_connection(tls_connection_t *connection)
{
    memset(connection, 0, sizeof(*connection));
    connection->socket_fd = -1;
    mbedtls_ssl_init(&connection->ssl);
    mbedtls_ssl_config_init(&connection->config);
    mbedtls_entropy_init(&connection->entropy);
    mbedtls_ctr_drbg_init(&connection->random);
    mbedtls_x509_crt_init(&connection->ca);

    if (AUTH_ROOT_CA_PEM[0] == '\0') return -1;

    int result = mbedtls_entropy_add_source(&connection->entropy, stm32_rng_poll, NULL,
                                            32U, MBEDTLS_ENTROPY_SOURCE_STRONG);
    if (result != 0) return result;
    result = mbedtls_ctr_drbg_seed(&connection->random, mbedtls_entropy_func,
                                   &connection->entropy,
                                   (const unsigned char *)"arbeiter-auth", 13U);
    if (result != 0) return result;
    result = mbedtls_x509_crt_parse(&connection->ca,
                                    (const unsigned char *)AUTH_ROOT_CA_PEM,
                                    sizeof(AUTH_ROOT_CA_PEM));
    if (result != 0) return result;
    result = mbedtls_ssl_config_defaults(&connection->config,
                                         MBEDTLS_SSL_IS_CLIENT,
                                         MBEDTLS_SSL_TRANSPORT_STREAM,
                                         MBEDTLS_SSL_PRESET_DEFAULT);
    if (result != 0) return result;

    mbedtls_ssl_conf_authmode(&connection->config, MBEDTLS_SSL_VERIFY_REQUIRED);
    mbedtls_ssl_conf_min_version(&connection->config,
                                 MBEDTLS_SSL_MAJOR_VERSION_3,
                                 MBEDTLS_SSL_MINOR_VERSION_3); /* TLS 1.2 minimum */
    mbedtls_ssl_conf_ca_chain(&connection->config, &connection->ca, NULL);
    mbedtls_ssl_conf_rng(&connection->config, mbedtls_ctr_drbg_random, &connection->random);
    result = mbedtls_ssl_setup(&connection->ssl, &connection->config);
    if (result != 0) return result;
    result = mbedtls_ssl_set_hostname(&connection->ssl, AUTH_API_HOST);
    if (result != 0) return result;

    struct addrinfo hints;
    memset(&hints, 0, sizeof(hints));
    hints.ai_family = AF_UNSPEC;
    hints.ai_socktype = SOCK_STREAM;
    struct addrinfo *addresses = NULL;
    if (lwip_getaddrinfo(AUTH_API_HOST, AUTH_API_PORT, &hints, &addresses) != 0 || !addresses) {
        return -1;
    }
    for (struct addrinfo *address = addresses; address; address = address->ai_next) {
        connection->socket_fd = lwip_socket(address->ai_family, address->ai_socktype,
                                            address->ai_protocol);
        if (connection->socket_fd >= 0 &&
            lwip_connect(connection->socket_fd, address->ai_addr, address->ai_addrlen) == 0) {
            break;
        }
        if (connection->socket_fd >= 0) lwip_close(connection->socket_fd);
        connection->socket_fd = -1;
    }
    lwip_freeaddrinfo(addresses);
    if (connection->socket_fd < 0) return -1;

    struct timeval timeout = { .tv_sec = 10, .tv_usec = 0 };
    (void)lwip_setsockopt(connection->socket_fd, SOL_SOCKET, SO_RCVTIMEO, &timeout, sizeof(timeout));
    (void)lwip_setsockopt(connection->socket_fd, SOL_SOCKET, SO_SNDTIMEO, &timeout, sizeof(timeout));
    mbedtls_ssl_set_bio(&connection->ssl, &connection->socket_fd,
                        socket_send, socket_receive, NULL);
    do {
        result = mbedtls_ssl_handshake(&connection->ssl);
    } while (result == MBEDTLS_ERR_SSL_WANT_READ || result == MBEDTLS_ERR_SSL_WANT_WRITE);
    if (result != 0 || mbedtls_ssl_get_verify_result(&connection->ssl) != 0) {
        return result != 0 ? result : MBEDTLS_ERR_X509_CERT_VERIFY_FAILED;
    }
    connection->handshake_complete = true;
    return 0;
}

tls_connection_t *tls_connection_open(void)
{
    tls_connection_t *connection = calloc(1U, sizeof(*connection));
    if (!connection) return NULL;
    if (open_connection(connection) != 0) {
        tls_connection_close(connection);
        return NULL;
    }
    return connection;
}

int tls_connection_write(tls_connection_t *connection, const void *data, size_t length)
{
    const unsigned char *bytes = data;
    size_t sent = 0U;
    while (sent < length) {
        int written = mbedtls_ssl_write(&connection->ssl, bytes + sent, length - sent);
        if (written == MBEDTLS_ERR_SSL_WANT_READ || written == MBEDTLS_ERR_SSL_WANT_WRITE) continue;
        if (written <= 0) return -1;
        sent += (size_t)written;
    }
    return 0;
}

int tls_connection_read(tls_connection_t *connection, void *data, size_t capacity)
{
    for (;;) {
        int received = mbedtls_ssl_read(&connection->ssl, data, capacity);
        if (received == MBEDTLS_ERR_SSL_WANT_READ || received == MBEDTLS_ERR_SSL_WANT_WRITE) continue;
        if (received == MBEDTLS_ERR_SSL_PEER_CLOSE_NOTIFY) return 0;
        return received >= 0 ? received : -1;
    }
}
