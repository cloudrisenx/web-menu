"""Hero HP: potongan persegi dari foto potret 'FOTO KUAH DITUANG' -> web/static/hero-m-640.webp, hero-m-960.webp (idempoten)."""
from PIL import Image, ImageOps
im = ImageOps.exif_transpose(Image.open("menu/FOTO WEBSITE/FOTO KUAH DITUANG.jpeg")).convert("RGB")
sq = im.crop((0, 1040, 3120, 4160))  # sendok + dua mangkuk di atas, meja kosong di bawah untuk teks
for w, q in ((640, 80), (960, 78)):
    sq.resize((w, w), Image.LANCZOS).save(f"web/static/hero-m-{w}.webp", "WEBP", quality=q, method=6)
