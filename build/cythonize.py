"""Converts the Python modules listed in convert.txt to C with Cython and compiles them for the parts.

usage: cythonize.py WORK convert.txt

Each module becomes WORK/cy/<dotted name with _>.o, position independent, whose PyInit function is named
PyInit_<dotted name with _>. `lazy import` lines become plain imports in the copy Cython reads: Cython does
not parse them yet, and a module imported at build time is in the image either way.
"""
import os, re, subprocess, sys
from concurrent.futures import ThreadPoolExecutor

W, LIST = sys.argv[1:]
X = W + "/cpython/cross-build/wasm32-wasip1"
OUT = W + "/cy"
RUN = "import sys\nfrom Cython.Compiler import Options\nOptions.error_on_unknown_names = False\nfrom Cython.Compiler.Main import setuptools_main\nsys.argv[0] = 'cython'\nsetuptools_main()\n"


def source(mod):
    rel = mod.replace(".", "/")
    for root in (W + "/site", W + "/cpython/Lib"):
        for f in (rel + "/__init__.py", rel + ".py"):
            if os.path.exists(root + "/" + f):
                return root + "/" + f, f
    sys.exit("no source for " + mod)


def convert(mod):
    sym = mod.replace(".", "_")
    obj = OUT + "/" + sym + ".o"
    src, rel = source(mod)
    copy = OUT + "/src/" + rel
    os.makedirs(os.path.dirname(copy), exist_ok=True)
    text = re.sub(r"(?m)^(\s*)lazy (import|from) ", r"\1\2 ", open(src, encoding="utf-8").read())
    if os.path.exists(obj) and os.path.exists(copy) and open(copy, encoding="utf-8").read() == text:
        return
    if os.path.exists(obj):
        os.remove(obj)
    open(copy, "w", encoding="utf-8").write(text)
    c = OUT + "/" + sym + ".c"
    env = dict(os.environ, PYTHONPATH=W + "/cytool")
    r = subprocess.run([sys.executable, "-c", RUN, "-3", "-X", "binding=True", "-X", "annotation_typing=False", "--module-name", mod, copy, "-o", c],
                       env=env, capture_output=True, text=True)
    if r.returncode:
        sys.exit("cython failed for %s:\n%s" % (mod, r.stdout + r.stderr))
    name = re.search(r"PyMODINIT_FUNC PyInit_(\w+)", open(c).read()).group(1)
    r = subprocess.run([W + "/sdk/bin/clang", "--target=wasm32-wasip1", "-fPIC", "-O2", "-w", "-DNDEBUG", "-DPyInit_%s=PyInit_%s" % (name, sym),
                        "-I" + X, "-I" + W + "/cpython/Include", "-c", c, "-o", obj + ".tmp"], capture_output=True, text=True)
    if r.returncode:
        sys.exit("compile failed for %s:\n%s" % (mod, r.stderr))
    os.rename(obj + ".tmp", obj)


os.makedirs(OUT + "/src", exist_ok=True)
mods = open(LIST).read().split()
with ThreadPoolExecutor(os.cpu_count()) as pool:
    list(pool.map(convert, mods))
print(len(mods), "modules converted")
