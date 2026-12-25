"""Genera db/seed/catalog.json (fuente de la base de datos) a partir de
Vortex 3D/sources/Catalogo/<modelo>/info.txt y de los JSON de litofanías.
Uso (desde esta carpeta): python3 build_seed.py
Los códigos vtx-01-### ya asignados NUNCA cambian: los 62 comerciales conservan su número
y los demás continúan la numeración."""
import json, os, re, pathlib
here = pathlib.Path(__file__).parent
CAT = here.parents[3] / "sources" / "Catalogo"            # Vortex 3D/sources/Catalogo
old = json.loads((here / "catalogo-llaveros.json").read_text(encoding="utf-8"))
code_of = {x["slug"]: x["code"] for x in old}
img_of = {x["slug"]: f"img/{x['slug']}.webp" for x in old}

def desc(name):
    n = name.lower()
    kind = "articulado" if "articulad" in n else "flexible" if "flexible" in n else "con movimiento"
    return f"Llavero {kind} de 6 cm impreso en 3D, a todo color y listo para usar."

products = []
nonsell = []
for f in sorted(os.listdir(CAT)):
    p = CAT / f / "info.txt"
    if not p.is_file():
        continue
    t = p.read_text(encoding="utf-8")
    slug = re.search(r"Referencia: (\S+)", t).group(1)
    name = re.search(r"Nombre: (.+)", t).group(1)
    sellable = "USO COMERCIAL: SÍ" in t
    colors = [h.upper() for h in re.findall(r"(#[0-9A-Fa-f]{6})\n(?:PLA\n)?<?\d+%", t)]
    item = {"category": "llaveros", "name": name, "description": desc(name), "colors": colors,
            "sellable": sellable, "licence": "si" if sellable else "no", "source": "Maestro 3D",
            "source_ref": slug, "source_path": f"Vortex 3D/sources/Catalogo/{f}", "featured": False}
    if sellable:
        item["code"] = code_of[slug]; item["image"] = img_of[slug]; item["images"] = [img_of[slug]]
        products.append(item)
    else:
        item["image"] = None; item["images"] = []; nonsell.append(item)
products.sort(key=lambda x: x["code"])
for i, it in enumerate(sorted(nonsell, key=lambda x: x["name"].lower()), start=len(products) + 1):
    it["code"] = f"vtx-01-{i:03d}"; products.append(it)
for slug in ("chaveiros-golden-retrivier-articulado", "chaveiros-abelha-articulada",
             "chaveiros-articulating-axolotl", "chaveiros-cachorrinho-articulado", "chaveiros-tigre-articulado"):
    for it in products:
        if it["source_ref"] == slug: it["featured"] = True

for x in json.loads((here / "catalogo-litofanias.json").read_text(encoding="utf-8")):
    lamp = x["slug"].startswith("lamp")
    products.append({
        "code": x["code"], "category": "litofanias", "name": x["name"], "title": x.get("title"),
        "description": x.get("description") or (("Lámpara" if lamp else "Panel") + f" de {x['size']} con tu foto y luz LED, hecha a pedido."),
        "size_label": x["size"], "price": x["price"], "colors": [], "facts": x.get("facts"),
        "image": f"img/{x.get('img', x['slug'])}.webp", "images": [f"img/{x.get('img', x['slug'])}.webp"], "illustrative": bool(x.get("ilus")),
        "sellable": True, "licence": "si", "source": "Vortex 3D", "source_ref": None, "source_path": None,
        "featured": x["code"] == "vtx-02-001"})

catalog = {
  "settings": {"brand": "Vortex 3D", "whatsapp": "50688443317", "free_shipping_min": 10000, "shipping_fee": 4000, "currency": "CRC",
               "made_to_order_min_days": 4, "page_size": 24},
  "categories": [
    {"code": "01", "slug": "llaveros", "name": "Llaveros", "sort": 1,
     "description": "Llaveros de 6 cm, articulados y flexibles.",
     "made_to_order": False, "lead_days": 0, "notice": None,
     "tiers": [{"min_qty": 1, "unit_price": 3000}, {"min_qty": 2, "unit_price": 2500}, {"min_qty": 4, "unit_price": 2000}],
     "media": []},
    {"code": "02", "slug": "litofanias", "name": "Litofanías", "sort": 2,
     "description": "Tu foto hecha luz. Personalizadas, a pedido.",
     "made_to_order": True, "lead_days": 4,
     "notice": "Cada litofanía es personalizada: se imprime después de que pedís y tarda mínimo 4 días.",
     "tiers": [],
     "media": [{"path": f"img/lito-{i}.webp", "caption": "Ejemplo real de litofanía encendida", "illustrative": False} for i in (1, 4, 3, 2, 5)]},
  ],
  "products": products,
}
(here / "catalog.json").write_text(json.dumps(catalog, ensure_ascii=False, indent=1), encoding="utf-8")
print(len(products), "productos;", sum(1 for p in products if p["sellable"]), "vendibles")
