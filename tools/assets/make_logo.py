"""Logo transparan bersih dari JPEG resmi -> logo.webp (master), logo-96/192.webp. Idempoten."""
import numpy as np, cv2
from PIL import Image
from scipy import ndimage as ndi

SRC = r"g:\Project\Menu Makanan SAY\menu\FOTO WEBSITE\WhatsApp Image 2026-12-22 at 10.45.09 AM.jpeg"
OUT = "tools/assets/src/logo.webp"
STATIC = "web/static/logo-%d.webp"

im = np.array(Image.open(SRC).convert("RGB"))
# bagian paling bawah-kanan memuat watermark kecil: batasi crop ke kotak logo + margin
x0, y0, x1, y1 = 262, 56, 790, 552
im = im[y0:y1, x0:x1]
f = im.astype(np.float32)

# latar lokal: median besar dari piksel tepi, interpolasi halus (latar krem rata)
border = np.zeros(im.shape[:2], bool); border[:12] = border[-12:] = True; border[:, :12] = border[:, -12:] = True
bg = np.zeros_like(f)
for c in range(3):
    ch = f[..., c].copy(); ch[~border] = np.nan
    m = np.nanmedian(ch)
    bg[..., c] = m
dist = np.sqrt(((f - bg) ** 2).sum(2))
fg = dist > 38
fg = ndi.binary_closing(fg, iterations=2)
lab, n = ndi.label(fg)
fg = lab == (1 + np.argmax(ndi.sum(fg, lab, range(1, n + 1))))
fg = ndi.binary_fill_holes(fg)
fg = ndi.binary_opening(fg, iterations=1)

# erosi 1 px + feather
m = ndi.binary_erosion(fg, iterations=1).astype(np.float32)
alpha = np.clip(cv2.GaussianBlur(m, (0, 0), 0.8), 0, 1)

# dekontaminasi: RGB piksel tepi = RGB inti terdekat (inti = erosi 3 px)
core = ndi.binary_erosion(fg, iterations=3)
idx = ndi.distance_transform_edt(~core, return_distances=False, return_indices=True)
rgb = im[idx[0], idx[1]]
rgb = np.where(core[..., None], im, rgb)

rgba = np.dstack([rgb, (alpha * 255).round().astype(np.uint8)])
ys, xs = np.where(alpha > 0.01)
pad = 4
rgba = rgba[max(ys.min() - pad, 0):ys.max() + pad + 1, max(xs.min() - pad, 0):xs.max() + pad + 1]
Image.fromarray(rgba, "RGBA").save(OUT, "WEBP", lossless=True, method=6)

def premul_resize(a, w):
    h = round(a.shape[0] * w / a.shape[1])
    p = a.astype(np.float32) / 255
    p[..., :3] *= p[..., 3:]
    r = np.dstack([cv2.resize(p[..., i], (w, h), interpolation=cv2.INTER_LANCZOS4) for i in range(4)])
    r = np.clip(r, 0, 1)
    al = r[..., 3:]
    r[..., :3] = np.where(al > 1e-4, r[..., :3] / np.maximum(al, 1e-4), 0)
    return Image.fromarray((np.clip(r, 0, 1) * 255).round().astype(np.uint8), "RGBA")

for w in (96, 192):
    premul_resize(rgba, w).save(STATIC % w, "WEBP", quality=88, method=6)
