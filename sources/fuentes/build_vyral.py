#!/usr/bin/env python3
"""Builds vyral.md from _raw/vyral-packs.txt (title|count|driveId), read from the public JS bundle of https://www.vyralstlapp.site/ . Listing only."""
import re,datetime
B=r"lego|pok[eé]mon|bulbasaur|marvel|black panther|dc\b|batman|superman|disney|mario|sonic|goku|dragon ball|one piece|naruto|demon slayer|chainsaw|yu-gi-oh|harry potter|street fighter|mortal kombat|sub-zero|raiden|spawn|chucky|pennywise|jason|funko|anime|games|tv series|cosplay|weapons|minion|grinch|night fury|ghibli|anya|simpson|spongebob|asterix|spaceballs|beetlejuice|toy story|ninjago|monster|backpack|multi-part|rpg|hot dog$"
BRAND=re.compile(r"lego|pok[eé]mon|bulbasaur|marvel|black panther|^dc$|batman|superman|disney|mario|sonic|goku|dragon ball|one piece|naruto|demon slayer|chainsaw|yu-gi-oh|harry potter|street fighter|mortal kombat|sub-zero|raiden|spawn|chucky|pennywise|jason|funko|anime|^games$|tv series|minion|grinch|night fury|ghibli|anya|simpson|spongebob|asterix|spaceballs|beetlejuice|ninjago|^monster$|stitch",re.I)
COL=re.compile(r"multi-?part|multi-?color|ams",re.I)
rows=[l.split('|') for l in open('_raw/vyral-packs.txt',encoding='utf8').read().splitlines()]
out=["# Source: Vyral STL (https://www.vyralstlapp.site/)",f"\nGenerated {datetime.date.today()} by `build_vyral.py`. Listing only; nothing downloaded; no login used.\n",
"## Access\n- The site is a members app (email + password). The catalog (title, file count, Google Drive folder link) is embedded in the public JS bundle, so this list needs no login.\n- Each entry is a Google Drive **folder**, not a single model. Individual models/STL inside each folder are NOT listed yet (needs Drive listing, read-only).\n- No licence text per entry. Rule (Pablo, 2026-12-24): brand/character = `NOT_COM`; nothing stated = `Not_Set`.\n- The big entry \"+90,000 Models\" is one folder with 90,000+ STL organised by category.\n",
f"## Entries ({len(rows)})\n","| # | Title | Files (as stated) | Colour parts | Licence | Drive folder |","|---|---|---|---|---|---|"]
n=nb=0
for i,(t,c,d) in enumerate(rows,1):
    lic='NOT_COM' if BRAND.search(t) else 'Not_Set'; nb+=lic=='NOT_COM'
    out.append(f"| {i} | {t} | {c} | {'yes' if COL.search(t+' '+c) else ''} | {lic} | {('https://drive.google.com/drive/folders/'+d) if d else '(no link in the app)'} |")
out.insert(4,f"- Totals: {len(rows)} entries, NOT_COM {nb}, Not_Set {len(rows)-nb}.\n")
open('vyral.md','w',encoding='utf8').write('\n'.join(out)+'\n')
print(len(rows),nb)
