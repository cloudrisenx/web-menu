package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

//go:embed seed
var seedFS embed.FS

// oldSeedHash: hash foto seed lama (flyer) per menu; v2 boleh menggantinya, unggahan admin tidak.
var oldSeedHash = map[string]string{
	"Sop Dada": "b46bf010a1ea355f", "Sop Sayap": "d24d096f5a1a0b90", "Sop Paha": "2a9dc3ee26a6274b",
	"Sop Daging": "2de0231f782fe235", "Sop Uritan": "7e293432d9efce53", "Sop Kulit": "251dca9df981c11d",
	"Sop Kepala": "c75501ced1a8a9ad", "Sop Brutu": "21dbee4b771ed268", "Sop Ceker": "04755db1843181a3",
	"Sop Campur": "1fc299fa473265df", "Nasi Putih": "057277e1d2458395", "Teh Manis": "91c1959875ae6fed",
	"Jeruk Peras": "36f39008588a89a1", "Kopi Susu": "1ee544edf9781773",
}

// seedImages memasang foto awal ke menu bernama sama. Tiap versi berjalan sekali (setting seed_images_vN):
// v1 hanya mengisi yang kosong; v2 (foto asli) juga mengganti foto seed lama. Foto unggahan admin tidak disentuh.
func (a *App) seedImages() error {
	if err := a.seedImagesRun("seed_images_v1", false); err != nil {
		return err
	}
	return a.seedImagesRun("seed_images_v2", true)
}

func (a *App) seedImagesRun(key string, replaceOld bool) error {
	set, err := a.st.Settings()
	if err != nil || set[key] == "done" {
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
	ok := map[string]string{}
	for name, base := range m {
		if err := a.copySeed(base); err != nil {
			log.Printf("seed foto %q dilewati: %v", name, err)
			continue
		}
		ok[name] = base
	}
	return a.st.Update(func(tx *sql.Tx) error {
		for name, base := range ok {
			q, args := `UPDATE item SET image_path=? WHERE name=? AND image_path=''`, []any{base, name}
			if old := oldSeedHash[name]; replaceOld && old != "" {
				q, args = `UPDATE item SET image_path=? WHERE name=? AND (image_path='' OR image_path=?)`, []any{base, name, old}
			}
			if _, err := tx.Exec(q, args...); err != nil {
				return err
			}
		}
		_, err := tx.Exec(`INSERT INTO setting(key,value) VALUES(?,'done') ON CONFLICT(key) DO UPDATE SET value='done'`, key)
		return err
	})
}

func (a *App) copySeed(base string) error {
	if err := os.MkdirAll(filepath.Join(a.dataDir, "img"), 0o755); err != nil {
		return err
	}
	for _, w := range []string{"400", "800"} {
		name := base + "-" + w + ".webp"
		dst := filepath.Join(a.dataDir, "img", name)
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		b, err := seedFS.ReadFile("seed/img/" + name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
