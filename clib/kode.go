package clib

/*
#include <stdlib.h>
#include "kodetiket.h"
*/
import "C"
import "unsafe"

func GenerateKode(konserID int) string {
    buf := (*C.char)(C.malloc(32))
    defer C.free(unsafe.Pointer(buf))
    C.generate_kode(C.int(konserID), buf, 32)
    return C.GoString(buf)
}

func ValidasiKode(kode string) bool {
    c := C.CString(kode)
    defer C.free(unsafe.Pointer(c))
    return C.validasi_kode(c) == 1
}
