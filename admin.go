package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	maxUpload   = 8 << 20
	sessionLife = 7 * 24 * time.Hour
	cookieName  = "say_s"
)

func hashHex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// ---- sesi: cookie "user|exp|sig", sig = HMAC(user|exp|awalan hash sandi) ----

type sess struct{ User, CSRF string }

func (a *App) mac(s string) string {
	m := hmac.New(sha256.New, a.secret)
	m.Write([]byte(s))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (a *App) newSession(user, hash string) string {
	exp := strconv.FormatInt(time.Now().Add(sessionLife).Unix(), 10)
	p := user + "|" + exp
	return p + "|" + a.mac(p+"|"+hash[:12])
}

func (a *App) readSession(r *http.Request) *sess {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil
	}
	parts := strings.Split(c.Value, "|")
	if len(parts) != 3 {
		return nil
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return nil
	}
	h, err := a.st.AdminHash(parts[0])
	if err != nil || len(h) < 12 {
		return nil
	}
	want := a.mac(parts[0] + "|" + parts[1] + "|" + h[:12])
	if subtle.ConstantTimeCompare([]byte(want), []byte(parts[2])) != 1 {
		return nil
	}
	return &sess{User: parts[0], CSRF: a.mac("csrf|" + c.Value)}
}

func (a *App) setCookie(w http.ResponseWriter, val string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: val, Path: "/admin", MaxAge: maxAge,
		HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
}

// ---- pembatas percobaan login ----

type limiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
}

func (l *limiter) prune(ip string) []time.Time {
	cut := time.Now().Add(-10 * time.Minute)
	f := l.fails[ip][:0]
	for _, t := range l.fails[ip] {
		if t.After(cut) {
			f = append(f, t)
		}
	}
	if len(f) == 0 {
		delete(l.fails, ip)
	} else {
		l.fails[ip] = f
	}
	return f
}
func (l *limiter) blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.prune(ip)) >= 5
}
func (l *limiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fails[ip] = append(l.prune(ip), time.Now())
}
func (l *limiter) clear(ip string) { l.mu.Lock(); delete(l.fails, ip); l.mu.Unlock() }

// clientIP memercayai header proxy hanya bila sambungan datang dari nginx lokal.
func clientIP(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if v := r.Header.Get("CF-Connecting-IP"); v != "" {
			return v
		}
		if v := r.Header.Get("X-Forwarded-For"); v != "" {
			return strings.TrimSpace(strings.Split(v, ",")[0])
		}
	}
	return host
}

// ---- data untuk template admin ----

type AdminData struct {
	CSRF, Msg, Err, OptText string
	User                    string
	Cats                    []Category
	Cat                     *Category
	Item                    *Item
	Set                     map[string]string
	IsNew                   bool
}

var msgs = map[string]string{"saved": "Tersimpan.", "deleted": "Dihapus.", "added": "Ditambahkan."}

func (a *App) page(w http.ResponseWriter, r *http.Request, s *sess, name string, d *AdminData, code int) {
	if d == nil {
		d = &AdminData{}
	}
	if s != nil {
		d.CSRF, d.User = s.CSRF, s.User
	}
	if d.Msg == "" {
		d.Msg = msgs[r.URL.Query().Get("m")]
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if err := a.tpl.ExecuteTemplate(w, name, d); err != nil {
		a.logf("template %s: %v", name, err)
	}
}

type handler func(w http.ResponseWriter, r *http.Request, s *sess)

// auth: wajib login; untuk POST juga memeriksa CSRF dan membatasi ukuran badan.
func (a *App) auth(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := a.readSession(r)
		if s == nil {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, maxUpload+(1<<20))
			var err error
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
				err = r.ParseMultipartForm(1 << 20)
			} else {
				err = r.ParseForm()
			}
			if err != nil {
				a.page(w, r, s, "a-error", &AdminData{Err: "Berkas terlalu besar (maks 8 MB) atau formulir rusak."}, http.StatusRequestEntityTooLarge)
				return
			}
			if !hmac.Equal([]byte(r.PostFormValue("csrf")), []byte(s.CSRF)) {
				http.Error(w, "Token tidak valid. Muat ulang halaman.", http.StatusForbidden)
				return
			}
		}
		h(w, r, s)
	}
}

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy"), 10)

