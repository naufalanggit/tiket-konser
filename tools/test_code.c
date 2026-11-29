#include <stdio.h>
#include <string.h>
#include "kodetiket.h"

int main(void) {
    char kode[32], rusak[32];
    generate_kode(1, kode, sizeof(kode));
    printf("Kode      : %s\n", kode);
    printf("Valid     : %d\n", validasi_kode(kode));

    strcpy(rusak, kode);
    rusak[15] = (kode[15] == 'A') ? 'B' : 'A';
    printf("Diubah    : %s\n", rusak);
    printf("Valid     : %d\n", validasi_kode(rusak));
    return 0;
}