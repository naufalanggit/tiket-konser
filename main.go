package main

import (
    "crypto/hmac"
    "crypto/sha256"
    "crypto/subtle"
    "encoding/hex"
    "fmt"
    "html/template"
    "log"
    "net/http"
    "net/url"
    "os/exec"
    "sort"
    "strconv"
    "strings"
    "sync"
    "time"

    "tiket-konser/clib"
)

type Konser struct {
    ID         int
    Nama       string
    Harga      int
    Stok       int
    Tanggal    string
    TanggalFmt string
    Venue      string
    Mendatang  bool
    Terjual    int
    Pendapatan int
}

type Transaksi struct {
    Kode   string
    Nama   string
    Konser string
    Jumlah int
    Total  int
}

type formKonser struct {
    Nama, Tgl, Venue string
    Harga, Stok      int
}

var (
    mu   sync.Mutex
    tmpl = template.Must(template.New("").Funcs(template.FuncMap{"rupiah": rupiah}).ParseGlob("templates/*.html"))
)

func dekode(s string) string {
    return strings.ReplaceAll(s, "_", " ")
}

func render(w http.ResponseWriter, nama string, data any) {
    if err := tmpl.ExecuteTemplate(w, nama, data); err != nil {
        log.Println("template:", err)
    }
}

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
    today := hariIni()
    var hasil []Konser
    for _, l := range lines {
        p := strings.Split(strings.TrimSpace(l), "|")
        if len(p) != 6 {
            continue
        }
        id, _ := strconv.Atoi(p[0])
        harga, _ := strconv.Atoi(p[2])
        stok, _ := strconv.Atoi(p[3])
        hasil = append(hasil, Konser{
            ID: id, Nama: dekode(p[1]), Harga: harga, Stok: stok,
            Tanggal: p[4], TanggalFmt: formatTanggal(p[4]),
            Venue: dekode(p[5]), Mendatang: p[4] >= today,
        })
    }
    sort.Slice(hasil, func(i, j int) bool {
        if hasil[i].Tanggal != hasil[j].Tanggal {
            return hasil[i].Tanggal < hasil[j].Tanggal
        }
        return hasil[i].ID < hasil[j].ID
    })
    return hasil, nil
}

// ---------- Auth admin (cookie bertanda tangan, tanpa session di server) ----------

func tokenAdmin() string {
    m := hmac.New(sha256.New, []byte(adminPassword()))
    m.Write([]byte("tiket-konser-admin"))
    return hex.EncodeToString(m.Sum(nil))
}

func sudahLogin(r *http.Request) bool {
    c, err := r.Cookie("admin")
    if err != nil {
        return false
    }
    return subtle.ConstantTimeCompare([]byte(c.Value), []byte(tokenAdmin())) == 1
}

func wajibAdmin(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if !sudahLogin(r) {
            http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
            return
        }
        next(w, r)
    }
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodPost {
        pw := r.FormValue("password")
        if subtle.ConstantTimeCompare([]byte(pw), []byte(adminPassword())) == 1 {
            http.SetCookie(w, &http.Cookie{
                Name: "admin", Value: tokenAdmin(), Path: "/",
                HttpOnly: true, SameSite: http.SameSiteLaxMode,
                Secure: r.Header.Get("X-Forwarded-Proto") == "https",
                MaxAge: 8 * 3600,
            })
            http.Redirect(w, r, "/admin", http.StatusSeeOther)
            return
        }
        w.WriteHeader(http.StatusUnauthorized)
        render(w, "login.html", struct{ Error string }{"Password salah"})
        return
    }
    render(w, "login.html", struct{ Error string }{""})
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
    http.SetCookie(w, &http.Cookie{Name: "admin", Value: "", Path: "/", MaxAge: -1})
    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ---------- Halaman user ----------

func balikIndex(w http.ResponseWriter, r *http.Request, pesan string) {
    http.Redirect(w, r, "/?err="+url.QueryEscape(pesan), http.StatusSeeOther)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        http.NotFound(w, r)
        return
    }
    semua, err := ambilKonser()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    var tersedia, jadwal []Konser
    for _, k := range semua {
        if !k.Mendatang {
            continue
        }
        jadwal = append(jadwal, k)
        if k.Stok > 0 {
            tersedia = append(tersedia, k)
        }
    }
    data := struct {
        Tersedia []Konser
        Jadwal   []Konser
        Error    string
    }{tersedia, jadwal, r.URL.Query().Get("err")}
    render(w, "index.html", data)
}

func beliHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }
    nama := strings.TrimSpace(r.FormValue("nama"))
    id, err1 := strconv.Atoi(r.FormValue("konser_id"))
    jumlah, err2 := strconv.Atoi(r.FormValue("jumlah"))
    if nama == "" || err1 != nil || err2 != nil || jumlah <= 0 || jumlah > 99999 {
        balikIndex(w, r, "Data pembelian tidak valid")
        return
    }

    semua, err := ambilKonser()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    var pilih *Konser
    for i := range semua {
        if semua[i].ID == id {
            pilih = &semua[i]
        }
    }
    if pilih == nil {
        balikIndex(w, r, "Konser tidak ditemukan")
        return
    }
    if !pilih.Mendatang {
        balikIndex(w, r, "Konser ini sudah lewat")
        return
    }

    kode := clib.GenerateKode(id)
    lines, err := jalankanCobol("BELI", strconv.Itoa(id), strconv.Itoa(jumlah), kode, bersihkan(nama, 25, "Pembeli"))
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
        balikIndex(w, r, pesan)
        return
    }

    total, _ := strconv.Atoi(p[1])
    data := struct {
        Nama       string
        Jumlah     int
        Total      int
        Kode       string
        Valid      bool
        Konser     string
        TanggalFmt string
        Venue      string
    }{nama, jumlah, total, kode, clib.ValidasiKode(kode), pilih.Nama, pilih.TanggalFmt, pilih.Venue}
    render(w, "sukses.html", data)
}

