#!/usr/bin/env python3
"""Vortex 3D - 9cmDepth v2 kit generator (lithophane boxes).

Run ONCE on a clean copy of "Kit Litofanias" (the original *_caja.stl / *_tapa.stl are replaced).
It does not edit the old gen_9cmDepth.py. Changes with respect to v1:

 - No screws or nuts anywhere. The universal screw-on base is replaced by a square holder
   "base-porcelana-55x55" (55 x 55 mm, 2 mm walls, 51 x 51 mm pocket) glued with silicone.
 - Lid retention (CRITICAL): vertical crush ribs on the outside of every lid plug
   (RIB_H = 0.4 mm over a 0.25 mm gap = 0.15 mm interference), with a lead-in ramp.
   Same ribs on the lamp top cap and the lamp base ring.
 - 10x15 lamp (4 faces): body side S = 116 mm (thinner walls: 1.6 front skin + 4 slot + 2.0 rear skin).
 - Optional features, OFF by default: box vent slots (VENT_ENABLE) and plug bead + groove (BEAD_ENABLE).
 - Also writes the small test pieces to "TEST - lid retention" (see make_test_pieces()).

Boxes keep 9 cm of interior depth (R_NEW) for every format, whatever the porcelain socket is.
"""
import glob, json, os, sys
import numpy as np, trimesh
from shapely.geometry import Polygon, LinearRing, box as sbox
from shapely.geometry.polygon import orient
import shapely

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.join(HERE, '02 - ARCHIVOS DEL KIT')
TEST_DIR = os.path.join(HERE, 'TEST - lid retention')
SUF = '-9cmDepth'

# ---------------------------------------------------------------- box / lid geometry (mm)
SHELF = 9.6            # end of the frame (slot + window); the box starts here
R_NEW = 93.2           # box rim height: 90 mm interior between the two panels
GAP = 0.25             # plug-to-pocket clearance per side (same as the original kit)
PLUG_H, PLUG_W = 6.0, 2.0
WALL = 2.4             # box wall thickness

# ---------------------------------------------------------------- lid retention ribs (CRITICAL)
RIB_H = 0.4            # rib height over the plug face. Interference = RIB_H - GAP = 0.15 mm
RIB_BASE_W = 1.4       # width at the plug face
RIB_TIP_W = 1.0        # width at the rib tip
RIB_RAMP = 1.5         # lead-in ramp length at the free end of the plug (rib height goes 0 -> RIB_H)
RIB_EMBED = 0.5        # how far the rib base sinks into the plug wall (plug wall is 2 mm)
RIB_PITCH = 50.0       # max spacing along a straight stretch
RIB_MIN_PER_RUN = 2    # at least this many ribs on each straight stretch (>= RIB_MIN_RUN_LEN long)
RIB_MIN_RUN_LEN = 16.0
RIB_CORNER_MARGIN = 6.0      # no rib closer than ~6 mm to a corner / sharp curve
RIB_NOTCH_MARGIN = 4.0       # no rib closer than 4 mm to the cable notch
RIB_STRAIGHT_TOL_DEG = 20.0  # max heading change inside the +-6 mm window (curved sides still qualify down to R ~ 35)

# ---------------------------------------------------------------- optional features (OFF)
VENT_ENABLE = False    # labyrinth vent slots in the box wall just under the lid flange
VENT_LEN, VENT_Z0, VENT_Z1 = 12.0, 2.0, 5.0   # slot length; z measured down from the rim
BEAD_ENABLE = False    # 0.3 mm bead on the plug + matching groove in the box wall (marginal, see README)
BEAD_H = 0.3
BEAD_DIST = 1.0        # distance from the flange face to the first bead step
BEAD_STEP_H = 0.4      # three steps (0.3 / 0.2 / 0.1), flat side towards the flange
BEAD_GROOVE = 0.15     # groove depth beyond the pocket face

# ---------------------------------------------------------------- porcelain holder 55x55
HOLDER_OUT = 55.0
HOLDER_POCKET = 51.0   # 50 mm porcelain + 0.5 mm per side (rule 7); the 39 mm one just sits loose
HOLDER_WALL_T = (HOLDER_OUT - HOLDER_POCKET) / 2.0   # 2.0
HOLDER_FLOOR = 3.0     # standalone base floor (2-3 mm)
HOLDER_WALL_H = 8.0    # wall height above the floor
NOTCH_W, NOTCH_H = 8.0, 6.0   # cable notch, open from the floor
TEX_DEPTH, TEX_W, TEX_PITCH = 0.5, 1.2, 3.0     # floor grid grooves (silicone key)
TEX_MARGIN = 1.5       # keep the groove grid this far from the pocket walls
BOT_TEX = True         # bottom face grooves (one direction) so the silicone bonds to the box too
BOT_TEX_W, BOT_TEX_PITCH = 1.5, 4.0

