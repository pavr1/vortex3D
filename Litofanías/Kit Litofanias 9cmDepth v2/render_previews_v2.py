#!/usr/bin/env python3
"""Offscreen preview renders (PIL, painter's algorithm, flat shading). No GUI needed."""
import os, numpy as np, trimesh
from PIL import Image, ImageDraw
HERE = os.path.dirname(os.path.abspath(__file__))

def render(mesh, out, az=-35, el=35, size=900, crop=None):
    m = mesh.copy(); m.apply_translation(-m.bounds.mean(axis=0))
    a, e = np.radians(az), np.radians(el)
    Rz = np.array([[np.cos(a), -np.sin(a), 0], [np.sin(a), np.cos(a), 0], [0, 0, 1]])
    Rx = np.array([[1, 0, 0], [0, np.cos(e - np.pi/2), -np.sin(e - np.pi/2)], [0, np.sin(e - np.pi/2), np.cos(e - np.pi/2)]])
    R = Rx @ Rz
    v = m.vertices @ R.T
    tri = v[m.faces]; n = np.cross(tri[:, 1] - tri[:, 0], tri[:, 2] - tri[:, 0])
    n /= np.maximum(np.linalg.norm(n, axis=1, keepdims=True), 1e-12)
    vis = n[:, 2] > 0            # camera looks down -z in view space; faces toward +z are visible
    order = np.argsort(tri[:, :, 2].mean(axis=1))
    scale = size * 0.42 / np.abs(v[:, :2]).max()
    img = Image.new('RGB', (size, size), (255, 255, 255)); d = ImageDraw.Draw(img)
    light = np.array([-0.4, 0.5, 0.8]); light /= np.linalg.norm(light)
    for i in order:
        if not vis[i]: continue
        s = 0.35 + 0.65 * max(0, float(n[i] @ light))
        c = tuple(int(x * s) for x in (60, 140, 220))
        pts = [(size/2 + p[0]*scale, size/2 - p[1]*scale) for p in tri[i]]
        d.polygon(pts, fill=c, outline=c)
    img.save(out)

if __name__ == '__main__':
    base = trimesh.load(os.path.join(HERE, '02 - ARCHIVOS DEL KIT', '0 - BASE PORCELANA (nuevo)', 'base-porcelana-55x55.stl'))
    render(base, os.path.join(HERE, 'preview-base-porcelana-55x55.png'), az=-30, el=50)
    lid = trimesh.load(os.path.join(HERE, 'TEST - lid retention', 'test-lid-mini-rib0.4mm-2dots.stl'))
    # flip so the plug points up (it already does: flange z 0..2.4, plug up)
    render(lid, os.path.join(HERE, 'preview-lid-plug-with-ribs.png'), az=-30, el=40)

    import gen_9cmDepth_v2 as g
    crop = g.inter(lid, trimesh.creation.box(bounds=[[8, 34, 2.0], [38, 46, 9]]))
    render(crop, os.path.join(HERE, 'preview-lid-plug-with-ribs.png'), az=165, el=22)

    import glob
    fb = glob.glob(os.path.join(HERE, '02 - ARCHIVOS DEL KIT', '**', '*10x15cm-con-caja-9cmDepth_cuerpo-4-caras.stl'), recursive=True)[0]
    body = trimesh.load(fb)
    body.apply_transform(trimesh.transformations.rotation_matrix(np.pi, [1, 0, 0], body.bounds.mean(axis=0)))   # back to roof-up for the picture
    render(body, os.path.join(HERE, 'preview-lamp-10x15-body.png'), az=-35, el=30, size=1000)
