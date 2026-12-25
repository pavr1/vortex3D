#!/usr/bin/env python3
"""Parses (as data, never executes) the Maestro 3D catalog chunk saved in _raw/maestro3d-chunk.js into _raw/maestro3d-catalog.json
and re-implements the site's licence rule (museum / brand keyword lists read from the same file)."""
import re, json, unicodedata
t = open('_raw/maestro3d-chunk.js', encoding='utf8').read()
def balanced(s, start):
    op = s[start]; cl = {'[':']','{':'}'}[op]; d = 0; q = None; i = start
    while i < len(s):
        ch = s[i]
        if q:
            if ch == '\\': i += 1
            elif ch == q: q = None
        elif ch in '"\'`': q = ch
        elif ch == op: d += 1
        elif ch == cl:
            d -= 1
            if d == 0: return s[start:i+1]
        i += 1
def tojson(s):
    s = re.sub(r'!0', 'true', s); s = re.sub(r'!1', 'false', s); s = s.replace('void 0','null')
    out=[]; i=0; q=None; buf=''
    # quote bare keys outside strings
    res=[]; i=0
    while i < len(s):
        ch=s[i]
        if ch=='"':
            j=i+1
            while s[j]!='"':
                j += 2 if s[j]=='\\' else 1
            res.append(s[i:j+1]); i=j+1; continue
        m=re.match(r'([{,])([A-Za-z_$][\w$]*):', s[i:])
        if m: res.append(m.group(1)+'"'+m.group(2)+'":'); i+=m.end(); continue
        res.append(ch); i+=1
    return json.loads(''.join(res))
h = tojson(balanced(t, t.index('let h=[')+6))
g = tojson(balanced(t, t.index(',g=[')+3)) if ',g=[' in t else None
a = tojson(balanced(t, t.index('let a={')+6)) if False else None
def lst(name_start):
    i = t.index(name_start); return tojson(balanced(t, i+len(name_start)-1))
COLL_LIC = tojson(balanced(t, t.index('let a=')+6))          # collection -> motive (non-commercial)
BRANDS = lst('e=[')    # brand keywords
MUSEUM = lst('t=[')
OVR = tojson(balanced(t, t.index('i={')+2))
def norm(x): return ''.join(c for c in unicodedata.normalize('NFD', x) if not unicodedata.combining(c)).lower()
def licence(m):
    if m['id'] in OVR: return OVR[m['id']]['licenca'], OVR[m['id']]['motivo']
    if m['colecaoId'] in COLL_LIC: return 'pessoal', COLL_LIC[m['colecaoId']]
    if m['colecaoId']=='chaveiros' and re.search('pack', m['titulo'], re.I): return 'pessoal','misto'
    s = norm(f"{m['titulo']} {m['id']}")
    if any(k in s for k in MUSEUM): return 'pessoal','museu'
    if any(k in s for k in BRANDS): return 'pessoal','marca'
    return 'comercial','original'
for m in h: m['licenca'], m['licencaMotivo'] = licence(m)
json.dump({'collections': g, 'models': h}, open('_raw/maestro3d-catalog.json','w'), ensure_ascii=False)
from collections import Counter
print(len(h), Counter(m['licenca'] for m in h), Counter(m['licencaMotivo'] for m in h))
print(sum(1 for m in h if len((m.get('modelo3d') or {}).get('cores') or [])>1))