# ---------------------------------------------------------------- 10x15 lamp (4 faces)
LAMP_CAV = 100.8       # inner cavity (same as v1)
LAMP_SKIN_F, LAMP_SLOT, LAMP_SKIN_R = 1.6, 4.0, 2.0
LAMP_WALL = LAMP_SKIN_F + LAMP_SLOT + LAMP_SKIN_R     # 7.6
LAMP_S = LAMP_CAV + 2 * LAMP_WALL                     # 116.0
LAMP_H = 166.0

BUILD_LOG = []


# ================================================================= helpers
def bx(x0, x1, y0, y1, z0, z1):
    return trimesh.creation.box(bounds=[[x0, y0, z0], [x1, y1, z1]])

def union(ms):
    return trimesh.boolean.union(ms, engine='manifold')

def diff(a, bs):
    return trimesh.boolean.difference([a] + list(bs), engine='manifold')

def inter(a, b):
    return trimesh.boolean.intersection([a, b], engine='manifold')

def extrude(poly, z0, h):
    m = trimesh.creation.extrude_polygon(poly, h)
    m.apply_translation([0, 0, z0])
    return m

def cyl(cx, cy, d, z0, h):
    c = trimesh.creation.cylinder(radius=d/2, height=h, sections=48)
    c.apply_translation([cx, cy, z0 + h/2])
    return c

def wall_polygon(m, z):
    sec = m.section(plane_origin=[0, 0, z], plane_normal=[0, 0, 1])
    p2, _ = sec.to_2D(to_2D=np.eye(4))
    return max(p2.polygons_full, key=lambda p: p.area)

def rotz(a, cx=0.0, cy=0.0):
    return trimesh.transformations.rotation_matrix(a, [0, 0, 1], [cx, cy, 0])


# ================================================================= crush ribs
def make_rib(h, z0, z1):
    """One rib in local coordinates: u along the wall (x), v outward from the plug face (y).
    Trapezoid section (RIB_BASE_W at the face, RIB_TIP_W at the tip), full height z0..z1,
    lead-in ramp at the free end z1 (height 0 at z1, full height RIB_H at z1 - RIB_RAMP)."""
    bw, tw, e = RIB_BASE_W, RIB_TIP_W, RIB_EMBED
    sec = Polygon([(-bw/2, -e), (bw/2, -e), (bw/2, 0), (tw/2, h), (-tw/2, h), (-bw/2, 0)])
    r1 = extrude(sec, z0, z1 - z0)
    vmax = h + 0.6
    zz = z1 - RIB_RAMP * vmax / h
    prof = Polygon([(-e - 0.1, z0 - 0.1), (vmax, z0 - 0.1), (vmax, zz), (0, z1), (-e - 0.1, z1)])   # (v, z)
    k = trimesh.creation.extrude_polygon(prof, 3.0)       # x=v, y=z, z=u
    k.apply_translation([0, 0, -1.5])
    M = np.eye(4); M[:3, :3] = [[0, 0, 1], [1, 0, 0], [0, 1, 0]]   # (x,y,z) -> (z,x,y), proper rotation
    k.apply_transform(M)
    return inter(r1, k)

def ring_layout(poly, exclude=None, pitch=RIB_PITCH, step=0.5):
    """Rib positions on the outer boundary of `poly`: only on straight (or gently curved) stretches.
    Returns a list of runs; each run is a list of (x, y, nx, ny), n = outward normal.
    Also returns the closed-ring flag per run."""
    poly = orient(poly, 1.0)
    ring = LinearRing(poly.exterior.coords)
    n = int(round(ring.length / step)); st = ring.length / n
    pts = np.array([ring.interpolate(i * st).coords[0] for i in range(n)])
    k = max(1, int(round(1.5 / st)))
    d = np.roll(pts, -k, 0) - np.roll(pts, k, 0)
    head = np.arctan2(d[:, 1], d[:, 0])
    w = int(round(RIB_CORNER_MARGIN / st))
    tol = np.radians(RIB_STRAIGHT_TOL_DEG)
    ok = np.ones(n, bool)
    for off in range(-w, w + 1, 2):
        dh = np.abs((np.roll(head, -off) - head + np.pi) % (2 * np.pi) - np.pi)
        ok &= dh < tol
    if exclude is not None:
        ok &= ~shapely.contains_xy(exclude, pts[:, 0], pts[:, 1])
    runs, closed = [], []
    def mk(idx):
        return [(pts[i, 0], pts[i, 1], np.sin(head[i]), -np.cos(head[i])) for i in idx]
    if ok.all():
        m = n
        nr = max(int(np.ceil(m * st / pitch)), 3)
        idx = [int(round(j * m / nr)) % n for j in range(nr)]
        return [mk(idx)], [True]
    start = int(np.argmin(ok))
    order = [(start + i) % n for i in range(n)]
    cur = []
    groups = []
    for i in order:
        if ok[i]:
            cur.append(i)
        elif cur:
            groups.append(cur); cur = []
    if cur:
        groups.append(cur)
    for g in groups:
        L = len(g) * st
        if L < 6.0:
            continue
        nr = max(int(np.ceil(L / pitch)), RIB_MIN_PER_RUN if L >= RIB_MIN_RUN_LEN else 1)
        idx = [g[min(len(g) - 1, int((j + 0.5) * len(g) / nr))] for j in range(nr)]
        runs.append(mk(idx)); closed.append(False)
    return runs, closed