func (a *App) adminRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /admin/login", func(w http.ResponseWriter, r *http.Request) {
		a.page(w, r, nil, "a-login", nil, http.StatusOK)
	})
	m.HandleFunc("POST /admin/login", a.login)
	m.HandleFunc("POST /admin/logout", a.auth(func(w http.ResponseWriter, r *http.Request, s *sess) {
		a.setCookie(w, "", -1)
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
	}))
	m.HandleFunc("GET /admin", a.auth(a.dashboard))
	m.HandleFunc("GET /admin/{$}", a.auth(a.dashboard))
	m.HandleFunc("POST /admin/items/{id}/quick", a.auth(a.quick))
	m.HandleFunc("POST /admin/items/{id}/move", a.auth(a.move))
	m.HandleFunc("GET /admin/items/new", a.auth(a.itemForm))
	m.HandleFunc("GET /admin/items/{id}", a.auth(a.itemForm))
	m.HandleFunc("POST /admin/items", a.auth(a.itemSave))
	m.HandleFunc("POST /admin/items/{id}", a.auth(a.itemSave))
	m.HandleFunc("GET /admin/items/{id}/delete", a.auth(a.itemDeleteAsk))
	m.HandleFunc("POST /admin/items/{id}/delete", a.auth(a.itemDelete))
	m.HandleFunc("GET /admin/categories", a.auth(a.categories))
	m.HandleFunc("POST /admin/categories", a.auth(a.categorySave))
	m.HandleFunc("POST /admin/categories/{id}", a.auth(a.categorySave))
	m.HandleFunc("POST /admin/categories/{id}/delete", a.auth(a.categoryDelete))
	m.HandleFunc("GET /admin/settings", a.auth(a.settings))
	m.HandleFunc("POST /admin/settings", a.auth(a.settingsSave))
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if a.rl.blocked(ip) {
		a.page(w, r, nil, "a-login", &AdminData{Err: "Terlalu banyak percobaan. Coba lagi dalam 10 menit."}, http.StatusTooManyRequests)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if r.ParseForm() != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	user, pass := strings.TrimSpace(r.PostFormValue("username")), r.PostFormValue("password")
	hash, err := a.st.AdminHash(user)
	if err != nil {
		hash = string(dummyHash) // waktu sama untuk pengguna yang tidak ada
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) != nil || err != nil {
		a.rl.fail(ip)
		a.page(w, r, nil, "a-login", &AdminData{Err: "Nama pengguna atau sandi salah."}, http.StatusUnauthorized)
		return
	}
	a.rl.clear(ip)
	a.setCookie(w, a.newSession(user, hash), int(sessionLife.Seconds()))
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (a *App) dashboard(w http.ResponseWriter, r *http.Request, s *sess) {
	cats, err := a.st.Menu(true)
	if err != nil {
		a.fail(w, r, s, err)
		return
	}
	a.page(w, r, s, "a-dash", &AdminData{Cats: cats}, http.StatusOK)
}

func (a *App) fail(w http.ResponseWriter, r *http.Request, s *sess, err error) {
	a.logf("%s %s: %v", r.Method, r.URL.Path, err)
	a.page(w, r, s, "a-error", &AdminData{Err: "Terjadi kesalahan di server. Coba lagi."}, http.StatusInternalServerError)
}

func pathID(r *http.Request) int64 { id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64); return id }

func parsePrice(v string) (int, error) {
	v = strings.NewReplacer(".", "", ",", "", " ", "").Replace(v)
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 10_000_000 {
		return 0, userErr("Harga harus angka bulat 0 sampai 10.000.000.")
	}
	return n, nil
}

