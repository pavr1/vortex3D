#!/usr/bin/env python3
"""Regenera apps/manifest.json (lo que lee la pestaña Directorio del panel apps/index.html).

- Lista los archivos versionados en git (git ls-files), con rutas relativas a la RAIZ del repo.
- Excluye: carpetas que empiezan con punto, shared/, el propio manifest y apps/index.html.
- Si nada cambio respecto al manifest actual, no toca el archivo (asi no hay commits vacios).

Uso:  python tools/generar_manifest.py        (desde cualquier carpeta)
"""
import json
import subprocess
import sys
import unicodedata
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
OUT = ROOT / "apps" / "manifest.json"
EXCLUIR_ARCHIVOS = {"apps/manifest.json", "apps/index.html"}
EXCLUIR_CARPETAS = {"shared"}


def archivos_versionados():
    salida = subprocess.run(
        ["git", "-c", "core.quotepath=off", "ls-files", "-z"],
        cwd=ROOT, check=True, capture_output=True,
    ).stdout.decode("utf-8")
    for ruta in filter(None, salida.split("\0")):
        ruta = unicodedata.normalize("NFC", ruta)
        partes = ruta.split("/")
        if ruta in EXCLUIR_ARCHIVOS:
            continue
        if partes[0] in EXCLUIR_CARPETAS or any(p.startswith(".") for p in partes):
            continue
        if not (ROOT / ruta).is_file():  # borrado sin commit, etc.
            continue
        yield ruta


def leer_apps(archivos):
    """Una app = carpeta apps/<id>/ con un app.json (name, description, icon, entry, featured, link).
    El panel arma la pestana Apps con esta lista, sin escribir cada app a mano."""
    apps = []
    for a in archivos:
        partes = a["path"].split("/")
        if len(partes) == 3 and partes[0] == "apps" and partes[2] == "app.json":
            try:
                datos = json.loads((ROOT / a["path"]).read_text(encoding="utf-8"))
            except ValueError:
                print("app.json invalido: " + a["path"], file=sys.stderr)
                continue
            apps.append({"id": partes[1], **datos})
    return apps


def construir():
    raiz = {"children": {}}
    archivos = []
    total = 0
    for ruta in sorted(archivos_versionados()):
        size = (ROOT / ruta).stat().st_size
        ext = Path(ruta).suffix.lstrip(".").lower()
        archivos.append({"path": ruta, "size": size, "ext": ext})
        total += size
        nodo = raiz
        *carpetas, nombre = ruta.split("/")
        for c in carpetas:
            nodo = nodo["children"].setdefault(c, {"children": {}})
        nodo["children"][nombre] = {"path": ruta, "size": size, "ext": ext}

    def a_lista(nodo):
        lista = []
        for nombre in sorted(nodo["children"]):
            hijo = nodo["children"][nombre]
            if "children" in hijo:
                lista.append({"name": nombre, "type": "folder", "children": a_lista(hijo)})
            else:
                lista.append({"name": nombre, "type": "file", **hijo})
        return lista

    return {
        "totalBytes": total,
        "fileCount": len(archivos),
        "apps": leer_apps(archivos),
        "tree": a_lista(raiz),
        "files": archivos,
    }


def main():
    nuevo = construir()
    actual = None
    if OUT.exists():
        try:
            actual = json.loads(OUT.read_text(encoding="utf-8"))
        except ValueError:
            actual = None
    if actual and all(actual.get(k) == nuevo[k] for k in nuevo):
        print("manifest sin cambios (%d archivos)" % nuevo["fileCount"])
        return 0
    nuevo = {"generated": date.today().isoformat(), **nuevo}
    OUT.write_text(json.dumps(nuevo, ensure_ascii=False, indent=1) + "\n", encoding="utf-8", newline="\n")
    print("manifest actualizado: %d archivos, %d bytes" % (nuevo["fileCount"], nuevo["totalBytes"]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