def rib_instances(base, runs, h):
    out = []
    for run in runs:
        for (x, y, nx, ny) in run:
            r = base.copy()
            T = trimesh.transformations.translation_matrix([x, y, 0]) @ rotz(np.arctan2(ny, nx) - np.pi / 2)
            r.apply_transform(T)
            out.append(r)
    return out

def add_ribs(plug, plug_outer, z0, z1, exclude=None, h=None):
    """Union of `plug` with crush ribs on the outer face of `plug_outer`. Returns (solid, n_ribs)."""
    h = RIB_H if h is None else h
    if h <= 0:
        return plug, 0
    runs, _ = ring_layout(plug_outer, exclude)
    base = make_rib(h, z0, z1)
    ribs = rib_instances(base, runs, h)
    return (union([plug] + ribs) if ribs else plug), len(ribs)

def vent_cutters(plug_outer, exclude, rim_z):
    """Labyrinth vent slots through the box wall, midway between adjacent ribs."""
    runs, _ = ring_layout(plug_outer, exclude)
    cs = []
    for run in runs:
        for a, b in zip(run[:-1], run[1:]):
            x, y = (a[0] + b[0]) / 2, (a[1] + b[1]) / 2
            nx, ny = a[2], a[3]
            c = bx(-VENT_LEN / 2, VENT_LEN / 2, GAP - 0.5, GAP + WALL + 0.5, rim_z - VENT_Z1, rim_z - VENT_Z0)
            c.apply_transform(trimesh.transformations.translation_matrix([x, y, 0]) @ rotz(np.arctan2(ny, nx) - np.pi / 2))
            cs.append(c)
    return cs

def bead_solid(plug_outer, notch, z_flange):
    """Stepped bead around the plug (flat side towards the flange, ramp towards the tip)."""
    inner = plug_outer.buffer(-1.0, join_style=2)
    parts = []
    for i, off in enumerate((BEAD_H, BEAD_H * 2 / 3, BEAD_H / 3)):
        ring = plug_outer.buffer(off, join_style=2).difference(inner)
        if notch is not None:
            ring = ring.difference(notch)
        parts.append(extrude(ring, z_flange + BEAD_DIST + i * BEAD_STEP_H, BEAD_STEP_H))
    return union(parts)

def groove_cutter(pocket, rim_z):
    ring = pocket.buffer(BEAD_GROOVE, join_style=2).difference(pocket.buffer(-0.01, join_style=2))
    z_hi = rim_z - BEAD_DIST + 0.2
    z_lo = rim_z - BEAD_DIST - 3 * BEAD_STEP_H - 0.2
    return extrude(ring, z_lo, z_hi - z_lo)


# ================================================================= box + lid (kit formats)
def build_lid_plug(pocket, xc, miny, shelf, ribs_h=None, bead=None):
    """Plug ring (with ribs) for a pocket polygon. Returns (plug_solid, n_ribs)."""
    plug_outer = pocket.buffer(-GAP, join_style=2)
    plug_inner = pocket.buffer(-GAP - PLUG_W, join_style=2)
    notch = sbox(xc - 5, miny - 1, xc + 5, miny + 12)
    rim_poly = plug_outer.difference(plug_inner).difference(notch)
    z0, h = shelf - 0.05, PLUG_H + 0.05
    plug = extrude(rim_poly, z0, h)
    excl = sbox(xc - 5 - RIB_NOTCH_MARGIN, miny - 1, xc + 5 + RIB_NOTCH_MARGIN, miny + 12)
    plug, n = add_ribs(plug, plug_outer, z0, z0 + h, excl, ribs_h)
    if bead:
        plug = union([plug, bead_solid(plug_outer, notch, shelf)])
    return plug, n

