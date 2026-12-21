"""Trace menu/halal-sumber.jpg -> web/static/halal.svg + halal-putih.svg (idempoten).
Butuh: opencv, numpy, potracer (pip install potracer; atau set env POTRACE_LIB ke folder instalnya)."""
import os, sys
if os.environ.get("POTRACE_LIB"): sys.path.insert(0, os.environ["POTRACE_LIB"])
import cv2, numpy as np, potrace

SRC, OUT = "menu/halal-sumber.jpg", "web/static"
g = cv2.imread(SRC, 0)
g = cv2.resize(g, None, fx=3, fy=3, interpolation=cv2.INTER_CUBIC)
g = cv2.GaussianBlur(g, (0, 0), 1.0)
bw = (g < 128).astype(np.uint8)  # glyph hitam pekat; kotak abu/putih >200
n, lab, st, _ = cv2.connectedComponentsWithStats(bw, connectivity=8)
for i in range(1, n):
    if st[i, cv2.CC_STAT_AREA] < 60: bw[lab == i] = 0  # bintik
ys, xs = np.where(bw)
x0, x1, y0, y1 = xs.min(), xs.max() + 1, ys.min(), ys.max() + 1
side = max(x1 - x0, y1 - y0); pad = round(side * 0.02); side += 2 * pad
cx, cy = (x0 + x1) // 2, (y0 + y1) // 2
sq = np.zeros((side, side), np.uint8)
oy, ox = pad + (side - 2 * pad - (y1 - y0)) // 2, pad + (side - 2 * pad - (x1 - x0)) // 2
sq[oy:oy + y1 - y0, ox:ox + x1 - x0] = bw[y0:y1, x0:x1]

k = 100 / side  # viewBox 100 -> koordinat ringkas
d = []
f = lambda p: f"{p.x * k:.1f} {p.y * k:.1f}"
for c in potrace.Bitmap(sq.astype(bool)).trace(turdsize=20, alphamax=1.2, opttolerance=0.5):
    s = c.start_point; d.append(f"M{f(s)}")
    for seg in c.segments:
        d.append(f"C{f(seg.c1)} {f(seg.c2)} {f(seg.end_point)}" if seg.is_corner is False
                 else f"L{f(seg.c)}L{f(seg.end_point)}")
    d.append("Z")
path = "".join(d).replace("M0.0 50.0L0.0 0.0L50.0 0.0L100.0 0.0L100.0 50.0L100.0 100.0L50.0 100.0L0.0 100.0L0.0 50.0Z", "", 1)  # buang persegi latar (sudut di luar lingkaran)
for name, col in (("halal.svg", "#111"), ("halal-putih.svg", "#fff")):
    svg = (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><title>Halal</title>'
           f'<path fill="{col}" fill-rule="evenodd" d="{path}"/></svg>\n')
    with open(f"{OUT}/{name}", "w", newline="\n", encoding="utf-8") as fh: fh.write(svg)
    print(name, len(svg), "B")
