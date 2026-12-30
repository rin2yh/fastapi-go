#!/bin/bash
# Fetches FastAPI's tests and what they import into conformance/work, for go run ./conformance.
# Needs git, curl and Linux x86-64: the bytecode has to come from the baked-in version of Python.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd); W=$HERE/work; mkdir -p "$W/dl"; cd "$W"
# The versions of build/build.sh
FASTAPI=0.170.1 COMMIT=3c09ba28f63082a0ff1ab44ad699596d7f4d3673
GH=https://github.com
PY_URL="$GH/astral-sh/python-build-standalone/releases/download/20261026/cpython-3.15.2+20261026-x86_64-unknown-linux-gnu-install_only.tar.gz"
PY_SHA256=08d4ae9024a7cfbd3b70e559241afa2571cd3208d7bd5f96f88e0080dd4092aa

# Renamed when complete, and named after the checksum: neither a broken nor an older one is taken for it.
PY=$W/py-${PY_SHA256:0:12}
if [ ! -d "$PY" ]; then
  curl -fsSL -o dl/py.tgz "$PY_URL"
  echo "$PY_SHA256  dl/py.tgz" | sha256sum -c --quiet
  rm -rf py.tmp; mkdir py.tmp; tar xf dl/py.tgz -C py.tmp --strip-components 1
  mv py.tmp "$PY"
fi

[ -d fastapi ] || git -c advice.detachedHead=false clone -q --depth 1 --branch $FASTAPI $GH/fastapi/fastapi
[ "$(git -C fastapi rev-parse HEAD)" = $COMMIT ] || { echo "fastapi $FASTAPI is not $COMMIT" >&2; exit 1; }

rm -rf site site.zip tests.txt
"$PY/bin/python3" -m pip install -q --disable-pip-version-check --root-user-action=ignore --require-hashes --no-deps \
  --only-binary=:all: --target site -r "$HERE/requirements.txt"
"$PY/bin/python3" "$HERE/pack.py" site.zip site
ls -l site.zip

# Every test there is, as Python itself collects them: main.go reports those that the interpreter does not get to.
(cd fastapi && PYTEST_DISABLE_PLUGIN_AUTOLOAD=1 PYTHONDONTWRITEBYTECODE=1 PYTHONPATH=docs_src:$W/site:. "$PY/bin/python3" -m pytest \
  -p anyio.pytest_plugin -p inline_snapshot.pytest_plugin -p pytest_codspeed.plugin -p no:cacheprovider \
  -o addopts= -o filterwarnings= \
  --collect-only -q tests scripts/tests) > collected.log || { tail -20 collected.log; exit 1; }
grep '::' collected.log > tests.txt
wc -l tests.txt