def process_box(path):
    m = trimesh.load(path)
    rim_old = m.vertices[:, 2].max()
    wall = wall_polygon(m, rim_old - 1.0)
    pocket = Polygon(wall.interiors[0])
    minx, miny, maxx, maxy = wall.bounds
    low = np.array([p for p in wall.exterior.coords if p[1] < miny + 0.5])
    xc = float(low[:, 0].mean())
    v = m.vertices.copy()
    v[v[:, 2] > SHELF + 0.1, 2] = R_NEW
    box_m = trimesh.Trimesh(v, m.faces.copy(), process=True)
    cuts = [bx(xc - 5, xc + 5, miny - 1, miny + 5, R_NEW - PLUG_H, R_NEW + 1)]    # cable notch
    if VENT_ENABLE:
        excl = sbox(xc - 5 - RIB_NOTCH_MARGIN, miny - 1, xc + 5 + RIB_NOTCH_MARGIN, miny + 12)
        cuts += vent_cutters(pocket.buffer(-GAP, join_style=2), excl, R_NEW)
    if BEAD_ENABLE:
        cuts.append(groove_cutter(pocket, R_NEW))
    box_m = diff(box_m, cuts)
    seg = inter(m, bx(minx - 80, maxx + 80, miny - 80, maxy + 80, -1, SHELF))
    plug, n = build_lid_plug(pocket, xc, miny, SHELF, bead=BEAD_ENABLE)
    lid = union([seg, plug])
    return box_m, lid, n