// ---------- Halaman admin ----------

func kembaliAdmin(w http.ResponseWriter, r *http.Request, kunci, pesan string) {
    http.Redirect(w, r, "/admin?"+kunci+"="+url.QueryEscape(pesan), http.StatusSeeOther)
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
    semua, err := ambilKonser()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    idx := map[int]int{}
    for i, k := range semua {
        idx[k.ID] = i
    }

    lines, err := jalankanCobol("LAPORAN")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    var daftar []Transaksi
    pendapatan, totalTiket := 0, 0
    for _, l := range lines {
        p := strings.Split(strings.TrimSpace(l), "|")
        switch {
        case p[0] == "T" && len(p) == 6:
            kid, _ := strconv.Atoi(p[3])
            qty, _ := strconv.Atoi(p[4])
            tot, _ := strconv.Atoi(p[5])
            namaKonser := "(konser tidak ada)"
            if i, ok := idx[kid]; ok {
                namaKonser = semua[i].Nama
                semua[i].Terjual += qty
                semua[i].Pendapatan += tot
            }
            totalTiket += qty
            daftar = append(daftar, Transaksi{
                Kode: p[1], Nama: dekode(p[2]), Konser: namaKonser, Jumlah: qty, Total: tot,
            })
        case p[0] == "TOTAL" && len(p) == 2:
            pendapatan, _ = strconv.Atoi(p[1])
        }
    }
    // transaksi terbaru di atas
    for i, j := 0, len(daftar)-1; i < j; i, j = i+1, j-1 {
        daftar[i], daftar[j] = daftar[j], daftar[i]
    }

    data := struct {
        Konser     []Konser
        Transaksi  []Transaksi
        Pendapatan int
        TotalTiket int
        Pesan      string
        Error      string
    }{semua, daftar, pendapatan, totalTiket, r.URL.Query().Get("ok"), r.URL.Query().Get("err")}
    render(w, "admin.html", data)
}

func bacaForm(r *http.Request) (formKonser, string) {
    var f formKonser
    f.Nama = bersihkan(r.FormValue("nama"), 30, "")
    if f.Nama == "" {
        return f, "Nama konser wajib diisi"
    }
    f.Tgl = strings.TrimSpace(r.FormValue("tanggal"))
    if _, err := time.Parse("2006-01-02", f.Tgl); err != nil {
        return f, "Tanggal tidak valid"
    }
    f.Venue = bersihkan(r.FormValue("venue"), 25, "-")
    harga, e1 := strconv.Atoi(strings.TrimSpace(r.FormValue("harga")))
    stok, e2 := strconv.Atoi(strings.TrimSpace(r.FormValue("stok")))
    if e1 != nil || e2 != nil || harga <= 0 || harga > 99999999 || stok < 0 || stok > 99999 {
        return f, "Harga atau stok tidak valid"
    }
    f.Harga, f.Stok = harga, stok
    return f, ""
}

func adminTambahHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Redirect(w, r, "/admin", http.StatusSeeOther)
        return
    }
    f, pesan := bacaForm(r)
    if pesan != "" {
        kembaliAdmin(w, r, "err", pesan)
        return
    }
    lines, err := jalankanCobol("TAMBAH", f.Nama, f.Tgl, f.Venue, strconv.Itoa(f.Harga), strconv.Itoa(f.Stok))
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    if !strings.HasPrefix(lines[0], "OK") {
        kembaliAdmin(w, r, "err", "Gagal menambah konser")
        return
    }
    kembaliAdmin(w, r, "ok", "Konser berhasil ditambahkan")
}

func adminUbahHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Redirect(w, r, "/admin", http.StatusSeeOther)
        return
    }
    id, err := strconv.Atoi(r.FormValue("id"))
    if err != nil || id <= 0 {
        kembaliAdmin(w, r, "err", "ID konser tidak valid")
        return
    }
    f, pesan := bacaForm(r)
    if pesan != "" {
        kembaliAdmin(w, r, "err", pesan)
        return
    }
    lines, err := jalankanCobol("UBAH", strconv.Itoa(id), f.Nama, f.Tgl, f.Venue, strconv.Itoa(f.Harga), strconv.Itoa(f.Stok))
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    if !strings.HasPrefix(lines[0], "OK") {
        kembaliAdmin(w, r, "err", "Gagal mengubah konser")
        return
    }
    kembaliAdmin(w, r, "ok", "Konser berhasil diperbarui")
}

func main() {
    http.HandleFunc("/", indexHandler)
    http.HandleFunc("/beli", beliHandler)
    http.HandleFunc("/laporan", func(w http.ResponseWriter, r *http.Request) {
        http.Redirect(w, r, "/admin", http.StatusSeeOther)
    })
    http.HandleFunc("/admin/login", loginHandler)
    http.HandleFunc("/admin/logout", logoutHandler)
    http.HandleFunc("/admin/tambah", wajibAdmin(adminTambahHandler))
    http.HandleFunc("/admin/ubah", wajibAdmin(adminUbahHandler))
    http.HandleFunc("/admin", wajibAdmin(adminHandler))

    if passwordDefault() {
        log.Println("PERINGATAN: ADMIN_PASSWORD belum diset, memakai password bawaan")
    }
    log.Println("Server jalan di port", alamat())
    log.Fatal(http.ListenAndServe(alamat(), nil))
}
