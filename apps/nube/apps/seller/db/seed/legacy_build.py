"""Genera index.html a partir de template.html + catalogos (llaveros y litofanías).
Uso: python3 build.py   (desde esta carpeta)"""
import json, pathlib
here = pathlib.Path(__file__).parent
data = []
for f in ("catalogo-llaveros.json", "catalogo-litofanias.json"):
    data += json.loads((here / f).read_text(encoding="utf-8"))
html = (here / "template.html").read_text(encoding="utf-8")
html = html.replace("__CATALOG__", json.dumps(data, ensure_ascii=False))
(here / "index.html").write_text(html, encoding="utf-8")
print("index.html listo,", len(data), "productos")