# ================================================================= porcelain holder 55x55
def holder_texture(cx, cy, z_top):
    """Grid grooves in the pocket floor (open to the top, print without supports)."""
    half = HOLDER_POCKET / 2 - TEX_MARGIN
    n = int(half // TEX_PITCH)
    cs = []
    for i in range(-n, n + 1):
        o = i * TEX_PITCH
        cs.append(bx(cx + o - TEX_W/2, cx + o + TEX_W/2, cy - half, cy + half, z_top - TEX_DEPTH, z_top + 0.01))
        cs.append(bx(cx - half, cx + half, cy + o - TEX_W/2, cy + o + TEX_W/2, z_top - TEX_DEPTH, z_top + 0.01))
    return cs

def holder_walls(cx, cy, z0, z1):
    outer = sbox(cx - HOLDER_OUT/2, cy - HOLDER_OUT/2, cx + HOLDER_OUT/2, cy + HOLDER_OUT/2)
    inner = sbox(cx - HOLDER_POCKET/2, cy - HOLDER_POCKET/2, cx + HOLDER_POCKET/2, cy + HOLDER_POCKET/2)
    return extrude(outer.difference(inner), z0, z1 - z0)

def holder_notches(cx, cy, z_floor):
    """Cable notch in the -y wall and a second one in the +y wall (alternative exit); open from the floor."""
    cs = []
    for s in (-1, 1):
        y0 = cy + s * (HOLDER_POCKET / 2 - 0.5)
        y1 = cy + s * (HOLDER_OUT / 2 + 0.5)
        cs.append(bx(cx - NOTCH_W/2, cx + NOTCH_W/2, min(y0, y1), max(y0, y1), z_floor, z_floor + NOTCH_H))
    return cs

def base_porcelain_55():
    cx = cy = HOLDER_OUT / 2
    plate = bx(0, HOLDER_OUT, 0, HOLDER_OUT, 0, HOLDER_FLOOR)
    b = union([plate, holder_walls(cx, cy, HOLDER_FLOOR - 0.01, HOLDER_FLOOR + HOLDER_WALL_H)])
    cuts = holder_texture(cx, cy, HOLDER_FLOOR) + holder_notches(cx, cy, HOLDER_FLOOR)
    if BOT_TEX:
        half = HOLDER_OUT / 2 - 2.0
        n = int(half // BOT_TEX_PITCH)
        for i in range(-n, n + 1):
            o = cx + i * BOT_TEX_PITCH
            cuts.append(bx(o - BOT_TEX_W/2, o + BOT_TEX_W/2, cy - half, cy + half, -0.01, TEX_DEPTH))
    return diff(b, cuts)


# ================================================================= 10x15 lamp (4 faces), integrated roof
LAMP_ROOF = 3.0        # roof thickness (printed FIRST, lying on the bed)
LAMP_PANEL_H = 150.0   # panel 100 x 150 mm; rests on the base plate, enters from the BOTTOM
LAMP_SKIRT_H = 10.0    # SKIRT_H: continuous bottom ring (116 x 116) that ties the 4 corner posts together; also the window sill
LAMP_PAD_H = LAMP_SKIRT_H - 4.0   # panel seat pads on the base (panel image area starts 4 mm above the panel bottom)
LAMP_PAD_CLEAR = 0.5   # pad clearance inside the 4 mm slot, per side (rule 7)
LAMP_FRONT_W, LAMP_FRONT_TOP = 92.0, LAMP_SKIRT_H + 142.0   # front window 92 x 142, sill = skirt top
LAMP_REAR_W, LAMP_REAR_TOP = 94.0, LAMP_SKIRT_H + 144.0     # rear (light) window 94 wide (v1: 100)
LAMP_VENT_DX = (-36, -24, -12, 0, 12, 24, 36)  # roof vent slots 4 x 70 mm

def lamp_ring(S):
    ow = LAMP_CAV - 2 * GAP
    outer = sbox(S/2 - ow/2, S/2 - ow/2, S/2 + ow/2, S/2 + ow/2)
    inner = sbox(S/2 - ow/2 + PLUG_W, S/2 - ow/2 + PLUG_W, S/2 + ow/2 - PLUG_W, S/2 + ow/2 - PLUG_W)
    return outer, outer.difference(inner)

def lamp_body(S=LAMP_S, H=LAMP_H):
    """One piece: 4 faces + integrated roof + bottom skirt. Panels enter from the bottom through the slots
    (blind at the roof, open through the skirt). The skirt top is the window sill: printed roof-down the sills
    are the only bridges (front 92 mm x 1.6, rear 94 mm x 2.0)."""
    W = LAMP_WALL
    z_top = H - LAMP_ROOF
    block = bx(0, S, 0, S, 0, H)
    cav = bx(W, S - W, W, S - W, -1, z_top)
    cut = [bx((S - LAMP_FRONT_W) / 2, (S + LAMP_FRONT_W) / 2, -1, LAMP_SKIN_F + 0.1, LAMP_SKIRT_H, LAMP_FRONT_TOP),
           bx(W, S - W, LAMP_SKIN_F, LAMP_SKIN_F + LAMP_SLOT, -1, z_top),                       # 4 mm panel slot, blind at the roof
           bx((S - LAMP_REAR_W) / 2, (S + LAMP_REAR_W) / 2, LAMP_SKIN_F + LAMP_SLOT - 0.1, W + 0.1, LAMP_SKIRT_H, LAMP_REAR_TOP)]
    cutters = [cav]
    for k in range(4):
        for c in cut:
            c2 = c.copy()
            c2.apply_transform(rotz(np.radians(90 * k), S/2, S/2))
            cutters.append(c2)
    cutters += [bx(S/2 + dx - 2, S/2 + dx + 2, S/2 - 35, S/2 + 35, z_top - 1, H + 1) for dx in LAMP_VENT_DX]
    return diff(block, cutters)

def lamp_base_rib_positions(S=LAMP_S):
    """Base-ring ribs press on the rear-skin lips next to each cavity corner (the rear window is open in the middle
    of each side, so mid-side ribs would press on nothing). 2 per side, 8 total."""
    ow = LAMP_CAV - 2 * GAP
    lo, hi = S/2 - ow/2, S/2 + ow/2
    off = ((LAMP_WALL + (S - LAMP_REAR_W) / 2) / 2) - lo                              # = lip centre - ring edge
    pos = []
    for t in (lo + off, hi - off):
        pos += [(t, lo, 0, -1), (t, hi, 0, 1), (lo, t, -1, 0), (hi, t, 1, 0)]
    return [pos]

def add_ribs_at(plug, runs, z0, z1, h=None):
    h = RIB_H if h is None else h
    base = make_rib(h, z0, z1)
    ribs = rib_instances(base, runs, h)
    return union([plug] + ribs), len(ribs)

def lamp_base(S=LAMP_S):
    outer, ring = lamp_ring(S)
    T = 6.0
    z0, h = T - 0.05, 8.05
    plug, n = add_ribs_at(extrude(ring, z0, h), lamp_base_rib_positions(S), z0, z0 + h)
    pads = []
    for k in range(4):     # panel seat pads: enter the 4 slots through the skirt, lift the panel so the image sits in the window
        pd = bx(LAMP_WALL + LAMP_PAD_CLEAR, S - LAMP_WALL - LAMP_PAD_CLEAR, LAMP_SKIN_F + LAMP_PAD_CLEAR,
                LAMP_SKIN_F + LAMP_SLOT - LAMP_PAD_CLEAR, T - 0.01, T + LAMP_PAD_H)
        pd.apply_transform(rotz(np.radians(90 * k), S/2, S/2)); pads.append(pd)
    b = union([bx(0, S, 0, S, 0, T), plug, holder_walls(S/2, S/2, T - 0.01, T + HOLDER_WALL_H)] + pads)
    cuts = holder_texture(S/2, S/2, T) + holder_notches(S/2, S/2, T)
    cuts += [bx(S/2 - 36 - 2, S/2 - 36 + 2, S/2 - 24, S/2 + 24, -1, T + 1),     # air inlets
             bx(S/2 + 36 - 2, S/2 + 36 + 2, S/2 - 24, S/2 + 24, -1, T + 1)]
    cuts += [cyl(S/2, 22, 7.0, -1, 8), bx(S/2 - 3.5, S/2 + 3.5, -1, 22, -0.01, 3.5)]   # cable hole + underside channel
    return diff(b, cuts), n

def to_print_position(body, S=LAMP_S, H=LAMP_H):
    """Roof on the bed: rotate 180 deg about the x axis (z' = H - z)."""
    m = body.copy()
    m.apply_transform(trimesh.transformations.rotation_matrix(np.pi, [1, 0, 0], [0, S/2, H/2]))
    return m

def write_lamp(stem, rel):
    body = lamp_body(); base, n_base = lamp_base()
    body_print = to_print_position(body)
    body_print.export(stem + '_cuerpo-4-caras.stl'); base.export(stem + '_base-porcelana.stl')
    old = stem + '_tapa-superior.stl'
    if os.path.exists(old):
        os.remove(old)      # v2 file of an earlier run; the roof is now part of the body
    BUILD_LOG[:] = [d for d in BUILD_LOG if '10x15cm' not in d['file']]
    BUILD_LOG.append({'file': rel + '_cuerpo-4-caras.stl', 'ribs': 0})
    BUILD_LOG.append({'file': rel + '_base-porcelana.stl', 'ribs': n_base})
    print('LAMP', body_print.is_watertight, base.is_watertight, body_print.bounds[1].round(1).tolist(), 'base ribs', n_base)
    return body, base

def lamp_only():
    global BUILD_LOG
    f = glob.glob(os.path.join(ROOT, '**', '*10x15cm-con-caja-9cmDepth_cuerpo-4-caras.stl'), recursive=True)[0]
    stem = f[:-len('_cuerpo-4-caras.stl')]
    lp = os.path.join(HERE, 'build_log_v2.json')
    BUILD_LOG = json.load(open(lp))
    write_lamp(stem, os.path.relpath(stem, ROOT))
    make_lamp_test_pieces()
    json.dump(BUILD_LOG, open(lp, 'w'), indent=1)


# ================================================================= test pieces
MINI_POCKET = 41.2     # pocket side of the mini box (outer 46 x 46)
MINI_H = 14.0          # mini box height
MINI_FLANGE = 2.4

def mini_parts(rib_h, dots, bead=False, vents=False):
    """Mini box (pocket 41.2 x 41.2, wall 2.4, cable notch like the real boxes) and mini lid."""
    o = WALL
    outer = sbox(0, 0, MINI_POCKET + 2 * o, MINI_POCKET + 2 * o)
    pocket = sbox(o, o, o + MINI_POCKET, o + MINI_POCKET)
    xc = (MINI_POCKET + 2 * o) / 2
    box_m = extrude(outer, 0, MINI_H)
    cuts = [extrude(pocket, WALL, MINI_H),
            bx(xc - 5, xc + 5, -1, 5, MINI_H - PLUG_H, MINI_H + 1)]
    excl = sbox(xc - 5 - RIB_NOTCH_MARGIN, -1, xc + 5 + RIB_NOTCH_MARGIN, 12)
    if vents:
        cuts += vent_cutters(pocket.buffer(-GAP, join_style=2), excl, MINI_H)
    if bead:
        cuts.append(groove_cutter(pocket, MINI_H))
    box_m = diff(box_m, cuts)
    flange = extrude(outer, 0, MINI_FLANGE)
    plug, n = build_lid_plug(pocket, xc, 0.0, MINI_FLANGE, ribs_h=rib_h, bead=bead)
    lid = union([flange, plug])
    if dots:
        holes = [cyl(8 + 7 * i, 8, 2.4, -0.01, 0.8) for i in range(dots)]
        lid = diff(lid, holes)
    return box_m, lid, n

def make_test_pieces():
    os.makedirs(TEST_DIR, exist_ok=True)
    info = {}
    bm, _, _ = mini_parts(0.4, 0)
    bm.export(os.path.join(TEST_DIR, 'test-box-mini.stl'))
    info['test-box-mini.stl'] = bm
    for h, dots in ((0.3, 1), (0.4, 2), (0.5, 3)):
        _, lid, n = mini_parts(h, dots)
        name = 'test-lid-mini-rib%.1fmm-%ddot%s.stl' % (h, dots, '' if dots == 1 else 's')
        lid.export(os.path.join(TEST_DIR, name)); info[name] = lid
        BUILD_LOG.append({'file': 'TEST - lid retention/' + name, 'ribs': n, 'rib_h': h})
    bv, _, _ = mini_parts(0.4, 0, vents=True)
    bv.export(os.path.join(TEST_DIR, 'test-box-mini-OPTIONAL-vents.stl')); info['test-box-mini-OPTIONAL-vents.stl'] = bv
    bb, lb, _ = mini_parts(0.4, 4, bead=True)
    bb.export(os.path.join(TEST_DIR, 'test-box-mini-OPTIONAL-bead-groove.stl'))
    lb.export(os.path.join(TEST_DIR, 'test-lid-mini-OPTIONAL-rib0.4mm-bead0.3mm-4dots.stl'))
    info['test-box-mini-OPTIONAL-bead-groove.stl'] = bb
    info['test-lid-mini-OPTIONAL-rib0.4mm-bead0.3mm-4dots.stl'] = lb
    with open(os.path.join(TEST_DIR, 'README-test.txt'), 'w') as f:
        f.write(TEST_README)
    for k, m in info.items():
        print('TEST', k, m.is_watertight, m.bounds[1].round(1).tolist())


TEST_README = """LID RETENTION TEST PIECES (do NOT print the full kit before testing these)

Print in PLA, profile "Claude HD Pro" (or the one you use for frames), plug facing UP (no supports).
Mini box: 46 x 46 x 14 mm, pocket 41.2 x 41.2, 2.4 mm walls, cable notch like the real boxes.

Three mini lids, identical except for the rib height (dimples on the flat face tell them apart):
  1 dimple  : rib 0.3 mm  (interference 0.05 mm)  -> loosest
  2 dimples : rib 0.4 mm  (interference 0.15 mm)  -> design value
  3 dimples : rib 0.5 mm  (interference 0.25 mm)  -> tightest
Test: closes with one hand? stays when the box is held upside down and shaken lightly?
opens by hand without damaging the wall? Report which one is best; the kit is generated with RIB_H in gen_9cmDepth_v2.py.

OPTIONAL pieces (not part of the default kit, untested):
  *-OPTIONAL-vents      : same box with labyrinth vent slots in the wall (light-tight: the plug covers them).
  *-OPTIONAL-bead-groove: box with a groove + lid with a 0.3 mm bead (4 dimples). With a 0.25 mm gap the bead only
                          gives 0.05 mm of interference, so it is marginal; try it only if the ribs are not enough.
"""


LAMP_TEST_DIR = os.path.join(HERE, 'TEST - lamp supports')

def make_lamp_test_pieces():
    os.makedirs(LAMP_TEST_DIR, exist_ok=True)
    for f in glob.glob(os.path.join(LAMP_TEST_DIR, '*.stl')) + glob.glob(os.path.join(LAMP_TEST_DIR, 'FALLBACK*', '*.stl')):
        os.remove(f)
    body = lamp_body()
    H, S = LAMP_H, LAMP_S
    top = g_inter(body, bx(-1, S + 1, -1, S + 1, H - 40, H + 1))
    top.apply_translation([0, 0, -(H - 40)])
    top = to_print_position_h(top, 40.0)
    top.export(os.path.join(LAMP_TEST_DIR, 'test-lamp-top-40mm_print-roof-down.stl'))
    band = 45.0
    bot = g_inter(body, bx(-1, S + 1, -1, S + 1, -1, band))
    bot = to_print_position_h(bot, band)          # cut face on the bed, skirt + sill at the top = the bridges
    bot.export(os.path.join(LAMP_TEST_DIR, 'test-lamp-skirt-45mm_print-cut-face-down_BRIDGES.stl'))
    fb = os.path.join(LAMP_TEST_DIR, 'FALLBACK-split-skirt')
    os.makedirs(fb, exist_ok=True)
    upper = g_inter(body, bx(-1, S + 1, -1, S + 1, LAMP_SKIRT_H, H + 1))
    upper = to_print_position(upper)              # roof on the bed; lower end open, windows open: no bridges
    upper.export(os.path.join(fb, 'lamp-body-without-skirt_print-roof-down.stl'))
    skirt = g_inter(body, bx(-1, S + 1, -1, S + 1, -1, LAMP_SKIRT_H))
    skirt.export(os.path.join(fb, 'lamp-skirt-ring_print-flat.stl'))
    with open(os.path.join(LAMP_TEST_DIR, 'README-test.txt'), 'w') as f:
        f.write(LAMP_TEST_README)
    for nm, m in (('top', top), ('skirt', bot), ('fb body', upper), ('fb skirt', skirt)):
        print('LAMP TEST', nm, m.is_watertight, m.bounds[1].round(1).tolist())

def g_inter(a, b):
    return inter(a, b)

def to_print_position_h(m, h, S=LAMP_S):
    m = m.copy()
    m.apply_transform(trimesh.transformations.rotation_matrix(np.pi, [1, 0, 0], [0, S/2, h/2]))
    return m

LAMP_TEST_README = """LAMP SUPPORT / BRIDGE TEST PIECES (10x15 four-face lamp, one-piece body: integrated roof + bottom skirt)

The lamp body is ONE tall piece (116 x 116 x 166 mm): roof (3 mm) on top, a continuous 10 mm skirt ring at the bottom
(SKIRT_H) that ties the four corner posts together. Do not print the full body until these pieces are good.
PLA, profile "Claude HD Pro", 0.16 mm layers, brim 5 mm.

THE ONLY BRIDGES: printed roof-down, the skirt top (the window sill) hangs in the air over each window:
front sill 92 mm long x 1.6 mm, rear sill 94 mm x 2.0 mm (8 sills, 1341 mm2 in total). Supports are not practical there:
a support would have to stand 142 mm tall on a 1.6 mm strip (or inside the cavity on the roof plate).
So the plan is: bridge them (slow bridge speed, fan 100 %), and if the test sags, use the FALLBACK split skirt.

1) test-lamp-skirt-45mm_print-cut-face-down_BRIDGES.stl   (about 1.5 h)   <- THE IMPORTANT ONE
   Bottom 45 mm of the body (skirt + 35 mm of windows). Already in print position: cut face on the bed, skirt up.
   Print it with NO supports first. Settings to try: bridge speed 20-30 mm/s, bridge flow 90-95 %, fan 100 %,
   "thick bridges" OFF, nozzle 220-215 C for PLA. Look at:
   - the underside of the 8 sills (inside the windows): sag below 1 mm and no loose strands = pass;
   - the 4 mm panel slots go through the skirt (slide a 3.2 mm panel / 3 mm card through from the open end);
   - the skirt ring is continuous and the corner posts are tied together;
   - the base ring of the lamp base (print the real base from the kit) enters the skirt cavity by hand and the 8 ribs
     (0.4 mm) hold it; the 4 base pads enter the slots.
   Then try the same piece WITH tree supports only under the sills (Claude HD Pro, 45 deg, enforce supports on sills
   only) to compare: expect supports to be hard to remove inside the 1.6 mm skin.

2) test-lamp-top-40mm_print-roof-down.stl   (about 1 h)
   Top 40 mm: roof with 7 vent slots, 4 blind panel slots, windows, corner posts. Print roof-down, no supports.
   Look at the roof underside / vent edges, the thin 1.6 / 2.0 mm lips (straight, not wobbling), panel slot clearance.

3) FALLBACK-split-skirt/  (print only if test 1 sags)
   lamp-body-without-skirt_print-roof-down.stl : the body without the 10 mm skirt, roof on the bed, windows open at the
   bottom: NO bridges at all. lamp-skirt-ring_print-flat.stl : the skirt ring, printed flat. Glue the ring to the post
   bottoms with CA glue or silicone (butt joint: weaker than one piece).

Report what you see; RIB_H stays 0.4 mm.
"""


# ================================================================= main
def main():
    out_base = os.path.join(ROOT, '0 - BASE PORCELANA (nuevo)')
    os.makedirs(out_base, exist_ok=True)
    cajas = sorted(glob.glob(os.path.join(ROOT, '**', '*_caja.stl'), recursive=True))
    cajas = [c for c in cajas if SUF not in c]
    for c in cajas:
        t = c.replace('_caja.stl', '_tapa.stl')
        name = os.path.basename(c)
        stem = c[:-len('_caja.stl')] + SUF
        rel = os.path.relpath(stem, ROOT)
        if name.startswith('01-placa-vertical-P-10x15cm'):
            write_lamp(stem, rel)
        else:
            bm, lid, n = process_box(c)
            bm.export(stem + '_caja.stl'); lid.export(stem + '_tapa.stl')
            BUILD_LOG.append({'file': rel + '_tapa.stl', 'ribs': n})
            print('OK', name, bm.is_watertight, lid.is_watertight, bm.bounds[1].round(1).tolist(), lid.bounds[1].round(1).tolist(), 'ribs', n)
        os.remove(c); os.remove(t)
    bu = base_porcelain_55()
    bu.export(os.path.join(out_base, 'base-porcelana-55x55.stl'))
    print('base 55x55', bu.is_watertight, bu.bounds.tolist())
    make_test_pieces()
    make_lamp_test_pieces()
    with open(os.path.join(HERE, 'build_log_v2.json'), 'w') as f:
        json.dump(BUILD_LOG, f, indent=1)

if __name__ == '__main__':
    if '--lamp-only' in sys.argv:
        lamp_only()
    elif '--test-only' in sys.argv:
        make_test_pieces()
    else:
        main()
