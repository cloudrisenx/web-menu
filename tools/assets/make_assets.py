"""Potong foto dan logo dari flyer (folder menu/, tidak di-commit) menjadi aset situs.

Jalankan dari akar proyek:  python tools/assets/make_assets.py
Keluaran (di-commit): seed/img/<hash>-400.webp dan -800.webp, seed/images.json,
                      tools/assets/src/logo.webp, web/static/hero.webp, web/static/drinks.webp
Catatan kualitas: sumbernya flyer 905x1280, foto menu hanya ±125 px lebar, jadi hasilnya di-upscale
(Lanczos + sedikit penajaman) dan akan tampak lembut. Ganti dengan foto asli lewat /admin bila ada.
"""
import hashlib, io, json, os
import cv2, numpy as np
from PIL import Image, ImageFilter

F1 = "menu/Pasted image 2026-12-21 211057.png"   # flyer menu (logo, mangkuk, minuman)
F2 = "menu/Pasted image 2026-12-21 211102.png"   # flyer foto (12 foto menu)
OUT_IMG, OUT_STATIC = "seed/img", "web/static"
f1, f2 = Image.open(F1).convert("RGB"), Image.open(F2).convert("RGB")

def up(im, w, h):
    """Upscale bertahap lalu tajamkan ringan; potong tengah ke rasio w:h."""
    r = max(w / im.width, h / im.height)
    im = im.resize((round(im.width * r), round(im.height * r)), Image.LANCZOS)
    l, t = (im.width - w) // 2, (im.height - h) // 2
    im = im.crop((l, t, l + w, t + h))
    return im.filter(ImageFilter.UnsharpMask(radius=1.6, percent=70, threshold=2))

def save_pair(im, name_for_hash):
    big = up(im, 800, 600)
    buf = io.BytesIO(); big.save(buf, "WEBP", quality=82, method=6); b800 = buf.getvalue()
    base = hashlib.sha256(b800).hexdigest()[:16]
    open(f"{OUT_IMG}/{base}-800.webp", "wb").write(b800)
    up(im, 400, 300).save(f"{OUT_IMG}/{base}-400.webp", "WEBP", quality=82, method=6)
    return base

# 12 foto di flyer 2: pusat piring (cx, cy); baris 603/823/1043, kolom 125/335/545/755
cols, rows = [125, 335, 545, 755], [603, 823, 1043]
names = [["Sop Dada", "Sop Sayap", "Sop Paha", "Sop Daging"],
         ["Sop Uritan", "Sop Kulit", "Sop Kepala", "Sop Brutu"],
         ["Sop Ceker", "Sop Campur", "Nasi Putih", None]]
images = {}
for r, cy in enumerate(rows):
    for c, cx in enumerate(cols):
        n = names[r][c]
        if not n: continue
        w, h = (124, 93) if n == "Sop Campur" else (108, 81)   # potong ke dalam piring agar bingkai flyer tidak ikut
        box = (cx - w // 2, cy - h // 2 + (3 if n != "Sop Campur" else 0), cx + w // 2, cy + h // 2 + (3 if n != "Sop Campur" else 0))
        images[n] = save_pair(f2.crop(box), n)

# tiga gelas minuman di flyer 1
for n, cx in [("Teh Manis", 613), ("Jeruk Peras", 726), ("Kopi Susu", 839)]:
    images[n] = save_pair(f1.crop((cx - 52, 1134, cx + 52, 1212)), n)
json.dump(images, open("seed/images.json", "w"), indent=1, ensure_ascii=False)

# hero (mangkuk) dan foto minuman, lebar 960 / 4:3
hero = f1.crop((548, 196, 905, 488))   # tanpa lengkung putih/hijau dekorasi flyer
hr = hero.resize((960, round(960 * hero.height / hero.width)), Image.LANCZOS).filter(ImageFilter.UnsharpMask(1.6, 70, 2))
hr.save(f"{OUT_STATIC}/hero.webp", "WEBP", quality=80, method=6)
dr = f1.crop((540, 1070, 905, 1270))
dr.resize((900, round(900 * dr.height / dr.width)), Image.LANCZOS).filter(ImageFilter.UnsharpMask(1.6, 70, 2)).save(f"{OUT_STATIC}/drinks.webp", "WEBP", quality=80, method=6)


# logo hexagon, latar transparan: kontur = convex hull garis hijau tua (heksagon + gagang sendok)
# + ayam/jempol/jengger lewat GrabCut dalam poligon terbatas; erosi, feather, dekontaminasi tepi
E_ = lambda s: cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (s, s))
im = cv2.imread(F1); x0, y0, x1, y1 = 322, 142, 512, 322; k = 4
big = cv2.resize(im[y0:y1, x0:x1], None, fx=k, fy=k, interpolation=cv2.INTER_LANCZOS4)
g = cv2.inRange(cv2.cvtColor(big, cv2.COLOR_BGR2HSV), (50, 60, 0), (95, 255, 130))
n, lab, st, _ = cv2.connectedComponentsWithStats(g)
keep = np.isin(lab, [i for i in range(1, n) if st[i, 4] > 400]).astype(np.uint8) * 255
cn, _ = cv2.findContours(keep, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)
H = np.zeros(g.shape, np.uint8); cv2.fillPoly(H, [cv2.convexHull(np.vstack(cn))], 255)
gen = np.zeros_like(H)   # area ayam/jempol/ujung sendok yang menonjol di luar hull
for p in [[(495, 105), (520, 50), (575, 40), (615, 70), (625, 115), (610, 150)],
          [(630, 170), (675, 175), (712, 215), (725, 265), (722, 310), (690, 335), (640, 330)],
          [(110, 105), (175, 105), (165, 150), (120, 150)]]:
    cv2.fillPoly(gen, [np.array(p, np.int32)], 255)
