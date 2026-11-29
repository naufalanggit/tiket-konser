#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "kodetiket.h"

static char hitung_cek(const char *body) {
    int sum = 0;
    for (int i = 0; body[i]; i++) {
        sum += (unsigned char)body[i] * (i + 1);
    }
    return 'A' + (sum % 26);
}

void generate_kode(int konser_id, char *out, int size) {
    static int seeded = 0;
    if (!seeded) {
        srand((unsigned)time(NULL));
        seeded = 1;
    }
    char body[32];
    snprintf(body, sizeof(body), "TKT-%03d-%06d", konser_id, rand() % 1000000);
    snprintf(out, size, "%s-%c", body, hitung_cek(body));
}

int validasi_kode(const char *kode) {
    if (strlen(kode) != 16) return 0;
    if (strncmp(kode, "TKT-", 4) != 0) return 0;
    if (kode[14] != '-') return 0;
    char body[32];
    memcpy(body, kode, 14);
    body[14] = '\0';
    return kode[15] == hitung_cek(body);
}