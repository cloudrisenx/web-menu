package main

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func testApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("SAY_INSECURE_COOKIES", "1")
	a, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SAY_ADMIN_PASSWORD", "sandi-uji-12345")
	if err := a.ensureAdmin(); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestHelpers(t *testing.T) {
	for in, want := range map[int]string{0: "Rp0", 999: "Rp999", 3000: "Rp3.000", 20000: "Rp20.000", 1234567: "Rp1.234.567"} {
		if got := rupiah(in); got != want {
			t.Errorf("rupiah(%d)=%s want %s", in, got, want)
		}
	}
	if got := telHref("0858 8265 9429"); got != "tel:+6285882659429" {
		t.Errorf("telHref=%s", got)
	}
	if got := slug("Menu Utama"); got != "menu-utama" {
		t.Errorf("slug=%s", got)
	}
	if _, err := parsePrice("-1"); err == nil {
		t.Error("harga negatif harus ditolak")
	}
	if n, err := parsePrice("20.000"); err != nil || n != 20000 {
		t.Errorf("parsePrice 20.000 = %d, %v", n, err)
	}
}

func TestPublicBothLanguagesAndCache(t *testing.T) {
	a := testApp(t)
	h := a.routes()
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	id, en := get("/"), get("/en/")
	if id.Code != 200 || en.Code != 200 {
		t.Fatalf("status %d %d", id.Code, en.Code)
	}
	if !strings.Contains(id.Body.String(), "Rp20.000") || !strings.Contains(id.Body.String(), "Menu Utama") {
		t.Error("halaman ID tidak berisi menu seed")
	}
	if !strings.Contains(en.Body.String(), "Main Dishes") || !strings.Contains(en.Body.String(), `lang="en"`) {
		t.Error("halaman EN tidak berbahasa Inggris")
	}
	if strings.Contains(id.Body.String(), "Sop Kepala") {
		t.Error("Sop Kepala seharusnya tersembunyi sampai dikonfirmasi")
	}
	// Tanpa stale-while-revalidate: nginx/Cloudflare tidak boleh menyajikan harga lama > ±1 menit
	if cc := id.Header().Get("Cache-Control"); cc != "public, max-age=30" {
		t.Errorf("Cache-Control = %q", cc)
	}
	csp := id.Header().Get("Content-Security-Policy")
	for _, want := range []string{"script-src 'self' https://static.cloudflareinsights.com;", "connect-src 'self' https://cloudflareinsights.com;"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP tanpa %q: %s", want, csp)
		}
	}
	if strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "challenges.cloudflare.com") {
		t.Errorf("CSP terlalu longgar: %s", csp)
	}
	// ETag: permintaan kedua dengan If-None-Match -> 304
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("If-None-Match", id.Header().Get("ETag"))
	h.ServeHTTP(w, r)
	if w.Code != 304 {
		t.Errorf("ETag harus 304, dapat %d", w.Code)
	}
	// Perubahan harga menaikkan versi dan mengubah halaman
	v0 := a.st.Version()
	if err := a.st.QuickItem(1, 21000, true); err != nil {
		t.Fatal(err)
	}
	if a.st.Version() != v0+1 {
		t.Error("menu_version harus naik")
	}
	if !strings.Contains(get("/").Body.String(), "Rp21.000") {
		t.Error("harga baru tidak tampil")
	}
}

func TestHealthzNoStore(t *testing.T) {
	w := httptest.NewRecorder()
	testApp(t).routes().ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("/healthz: %d, Cache-Control=%q", w.Code, w.Header().Get("Cache-Control"))
	}
}

