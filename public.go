package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// Semua teks antarmuka publik. Kunci sama di kedua bahasa (SOT §5a).
var tr = map[string]map[string]string{
	"id": {
		"title": "Menu Sop Ayam Yes! | Sop Ayam di Serpong Utara", "desc": "Daftar menu dan harga Sop Ayam Yes! di Jl. Jelupang Utama, Serpong Utara: sop ayam, sate, dan minuman.",
		"skip": "Lewati ke menu", "halal": "Halal", "language": "Bahasa", "categories": "Kategori menu",
		"hero_sub": "Sop Ayam Yes!: menu lengkap dan harga terbaru.", "gofood_short": "GoFood", "contact_choose": "Hubungi kami", "call_normal": "Telepon", "whatsapp": "WhatsApp", "copy_number": "Salin nomor", "copied": "Nomor disalin", "close": "Tutup", "see_menu": "Lihat menu", "call": "Telepon kami", "nav_bottom": "Navigasi bawah",
		"sold_out": "Habis", "address": "Alamat", "phone": "Telepon", "price": "Harga", "empty": "Menu belum tersedia.",
		"gofood": "Pesan lewat GoFood", "gofood_title": "Buka GoFood di HP", "gofood_hint": "Link GoFood paling lancar dibuka di HP, karena langsung masuk ke aplikasi Gojek.", "gofood_open": "Buka tetap", "copy_link": "Salin link", "link_copied": "Link tersalin", "updated": "Harga dapat berubah sewaktu-waktu.",
		"tagline": "Sop ayam hangat, dekat rumah", "nav_main": "Navigasi utama", "nav_home": "Beranda", "nav_menu": "Menu", "nav_contact": "Kontak",
		"contact_title": "Kontak dan lokasi", "open_maps": "Buka di peta", "theme": "Ganti tema", "logo_alt": "Logo Sop Ayam Yes!",
		"drinks_alt": "Pilihan minuman Sop Ayam Yes!", "no_photo": "Foto belum tersedia", "photo_place": "Bagian dalam restoran Sop Ayam Yes!", "photo_location": "Lokasi Sop Ayam Yes! di Jl. Jelupang Utama",
	},
	"en": {
		"title": "Sop Ayam Yes! Menu | Chicken Soup in Serpong Utara", "desc": "Menu and prices at Sop Ayam Yes!, Jl. Jelupang Utama, Serpong Utara: chicken soup, satay, and drinks.",
		"skip": "Skip to menu", "halal": "Halal", "language": "Language", "categories": "Menu categories",
		"hero_sub": "Sop Ayam Yes!: full menu and current prices.", "gofood_short": "GoFood", "contact_choose": "Contact us", "call_normal": "Call", "whatsapp": "WhatsApp", "copy_number": "Copy number", "copied": "Number copied", "close": "Close", "see_menu": "See menu", "call": "Call us", "nav_bottom": "Bottom navigation",
		"sold_out": "Sold out", "address": "Address", "phone": "Phone", "price": "Price", "empty": "The menu is not available yet.",
		"gofood": "Order on GoFood", "gofood_title": "Open GoFood on your phone", "gofood_hint": "The GoFood link works best on a phone, where it opens the Gojek app directly.", "gofood_open": "Open anyway", "copy_link": "Copy link", "link_copied": "Link copied", "updated": "Prices may change without notice.",
		"tagline": "Warm chicken soup, close to home", "nav_main": "Main navigation", "nav_home": "Home", "nav_menu": "Menu", "nav_contact": "Contact",
		"contact_title": "Contact and location", "open_maps": "Open in maps", "theme": "Switch theme", "logo_alt": "Sop Ayam Yes! logo",
		"drinks_alt": "Sop Ayam Yes! drinks", "no_photo": "Photo not available yet", "photo_place": "Inside the Sop Ayam Yes! restaurant", "photo_location": "Sop Ayam Yes! location on Jl. Jelupang Utama",
	},
}

type PageData struct {
	Lang, Home, Canon, BaseURL string
	Menu                       []Category
	Set                        map[string]string
}

func (d *PageData) T(k string) string { return tr[d.Lang][k] }

