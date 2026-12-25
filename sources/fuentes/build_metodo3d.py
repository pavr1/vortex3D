#!/usr/bin/env python3
"""Builds metodo3d.md + metodo3d/<pack>.md from the public site data files (listing only, nothing downloaded).
Source: https://90000stlfilespro.netlify.app/  (CATEGORIES in index.html + data/<pack>.js)."""
import json, glob, os, re, datetime
from collections import defaultdict
cats = json.load(open('_raw/metodo3d-categories.json'))
BRAND_PACKS = {'dragonball','pokemon-gen1','pokemon-gen2','pokemon-gen3','pokemon-gen4','q-dc-comics','q-marvel','q-dibujos-animados','q-miniaturas-nuevas'}
BRAND_WORDS = r"dragon ?ball|goku|vegeta|marvel|iron man|spider|batman|superman|joker|pokemon|pikachu|mario|zelda|sonic|naruto|one piece|disney|mickey|star wars|yoda|harry potter|minecraft|simpson|stitch|hello kitty|fortnite|barbie|transformers|lego|nintendo|avengers|hulk|thor|deadpool|venom|groot|pokeball|snoopy|minion|shrek|toy story|frozen|mandalorian|darth|stormtrooper"
COLOR = re.compile(r"multi\s?-?part|multipieza|sin ams|no ams|multicolor|multi\s?color|multicolour|by color|por color|ams", re.I)
def clean(n): return re.sub(r'\.(rar|zip|7z|stl|obj|3mf|x-zip-compressed)$','',n,flags=re.I).replace('_',' ').replace('+',' ').strip()
def lic(pack, name, path):
    s = (name+' '+' '.join(path)).lower()
    if pack in BRAND_PACKS or re.search(BRAND_WORDS, s): return 'No'
    return 'To verify'
os.makedirs('metodo3d', exist_ok=True)
packinfo = {}
for f in sorted(glob.glob('_raw/metodo3d-data/*.js')):
    key = os.path.basename(f)[:-3]
    t = open(f).read(); j = json.loads(t[t.index('={')+1:].rstrip(';\n'))
    N = j['nodes']
    kids = defaultdict(list)
    for i, x in enumerate(N): kids[x[2]].append(i)
    def path(i):
        out=[]; p=N[i][2]
        while p>=0: out.append(N[p][1]); p=N[p][2]
        return out[::-1]
    models = []
    def img_of(parent):
        im = [N[k][0] for k in kids[parent] if N[k][3]==3]
        return f"https://drive.google.com/thumbnail?id={im[0]}&sz=w400" if im else ''
    for i, x in enumerate(N):
        if x[3] == 0:  # folder
            files = [k for k in kids[i] if N[k][3] in (1,2,4)]
            if not files: continue
            if len(files) > 15:
                for k in files: models.append((clean(N[k][1]), path(k), 'https://drive.google.com/file/d/'+N[k][0]+'/view', img_of(i), 1, N[k][4]))
            else:
                models.append((clean(x[1]), path(i), 'https://drive.google.com/drive/folders/'+x[0], img_of(i), len(files), sum(N[k][4] for k in files)))
        elif x[3] in (1,2,4) and x[2] == -1:
            models.append((clean(x[1]), [], 'https://drive.google.com/file/d/'+x[0]+'/view', '', 1, x[4]))
    rows = [(m, lic(key, m[0], m[1]), bool(COLOR.search(m[0]+' '+' '.join(m[1])))) for m in models]
    out = [f"# Método 3D pack: {j['name']} (`{key}`)\n\nSource: https://90000stlfilespro.netlify.app/ (listing from the site's own public data file `data/{key}.js`; nothing downloaded). STL links are Google Drive links (`file/d/<id>/view`); opening them may need the Drive share to still be alive.\n\nLicence evidence: the site states no licence per model. Rule: No = protected brand/character, To verify = no brand known, Yes = none (nothing declared). Colour parts = name contains multipart / sin AMS / multicolor / AMS.\n\nModels: **{len(rows)}** · colour parts: **{sum(r[2] for r in rows)}** · To verify: **{sum(r[1]=='To verify' for r in rows)}** · No: **{sum(r[1]=='No' for r in rows)}**\n"]
    for title, flt in (('Commercialisable candidates (To verify)', lambda r: r[1]=='To verify'), ('Not commercialisable (protected brand)', lambda r: r[1]=='No')):
        sel = [r for r in rows if flt(r)]
        out.append(f"\n## {title} ({len(sel)})\n\n| Name | Folder | Files | Colour parts | Licence | Image | STL / folder link |\n|---|---|---|---|---|---|---|\n")
        for (nm, pth, link, im, nf, sz), l, c in sorted(sel, key=lambda r:(not r[2], r[0][0].lower())):
            out.append(f"| {nm.replace('|','/')} | {' / '.join(pth).replace('|','/')} | {nf} | {'yes' if c else ''} | {l} | {im} | {link} |\n")
    open(f'metodo3d/{key}.md','w').write(''.join(out))
    packinfo[key] = (j['name'], len(rows), sum(r[2] for r in rows), sum(r[1]=='To verify' for r in rows), sum(r[1]=='No' for r in rows))
idx = [f"# Source: Método 3D (https://90000stlfilespro.netlify.app/)\n\nGenerated {datetime.date.today()} by `build_metodo3d.py`. Listing only; nothing downloaded.\n\n## Access\n- The site is public (no login). Its categories and drive links are in the page itself; 23 'pack' lists have a full file tree in `data/<pack>.js`, which this inventory read.\n- Other folders are only a Google Drive link (no tree): they are listed in the second table as PENDING and need Drive listing (read-only, no download).\n\n## Licence evidence\n- The site states no licence per model. Brand packs (Dragon Ball, Pokémon, Marvel, DC, cartoons) are **No**; the rest **To verify** (not discarded). Yes: none.\n\n## Packs with a full listing\n| Pack | File | Models | Colour parts | To verify | No |\n|---|---|---|---|---|---|\n"]
for k,(n,m,c,v,no) in packinfo.items(): idx.append(f"| {n} | [metodo3d/{k}.md](metodo3d/{k}.md) | {m} | {c} | {v} | {no} |\n")
tm = sum(v[1] for v in packinfo.values()); tc = sum(v[2] for v in packinfo.values())
idx.append(f"| **Total** | | **{tm}** | **{tc}** | | |\n\n## Drive folders with no tree yet (PENDING listing)\n\n| Category | Folder | Drive link |\n|---|---|---|\n")
n=0
for c in cats:
    for f in c['folders']:
        if 'drive' in f and 'pack' not in f:
            n+=1; idx.append(f"| {c['name']} | {f['name']} | {f['drive']} |\n")
idx.append(f"\nPending Drive folders: **{n}**.\n")
open('metodo3d.md','w').write(''.join(idx))
print(tm,tc,n)
