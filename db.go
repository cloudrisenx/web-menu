package main

import (
	"database/sql"
	"errors"
	"strings"
	"sync/atomic"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS category(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL, name_en TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '', note_en TEXT NOT NULL DEFAULT '',
  sort INTEGER NOT NULL DEFAULT 0, is_active INTEGER NOT NULL DEFAULT 1);
CREATE TABLE IF NOT EXISTS item(
  id INTEGER PRIMARY KEY,
  category_id INTEGER NOT NULL REFERENCES category(id) ON DELETE RESTRICT,
  name TEXT NOT NULL, name_en TEXT NOT NULL DEFAULT '',
  price_idr INTEGER NOT NULL CHECK(price_idr >= 0),
  description TEXT NOT NULL DEFAULT '', description_en TEXT NOT NULL DEFAULT '',
  image_path TEXT NOT NULL DEFAULT '',
  is_available INTEGER NOT NULL DEFAULT 1, is_active INTEGER NOT NULL DEFAULT 1,
  sort INTEGER NOT NULL DEFAULT 0,
  updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE INDEX IF NOT EXISTS item_cat ON item(category_id, sort);
CREATE TABLE IF NOT EXISTS item_option(
  id INTEGER PRIMARY KEY,
  item_id INTEGER NOT NULL REFERENCES item(id) ON DELETE CASCADE,
  label TEXT NOT NULL, label_en TEXT NOT NULL DEFAULT '', sort INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS setting(key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS admin_user(
  id INTEGER PRIMARY KEY, username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS menu_version(id INTEGER PRIMARY KEY CHECK(id = 1), version INTEGER NOT NULL);
INSERT OR IGNORE INTO menu_version(id, version) VALUES(1, 1);
`

type Option struct {
	ID, ItemID     int64
	Label, LabelEN string
}

type Item struct {
	ID, CategoryID      int64
	Name, NameEN        string
	Price               int
	Desc, DescEN, Image string
	Available, Active   bool
	Sort                int
	Options             []Option
}

type Category struct {
	ID                         int64
	Name, NameEN, Note, NoteEN string
	Sort                       int
	Active                     bool
	Items                      []Item
}

// Slug dipakai untuk deep link (/#minuman); selalu dari nama Indonesia agar sama di ID dan EN.
func (c Category) Slug() string { return slug(c.Name) }

type Store struct {
	db  *sql.DB
	ver atomic.Int64 // sumber kebenaran: menu_version; hanya satu proses yang menulis
}

func openStore(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	s := &Store{db: db}
	var v int64
	if err := db.QueryRow(`SELECT version FROM menu_version WHERE id=1`).Scan(&v); err != nil {
		return nil, err
	}
	s.ver.Store(v)
	return s, s.seed()
}

func (s *Store) Version() int64 { return s.ver.Load() }

// Update menjalankan satu transaksi dan menaikkan menu_version (dipakai cache publik).
func (s *Store) Update(fn func(tx *sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	var v int64
	if err := tx.QueryRow(`UPDATE menu_version SET version=version+1 WHERE id=1 RETURNING version`).Scan(&v); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.ver.Store(v)
	return nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Menu: all=false untuk publik (hanya yang aktif, kategori kosong dibuang).
func (s *Store) Menu(all bool) ([]Category, error) {
	cq := `SELECT id,name,name_en,note,note_en,sort,is_active FROM category`
	iq := `SELECT id,category_id,name,name_en,price_idr,description,description_en,image_path,is_available,is_active,sort FROM item`
	if !all {
		cq += ` WHERE is_active=1`
		iq += ` WHERE is_active=1`
	}
	cq += ` ORDER BY sort,id`
	iq += ` ORDER BY sort,id`

	rows, err := s.db.Query(cq)
	if err != nil {
		return nil, err
	}
	var cats []Category
	for rows.Next() {
		var c Category
		var act int
		if err := rows.Scan(&c.ID, &c.Name, &c.NameEN, &c.Note, &c.NoteEN, &c.Sort, &act); err != nil {
			rows.Close()
			return nil, err
		}
		c.Active = act == 1
		cats = append(cats, c)
	}
	rows.Close()
	idx := map[int64]int{}
	for i, c := range cats {
		idx[c.ID] = i
	}

	rows, err = s.db.Query(iq)
	if err != nil {
		return nil, err
	}
	itemAt := map[int64][2]int{}
	for rows.Next() {
		var it Item
		var av, act int
		if err := rows.Scan(&it.ID, &it.CategoryID, &it.Name, &it.NameEN, &it.Price, &it.Desc, &it.DescEN, &it.Image, &av, &act, &it.Sort); err != nil {
			rows.Close()
			return nil, err
		}
		it.Available, it.Active = av == 1, act == 1
		if ci, ok := idx[it.CategoryID]; ok {
			cats[ci].Items = append(cats[ci].Items, it)
			itemAt[it.ID] = [2]int{ci, len(cats[ci].Items) - 1}
		}
	}
	rows.Close()

	rows, err = s.db.Query(`SELECT id,item_id,label,label_en FROM item_option ORDER BY sort,id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var o Option
		if err := rows.Scan(&o.ID, &o.ItemID, &o.Label, &o.LabelEN); err != nil {
			rows.Close()
			return nil, err
		}
		if p, ok := itemAt[o.ItemID]; ok {
			it := &cats[p[0]].Items[p[1]]
			it.Options = append(it.Options, o)
		}
	}
	rows.Close()

	if !all {
		out := cats[:0]
		for _, c := range cats {
			if len(c.Items) > 0 {
				out = append(out, c)
			}
		}
		cats = out
	}
	return cats, nil
}

func (s *Store) Item(id int64) (*Item, error) {
	cats, err := s.Menu(true)
	if err != nil {
		return nil, err
	}
	for _, c := range cats {
		for _, it := range c.Items {
			if it.ID == id {
				return &it, nil
			}
		}
	}
	return nil, sql.ErrNoRows
}

func (s *Store) Settings() (map[string]string, error) {
	m := map[string]string{}
	rows, err := s.db.Query(`SELECT key,value FROM setting`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		m[k] = v
	}
	return m, rows.Err()
}

func (s *Store) SetSettings(m map[string]string) error {
	return s.Update(func(tx *sql.Tx) error {
		for k, v := range m {
			if _, err := tx.Exec(`INSERT INTO setting(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, k, v); err != nil {
				return err
			}
		}
		return nil
	})
}

// SaveItem membuat (ID==0) atau mengubah item beserta variannya.
func (s *Store) SaveItem(it *Item) error {
	return s.Update(func(tx *sql.Tx) error {
		if it.ID == 0 {
			var next int
			tx.QueryRow(`SELECT COALESCE(MAX(sort),0)+10 FROM item WHERE category_id=?`, it.CategoryID).Scan(&next)
			res, err := tx.Exec(`INSERT INTO item(category_id,name,name_en,price_idr,description,description_en,image_path,is_available,is_active,sort) VALUES(?,?,?,?,?,?,?,?,?,?)`,
				it.CategoryID, it.Name, it.NameEN, it.Price, it.Desc, it.DescEN, it.Image, b2i(it.Available), b2i(it.Active), next)
			if err != nil {
				return err
			}
			it.ID, _ = res.LastInsertId()
		} else {
			res, err := tx.Exec(`UPDATE item SET category_id=?,name=?,name_en=?,price_idr=?,description=?,description_en=?,image_path=?,is_available=?,is_active=?,updated_at=CURRENT_TIMESTAMP WHERE id=?`,
				it.CategoryID, it.Name, it.NameEN, it.Price, it.Desc, it.DescEN, it.Image, b2i(it.Available), b2i(it.Active), it.ID)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return sql.ErrNoRows
			}
		}
		if _, err := tx.Exec(`DELETE FROM item_option WHERE item_id=?`, it.ID); err != nil {
			return err
		}
		for i, o := range it.Options {
			if _, err := tx.Exec(`INSERT INTO item_option(item_id,label,label_en,sort) VALUES(?,?,?,?)`, it.ID, o.Label, o.LabelEN, i); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) QuickItem(id int64, price int, available bool) error {
	return s.Update(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE item SET price_idr=?,is_available=?,updated_at=CURRENT_TIMESTAMP WHERE id=?`, price, b2i(available), id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		return nil
	})
}

func (s *Store) DeleteItem(id int64) error {
	return s.Update(func(tx *sql.Tx) error { _, err := tx.Exec(`DELETE FROM item WHERE id=?`, id); return err })
}

// MoveItem menukar urutan dengan tetangganya dalam kategori yang sama.
func (s *Store) MoveItem(id int64, up bool) error {
	return s.Update(func(tx *sql.Tx) error {
		var cat int64
		if err := tx.QueryRow(`SELECT category_id FROM item WHERE id=?`, id).Scan(&cat); err != nil {
			return err
		}
		rows, err := tx.Query(`SELECT id FROM item WHERE category_id=? ORDER BY sort,id`, cat)
		if err != nil {
			return err
		}
		var ids []int64
		for rows.Next() {
			var x int64
			rows.Scan(&x)
			ids = append(ids, x)
		}
		rows.Close()
		for i, x := range ids {
			j := i + 1
			if up {
				j = i - 1
			}
			if x == id && j >= 0 && j < len(ids) {
				ids[i], ids[j] = ids[j], ids[i]
				break
			}
		}
		for i, x := range ids {
			if _, err := tx.Exec(`UPDATE item SET sort=? WHERE id=?`, i*10, x); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) SaveCategory(c *Category) error {
	return s.Update(func(tx *sql.Tx) error {
		if c.ID == 0 {
			var next int
			tx.QueryRow(`SELECT COALESCE(MAX(sort),0)+10 FROM category`).Scan(&next)
			_, err := tx.Exec(`INSERT INTO category(name,name_en,note,note_en,sort,is_active) VALUES(?,?,?,?,?,?)`, c.Name, c.NameEN, c.Note, c.NoteEN, next, b2i(c.Active))
			return err
		}
		_, err := tx.Exec(`UPDATE category SET name=?,name_en=?,note=?,note_en=?,sort=?,is_active=? WHERE id=?`, c.Name, c.NameEN, c.Note, c.NoteEN, c.Sort, b2i(c.Active), c.ID)
		return err
	})
}

var ErrNotEmpty = errors.New("kategori masih berisi menu")

func (s *Store) DeleteCategory(id int64) error {
	return s.Update(func(tx *sql.Tx) error {
		var n int
		tx.QueryRow(`SELECT COUNT(*) FROM item WHERE category_id=?`, id).Scan(&n)
		if n > 0 {
			return ErrNotEmpty
		}
		_, err := tx.Exec(`DELETE FROM category WHERE id=?`, id)
		return err
	})
}

func (s *Store) AdminCount() (n int) {
	s.db.QueryRow(`SELECT COUNT(*) FROM admin_user`).Scan(&n)
	return
}

func (s *Store) AdminHash(user string) (string, error) {
	var h string
	err := s.db.QueryRow(`SELECT password_hash FROM admin_user WHERE username=?`, user).Scan(&h)
	return h, err
}

func (s *Store) SetAdmin(user, hash string) error {
	_, err := s.db.Exec(`INSERT INTO admin_user(username,password_hash) VALUES(?,?) ON CONFLICT(username) DO UPDATE SET password_hash=excluded.password_hash`, user, hash)
	return err
}

// seed mengisi data awal dari SOT §3 hanya bila database kosong.
// Sop Kepala disembunyikan sampai pemilik mengonfirmasi (SOT §3, pertanyaan 2).
func (s *Store) seed() error {
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM category`).Scan(&n)
	if n > 0 {
		return nil
	}
	type seedItem struct {
		name   string
		price  int
		hidden bool
		opts   string // "Es|Iced;Panas|Hot"
	}
	type seedCat struct {
		name, en, note, noteEN string
		items                  []seedItem
	}
	data := []seedCat{
		{"Menu Utama", "Main Dishes", "Menu utama belum termasuk nasi putih, kecuali Sop Campur.", "Main dishes do not include steamed rice, except Sop Campur.", []seedItem{
			{"Sop Dada", 20000, false, ""}, {"Sop Sayap", 15000, false, ""}, {"Sop Paha", 20000, false, ""},
			{"Sop Daging", 20000, false, ""}, {"Sop Uritan", 15000, false, ""}, {"Sop Kulit", 15000, false, ""},
			{"Sop Kepala", 14000, true, ""}, {"Sop Brutu", 18000, false, ""}, {"Sop Campur", 10000, false, ""},
			{"Sop Ceker", 15000, false, ""}}},
		{"Pelengkap", "Sides", "", "", []seedItem{
			{"Sate Telur Puyuh", 3000, false, ""}, {"Sate Ati", 3000, false, ""}, {"Sate Usus", 3000, false, ""},
			{"Perkedel", 3000, false, ""}, {"Tempe / Tahu Bacem", 3000, false, ""},
			{"Mendoan (seporsi)", 10000, false, ""}, {"Kerupuk", 2000, false, ""}, {"Nasi Putih", 4000, false, ""}}},
		{"Minuman", "Drinks", "", "", []seedItem{
			{"Teh Manis", 5000, false, "Es|Iced;Panas|Hot"}, {"Air Mineral", 5000, false, ""},
			{"Jeruk Peras", 7000, false, "Es|Iced;Panas|Hot"}, {"Kopi Hitam", 5000, false, ""},
			{"Kopi Susu", 5000, false, "Es|Iced;Panas|Hot"}}},
	}
	itemEN := map[string]string{"Mendoan (seporsi)": "Mendoan (one portion)"}
	return s.Update(func(tx *sql.Tx) error {
		for ci, c := range data {
			res, err := tx.Exec(`INSERT INTO category(name,name_en,note,note_en,sort) VALUES(?,?,?,?,?)`, c.name, c.en, c.note, c.noteEN, ci*10)
			if err != nil {
				return err
			}
			cid, _ := res.LastInsertId()
			for ii, it := range c.items {
				r, err := tx.Exec(`INSERT INTO item(category_id,name,name_en,price_idr,is_active,sort) VALUES(?,?,?,?,?,?)`, cid, it.name, itemEN[it.name], it.price, b2i(!it.hidden), ii*10)
				if err != nil {
					return err
				}
				iid, _ := r.LastInsertId()
				if it.opts != "" {
					for oi, o := range strings.Split(it.opts, ";") {
						p := strings.SplitN(o, "|", 2)
						if _, err := tx.Exec(`INSERT INTO item_option(item_id,label,label_en,sort) VALUES(?,?,?,?)`, iid, p[0], p[1], oi); err != nil {
							return err
						}
					}
				}
			}
		}
		for k, v := range map[string]string{
			"address": "Jl. Jelupang Utama No.41, Serpong Utara", "phone": "0858 8265 9429",
			"gofood_url": "", "banner": "", "banner_en": "",
		} {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO setting(key,value) VALUES(?,?)`, k, v); err != nil {
				return err
			}
		}
		return nil
	})
}
