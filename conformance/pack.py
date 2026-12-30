"""Packs the test dependencies as uncompressed bytecode: pack.py site.zip installed-packages.

Extension modules are left out, so packages use their pure Python versions where they have one."""
import importlib.util, marshal, os, sys, warnings, zipfile
out, site = sys.argv[1:]
# opentelemetry-sdk reads the bits of a float with ctypes, which WASI does not have.
IEEE_754 = "opentelemetry/sdk/metrics/_internal/exponential_histogram/mapping/ieee_754.py"
USES, INSTEAD = b"c_uint64.from_buffer(c_double(value)).value", b"int.from_bytes(__import__('struct').pack('>d', value))"
warnings.simplefilter("ignore")
with zipfile.ZipFile(out, "w", zipfile.ZIP_STORED) as z:
    for d, ds, fs in os.walk(site):
        ds[:] = sorted(x for x in ds if x not in {"__pycache__", "bin", "tests", "test"})
        for f in sorted(fs):
            p = os.path.join(d, f); rel = os.path.relpath(p, site)
            data = open(p, "rb").read()
            if f.endswith((".so", ".pyi", ".pyc")): continue
            if rel == IEEE_754:
                assert USES in data
                data = data.replace(b"from ctypes import c_double, c_uint64\n", b"\n").replace(USES, INSTEAD)
            if f.endswith(".py"):
                try: code = compile(data, "/site.zip/" + rel, "exec", dont_inherit=True, optimize=0)
                except SyntaxError: continue
                data = importlib.util.MAGIC_NUMBER + bytes(12) + marshal.dumps(code); rel += "c"
            z.writestr(zipfile.ZipInfo(rel, (2026, 1, 1, 0, 0, 0)), data)
