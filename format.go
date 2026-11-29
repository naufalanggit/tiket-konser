package main

import (
    "os"
    "strconv"
)

// Format angka jadi Rupiah: 1500000 -> Rp 1.500.000
func rupiah(n int) string {
    s := strconv.Itoa(n)
    var out []byte
    for i := 0; i < len(s); i++ {
        if i > 0 && (len(s)-i)%3 == 0 {
            out = append(out, '.')
        }
        out = append(out, s[i])
    }
    return "Rp " + string(out)
}

// Port dibaca dari environment (dipakai hosting), default 8080.
func alamat() string {
    p := os.Getenv("PORT")
    if p == "" {
        p = "8080"
    }
    return ":" + p
}