m = np.full(g.shape, cv2.GC_BGD, np.uint8)
m[cv2.dilate(H, E_(6)) > 0] = cv2.GC_PR_BGD; m[gen > 0] = cv2.GC_PR_BGD
m[H > 0] = cv2.GC_PR_FGD; m[cv2.erode(H, E_(25)) > 0] = cv2.GC_FGD
cv2.grabCut(big, m, None, np.zeros((1, 65)), np.zeros((1, 65)), 8, cv2.GC_INIT_WITH_MASK)
gc = ((m == 1) | (m == 3)).astype(np.uint8) * 255
ex = cv2.morphologyEx(cv2.bitwise_and(gc, gen), cv2.MORPH_OPEN, E_(7))
fg = cv2.morphologyEx(cv2.bitwise_or(cv2.dilate(H, E_(5)), ex), cv2.MORPH_CLOSE, E_(15))
cn, _ = cv2.findContours(fg, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_NONE)
fg = np.zeros_like(fg); cv2.drawContours(fg, [max(cn, key=cv2.contourArea)], -1, 255, -1)
fg = cv2.erode(fg, E_(5)); a = cv2.GaussianBlur(fg, (0, 0), 2.0)
inner = cv2.erode(fg, E_(13))   # piksel tepi memakai RGB inti terdekat (tanpa fringe latar)
_, nl = cv2.distanceTransformWithLabels(255 - inner, cv2.DIST_L2, 5, labelType=cv2.DIST_LABEL_PIXEL)
ys, xs = np.where(inner > 0); tab = np.zeros((nl.max() + 1, 3), np.uint8); tab[nl[ys, xs]] = big[ys, xs]
rgb = np.where((inner > 0)[..., None], big, tab[nl])
rgba = np.dstack([rgb, a]); ys, xs = np.where(a > 8); rgba = rgba[ys.min():ys.max() + 1, xs.min():xs.max() + 1]
logo = Image.fromarray(cv2.cvtColor(rgba, cv2.COLOR_BGRA2RGBA)); logo.thumbnail((450, 450), Image.LANCZOS)
logo.save(f"tools/assets/src/logo.webp", "WEBP", quality=90, method=6)
print("foto menu:", len(images), "| logo", logo.size)

# halal: berasal dari menu/halal-sumber.jpg lewat tools/assets/make_halal.py


def make_variants():
    """logo-96.webp dan hero-640.webp dari logo.webp/hero.webp (idempoten)."""
    lg = Image.open(f"tools/assets/src/logo.webp").convert("RGBA")
    # premultiplied-alpha agar tepi transparan tidak berfringe saat diperkecil
    a = np.asarray(lg).astype(np.float32); a[..., :3] *= a[..., 3:] / 255
    w, h = 96, round(lg.height * 96 / lg.width)
    ch = [Image.fromarray(a[..., i]).resize((w, h), Image.LANCZOS) for i in range(4)]
    s = np.dstack([np.asarray(c) for c in ch]); al = s[..., 3:]
    s[..., :3] = np.where(al > 0, s[..., :3] * 255 / np.maximum(al, 1), 0)
    Image.fromarray(np.clip(s, 0, 255).astype(np.uint8), "RGBA").save(f"{OUT_STATIC}/logo-96.webp", "WEBP", quality=86, method=6)
    hr = Image.open(f"{OUT_STATIC}/hero.webp").convert("RGB")
    hr.resize((640, round(hr.height * 640 / hr.width)), Image.LANCZOS).save(f"{OUT_STATIC}/hero-640.webp", "WEBP", quality=80, method=6)