func (a *App) quick(w http.ResponseWriter, r *http.Request, s *sess) {
	price, err := parsePrice(r.PostFormValue("price"))
	if err != nil {
		a.page(w, r, s, "a-error", &AdminData{Err: err.Error()}, http.StatusBadRequest)
		return
	}
	if err := a.st.QuickItem(pathID(r), price, r.PostFormValue("available") == "1"); err != nil {
		a.fail(w, r, s, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin?m=saved#i%d", pathID(r)), http.StatusSeeOther)
}

func (a *App) move(w http.ResponseWriter, r *http.Request, s *sess) {
	if err := a.st.MoveItem(pathID(r), r.PostFormValue("dir") == "up"); err != nil {
		a.fail(w, r, s, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin#i%d", pathID(r)), http.StatusSeeOther)
}

func optText(opts []Option) string {
	var l []string
	for _, o := range opts {
		if o.LabelEN != "" {
			l = append(l, o.Label+" | "+o.LabelEN)
		} else {
			l = append(l, o.Label)
		}
	}
	return strings.Join(l, "\n")
}

func parseOpts(t string) []Option {
	var out []Option
	for _, ln := range strings.Split(t, "\n") {
		p := strings.SplitN(strings.TrimSpace(ln), "|", 2)
		if l := strings.TrimSpace(p[0]); l != "" && len(out) < 8 {
			o := Option{Label: l}
			if len(p) == 2 {
				o.LabelEN = strings.TrimSpace(p[1])
			}
			out = append(out, o)
		}
	}
	return out
}

func (a *App) itemForm(w http.ResponseWriter, r *http.Request, s *sess) {
	cats, err := a.st.Menu(true)
	if err != nil {
		a.fail(w, r, s, err)
		return
	}
	d := &AdminData{Cats: cats}
	if r.PathValue("id") == "" { // /admin/items/new
		cid, _ := strconv.ParseInt(r.URL.Query().Get("cat"), 10, 64)
		d.Item, d.IsNew = &Item{CategoryID: cid, Available: true, Active: true}, true
	} else {
		it, err := a.st.Item(pathID(r))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		d.Item, d.OptText = it, optText(it.Options)
	}
	a.page(w, r, s, "a-item", d, http.StatusOK)
}

func (a *App) itemSave(w http.ResponseWriter, r *http.Request, s *sess) {
	it := &Item{
		ID:   pathID(r),
		Name: clip(r.PostFormValue("name"), 80), NameEN: clip(r.PostFormValue("name_en"), 80),
		Desc: clip(r.PostFormValue("description"), 300), DescEN: clip(r.PostFormValue("description_en"), 300),
		Available: r.PostFormValue("available") == "1", Active: r.PostFormValue("active") == "1",
		Options: parseOpts(r.PostFormValue("options")),
	}
	it.CategoryID, _ = strconv.ParseInt(r.PostFormValue("category_id"), 10, 64)
	var err error
	if it.Price, err = parsePrice(r.PostFormValue("price")); err == nil && it.Name == "" {
		err = userErr("Nama menu wajib diisi.")
	}
	if err == nil && it.CategoryID == 0 {
		err = userErr("Pilih kategori.")
	}
	if err == nil && it.ID != 0 {
		if old, e := a.st.Item(it.ID); e == nil {
			it.Image = old.Image
		}
	}
	if err == nil && r.PostFormValue("remove_image") == "1" {
		it.Image = ""
	}
	if err == nil {
		if f, _, e := r.FormFile("image"); e == nil {
			defer f.Close()
			if it.Image, err = a.processImage(r.Context(), f); err != nil {
				err = userErr("Foto gagal diproses: " + err.Error())
			}
		}
	}
	if err == nil {
		err = a.st.SaveItem(it)
	}
	if err != nil {
		cats, _ := a.st.Menu(true)
		code := http.StatusBadRequest
		if !isUserErr(err) {
			a.logf("itemSave: %v", err)
			err, code = errors.New("Gagal menyimpan. Coba lagi."), http.StatusInternalServerError
		}
		a.page(w, r, s, "a-item", &AdminData{Cats: cats, Item: it, OptText: r.PostFormValue("options"), IsNew: it.ID == 0, Err: err.Error()}, code)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin?m=saved#i%d", it.ID), http.StatusSeeOther)
}

// userErr: galat validasi yang aman ditampilkan ke admin (galat DB/sistem tidak pernah ditampilkan).
type userErr string

func (e userErr) Error() string { return string(e) }

func isUserErr(err error) bool { var u userErr; return errors.As(err, &u) }

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > n {
		return string([]rune(s)[:n])
	}
	return s
}

func (a *App) itemDeleteAsk(w http.ResponseWriter, r *http.Request, s *sess) {
	it, err := a.st.Item(pathID(r))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.page(w, r, s, "a-delete", &AdminData{Item: it}, http.StatusOK)
}

func (a *App) itemDelete(w http.ResponseWriter, r *http.Request, s *sess) {
	if err := a.st.DeleteItem(pathID(r)); err != nil {
		a.fail(w, r, s, err)
		return
	}
	http.Redirect(w, r, "/admin?m=deleted", http.StatusSeeOther)
}

func (a *App) categories(w http.ResponseWriter, r *http.Request, s *sess) {
	cats, err := a.st.Menu(true)
	if err != nil {
		a.fail(w, r, s, err)
		return
	}
	a.page(w, r, s, "a-cats", &AdminData{Cats: cats}, http.StatusOK)
}

func (a *App) categorySave(w http.ResponseWriter, r *http.Request, s *sess) {
	c := &Category{ID: pathID(r), Name: clip(r.PostFormValue("name"), 60), NameEN: clip(r.PostFormValue("name_en"), 60),
		Note: clip(r.PostFormValue("note"), 200), NoteEN: clip(r.PostFormValue("note_en"), 200), Active: r.PostFormValue("active") == "1"}
	c.Sort, _ = strconv.Atoi(r.PostFormValue("sort"))
	if c.Name == "" || slug(c.Name) == "" {
		a.page(w, r, s, "a-error", &AdminData{Err: "Nama kategori wajib diisi (huruf atau angka)."}, http.StatusBadRequest)
		return
	}
	if err := a.st.SaveCategory(c); err != nil {
		a.fail(w, r, s, err)
		return
	}
	http.Redirect(w, r, "/admin/categories?m=saved", http.StatusSeeOther)
}

func (a *App) categoryDelete(w http.ResponseWriter, r *http.Request, s *sess) {
	if err := a.st.DeleteCategory(pathID(r)); err != nil {
		if errors.Is(err, ErrNotEmpty) {
			a.page(w, r, s, "a-error", &AdminData{Err: "Kategori masih berisi menu. Pindahkan atau hapus menunya dulu."}, http.StatusConflict)
			return
		}
		a.fail(w, r, s, err)
		return
	}
	http.Redirect(w, r, "/admin/categories?m=deleted", http.StatusSeeOther)
}

func (a *App) settings(w http.ResponseWriter, r *http.Request, s *sess) {
	set, err := a.st.Settings()
	if err != nil {
		a.fail(w, r, s, err)
		return
	}
	a.page(w, r, s, "a-settings", &AdminData{Set: set}, http.StatusOK)
}

func (a *App) settingsSave(w http.ResponseWriter, r *http.Request, s *sess) {
	m := map[string]string{
		"address": clip(r.PostFormValue("address"), 200), "phone": clip(r.PostFormValue("phone"), 30),
		"gofood_url": clip(r.PostFormValue("gofood_url"), 300),
		"banner":     clip(r.PostFormValue("banner"), 160), "banner_en": clip(r.PostFormValue("banner_en"), 160),
	}
	if u := m["gofood_url"]; u != "" && !strings.HasPrefix(u, "https://") {
		a.page(w, r, s, "a-settings", &AdminData{Set: m, Err: "Tautan GoFood harus diawali https://"}, http.StatusBadRequest)
		return
	}
	if err := a.st.SetSettings(m); err != nil {
		a.fail(w, r, s, err)
		return
	}
	http.Redirect(w, r, "/admin/settings?m=saved", http.StatusSeeOther)
}

// processImage menyimpan unggahan sementara, memanggil say-img (Rust), mengembalikan nama dasar.
func (a *App) processImage(ctx context.Context, src io.Reader) (string, error) {
	tmp, err := os.CreateTemp(filepath.Join(a.dataDir, "tmp"), "up-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(src, maxUpload+1))
	tmp.Close()
	if err != nil {
		return "", err
	}
	if n > maxUpload {
		return "", userErr("berkas lebih dari 8 MB")
	}
	base := hex.EncodeToString(h.Sum(nil))[:16]
	imgDir := filepath.Join(a.dataDir, "img")
	if _, e1 := os.Stat(filepath.Join(imgDir, base+"-800.webp")); e1 == nil {
		return base, nil // foto yang sama sudah ada
	}
	select {
	case a.imgSem <- struct{}{}:
		defer func() { <-a.imgSem }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	cctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, a.imgBin, tmp.Name(), imgDir, base).CombinedOutput()
	if err != nil {
		a.logf("say-img: %v: %s", err, strings.TrimSpace(string(out)))
		return "", userErr("format tidak dikenali (pakai JPG, PNG, atau WebP)")
	}
	return base, nil
}
