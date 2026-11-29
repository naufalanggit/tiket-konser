package main

import (
    "fmt"
    "html/template"
    "log"
    "net/http"
    "net/url"
    "os/exec"
    "strconv"
    "strings"
    "sync"

    "tiket-konser/clib"
)

type Konser struct {
    ID    int
    Nama  string
    Harga int
    Stok  int
}

type Transaksi struct {
    Kode   string
    Nama   string
    Konser string
    Jumlah int
    Total  int
}

var (
    mu   sync.Mutex
    tmpl = template.Must(template.New("").Funcs(template.FuncMap{"rupiah": rupiah}).ParseGlob("templates/*.html"))
)

func jalankanCobol(args ...string) ([]string, error) {
    mu.Lock()
    defer mu.Unlock()
    out, err := exec.Command("./transaksi", args...).CombinedOutput()
    if err != nil {
        return nil, fmt.Errorf("cobol error: %v: %s", err, out)
    }
    return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

func ambilKonser() ([]Konser, error) {
    lines, err := jalankanCobol("LIST")
    if err != nil {
        return nil, err
    }
    var hasil []Konser
    for _, l := range lines {
        p := strings.Split(strings.TrimSpace(l), "|")
        if len(p) != 4 {
            continue
        }
        id, _ := strconv.Atoi(p[0])
        harga, _ := strconv.Atoi(p[2])
        stok, _ := strconv.Atoi(p[3])
        hasil = append(hasil, Konser{ID: id, Nama: p[1], Harga: harga, Stok: stok})
    }
    return hasil, nil
}

// Nama dibersihkan supaya aman dikirim lewat command line COBOL.
func bersihkanNama(s string) string {
    var b strings.Builder
    for _, r := range s {
        switch {
        case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-':
            b.WriteRune(r)
        case r == ' ':
            b.WriteRune('_')
        }
        if b.Len() >= 25 {
            break
        }
    }
    if b.Len() == 0 {
        return "Pembeli"
    }
    return b.String()
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        http.NotFound(w, r)
        return
    }
    konser, err := ambilKonser()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    data := struct {
        Konser []Konser
        Error  string
    }{konser, r.URL.Query().Get("err")}
    tmpl.ExecuteTemplate(w, "index.html", data)
}

func beliHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }
    nama := strings.TrimSpace(r.FormValue("nama"))
    id, err1 := strconv.Atoi(r.FormValue("konser_id"))
    jumlah, err2 := strconv.Atoi(r.FormValue("jumlah"))
    if nama == "" || err1 != nil || err2 != nil || jumlah <= 0 {
        http.Redirect(w, r, "/?err="+url.QueryEscape("Data pembelian tidak valid"), http.StatusSeeOther)
        return
    }

    kode := clib.GenerateKode(id)
    lines, err := jalankanCobol("BELI", strconv.Itoa(id), strconv.Itoa(jumlah), kode, bersihkanNama(nama))
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    p := strings.Split(strings.TrimSpace(lines[0]), "|")
    if p[0] != "OK" {
        pesan := "Transaksi gagal"
        if len(p) > 1 {
            pesan = p[1]
        }
        http.Redirect(w, r, "/?err="+url.QueryEscape(pesan), http.StatusSeeOther)
        return
    }

    total, _ := strconv.Atoi(p[1])
    data := struct {
        Nama   string
        Jumlah int
        Total  int
        Kode   string
        Valid  bool
    }{nama, jumlah, total, kode, clib.ValidasiKode(kode)}
    tmpl.ExecuteTemplate(w, "sukses.html", data)
}

func laporanHandler(w http.ResponseWriter, r *http.Request) {
    konser, err := ambilKonser()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    namaKonser := map[int]string{}
    for _, k := range konser {
        namaKonser[k.ID] = k.Nama
    }

    lines, err := jalankanCobol("LAPORAN")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    var daftar []Transaksi
    pendapatan := 0
    for _, l := range lines {
        p := strings.Split(strings.TrimSpace(l), "|")
        switch {
        case p[0] == "T" && len(p) == 6:
            kid, _ := strconv.Atoi(p[3])
            qty, _ := strconv.Atoi(p[4])
            tot, _ := strconv.Atoi(p[5])
            daftar = append(daftar, Transaksi{
                Kode:   p[1],
                Nama:   strings.ReplaceAll(p[2], "_", " "),
                Konser: namaKonser[kid],
                Jumlah: qty,
                Total:  tot,
            })
        case p[0] == "TOTAL" && len(p) == 2:
            pendapatan, _ = strconv.Atoi(p[1])
        }
    }
    data := struct {
        Transaksi  []Transaksi
        Pendapatan int
    }{daftar, pendapatan}
    tmpl.ExecuteTemplate(w, "laporan.html", data)
}

func main() {
    http.HandleFunc("/", indexHandler)
    http.HandleFunc("/beli", beliHandler)
    http.HandleFunc("/laporan", laporanHandler)
    log.Println("Server jalan di http://localhost:8080")
    log.Fatal(http.ListenAndServe(alamat(), nil))
}
