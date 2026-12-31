#!/bin/bash
# Builds the parts and translates each to Go under internal/parts:
#   h        CPython
#   p        pydantic-core
#   c0..c3   the Python modules of convert.txt (FastAPI, Starlette, pydantic, the standard library), converted
#            to C by Cython
# Each part is a wasm module of its own and a Go module of its own; internal/link joins them in one memory.
# Needs git, curl, make, a C compiler, Go 1.27, rustc 1.100.1, and wasmtime. Linux x86-64, 16 GB. About 90 minutes on four cores.
#   build/build.sh          everything
#   build/build.sh wasm     only the wasm modules
set -euo pipefail
MODE=${1:-}
HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$(dirname "$HERE"); W=${WORK:-$HERE/work}; mkdir -p "$W/dl"; cd "$W"
PYTHON=3.15.2 PYDANTIC=2.14.3 PYDANTIC_CORE=2.50.4 FASTAPI=0.170.1 CYTHON=3.3.2 PARTS=4 WASM2GO=72c98d6eb76e515d2682b9259e1139be979861dc RUST=1.100.1

get() { # url sha256 file
  [ -f "dl/$3" ] || curl -fsSL -o "dl/$3" "$1"
  echo "$2  dl/$3" | sha256sum -c --quiet
}
GH=https://github.com
get $GH/WebAssembly/wasi-sdk/releases/download/wasi-sdk-34/wasi-sdk-34.0-x86_64-linux.tar.gz b761e3a0721dbae9c09a0059e5fdb2bf917d1b4a8a7b430fb3b5aafb0984b2c4 sdk.tgz
get "$GH/astral-sh/python-build-standalone/releases/download/20261026/cpython-3.15.2+20261026-x86_64-unknown-linux-gnu-install_only.tar.gz" 08d4ae9024a7cfbd3b70e559241afa2571cd3208d7bd5f96f88e0080dd4092aa py.tgz
get https://files.pythonhosted.org/packages/9c/0f/34f9ce4ba701dd0b815033ef94d99b56f66200e578ee6052aa3ac26f064e/pydantic_core-2.50.4.tar.gz aead3b74b68396bf0feab5d57e050b730ded7df55853c1e048a87e00aaf033c6 pc.tgz
for t in "sdk tgz" "py tgz"; do set -- $t; [ -d "$1" ] || { mkdir "$1"; tar xf "dl/$1.$2" -C "$1" --strip-components 1; }; done
export WASI_SDK_PATH=$W/sdk PATH=$W/py/bin:$PATH
CC="$W/sdk/bin/clang --target=wasm32-wasip1 -O2" AR=$W/sdk/bin/llvm-ar

