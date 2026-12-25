#!/usr/bin/env python3
"""Builds llaveros.md: category 001 Llaveros across sources. Listing only. Run from fuentes/."""
import json, re, datetime, importlib.util, sys
seed=json.load(open('../../apps/seller/db/seed/catalog.json'))['products']
bn=json.load(open('_raw/blacknet3d-catalog.json'))
src=open('build_blacknet3d.py').read()
BRAND_CATS=eval(re.search(r"BRAND_CATS = (\{.*?\})",src).group(1))
BRAND_WORDS=re.search(r'BRAND_WORDS = r"(.*?)"\n',src).group(1)
COLOR=re.compile(r"multi\s?-?part|multipieza|multi\s?pieza|sin ams|no ams|multicolor|multi\s?color|multicolour|by color|por color",re.I)
KEY=re.compile(r"llavero|keychain|key chain|keyring|porta ?llaves",re.I)
rows=[]  # (name, source, source_ref, licence, evidence, colour, image, link)
for p in seed:
    if p['category']!='llaveros' or p['source']!='Maestro 3D': continue
    lic='yes' if p['licence']=='si' else 'no'
    ev=('Maestro 3D: "Puedes imprimirlo y vender las piezas impresas. Diseño original o genérico: no encontramos marca, personaje ni imagen de terceros."' if lic=='yes' else 'Maestro 3D: personaje/marca de terceros')
    rows.append((p['name'],'Maestro 3D',p['source_ref'],lic,ev,'yes','','',p['code']))
seen={}
for i in bn:
    seen[i['id']]=i
for i in sorted(seen.values(),key=lambda i:i['id'],reverse=True):
    t=i['title'];c=(i['category'] or '').lower()
    if not (c=='llavero' or KEY.search(t)): continue
    brand = c in BRAND_CATS or re.search(BRAND_WORDS,t.lower())
    rows.append((t,'BlackNet3D',i['job_code'],'no' if brand else 'uncertain','brand/character' if brand else 'no licence stated on the public page',
      'yes' if COLOR.search(t) else '', i.get('image') or '', f"https://blacknet3d.com/api/library/download/{i['id']} (login)",None))
# Metodo 3D porta-llaves
t=open('metodo3d/porta-llaves.md',encoding='utf8').read()
for l in t.splitlines():
    if l.startswith('| ') and not l.startswith('| Name') and not l.startswith('|---'):
        c=[x.strip() for x in l.strip('|').split('|')]
        rows.append((c[0],'Método 3D (porta-llaves)',c[1] or 'porta-llaves','uncertain','no licence stated on the site','', '', c[-1],None))
n=84; out=[]
for r in rows:
    if r[8] is None:
        n+=1; r=r[:8]+(f"vtx-001-{n:03d}",)
    else: r=r[:8]+("vtx-001-"+r[8].split('-')[-1],)
    out.append(r)
from collections import Counter
cnt=Counter((r[1],r[3]) for r in out)
L=[f"""# Category 001 — Llaveros (keychains)

Generated {datetime.date.today()} by `build_llaveros.py`. Listing only; nothing downloaded. Code format: **vtx-CCC-NNN** (category 001). Codes vtx-001-001..084 keep the numbering already used by the Seller seed (Maestro 3D); new ones continue from 085 and are provisional until Pablo confirms.

Licence values: `yes` (the source states it), `no` (protected brand/character), `uncertain` (no licence stated; model has no known brand), `not set`.

## Totals
- Models: **{len(out)}**
"""]
for k,v in sorted(cnt.items()): L.append(f"- {k[0]} / {k[1]}: {v}")
L.append("\n## Models\n\n| Code | Name | Source | Source ref | Licence | Evidence | Colour parts | Image | STL link |\n|---|---|---|---|---|---|---|---|---|")
for r in out:
    L.append(f"| {r[8]} | {r[0].replace('|','/')} | {r[1]} | {r[2]} | {r[3]} | {r[4]} | {r[5]} | {r[6]} | {r[7]} |")
open('llaveros.md','w',encoding='utf8').write('\n'.join(L)+'\n')
print(len(out),dict(cnt))
