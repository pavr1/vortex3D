#!/usr/bin/env python3
"""Split a hollow spherical lamp STL (planet lamps) into two halves with
interlocking teeth that add NO material at the cut line.

Why: lit from inside, any extra thickness at the seam (lip, collar, pegs)
casts a dark band. The teeth here are made only from the original wall.

Usage:
  python3 sphere_cut.py MODEL.stl|MODEL.3mf --out-dir OUT [--cut-frac 0.37]
Requires: numpy, trimesh, manifold3d (no lxml needed)  (pip install numpy trimesh manifold3d)
Output:   ONE file <stem>_cut.3mf with two objects: <stem>_lower (print as is) and
          <stem>_upper (cut face on the bed). Never deliver separate STL files.
"""
import argparse, math, os, sys
import numpy as np
import trimesh
import manifold3d as m3
from manifold3d import Manifold, CrossSection, Mesh

DEFAULT_ANGLES = [0, 58, 121, 188, 247, 305]  # uneven on purpose: closes in one position only


def write_3mf(path, items):
    """Minimal 3MF writer (no lxml needed): one object per (name, trimesh)."""
    import io, zipfile
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED, compresslevel=6) as z:
        z.writestr("[Content_Types].xml",
            '<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">'
            '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>'
            '<Default Extension="model" ContentType="application/vnd.ms-package.3dmanufacturing-3dmodel+xml"/></Types>')
        z.writestr("_rels/.rels",
            '<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
            '<Relationship Target="/3D/3dmodel.model" Id="rel0" Type="http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel"/></Relationships>')
        with z.open("3D/3dmodel.model", "w", force_zip64=True) as f:
            f.write(b'<?xml version="1.0" encoding="UTF-8"?><model unit="millimeter" xml:lang="en-US" '
                    b'xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02"><resources>')
            for i, (name, m) in enumerate(items, start=1):
                f.write(f'<object id="{i}" type="model" name="{name}"><mesh><vertices>'.encode())
                buf = io.BytesIO()
                np.savetxt(buf, np.asarray(m.vertices, dtype=np.float64), fmt='<vertex x="%.5f" y="%.5f" z="%.5f"/>')
                f.write(buf.getvalue())
                f.write(b"</vertices><triangles>")
                buf = io.BytesIO()
                np.savetxt(buf, np.asarray(m.faces, dtype=np.int64), fmt='<triangle v1="%d" v2="%d" v3="%d"/>')
                f.write(buf.getvalue())
                f.write(b"</triangles></mesh></object>")
            f.write(b"</resources><build>")
            for i in range(1, len(items) + 1):
                f.write(f'<item objectid="{i}"/>'.encode())
            f.write(b"</build></model>")


