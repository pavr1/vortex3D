#!/usr/bin/env python3
"""Builds blacknet3d.md from _raw/blacknet3d-catalog.json (public catalog API, listing only, nothing downloaded)."""
import json, re
from collections import defaultdict
items = {i['id']: i for i in json.load(open('_raw/blacknet3d-catalog.json'))}
items = sorted(items.values(), key=lambda i: i['id'], reverse=True)
BRAND_CATS = {'pokemon','dragon ball','marvel','mario','one piece','disney','dc','star wars','naruto','sonic','minecraft','harry potter','stlflix','joystick','superheroes','anime','videojuegos','stranger things','zelda','fortnite','hello kitty','simpsons','spiderman'}
BRAND_WORDS = r"gta|dragon ball|goku|vegeta|gohan|saiyan|roshi|kid buu|marvel|iron man|spider|batman|superman|joker|pokemon|pikachu|mario|luigi|zelda|sonic|naruto|one piece|luffy|mihawk|disney|mickey|frozen|rapunzel|star wars|yoda|vader|harry potter|minecraft|bugs bunny|looney|simpson|yu yu|urameshi|kuwabara|kurama|hiei|jotaro|jojo|pascal|stitch|hello kitty|fortnite|among us|batman|barbie|transformers|lego|nintendo|playstation|the last of us|ellie|michael gta|franklin|jason duval|lucia|cal hampton|mandy|chop"
COLOR = re.compile(r"multi\s?-?part|multipieza|multi\s?pieza|sin ams|no ams|multicolor|multi\s?color|multicolour|by color|por color", re.I)
def lic(i):
    t = i['title'].lower(); c = i['category'].lower()
    if c in BRAND_CATS or re.search(BRAND_WORDS, t): return 'No (protected brand/character)'
    return 'To verify (no written licence on the public page)'
rows = []
for i in items:
    rows.append((i['category'] or 'uncategorised', i, lic(i), bool(COLOR.search(i['title']))))
total=len(rows); colour=sum(1 for r in rows if r[3]); no=sum(1 for r in rows if r[2].startswith('No')); tv=total-no
cat = defaultdict(list)
for r in rows: cat[r[0]].append(r)
out = []
out.append(f"""# Source: BlackNet3D (https://blacknet3d.com/)

Inventory of the PUBLIC catalog (listing only; nothing downloaded). Generated {__import__('datetime').date.today()} by `build_blacknet3d.py` from `_raw/blacknet3d-catalog.json`.

## Access
- Catalog, titles, categories and cover images: public API `GET /api/catalog` (no login).
- STL download links: NOT exposed publicly (`download_links_exposed: false`). The download link per model is `https://blacknet3d.com/api/library/download/<id>` and needs a member login. STL links are therefore pending until Pablo signs in.
- Descriptions: the catalog gives only title + category (no description text). Per-model pages may have more; not read yet.

## Licence evidence
- The public pages state no commercial licence per model. Rule applied (decided by Pablo, 2026-12-11/24): **No** = protected brands or characters (by category or by name keyword), **To verify** = no written licence but no known brand (kept, not discarded). **Yes** = none, because the source declares nothing.
- Colour-parts flag (`colour parts`): title contains multipart / multipieza / sin AMS / no AMS / multicolor. These models are made of separate parts per colour, which is what Pablo prints.

## Totals
- Unique models read: **{total}** (the API paging shifts while new models are published, so ids are de-duplicated; ids range up to 4445, some may be missing and a second pass will fill gaps).
- Licence No (brands): **{no}**. To verify: **{tv}**. Yes: **0**.
- With colour parts (multipart / sin AMS): **{colour}**.

## Categories
| Category | Models | Colour parts | To verify | No |
|---|---|---|---|---|
""")
for c, rs in sorted(cat.items(), key=lambda x:-len(x[1])):
    out.append(f"| {c} | {len(rs)} | {sum(r[3] for r in rs)} | {sum(not r[2].startswith('No') for r in rs)} | {sum(r[2].startswith('No') for r in rs)} |\n")
def table(rs, title):
    if not rs: return
    out.append(f"\n#### {title} ({len(rs)})\n\n| ID | Title | Colour parts | Licence | Image | STL link |\n|---|---|---|---|---|---|\n")
    for c,i,l,col in rs:
        out.append(f"| {i['job_code']} | {i['title'].replace('|','/')} | {'yes' if col else ''} | {l.split(' ')[0]} | {i['image']} | https://blacknet3d.com/api/library/download/{i['id']} (login) |\n")
out.append("\n## Models by category\n")
for c, rs in sorted(cat.items(), key=lambda x:-len(x[1])):
    out.append(f"\n### {c} ({len(rs)})\n")
    table([r for r in rs if not r[2].startswith('No')], "Commercialisable candidates: To verify")
    table([r for r in rs if r[2].startswith('No')], "Not commercialisable: protected brand")
open('blacknet3d.md','w').write(''.join(out))
print(total,no,tv,colour)
