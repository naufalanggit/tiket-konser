#ifndef KODETIKET_H
#define KODETIKET_H

void generate_kode(int konser_id, char *out, int size);
int validasi_kode(const char *kode);

#endif