func (d *PageData) pick(id, en string) string {
	if d.Lang == "en" && en != "" {
		return en
	}
	return id
}
func (d *PageData) CatName(c Category) string { return d.pick(c.Name, c.NameEN) }
func (d *PageData) CatNote(c Category) string { return d.pick(c.Note, c.NoteEN) }
func (d *PageData) ItemName(i Item) string    { return d.pick(i.Name, i.NameEN) }
func (d *PageData) ItemDesc(i Item) string    { return d.pick(i.Desc, i.DescEN) }
func (d *PageData) Banner() string            { return d.pick(d.Set["banner"], d.Set["banner_en"]) }

// telHref hanya berisi "tel:+" dan digit, jadi aman sebagai template.URL.
func (d *PageData) TelHref() template.URL { return template.URL(telHref(d.Set["phone"])) }

// WaHref: tautan wa.me dari nomor di pengaturan (digit saja, awalan 0 jadi 62).
func (d *PageData) WaHref() string {
	t := strings.TrimPrefix(telHref(d.Set["phone"]), "tel:+")
	if t == "" {
		return ""
	}
	return "https://wa.me/" + t
}

// JSONLD: data terstruktur Restaurant; hanya fakta dari pengaturan (DB/SOT).
func (d *PageData) JSONLD() template.JS {
	street, loc, _ := strings.Cut(d.Set["address"], ",")
	m := map[string]any{
		"@context": "https://schema.org", "@type": "Restaurant", "name": "Sop Ayam Yes!",
		"url": d.Canon, "image": d.BaseURL + "/static/hero.webp", "servesCuisine": "Sop ayam",
		"address": map[string]string{"@type": "PostalAddress", "streetAddress": strings.TrimSpace(street),
			"addressLocality": strings.TrimSpace(loc), "addressCountry": "ID"},
	}
	if t := strings.TrimPrefix(telHref(d.Set["phone"]), "tel:"); t != "" {
		m["telephone"] = t
	}
	var secs []map[string]any
	for _, c := range d.Menu {
		var its []map[string]any
		for _, i := range c.Items {
			its = append(its, map[string]any{"@type": "MenuItem", "name": d.pick(i.Name, i.NameEN),
				"offers": map[string]any{"@type": "Offer", "price": i.Price, "priceCurrency": "IDR"}})
		}
		if len(its) > 0 {
			secs = append(secs, map[string]any{"@type": "MenuSection", "name": d.pick(c.Name, c.NameEN), "hasMenuItem": its})
		}
	}
	if len(secs) > 0 {
		m["hasMenu"] = map[string]any{"@type": "Menu", "name": "Menu Sop Ayam Yes!", "hasMenuSection": secs}
	}
	site := map[string]any{"@context": "https://schema.org", "@type": "WebSite", "name": "Sop Ayam Yes!",
		"alternateName": []string{"Sop Ayam Yes", "SAY"}, "url": d.BaseURL + "/"}
	b, _ := json.Marshal([]any{site, m}) // Marshal meloloskan <, >, & sebagai \u003c dst.
	return template.JS(b)
}
func (d *PageData) MapsURL() string {
	return "https://maps.google.com/?cid=11111947812622081847" // tempat SOP AYAM YES di Google Maps
}

// CatIcon memilih ikon kategori dari slug Indonesia yang stabil.
func (d *PageData) CatIcon(c Category) template.HTML {
	switch c.Slug() {
	case "menu-utama":
		return icon("bowl")
	case "minuman":
		return icon("cup")
	}
	return iconNasiSate
}

func (d *PageData) Opts(i Item) string {
	var l []string
	for _, o := range i.Options {
		l = append(l, d.pick(o.Label, o.LabelEN))
	}
	return strings.Join(l, " / ")
}

func rupiah(n int) string {
	s := strconv.Itoa(n)
	var b []byte
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			b = append(b, '.')
		}
		b = append(b, s[i])
	}
	return "Rp" + string(b)
}

func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// telHref: "0858 8265 9429" -> "tel:+6285882659429"
func telHref(p string) string {
	var d strings.Builder
	for _, r := range p {
		if r >= '0' && r <= '9' {
			d.WriteRune(r)
		}
	}
	s := d.String()
	switch {
	case strings.HasPrefix(s, "0"):
		s = "62" + s[1:]
	case s == "":
		return ""
	}
	return "tel:+" + s
}

type cachedPage struct {
	ver  int64
	body []byte
	etag string
}

type pageCache struct {
	mu sync.Mutex
	m  map[string]cachedPage
}

