#!/usr/bin/env python3
"""Verification of the v2 kit: watertight, bounds, rib interference (slice + volume)."""
import glob, json, os
import numpy as np, trimesh
from shapely.geometry import Point
import gen_9cmDepth_v2 as g

HERE = g.HERE
log = {d['file']: d for d in json.load(open(os.path.join(HERE, 'build_log_v2.json')))}
files = sorted(glob.glob(os.path.join(HERE, '**', '*.stl'), recursive=True))
new = [f for f in files if '-9cmDepth' in f or 'base-porcelana-55x55' in f or 'TEST - lid' in f]
print('STL total in v2:', len(files), ' generated/new:', len(new))
bad = 0
for f in new:
    m = trimesh.load(f)
    if not (m.is_watertight and m.volume > 0): bad += 1
    print('%-4s %s %s' % ('OK' if m.is_watertight and m.volume > 0 else 'BAD', os.path.relpath(f, HERE)[-70:], (m.bounds[1]-m.bounds[0]).round(1).tolist()))
print('not watertight:', bad)

def expected_per_rib(h, L):
    zs = np.linspace(0, L, 4001); tot = 0
    for z in zs:
        allowed = h if z <= L - g.RIB_RAMP else h * (L - z) / g.RIB_RAMP
        vm = min(h, allowed)
        if vm > g.GAP:
            w = lambda v: g.RIB_BASE_W - (g.RIB_BASE_W - g.RIB_TIP_W) * v / h
            tot += (w(g.GAP) + w(vm)) / 2 * (vm - g.GAP)
    return tot * (L / 4000)

print('\nFIT CHECK (lid mirrored into the box, volume of lid inside box wall):')
rows = []
for c in sorted(glob.glob(os.path.join(g.ROOT, '**', '*-9cmDepth_caja.stl'), recursive=True)):
    t = c.replace('_caja.stl', '_tapa.stl')
    box = trimesh.load(c); lid = trimesh.load(t)
    n = log[os.path.relpath(t, g.ROOT)]['ribs']
    l2 = lid.copy(); l2.apply_transform(np.diag([1, 1, -1, 1])); l2.apply_translation([0, 0, g.R_NEW + g.SHELF])
    slab = trimesh.creation.box(bounds=[[-5, -5, g.R_NEW - 7], [400, 400, g.R_NEW + 0.0]])
    bw = g.inter(box, slab)
    pl = g.inter(l2, slab)
    iv = g.inter(bw, pl).volume if n else 0
    # slice check at mid plug height (lid frame coords)
    sec = lid.section(plane_origin=[0, 0, g.SHELF + 2.0], plane_normal=[0, 0, 1])
    p2, _ = sec.to_2D(to_2D=np.eye(4)); pg = max(p2.polygons_full, key=lambda p: p.area)
    wallsec = box.section(plane_origin=[0, 0, g.R_NEW - 8.0], plane_normal=[0, 0, 1])
    w2, _ = wallsec.to_2D(to_2D=np.eye(4)); wp = max(w2.polygons_full, key=lambda p: p.area)
    pocket = g.Polygon(wp.interiors[0])
    out = pg.difference(pocket)
    parts = [p for p in (out.geoms if hasattr(out, 'geoms') else [out]) if p.area > 1e-3]
    mx = max([max(pocket.exterior.distance(Point(q)) for q in p.exterior.coords) for p in parts] or [0])
    ex = expected_per_rib(g.RIB_H, g.PLUG_H + 0.05) * n
    rows.append((os.path.basename(c)[:42], n, iv, ex, mx, len(parts)))
    print('%-44s ribs %2d  vol %.2f (expected %.2f, %+.0f%%)  max protrusion %.3f mm  rib blobs %d' % (rows[-1][0], n, iv, ex, (iv/ex-1)*100 if ex else 0, mx, len(parts)))

print('\nRIB INTERFERENCE per rib = RIB_H - GAP = %.2f mm (expected)' % (g.RIB_H - g.GAP))
print('\nLAMP:')
fb = glob.glob(os.path.join(g.ROOT, '**', '*10x15cm-con-caja-9cmDepth_cuerpo-4-caras.stl'), recursive=True)[0]
fs = fb.replace('_cuerpo-4-caras', '_base-porcelana')
body_p = trimesh.load(fb); base = trimesh.load(fs)
print('body (print position) bounds', body_p.bounds.round(2).tolist(), 'watertight', body_p.is_watertight, 'volume %.0f mm3' % body_p.volume)
print('base bounds', base.bounds.round(2).tolist(), 'watertight', base.is_watertight)
print('bodies/components:', len(body_p.split(only_watertight=False)), '(1 = single piece)')
def overhang(m, label, min_area=1.0):
    n = m.face_normals; ar = m.area_faces; zc = m.triangles_center[:, 2]
    zmin = m.bounds[0][2]
    sel = (n[:, 2] < -0.05) & (zc > zmin + 0.05)       # faces looking down, not on the bed
    flat = sel & (n[:, 2] < -0.95)                    # horizontal ceilings = bridges
    steep = sel & (n[:, 2] >= -0.95) & (n[:, 2] < -0.707)   # steeper than 45 deg from vertical axis (overhang > 45 deg)
    print('  %-22s down-facing area above bed: horizontal %.1f mm2 (%d faces), slanted >45deg %.1f mm2' % (label, ar[flat].sum(), flat.sum(), ar[steep].sum()))
    if flat.any():
        zs = zc[flat]; print('     horizontal ceilings at z =', sorted(set(np.round(zs, 1)))[:12])
        # cluster adjacent horizontal faces -> longest span of each bridge
        sub = m.submesh([np.where(flat)[0]], append=False)[0]
        comps = sub.split(only_watertight=False)
        spans = sorted([max(c.extents[:2]) for c in comps], reverse=True)
        print('     %d separate ceilings, longest span %.1f mm, areas %s' % (len(comps), spans[0], sorted(set(round(c.area/2 if False else c.area, 0) for c in comps))[:6]))
