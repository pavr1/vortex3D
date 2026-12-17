#!/usr/bin/env python3
"""Genera apps/nube/sources/repo-tree.json: árbol de pavr1/vortex3D (branch main) para el Directorio.
Uso: python3 tools/gen_repo_tree.py [ref]   (por defecto origin/main). Correr tras cada commit a main y subir el JSON al artifact."""
import json, subprocess, sys, os, datetime
ref = sys.argv[1] if len(sys.argv) > 1 else "origin/main"
out = subprocess.run(["git", "ls-tree", "-r", "-l", "-z", ref], capture_output=True, text=True, check=True).stdout
root, files, total = [], [], 0
for rec in filter(None, out.split("\0")):
    meta, path = rec.split("\t", 1)
    size = int(meta.split()[3])
    ext = path.rsplit(".", 1)[-1].lower() if "." in os.path.basename(path) else ""
    files.append({"path": path, "size": size, "ext": ext}); total += size
    level = root
    parts = path.split("/")
    for d in parts[:-1]:
        n = next((x for x in level if x["type"] == "folder" and x["name"] == d), None)
        if not n:
            n = {"name": d, "type": "folder", "children": []}; level.append(n)
        level = n["children"]
    level.append({"name": parts[-1], "type": "file", "path": path, "size": size, "ext": ext, "repo": True})
def sort(l):
    l.sort(key=lambda x: (x["type"] != "folder", x["name"].lower()))
    for x in l:
        if x["type"] == "folder": sort(x["children"])
sort(root)
res = {"repo": "pavr1/vortex3D", "branch": "main", "generated": datetime.date.today().isoformat(),
       "totalBytes": total, "fileCount": len(files), "tree": root, "files": files}
json.dump(res, open(os.path.join(os.path.dirname(__file__), "..", "apps/nube/sources/repo-tree.json"), "w"), ensure_ascii=False, separators=(",", ":"))
print(len(files), "archivos,", total, "bytes")
