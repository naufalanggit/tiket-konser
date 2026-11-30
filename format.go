package main

import (
    "fmt"
    "os"
    "strconv"
    "strings"
    "time"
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

// Password admin dibaca dari environment ADMIN_PASSWORD.
func adminPassword() string {
    p := os.Getenv("ADMIN_PASSWORD")
    if p == "" {
        p = "admin123"
    }
    return p
}

func passwordDefault() bool {
    return os.Getenv("ADMIN_PASSWORD") == ""
}

var bulan = []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
    "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

var wib = time.FixedZone("WIB", 7*60*60)

func hariIni() string {
    return time.Now().In(wib).Format("2006-01-02")
}

func formatTanggal(s string) string {
    t, err := time.Parse("2006-01-02", s)
    if err != nil {
        return s
    }
    return fmt.Sprintf("%d %s %d", t.Day(), bulan[t.Month()-1], t.Year())
}

// Bersihkan teks supaya aman dikirim lewat command line COBOL:
// hanya ASCII, spasi jadi "_", karakter "|" dibuang.
func bersihkan(s string, maks int, def string) string {
    s = strings.TrimSpace(s)
    var b []byte
    for i := 0; i < len(s) && len(b) < maks; i++ {
        c := s[i]
        switch {
        case c == ' ' || c == '\t':
            b = append(b, '_')
        case c > 32 && c < 127 && c != '|':
            b = append(b, c)
        }
    }
    if len(b) == 0 {
        return def
    }
    return string(b)
}
