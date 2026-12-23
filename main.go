package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"
)

//go:embed web
var webFS embed.FS

type App struct {
	st      *Store
	tpl     *template.Template
	secret  []byte
	dataDir string
	imgBin  string
	baseURL string
	secure  bool
	pages   pageCache
	rl      limiter
	imgSem  chan struct{}
}

func (a *App) logf(f string, v ...any) { log.Printf(f, v...) }

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

var assetVer = map[string]string{}

func hashAssets(static fs.FS) {
	fs.WalkDir(static, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := fs.ReadFile(static, p)
			assetVer[p] = hashHex(b)[:8]
		}
		return nil
	})
}

func newApp(dataDir string) (*App, error) {
	for _, d := range []string{"", "img", "tmp"} {
		if err := os.MkdirAll(filepath.Join(dataDir, d), 0o750); err != nil {
			return nil, err
		}
	}
	st, err := openStore(filepath.Join(dataDir, "say.db"))
	if err != nil {
		return nil, err
	}
	static, _ := fs.Sub(webFS, "web/static")
	hashAssets(static)
	tpl, err := template.New("").Funcs(template.FuncMap{
		"asset": func(n string) string { return "/static/" + n + "?v=" + assetVer[n] },
		"rp":    rupiah,
		"icon":  icon,
	}).ParseFS(webFS, "web/templates/*.html")
	if err != nil {
		return nil, err
	}
	secret, err := loadSecret(filepath.Join(dataDir, "secret"))
	if err != nil {
		return nil, err
	}
	a := &App{
		st: st, tpl: tpl, secret: secret, dataDir: dataDir,
		imgBin:  env("SAY_IMG", "say-img"),
		baseURL: strings.TrimRight(env("SAY_BASE_URL", "https://sopayamyes.my.id"), "/"),
		secure:  os.Getenv("SAY_INSECURE_COOKIES") != "1",
		pages:   pageCache{m: map[string]cachedPage{}},
		rl:      limiter{fails: map[string][]time.Time{}},
		imgSem:  make(chan struct{}, 1), // satu konversi gambar sekali jalan (RAM Pi sempit)
	}
	return a, a.seedImages()
}

func loadSecret(path string) ([]byte, error) {
	if b, err := os.ReadFile(path); err == nil && len(b) >= 32 {
		return b, nil
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, os.WriteFile(path, b, 0o600)
}

func randomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)[:n]
}

func (a *App) ensureAdmin() error {
	if a.st.AdminCount() > 0 {
		return nil
	}
	user, pass := env("SAY_ADMIN_USER", "admin"), os.Getenv("SAY_ADMIN_PASSWORD")
	generated := pass == ""
	if generated {
		pass = randomString(16)
	}
	h, err := bcrypt.GenerateFromPassword([]byte(pass), 10)
	if err != nil {
		return err
	}
	if err := a.st.SetAdmin(user, string(h)); err != nil {
		return err
	}
	if generated {
		log.Printf("ADMIN AWAL dibuat. user=%s password=%s (catat lalu ganti: say passwd %s)", user, pass, user)
	}
	return nil
}

var imgName = regexp.MustCompile(`^[a-f0-9]{16}-(400|800)\.webp$`)

func (a *App) routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", a.public("id"))
	m.HandleFunc("GET /en/{$}", a.public("en"))
	m.HandleFunc("GET /en", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/en/", http.StatusMovedPermanently) })
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store") // monitor harus melihat status nyata, bukan salinan cache Cloudflare/nginx
		if err := a.st.db.Ping(); err != nil {
			http.Error(w, "db", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	m.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("User-agent: *\nDisallow: /admin\nSitemap: " + a.baseURL + "/sitemap.xml\n"))
	})
	m.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		b, err := webFS.ReadFile("web/static/favicon.ico")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/x-icon")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(b)
	})
	m.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">` +
			`<url><loc>` + a.baseURL + `/</loc><xhtml:link rel="alternate" hreflang="id" href="` + a.baseURL + `/"/><xhtml:link rel="alternate" hreflang="en" href="` + a.baseURL + `/en/"/></url>` +
			`<url><loc>` + a.baseURL + `/en/</loc><xhtml:link rel="alternate" hreflang="id" href="` + a.baseURL + `/"/><xhtml:link rel="alternate" hreflang="en" href="` + a.baseURL + `/en/"/></url></urlset>`))
	})
	static, _ := fs.Sub(webFS, "web/static")
	fsrv := http.FileServerFS(static)
	m.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.StripPrefix("/static/", fsrv).ServeHTTP(w, r)
	})
	m.HandleFunc("GET /img/{name}", func(w http.ResponseWriter, r *http.Request) {
		n := r.PathValue("name")
		if !imgName.MatchString(n) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("Content-Type", "image/webp")
		http.ServeFile(w, r, filepath.Join(a.dataDir, "img", n))
	})
	a.adminRoutes(m)
	return secureHeaders(m)
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self' https://static.cloudflareinsights.com; connect-src 'self' https://cloudflareinsights.com; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		if strings.HasPrefix(r.URL.Path, "/admin") {
			h.Set("Cache-Control", "no-store")
			h.Set("X-Robots-Tag", "noindex, nofollow")
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	dataDir := env("SAY_DATA", "./data")
	if len(os.Args) > 2 && os.Args[1] == "passwd" {
		passwdCmd(dataDir, os.Args[2])
		return
	}
	a, err := newApp(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	if err := a.ensureAdmin(); err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr: env("SAY_ADDR", "127.0.0.1:8100"), Handler: a.routes(),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second,
		WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second,
	}
	go func() {
		log.Printf("SAY mendengarkan di %s (data: %s)", srv.Addr, dataDir)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

// passwdCmd: `echo 'sandi-baru' | say passwd admin`
func passwdCmd(dataDir, user string) {
	st, err := openStore(filepath.Join(dataDir, "say.db"))
	if err != nil {
		log.Fatal(err)
	}
	pw, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	pw = strings.TrimSpace(pw)
	if len(pw) < 10 {
		log.Fatal("sandi minimal 10 karakter (dibaca dari stdin)")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(pw), 10)
	if err != nil {
		log.Fatal(err)
	}
	if err := st.SetAdmin(user, string(h)); err != nil {
		log.Fatal(err)
	}
	log.Printf("sandi %s diperbarui", user)
}
