"""Foto asli (menu/FOTO WEBSITE/, tidak di-commit) -> aset situs WebP. Idempoten.

Jalankan dari akar proyek:  python tools/assets/make_photos.py
Keluaran: seed/img/<hash>-400|800.webp + seed/images.json (hash = sha256 800.webp), web/static/hero(-640),
drinks, lokasi(-400), restoran(-400), logo-96. Logo sumber: tools/assets/src/logo.webp (tidak diubah).
"""
import glob, hashlib, io, json, os
import numpy as np
from PIL import Image, ImageEnhance, ImageFilter, ImageOps
from scipy import ndimage

SRC, OUT_IMG, OUT_STATIC = "menu/FOTO WEBSITE/", "seed/img", "web/static"

def load(n): return ImageOps.exif_transpose(Image.open(SRC + n)).convert("RGB")

def grade(im):
    """Koreksi ringan yang sama untuk semua: sedikit terang, hangat, jenuh."""
    im = ImageEnhance.Brightness(im).enhance(1.04)
    im = ImageEnhance.Color(im).enhance(1.06)
    r, g, b = im.split()
    return Image.merge("RGB", (r.point(lambda v: min(255, v * 1.015)), g, b.point(lambda v: v * 0.985)))

def fit(im, box, w, h):
    im = im.crop(tuple(round(v) for v in box)).resize((w, h), Image.LANCZOS)
    return grade(im).filter(ImageFilter.UnsharpMask(radius=1.0, percent=60, threshold=2))

def webp(im, path=None, q=82, limit=None):
    while True:
        buf = io.BytesIO(); im.save(buf, "WEBP", quality=q, method=6); d = buf.getvalue()
        if not limit or len(d) <= limit or q <= 50: break
        q -= 4
    if path: open(path, "wb").write(d)
    return d

def plate_box(im):
    """Kotak piring: komponen terbesar piksel terang dan tak jenuh (piring putih di talenan kayu)."""
    a = np.asarray(im.resize((im.width // 4, im.height // 4))).astype(int)
    m = (a.min(2) > 120) & ((a.max(2) - a.min(2)) < 60)
    m = ndimage.binary_fill_holes(ndimage.binary_closing(m, iterations=6))
    m = ndimage.binary_opening(m, iterations=6)
    lab, n = ndimage.label(m)
    sl = ndimage.find_objects(lab)[int(np.argmax(ndimage.sum(m, lab, range(1, n + 1))))]
    return [sl[1].start * 4, sl[0].start * 4, sl[1].stop * 4, sl[0].stop * 4]

def dish_box(im):
    x0, y0, x1, y1 = plate_box(im); cx, cy = (x0 + x1) / 2, (y0 + y1) / 2
    w = min(im.width, (x1 - x0) / 0.74); h = w * 3 / 4
    if h > im.height: h = im.height; w = h * 4 / 3
    l = min(max(cx - w / 2, 0), im.width - w); t = min(max(cy - h / 2, 0), im.height - h)
    return (l, t, l + w, t + h)

# nama item -> berkas; None = deteksi piring otomatis, selain itu kotak manual (l, t, r, b) di piksel asli
DISHES = {"Sop Dada": "SOP DADA", "Sop Sayap": "SOP SAYAP", "Sop Paha": "SOP PAHA", "Sop Daging": "SOP DAGING",
          "Sop Uritan": "SOP URITAN", "Sop Kulit": "SOP KULIT", "Sop Kepala": "SOP KEPALA", "Sop Brutu": "SOP BRUTU",
          "Sop Ceker": "SOP CEKER", "Sop Campur": "SOP CAMPUR", "Nasi Putih": "NASI PUTIH"}
# minuman: kotak 4:3 3200x2400 mengelilingi gelas (pusat x), kayu di bawah
DRINKS = {"Teh Manis": ("es teh", 2040), "Jeruk Peras": ("es jeruk", 1714), "Kopi Susu": ("es kopi", 1950)}
AQUA_BOX = (0, 224, 960, 944)
HERO_BOX = (0, 1000, 3120, 3080)         # FOTO KUAH DITUANG: sendok sayur + dua mangkuk, 3:2
DRINKS_BOX = (0, 400, 4160, 2740)        # FOTO KUMPULAN MINUMAN, 16:9

def main():
    images = {}
    def pair(im, box, name):
        b800 = webp(fit(im, box, 800, 600), q=82)
        h = hashlib.sha256(b800).hexdigest()[:16]
        open(f"{OUT_IMG}/{h}-800.webp", "wb").write(b800)
        webp(fit(im, box, 400, 300), f"{OUT_IMG}/{h}-400.webp", q=80)
        images[name] = h
    keep = set()
    for n, f in DISHES.items():
        im = load(f + ".jpeg"); pair(im, dish_box(im), n)
    for n, (f, cx) in DRINKS.items():
        im = load(f + ".jpeg"); pair(im, (cx - 1600, 650, cx + 1600, 3050), n)
    pair(load("AQUA.jpeg"), AQUA_BOX, "Air Mineral")
    for f in glob.glob(f"{OUT_IMG}/*.webp"):   # buang berkas lama yang tak direferensikan
        if os.path.basename(f).split("-")[0] not in images.values(): os.remove(f)
    json.dump(images, open("seed/images.json", "w", encoding="utf8", newline="\n"), indent=1, ensure_ascii=False)

    k = load("FOTO KUAH DITUANG.jpeg")
    webp(fit(k, HERO_BOX, 1600, 1067), f"{OUT_STATIC}/hero.webp", 80, 150000)
    webp(fit(k, HERO_BOX, 640, 427), f"{OUT_STATIC}/hero-640.webp", 76, 45000)
    webp(fit(load("FOTO KUMPULAN MINUMAN.jpeg"), DRINKS_BOX, 1200, 675), f"{OUT_STATIC}/drinks.webp", 78, 90000)
    for n, f in [("lokasi", "FOTO LOKASI"), ("restoran", "FOTO RESTORAN")]:
        im = load(f + ".jpeg"); full = (0, 0, im.width, im.height)
        webp(fit(im, full, 800, 600), f"{OUT_STATIC}/{n}.webp", 76, 60000)
        webp(fit(im, full, 400, 300), f"{OUT_STATIC}/{n}-400.webp", 74)
    print("foto menu:", len(images))

if __name__ == "__main__":
    main()