// render menghasilkan HTML publik sekali per (bahasa, menu_version); sisanya dari memori.
func (a *App) render(lang string, ver int64) (cachedPage, error) {
	a.pages.mu.Lock()
	defer a.pages.mu.Unlock()
	if p, ok := a.pages.m[lang]; ok && p.ver == ver {
		return p, nil
	}
	menu, err := a.st.Menu(false)
	if err != nil {
		return cachedPage{}, err
	}
	set, err := a.st.Settings()
	if err != nil {
		return cachedPage{}, err
	}
	d := &PageData{Lang: lang, Home: "/", Canon: a.baseURL + "/", BaseURL: a.baseURL, Menu: menu, Set: set}
	if lang == "en" {
		d.Home, d.Canon = "/en/", a.baseURL+"/en/"
	}
	var buf bytes.Buffer
	if err := a.tpl.ExecuteTemplate(&buf, "public", d); err != nil {
		return cachedPage{}, err
	}
	sum := sha1.Sum(buf.Bytes())
	p := cachedPage{ver: ver, body: buf.Bytes(), etag: `"` + hex.EncodeToString(sum[:8]) + `"`}
	a.pages.m[lang] = p
	return p, nil
}

func (a *App) public(lang string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, err := a.render(lang, a.st.Version())
		if err != nil {
			a.logf("render %s: %v", lang, err)
			http.Error(w, "Terjadi kesalahan", http.StatusInternalServerError)
			return
		}
		h := w.Header()
		h.Set("ETag", p.etag)
		h.Set("Cache-Control", "public, max-age=30, stale-while-revalidate=300")
		h.Set("Content-Type", "text/html; charset=utf-8")
		if r.Header.Get("If-None-Match") == p.etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Write(p.body)
	}
}

var iconPaths = map[string]string{
	"home":  `<path d="M3 11 12 3l9 8"/><path d="M5 10v10h14V10"/><path d="M10 20v-6h4v6"/>`,
	"menu":  `<path d="M5 3v7a2 2 0 0 0 2 2v9"/><path d="M9 3v7a2 2 0 0 1-2 2"/><path d="M19 3c-2 1-3 4-3 7 0 1.5 1 2 3 2v9"/>`,
	"phone": `<path d="M5 4h4l2 5-2.5 1.5a11 11 0 0 0 5 5L15 13l5 2v4a2 2 0 0 1-2 2A15 15 0 0 1 3 6a2 2 0 0 1 2-2z"/>`,
	"pin":   `<path d="M12 21s7-6.2 7-11a7 7 0 0 0-14 0c0 4.8 7 11 7 11z"/><circle cx="12" cy="10" r="2.5"/>`,
	"sun":   `<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>`,
	"moon":  `<path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5z"/>`,
	"bowl":  `<path d="M3 12h18a9 9 0 0 1-18 0z"/><path d="M8 21h8"/><path d="M9 3.5c0 1.5 1 1.5 1 3M14 3.5c0 1.5 1 1.5 1 3"/>`,
	"cup":   `<path d="M5 6h14l-1.5 15h-11z"/><path d="M6 11h12"/><path d="M14 6l2-4"/>`,
	"chat":  `<path d="M4 5h16v11H9l-5 4z"/>`,
	"copy":  `<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V6a2 2 0 0 1 2-2h9"/>`,
	"out":   `<path d="M14 4h6v6"/><path d="M20 4 11 13"/><path d="M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/>`,
}

// iconNasiSate: nasi / sate, dua ikon dipisah garis miring, untuk kategori Pelengkap.
const iconNasiSate = template.HTML(`<svg class="ic" viewBox="0 0 40 24" width="40" height="24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false"><path d="M1 14h14a7 7 0 0 1-14 0z"/><path d="M3.4 14a4.6 4 0 0 1 9.2 0"/><path d="M18.2 21.5 21.8 2.5"/><path d="M24 22 39 7"/><g transform="translate(27.5 18.5) rotate(-45)"><rect x="-1.6" y="-3" width="3.2" height="6" rx="1" stroke-width="1.5"/></g><g transform="translate(31.5 14.5) rotate(-45)"><rect x="-1.6" y="-3" width="3.2" height="6" rx="1" stroke-width="1.5"/></g><g transform="translate(35.5 10.5) rotate(-45)"><rect x="-1.6" y="-3" width="3.2" height="6" rx="1" stroke-width="1.5"/></g></svg>`)

// icon: SVG satu set (garis 1.8, currentColor), dekoratif; label ada di teks sekitarnya.
func icon(name string) template.HTML {
	return template.HTML(`<svg class="ic" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">` + iconPaths[name] + `</svg>`)
}