print('Overhang analysis (bridges = horizontal downward faces above the bed):')
overhang(body_p, 'roof-down (as shipped)')
up = body_p.copy(); up.apply_transform(trimesh.transformations.rotation_matrix(np.pi, [1, 0, 0], [0, g.LAMP_S/2, g.LAMP_H/2]))
overhang(up, 'roof-up (not advised)')
for f in glob.glob(os.path.join(g.LAMP_TEST_DIR, '*.stl')):
    m = trimesh.load(f); print(' ', os.path.basename(f), 'wt', m.is_watertight, m.bounds[1].round(1).tolist()); overhang(m, '   ' + os.path.basename(f)[:19])
# base ring fit into the body (body in design orientation = 'up'), base plate top at z=0 of the body -> base z = 6 -> 0
b2 = base.copy(); b2.apply_translation([0, 0, -6.0])
slab = trimesh.creation.box(bounds=[[-5, -5, 0], [200, 200, 8.1]])
iv = g.inter(g.inter(up, slab), g.inter(b2, slab)).volume
n = log[os.path.relpath(fs, g.ROOT)]['ribs']
ex = expected_per_rib(g.RIB_H, 8.05) * n
print('Base ring vs body wall: ribs %d, interference volume %.2f mm3, expected %.2f (%+.0f%%)' % (n, iv, ex, (iv/ex-1)*100))
slab2 = trimesh.creation.box(bounds=[[-5, -5, 0.5], [200, 200, 1.0]])
ring_b = g.inter(b2, slab2); wall_b = g.inter(up, slab2)
print('  (control, base ring without ribs would be 0 by construction: gap %.2f mm)' % g.GAP)
# section area comparison
s0 = up.section(plane_origin=[0, 0, 80], plane_normal=[0, 0, 1]); p2, _ = s0.to_2D(to_2D=np.eye(4))
print('Section at z=80: %.0f mm2 solid (4 corner posts = %.0f)' % (sum(p.area for p in p2.polygons_full), 4 * g.LAMP_WALL ** 2))

# panel pass-through and base pads
def face_rot(m, k):
    m = m.copy(); m.apply_transform(g.rotz(np.radians(90 * k), g.LAMP_S/2, g.LAMP_S/2)); return m
S = g.LAMP_S
sweep = trimesh.creation.box(bounds=[[(S-100)/2, g.LAMP_SKIN_F + (g.LAMP_SLOT-3.2)/2, -200], [(S+100)/2, g.LAMP_SKIN_F + (g.LAMP_SLOT+3.2)/2, g.LAMP_PAD_H + 150]])
tot = 0
for k in range(4):
    tot += g.inter(up, face_rot(sweep, k)).volume if True else 0
print('Panel 3.2 x 100 x 150 swept from far below up to its seat (z=%.0f..%.0f): volume hitting the body = %.4f mm3 (0 = passes through slot and skirt on all 4 faces)' % (g.LAMP_PAD_H, g.LAMP_PAD_H + 150, tot))
pads = g.inter(b2, trimesh.creation.box(bounds=[[-5, -5, 0.2], [200, 7.0, g.LAMP_PAD_H]]))   # front-face pad only (the 4 pads are identical by rotation)
print('Base pads (z 0..%.0f) vs body volume overlap: %.4f mm3 (0 = free to enter the slots)' % (g.LAMP_PAD_H, g.inter(pads, up).volume))
print('Panel top at z=%.0f, slot ceiling at z=%.0f, front window z %.0f..%.0f (image area %.0f..%.0f)' % (g.LAMP_PAD_H + 150, g.LAMP_H - g.LAMP_ROOF, g.LAMP_SKIRT_H, g.LAMP_FRONT_TOP, g.LAMP_PAD_H + 4, g.LAMP_PAD_H + 146))
print('Sill underside theory: front 4 x %.0f x %.1f + rear 4 x %.0f x %.1f = %.0f mm2' % (g.LAMP_FRONT_W, g.LAMP_SKIN_F, g.LAMP_REAR_W, g.LAMP_SKIN_R if hasattr(g,'LAMP_SKIN_R') else 2.0, 4*g.LAMP_FRONT_W*g.LAMP_SKIN_F + 4*g.LAMP_REAR_W*g.LAMP_SKIN_R))
for f in glob.glob(os.path.join(g.LAMP_TEST_DIR, 'FALLBACK*', '*.stl')):
    m = trimesh.load(f); print('  fallback', os.path.basename(f), 'wt', m.is_watertight, m.bounds[1].round(1).tolist()); overhang(m, '   fb ' + os.path.basename(f)[:16])
