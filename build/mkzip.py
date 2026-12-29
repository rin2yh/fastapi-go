"""Packs the standard library and site-packages as uncompressed bytecode."""
import importlib.util, marshal, os, sys, zipfile
out, lib, site = sys.argv[1:]
SHADOWED = {"ssl.py"}  # site has its own
SKIP = {"test", "tests", "idlelib", "tkinter", "turtledemo", "ensurepip", "lib2to3", "__pycache__", "site-packages", "pydoc_data", "config", "venv", "curses", "_pyrepl", "profiling", "distutils"}
def add(z, root):
    for d, ds, fs in os.walk(root):
        ds[:] = sorted(x for x in ds if x not in SKIP)
        for f in sorted(fs):
            if root == lib and d == root and f in SHADOWED: continue
            p = os.path.join(d, f); rel = os.path.relpath(p, root)
            if f.endswith(".py"):
                src = open(p, "rb").read()
                try: code = compile(src, "/lib/python.zip/" + rel, "exec", dont_inherit=True, optimize=0)
                except SyntaxError: continue
                data = importlib.util.MAGIC_NUMBER + bytes(12) + marshal.dumps(code); rel += "c"
            elif f.endswith((".pyc", ".pyi", ".so", ".typed")): continue
            else: data = open(p, "rb").read()
            z.writestr(zipfile.ZipInfo(rel, (2026, 1, 1, 0, 0, 0)), data)
with zipfile.ZipFile(out, "w", zipfile.ZIP_STORED) as z: add(z, lib); add(z, site)