def load_bodies(path):
    """Return a list of watertight bodies. Accepts STL/OBJ/PLY and Bambu/Orca 3MF."""
    if path.lower().endswith(".3mf"):
        import re, zipfile
        z = zipfile.ZipFile(path)
        meshes = []
        for n in z.namelist():
            if n.startswith("3D/Objects/") and n.endswith(".model"):
                x = z.read(n).decode()
                V = np.array(re.findall(r'<vertex x="([^"]+)" y="([^"]+)" z="([^"]+)"', x), dtype=np.float64)
                T = np.array(re.findall(r'<triangle v1="(\d+)" v2="(\d+)" v3="(\d+)"', x), dtype=np.int64)
                meshes.append(trimesh.Trimesh(V, T, process=False))
        tm = trimesh.util.concatenate(meshes)
    else:
        tm = trimesh.load(path, process=False)
    tm.merge_vertices()
    bodies = []
    for c in tm.split(only_watertight=False):
        if not c.is_watertight:
            if abs(c.volume) < 1.0:
                print(f"ignored degenerate piece ({len(c.faces)} triangles)")
                continue
            sys.exit(f"ERROR: a body of {len(c.faces)} triangles is not watertight")
        if c.volume < 1.0:
            print(f"ignored degenerate piece ({len(c.faces)} triangles)")
            continue
        bodies.append(c)
    if not bodies:
        sys.exit("ERROR: no usable body in the file")
    return bodies


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("stl")
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--cut-frac", type=float, default=0.37, help="cut height as a fraction of the model height")
    ap.add_argument("--tooth-width", type=float, default=10.0, help="arc length in mm")
    ap.add_argument("--tooth-height", type=float, default=4.0)
    ap.add_argument("--gap", type=float, default=0.15, help="clearance per face in mm")
    ap.add_argument("--angles", type=float, nargs="*", default=DEFAULT_ANGLES)
    a = ap.parse_args()

    bodies = load_bodies(a.stl)
    tm = trimesh.util.concatenate(bodies)
    print(f"bodies={len(bodies)} triangles={len(tm.faces)}")
    lo, hi = tm.bounds
    cx, cy = (lo[0] + hi[0]) / 2, (lo[1] + hi[1]) / 2
    z0 = lo[2] + a.cut_frac * (hi[2] - lo[2])
    sec = tm.section(plane_origin=[0, 0, z0], plane_normal=[0, 0, 1])
    if sec is None:
        sys.exit("ERROR: cut plane does not intersect the model")
    rs = np.hypot(sec.vertices[:, 0] - cx, sec.vertices[:, 1] - cy)
    r_seam = float(rs.mean())
    wall = (rs.max() - rs.min())
    print(f"center=({cx:.2f},{cy:.2f}) z0={z0:.2f} seam radius={r_seam:.2f} wall spread={wall:.2f}")

    mans = []
    for b in bodies:
        v = np.asarray(b.vertices, dtype=np.float32).copy()
        v[:, 0] -= cx; v[:, 1] -= cy
        mans.append(Manifold(Mesh(vert_properties=v, tri_verts=np.asarray(b.faces, dtype=np.uint32))))
    M = Manifold.batch_boolean(mans, m3.OpType.Add)
    VM = M.volume()
    H, G = a.tooth_height, a.gap

    def sector(ang, half_mm, z_a, z_b):
        ha = math.degrees(half_mm / r_seam)
        angs = np.linspace(ang - ha, ang + ha, 24)
        R0, R1 = 0.6 * r_seam, 1.3 * r_seam
        pts = [(R1 * math.cos(math.radians(t)), R1 * math.sin(math.radians(t))) for t in angs]
        pts += [(R0 * math.cos(math.radians(t)), R0 * math.sin(math.radians(t))) for t in angs[::-1]]
        return Manifold.extrude(CrossSection([pts]), z_b - z_a).translate((0, 0, z_a))

    lowerM = M.trim_by_plane((0, 0, -1), -z0)
    upperM = M.trim_by_plane((0, 0, 1), z0)
    slab = Manifold.cube((10 * r_seam, 10 * r_seam, H - G), center=True).translate((0, 0, z0 + (H - G) / 2))
    teeth = [M ^ slab ^ sector(t, a.tooth_width / 2, z0 - 3, z0 + H + 3) for t in a.angles]
    lower = Manifold.batch_boolean([lowerM] + teeth, m3.OpType.Add)
    pockets = Manifold.batch_boolean(
        [sector(t, a.tooth_width / 2 + G, z0 - 1, z0 + H) for t in a.angles], m3.OpType.Add)
    upper = upperM - pockets

    Vl, Vu = lower.volume(), upper.volume()
    interf = (lower ^ upper).volume()
    lt = lower.trim_by_plane((0, 0, 1), z0 + 0.01)
    print(f"volume original={VM:.0f} lower={Vl:.0f} upper={Vu:.0f} missing(gaps)={VM-Vl-Vu:.1f} mm3 ({100*(VM-Vl-Vu)/VM:.3f}%)")
    print(f"interference={interf:.3g} mm3, tooth-pocket min gap={lt.min_gap(upper, 1.0):.3f} mm")
    if interf > 1e-3 or (VM - Vl - Vu) < -1:
        sys.exit("ERROR: halves overlap or material was added; do not use")

    os.makedirs(a.out_dir, exist_ok=True)
    stem = os.path.splitext(os.path.basename(a.stl))[0]
    parts = {}
    for man, label, dz in [(lower, "lower", -lo[2]), (upper, "upper", -z0)]:
        mm = man.translate((cx, cy, dz)).to_mesh()
        out = trimesh.Trimesh(np.asarray(mm.vert_properties)[:, :3], np.asarray(mm.tri_verts), process=False)
        ok = out.is_watertight and out.is_winding_consistent
        print(f"{label}: {len(out.faces)} tris, watertight={ok}, bounds={out.bounds.round(2).tolist()}")
        if not ok:
            sys.exit("ERROR: output mesh not watertight")
        parts[label] = out
    # Single deliverable: ONE 3MF with both halves side by side on the plate (Pablo, 2026-12-25: never several STL).
    width = parts["lower"].bounds[1][0] - parts["lower"].bounds[0][0]
    parts["upper"].apply_translation([
        parts["lower"].bounds[1][0] + 10 - parts["upper"].bounds[0][0],
        parts["lower"].centroid[1] - parts["upper"].centroid[1], 0])
    path = os.path.join(a.out_dir, f"{stem}_cut.3mf")
    write_3mf(path, [(f"{stem}_lower", parts["lower"]), (f"{stem}_upper", parts["upper"])])
    import re, zipfile
    xml = zipfile.ZipFile(path).read("3D/3dmodel.model").decode()
    n = 0
    for blk in xml.split("<object ")[1:]:
        V = np.array(re.findall(r'<vertex x="([^"]+)" y="([^"]+)" z="([^"]+)"', blk), dtype=np.float64)
        T = np.array(re.findall(r'<triangle v1="(\d+)" v2="(\d+)" v3="(\d+)"', blk), dtype=np.int64)
        chk = trimesh.Trimesh(V, T, process=False)
        if not chk.is_watertight:
            sys.exit("ERROR: object in the 3MF is not watertight")
        n += 1
    print(f"wrote {path} ({os.path.getsize(path)/1e6:.1f} MB) with {n} objects, all watertight")
    if n != 2:
        sys.exit("ERROR: 3MF does not contain exactly 2 objects")


if __name__ == "__main__":
    main()
