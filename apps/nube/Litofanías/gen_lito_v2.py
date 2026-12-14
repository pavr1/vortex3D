#!/usr/bin/env python3
"""Vortex 3D - generador de litofanías v2 (detalle alto, transiciones suaves).
Uso: python3 gen_lito_v2.py foto.png salida.stl --w 150 --h 100 [--crop x,y,w,h] [--pitch 0.15]
Cambios vs v1: suavizado en mm (bilateral + gaussiana), curva de tonos que comprime extremos,
grosor 0.74-4.0 mm con mapa mixto lineal/transmisión, malla fina (pitch 0.15) con fondo
de pocos triángulos, alturas suavizadas para que no se marquen escalones entre capas.
"""
import argparse, struct, numpy as np, cv2

ap = argparse.ArgumentParser()
ap.add_argument('img'); ap.add_argument('out')
ap.add_argument('--w', type=float, default=150); ap.add_argument('--h', type=float, default=100)
ap.add_argument('--crop', default='', help='x,y,w,h en px de la imagen (prueba 5x5)')
ap.add_argument('--border', type=float, default=4.0)
ap.add_argument('--border_t', type=float, default=3.8)
ap.add_argument('--bg_t', type=float, default=0.4)
ap.add_argument('--tmin', type=float, default=0.74)
ap.add_argument('--tmax', type=float, default=4.0)
ap.add_argument('--pitch', type=float, default=0.15)
ap.add_argument('--smooth_mm', type=float, default=0.10, help='desenfoque leve de la imagen (mm)')
ap.add_argument('--zsmooth_mm', type=float, default=0.12, help='suavizado de alturas (mm)')
ap.add_argument('--tone_k', type=float, default=0.8, help='compresión de extremos (0 = lineal)')
ap.add_argument('--mix', type=float, default=0.0, help='0 = grosor lineal, 1 = transmisión pura')
ap.add_argument('--mu', type=float, default=1.6, help='atenuación del PLA blanco por mm')
a = ap.parse_args()

g = cv2.imread(a.img, cv2.IMREAD_GRAYSCALE)
if g is None: raise SystemExit('no se pudo leer la imagen')
if a.crop:
    x, y, w, h = map(int, a.crop.split(','))
    g = g[y:y+h, x:x+w]
H0, W0 = g.shape
iw, ih = a.w - 2*a.border, a.h - 2*a.border
nx = int(round(a.w / a.pitch)) + 1; ny = int(round(a.h / a.pitch)) + 1
b = int(round(a.border / a.pitch))
tx, ty = nx - 2*b, ny - 2*b                       # celdas del área de imagen
sc = max(tx / W0, ty / H0)                         # cubrir y recortar al centro
rw, rh = max(tx, int(np.ceil(W0*sc))), max(ty, int(np.ceil(H0*sc)))
interp = cv2.INTER_AREA if sc < 1 else cv2.INTER_LANCZOS4
g = cv2.resize(g, (rw, rh), interpolation=interp).astype(np.float32)
x0, y0 = (rw - tx)//2, (rh - ty)//2
g = g[y0:y0+ty, x0:x0+tx]
bgmask = g >= 253                                  # fondo blanco puro

# 1) suavizado en milímetros: quita ruido/grano sin borrar rasgos
px = 1.0 / a.pitch
v = cv2.bilateralFilter(g, 0, 18, max(1.0, 0.6*px))
if a.smooth_mm > 0:
    v = cv2.GaussianBlur(v, (0, 0), a.smooth_mm*px)
v = v / 255.0
subj = v[~bgmask] if (~bgmask).sum() > 100 else v.ravel()
lo, hi = np.percentile(subj, [0.5, 99.5])            # usar todo el rango de grosor
v = np.clip((v - lo) / max(hi - lo, 1e-3), 0, 1)

# 2) curva de tonos: medios casi lineales, extremos comprimidos (sin blancos/negros duros)
if a.tone_k > 0:
    k = a.tone_k
    v = 0.5 + 0.5*np.tanh(k*(v - 0.5)) / np.tanh(0.5*k)

# 3) brillo -> grosor (mezcla lineal / transmisión física exp(-mu*t))
t_lin = a.tmin + (1 - v)*(a.tmax - a.tmin)
Tmax, Tmin = np.exp(-a.mu*a.tmin), np.exp(-a.mu*a.tmax)
def tl(x): return -np.log(Tmin + (0.03 + 0.97*x)*(Tmax - Tmin)) / a.mu   # 3% de piso evita la cola infinita
t_log = a.tmin + (tl(v) - tl(1.0)) / (tl(0.0) - tl(1.0)) * (a.tmax - a.tmin)
t = (1 - a.mix)*t_lin + a.mix*t_log
if a.zsmooth_mm > 0:
    t = cv2.GaussianBlur(t.astype(np.float32), (0, 0), a.zsmooth_mm*px)
t = np.clip(t, a.tmin, a.tmax)
t[bgmask] = a.bg_t
t = t.astype(np.float32)

Z = np.full((ny, nx), a.border_t, np.float32)
Z[b:b+ty, b:b+tx] = t[::-1]
np.save(a.out + '.Z.npy', Z)

# malla: superficie fina arriba, fondo plano con abanico (pocos triángulos), paredes laterales
xs = np.linspace(0, a.w, nx); ys = np.linspace(0, a.h, ny)
X, Y = np.meshgrid(xs, ys)
top = np.stack([X, Y, Z], -1).reshape(-1, 3)
idx = np.arange(nx*ny).reshape(ny, nx)
ring = np.concatenate([idx[0, :-1], idx[:-1, -1], idx[-1, ::-1][:-1], idx[::-1, 0][:-1]])
nb = len(ring)
botv = top[ring].copy(); botv[:, 2] = 0
center = np.array([[a.w/2, a.h/2, 0.0]])
V = np.vstack([top, botv, center]).astype(np.float64)
off = nx*ny; ci = off + nb
A, B, C, D = idx[:-1, :-1], idx[:-1, 1:], idx[1:, 1:], idx[1:, :-1]
Ft = np.concatenate([np.stack([A, B, C], -1).reshape(-1, 3), np.stack([A, C, D], -1).reshape(-1, 3)])
bi = np.arange(nb) + off; bi2 = np.roll(bi, -1)
Fb = np.stack([np.full(nb, ci), bi2, bi], -1)      # fondo mirando hacia abajo
r2 = np.roll(ring, -1)
Fs = np.concatenate([np.stack([ring, bi2, r2], -1), np.stack([ring, bi, bi2], -1)])
F = np.concatenate([Ft, Fb, Fs]).astype(np.int64)
tri = V[F]
n = np.cross(tri[:, 1]-tri[:, 0], tri[:, 2]-tri[:, 0])
n /= np.maximum(np.linalg.norm(n, axis=1, keepdims=True), 1e-12)
rec = np.zeros(len(F), dtype=[('n', '<f4', 3), ('v', '<f4', (3, 3)), ('a', '<u2')])
rec['n'] = n; rec['v'] = tri
with open(a.out, 'wb') as f:
    f.write(b'Vortex3D litofania v2'.ljust(80, b'\0') + struct.pack('<I', len(F)) + rec.tobytes())
print(f'{a.out}: {len(F)} triangulos, malla {nx}x{ny}, Z {t.min():.2f}-{t.max():.2f} mm')