func TestAdminAuth(t *testing.T) {
	a := testApp(t)
	h := a.routes()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/admin", nil))
	if w.Code != 303 || w.Header().Get("Location") != "/admin/login" {
		t.Errorf("tanpa login harus dialihkan, dapat %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/admin/items/1/quick", strings.NewReader("price=1")))
	if w.Code != 303 {
		t.Errorf("POST tanpa sesi harus ditolak, dapat %d", w.Code)
	}
	// cookie palsu ditolak
	r := httptest.NewRequest("GET", "/admin", nil)
	r.AddCookie(&http.Cookie{Name: cookieName, Value: "admin|9999999999|palsu"})
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 303 {
		t.Errorf("cookie palsu harus ditolak, dapat %d", w.Code)
	}
}

func TestPublicSEOAndText(t *testing.T) {
	if len(tr["id"]) != len(tr["en"]) {
		t.Fatal("kunci kamus id/en berbeda")
	}
	for k := range tr["id"] {
		if _, ok := tr["en"][k]; !ok {
			t.Errorf("kunci %q tidak ada di en", k)
		}
	}
	h := testApp(t).routes()
	for _, path := range []string{"/", "/en/"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		b := w.Body.String()
		if !strings.Contains(html.UnescapeString(b), `href="tel:+6285882659429"`) || strings.Contains(b, "ZgotmplZ") {
			t.Errorf("%s: href tel rusak", path)
		}
		for _, m := range []string{`og:title`, `og:image" content="`, `twitter:card`, `og:locale`} {
			if !strings.Contains(b, m) {
				t.Errorf("%s: meta %s hilang", path, m)
			}
		}
		mm := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`).FindStringSubmatch(b)
		if mm == nil || !json.Valid([]byte(mm[1])) {
			t.Errorf("%s: JSON-LD tidak valid", path)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/en/", nil))
	if !strings.Contains(w.Body.String(), "Warm chicken soup, close to home") || !strings.Contains(w.Body.String(), "en_US") {
		t.Error("/en/ tidak memakai teks EN")
	}
}

func TestSeedImagesV2(t *testing.T) {
	a := testApp(t)
	var m map[string]string
	raw, _ := seedFS.ReadFile("seed/images.json")
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	img := func(name string) (s string) {
		a.st.db.QueryRow(`SELECT image_path FROM item WHERE name=?`, name).Scan(&s)
		return
	}
	if img("Sop Dada") != m["Sop Dada"] {
		t.Fatalf("DB bersih: %q", img("Sop Dada"))
	}
	exec := func(q string, args ...any) {
		if _, err := a.st.db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE item SET image_path=? WHERE name='Sop Dada'`, oldSeedHash["Sop Dada"])
	exec(`UPDATE item SET image_path='unggahan01' WHERE name='Sop Paha'`)
	exec(`UPDATE item SET image_path='' WHERE name='Teh Manis'`)
	exec(`DELETE FROM setting WHERE key='seed_images_v2'`)
	v := a.st.Version()
	if err := a.seedImages(); err != nil {
		t.Fatal(err)
	}
	if img("Sop Dada") != m["Sop Dada"] || img("Teh Manis") != m["Teh Manis"] {
		t.Error("foto lama/kosong harus diganti foto baru")
	}
	if img("Sop Paha") != "unggahan01" {
		t.Error("unggahan admin tertimpa")
	}
	if a.st.Version() <= v {
		t.Error("menu_version harus naik")
	}
	exec(`UPDATE item SET image_path='' WHERE name='Sop Dada'`)
	if err := a.seedImages(); err != nil || img("Sop Dada") != "" {
		t.Error("v2 harus idempoten")
	}
}

func TestWaHrefAndContactDialog(t *testing.T) {
	d := &PageData{Set: map[string]string{"phone": "0858 8265 9429"}}
	if got := d.WaHref(); got != "https://wa.me/6285882659429" {
		t.Errorf("WaHref = %q", got)
	}
	h := testApp(t).routes()
	for _, path := range []string{"/", "/en/"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		b := w.Body.String()
		if !strings.Contains(b, `<dialog id="contact-dlg"`) || !strings.Contains(b, `href="https://wa.me/6285882659429"`) {
			t.Errorf("%s: dialog kontak/WA hilang", path)
		}
	}
}
