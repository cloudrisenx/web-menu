package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
)

//go:embed seed
var seedFS embed.FS

// seedImages memasang foto awal (dipotong dari flyer) ke menu bernama sama yang belum punya foto.
// Berjalan sekali (setting seed_images_v1): foto yang dihapus admin tidak muncul lagi.
func (a *App) seedImages() error {
	set, err := a.st.Settings()
	if err != nil || set["seed_images_v1"] == "done" {
		return err
	}
	raw, err := seedFS.ReadFile("seed/images.json")
	if err != nil {
		return err
	}
	var m map[string]string // nama menu -> nama dasar berkas
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	for _, base := range m {
		for _, w := range []string{"400", "800"} {
			name := base + "-" + w + ".webp"
			b, err := seedFS.ReadFile("seed/img/" + name)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(a.dataDir, "img", name), b, 0o644); err != nil {
				return err
			}
		}
	}
	return a.st.Update(func(tx *sql.Tx) error {
		for name, base := range m {
			if _, err := tx.Exec(`UPDATE item SET image_path=? WHERE name=? AND image_path=''`, base, name); err != nil {
				return err
			}
		}
		_, err := tx.Exec(`INSERT INTO setting(key,value) VALUES('seed_images_v1','done') ON CONFLICT(key) DO UPDATE SET value='done'`)
		return err
	})
}
