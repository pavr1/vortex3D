# STL configuration — how Claude modifies STL files for Vortex 3D

Single reference for every STL modification Claude applies on request. When Pablo gives an STL and names a recipe below, Claude applies it directly with the script, without asking again. **No result files are saved by default** (decision 2026-12-25): work in a temporary folder, attach the single .3mf in the project thread so Pablo downloads it himself (Pablo, 2026-12-25, replaces opening them in Creality Print, which he could not see), and delete the temp files afterwards.

**Rule (Pablo, 2026-12-25): every STL change is delivered as ONE downloadable .3mf file, never several STL files.**

Owner of this work: Claude in the Mac session (like the lithophane flow, skill `litofonia`). None of the marketing agency agents (`~/.claude/agents/agencia/`) handles STL files, so the Director has nothing to delegate here; this document is what the Director points to if STL work comes up.

## Recipe 1 — Planet lamp cut ("corte de esfera")

Applies to hollow spherical lamps (moon and other planets) that must be printed in two halves.

**Hard rule (Pablo, 2026-12-25): NO extra material at the cut line.** Lit from inside, any lip, collar, peg block or thick edge casts a dark band (the first moon print failed this way). The moon wall is only ~1.1 mm (0.5–1.9 mm because of the texture), so no lip fits in it.

Parameters (defaults in `tools/sphere_cut.py`):
- Flat cut at 37% of the model height, fixed for every planet (Pablo, 2026-12-25: with this technique the seam is barely visible, so no per-model tuning) (the big dome keeps the cut face on the bed; both halves print in the original orientation, no new supports).
- 6 teeth at uneven angles `0, 58, 121, 188, 247, 305` degrees (closes in one position only), 10 mm wide, 4 mm tall, built only from the original wall (same thickness, no protrusion inside or outside).
- Clearance 0.15 mm per face. Pockets in the upper half are 0.15 mm wider and 0.15 mm deeper than the teeth.
- Verification the script enforces: both halves watertight, no overlap, volume(lower)+volume(upper) equals the original minus the gaps (about 0.01%), tooth-pocket gap about 0.15 mm.
- Diagonal (scarf) cut was rejected: with a 1.1 mm wall it rises only 0.4 mm and the first layers of the upper half would have almost no wall.
- **Never glue the halves (Pablo, 2026-12-25).** The sphere must open to change the bulb. The upper half simply rests on the lower one by gravity, and the teeth keep it centered and stop it from sliding; the 0.15 mm clearance lets it lift off by hand. Do not suggest glue, resin, tape or any fixed seal.
- A faint light line at the 0.15 mm seam is accepted as the cost of an openable sphere.

Run:
```
python3 tools/sphere_cut.py MODEL.stl --out-dir /tmp/sphere_cut_out [--cut-frac 0.37]
```
Needs `numpy trimesh manifold3d`. Output: ONE file `<name>_cut.3mf` with two objects, `<name>_lower` (print as is) and `<name>_upper` (cut face already on the bed), side by side on the plate. Accepts STL or 3MF input. Takes about 1–2 minutes for a 5-million-triangle model.

Printing: Creality Print profile **Claude Esferas** (0.16 mm, 4 walls, Arachne, no supports/ironing, random seam, 5 mm outer brim) with filament **PLA Luna Ventilador 100** (fan 100%). The lower half may show about 4 g of automatic supports at the very bottom; that is fine.

Reference run: moon lamp `1_moon_3dPrintOnly_5_5_threaded_30deg_bambustudio.stl` (200 mm, 4.89 M triangles): cut at 68.9 mm, halves of 75 392 and 102 730 mm³.