# zlib
[ -d zlib ] || git clone -q --depth 1 --branch v1.3.1 $GH/madler/zlib
mkdir -p zl; cp zlib/zlib.h zlib/zconf.h zl/
for f in adler32 crc32 deflate infback inffast inflate inftrees trees zutil compress uncompr; do $CC -DHAVE_UNISTD_H -c zlib/$f.c -o zl/$f.o; done
rm -f zl/libz.a; $AR rcs zl/libz.a zl/*.o

# CPython
X=$W/cpython/cross-build/wasm32-wasip1
if [ ! -f "$X/libpython3.15.a" ]; then
  git clone -q --depth 1 --branch v$PYTHON $GH/python/cpython
  mkdir -p log; (cd cpython && python3 Platforms/WASI build --quiet --logdir "$W/log" -- --disable-test-modules --with-hash-algorithm=siphash13)
  printf '*static*\nzlib zlibmodule.c -I%s %s\n_interpreters _interpretersmodule.c\n_interpqueues _interpqueuesmodule.c\n' "$W/zl" "$W/zl/libz.a" > "$X/Modules/Setup.local"
  make -C "$X" -j"$(nproc)" python.wasm libpython3.15.a > log/make.log 2>&1
fi

# pydantic-core, position independent. The standard library is rebuilt from source with panic=abort, so no wasm
# exceptions appear.
RLIB=$W/rs/pic/wasm32-wasip1/release/libfastapigo_rust.a
if [ ! -f "$RLIB" ]; then
  SRC=$(rustc --print sysroot)/lib/rustlib/src/rust
  if [ ! -d "$SRC/library" ]; then
    git clone -q --depth 1 --branch $RUST --filter=blob:none --no-checkout $GH/rust-lang/rust rust
    (cd rust && git sparse-checkout set --no-cone /library/ /.gitmodules && git checkout -q && git submodule --quiet update --init --depth 1 library/backtrace)
    mkdir -p "$SRC"; cp -r rust/library "$SRC/"
  fi
  rm -rf rs/umb rs/pydantic_core-$PYDANTIC_CORE; mkdir -p rs/umb/src; tar xf dl/pc.tgz -C rs
  sed -i 's/crate-type = \["cdylib", "rlib"\]/crate-type = ["rlib"]/' rs/pydantic_core-$PYDANTIC_CORE/Cargo.toml
  cp rs/pydantic_core-$PYDANTIC_CORE/Cargo.lock rs/umb/
  echo 'extern crate _pydantic_core as _;' > rs/umb/src/lib.rs
  cat > rs/umb/Cargo.toml <<EOF
[package]
name = "fastapigo_rust"
version = "0.0.0"
edition = "2024"
[lib]
path = "src/lib.rs"
crate-type = ["staticlib"]
[dependencies]
pydantic-core = { path = "../pydantic_core-$PYDANTIC_CORE" }
[workspace]
[profile.release]
opt-level = 3
lto = "fat"
codegen-units = 1
panic = "abort"
EOF
  printf '%s\n' implementation=CPython version=3.15 shared=false abi3=false lib_name=python3.15 pointer_width=32 build_flags= suppress_build_script_link_lines=true > rs/pyo3.cfg
  (cd rs/umb && RUSTFLAGS="-C relocation-model=pic" CARGO_TARGET_DIR=$W/rs/pic RUSTC_BOOTSTRAP=1 PYO3_CONFIG_FILE=$W/rs/pyo3.cfg cargo build --release --target wasm32-wasip1 -Zbuild-std=std,panic_abort)
fi

# The Python library
rm -rf site root; mkdir -p site root/lib root/app
python3 -m pip install -q --disable-pip-version-check --no-compile --no-deps --only-binary=:all: --target site \
  fastapi==$FASTAPI pydantic==$PYDANTIC starlette==1.11.2 anyio==4.16.0 idna==3.22 typing-extensions==4.16.0 \
  typing-inspection==0.4.5 annotated-doc==0.0.7 annotated-types==0.9.0 opentelemetry-api==1.46.2 python-multipart==0.0.37
cp -r rs/pydantic_core-$PYDANTIC_CORE/python/pydantic_core site/
mkdir site/pydantic_core-$PYDANTIC_CORE.dist-info; cp rs/pydantic_core-$PYDANTIC_CORE/PKG-INFO site/pydantic_core-$PYDANTIC_CORE.dist-info/METADATA
cp "$HERE/fastapigo_guest.py" "$HERE/ssl.py" "$X"/build/lib.wasi-wasm32-3.15/_sysconfigdata*.py site/
python3 "$HERE/mkzip.py" root/lib/python.zip cpython/Lib site

# The translator, with the part support and the tool that writes the joining code.
[ -d wasm2go ] || { git clone -q $GH/goccy/wasm2go; git -C wasm2go checkout -q $WASM2GO
  git -C wasm2go apply "$HERE/wasm2go-jumptable.patch" "$HERE/wasm2go-parts.patch"; }
(cd wasm2go && go build -o "$W/wasm2go-bin" ./cmd/wasm2go && go build -o "$W/glue-bin" ./cmd/glue)

# The converted modules, grouped into parts.
if [ ! -d cytool ]; then
  python3 -m pip install -q --disable-pip-version-check --root-user-action ignore --only-binary=:all: --target cytool.tmp cython==$CYTHON
  patch -s -p0 -d cytool.tmp < "$HERE/cython-coroutine.patch"
  mv cytool.tmp cytool
fi
python3 "$HERE/cythonize.py" "$W" "$HERE/convert.txt"
python3 "$HERE/parts.py" "$W" "$HERE/convert.txt" $PARTS "$ROOT/internal/link/mods_gen.go"
SO="$W/sdk/bin/clang --target=wasm32-wasip1 -shared -nostdlib -Wl,--no-entry -Wl,--unresolved-symbols=import-dynamic"
NAMES="p"
for i in $(seq 0 $((PARTS - 1))); do
  # shellcheck disable=SC2046
  $SO $(cat parts/c$i.exp) -o parts/c$i.so @parts/c$i.lst
  NAMES="$NAMES c$i"
done
# Only the crate's own objects go in: compiler_builtins would take the place of the host's math functions.
rm -rf obj; mkdir obj; (cd obj && $AR x "$RLIB" && rm -f ./*compiler_builtins*)
$SO -Wl,--export=PyInit__pydantic_core -o parts/p.so obj/*.o

# The host: CPython with its own link command, its main replaced, exporting its API, its table, and what the parts import.
cd "$X"; LINK=$(make -n -W Programs/python.o python.wasm | grep -- '-o python.wasm' | tail -1)
$CC -I. -I../../Include -c "$HERE/main.c" -o "$W/main.o"
EXPORTS="-Wl,--export-dynamic -Wl,--export-table -Wl,--growable-table -Wl,--export=__stack_pointer -Wl,--export=calloc"
# shellcheck disable=SC2046
EXPORTS="$EXPORTS $("$W/glue-bin" -needs $(for n in $NAMES; do echo "$W/parts/$n.so"; done))"
eval "${LINK/-o python.wasm Programs\/python.o/-mexec-model=reactor $EXPORTS -o $W/parts/h.wasm $W/main.o}"
cd "$W"; for f in parts/h.wasm parts/*.so; do sdk/bin/llvm-strip --strip-debug "$f"; done
ls -l parts/h.wasm parts/*.so
[ "$MODE" != wasm ] || exit 0

# Translate, two parts at a time. The limits keep each within 4.5 GB.
cp root/lib/python.zip "$ROOT/internal/pylib/python.zip"
cd "$ROOT"; rm -rf internal/parts; mkdir -p internal/parts
MOD=github.com/rin2yh/go-fastapi-wasm2go/internal/parts
translate() { # name file extra-environment
  (cd internal/parts && env $3 W2G_EXACT_EXPORTS=1 GOGC=30 GOMEMLIMIT=4500MiB "$W/wasm2go-bin" -i "$W/parts/$2" -out-dir "$1" -pkg "$1" -import "$MOD/$1" > "$W/log/wasm2go-$1.log" 2>&1) ||
    { tail -5 "$W/log/wasm2go-$1.log"; return 1; }
  printf 'module %s/%s\n\ngo 1.27\n' "$MOD" "$1" > "internal/parts/$1/go.mod"
}
mkdir -p "$W/log"
translate h h.wasm W2G_UNUSED=1 &
for n in $NAMES; do
  while [ "$(jobs -rp | wc -l)" -ge 2 ]; do wait -n; done
  translate "$n" "$n.so" W2G_NO_CTOR=1 &
done
wait
for n in h $NAMES; do [ -f "internal/parts/$n/go.mod" ] || { echo "the translation of $n failed"; exit 1; }; done

# The joining code.
# shellcheck disable=SC2046
"$W/glue-bin" "$W/parts/h.wasm" "$MOD/h" internal/link $(for n in $NAMES; do echo "$n=$W/parts/$n.so=$MOD/$n=internal/parts/$n"; done)
gofmt -w internal/link internal/parts/*/glue_gen.go
du -sm internal/parts/*
