#!/bin/bash
# Builds fastapi.wasm (CPython, pydantic-core and FastAPI, already imported) and translates it to internal/guest.
# Needs git, curl, make, a C compiler, Go 1.27, and rustc 1.100.1. Linux x86-64. About 20 minutes on two cores.
#   build/build.sh          everything
#   build/build.sh wasm     only fastapi.wasm
set -euo pipefail
MODE=${1:-}
HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$(dirname "$HERE"); W=${WORK:-$HERE/work}; mkdir -p "$W/dl"; cd "$W"
PYTHON=3.15.2 PYDANTIC=2.14.3 PYDANTIC_CORE=2.50.4 FASTAPI=0.170.1 WASM2GO=72c98d6eb76e515d2682b9259e1139be979861dc RUST=1.100.1

get() { # url sha256 file
  [ -f "dl/$3" ] || curl -fsSL -o "dl/$3" "$1"
  echo "$2  dl/$3" | sha256sum -c --quiet
}
GH=https://github.com
get $GH/WebAssembly/wasi-sdk/releases/download/wasi-sdk-34/wasi-sdk-34.0-x86_64-linux.tar.gz b761e3a0721dbae9c09a0059e5fdb2bf917d1b4a8a7b430fb3b5aafb0984b2c4 sdk.tgz
get "$GH/astral-sh/python-build-standalone/releases/download/20261026/cpython-3.15.2+20261026-x86_64-unknown-linux-gnu-install_only.tar.gz" 08d4ae9024a7cfbd3b70e559241afa2571cd3208d7bd5f96f88e0080dd4092aa py.tgz
get $GH/bytecodealliance/wasmtime/releases/download/v51.0.0/wasmtime-v51.0.0-x86_64-linux.tar.xz a18020674fac4107f329bc9ed720ea9c88e4b30a61e8a527787bcce051123d32 wt.txz
get https://files.pythonhosted.org/packages/9c/0f/34f9ce4ba701dd0b815033ef94d99b56f66200e578ee6052aa3ac26f064e/pydantic_core-2.50.4.tar.gz aead3b74b68396bf0feab5d57e050b730ded7df55853c1e048a87e00aaf033c6 pc.tgz
for t in "sdk tgz" "py tgz" "wt txz"; do set -- $t; [ -d "$1" ] || { mkdir "$1"; tar xf "dl/$1.$2" -C "$1" --strip-components 1; }; done
export WASI_SDK_PATH=$W/sdk PATH=$W/wt:$W/py/bin:$PATH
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

# pydantic-core. The standard library is rebuilt from source with panic=abort, so no wasm exceptions appear.
RLIB=$W/rs/umb/target/wasm32-wasip1/release/libfastapigo_rust.a
if [ ! -f "$RLIB" ]; then
  SRC=$(rustc --print sysroot)/lib/rustlib/src/rust
  if [ ! -d "$SRC/library" ]; then
    git clone -q --depth 1 --branch $RUST --filter=blob:none --no-checkout $GH/rust-lang/rust rust
    (cd rust && git sparse-checkout set --no-cone /library/ /.gitmodules && git checkout -q && git submodule --quiet update --init --depth 1 library/backtrace)
    mkdir -p "$SRC"; cp -r rust/library "$SRC/"
  fi
  mkdir -p rs/umb/src; tar xf dl/pc.tgz -C rs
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
  (cd rs/umb && RUSTC_BOOTSTRAP=1 PYO3_CONFIG_FILE=$W/rs/pyo3.cfg cargo build --release --target wasm32-wasip1 -Zbuild-std=std,panic_abort)
fi

# Link the guest with CPython's own link command, its main replaced. Only the crate's own object goes in:
# compiler_builtins would take the place of wasi-libc's math functions.
rm -rf obj; mkdir obj; (cd obj && $AR x "$RLIB" && rm -f ./*compiler_builtins*)
cd "$X"; rm -f python.wasm
LINK=$(make -n python.wasm | grep -- '-o python.wasm' | tail -1)
$CC -I. -I../../Include -c "$HERE/main.c" -o "$W/main.o"
eval "${LINK/-o python.wasm Programs\/python.o/-mexec-model=reactor -o $W/guest.wasm $W/main.o} $(ls "$W"/obj/*.o | tr '\n' ' ')"
cd "$W"; sdk/bin/llvm-strip --strip-debug guest.wasm

# The Python library
rm -rf site root; mkdir -p site root/lib root/app
python3 -m pip install -q --disable-pip-version-check --no-compile --no-deps --only-binary=:all: --target site \
  fastapi==$FASTAPI pydantic==$PYDANTIC starlette==1.11.2 anyio==4.16.0 idna==3.22 typing-extensions==4.16.0 \
  typing-inspection==0.4.5 annotated-doc==0.0.7 annotated-types==0.9.0 opentelemetry-api==1.46.2 python-multipart==0.0.37
cp -r rs/pydantic_core-$PYDANTIC_CORE/python/pydantic_core site/
mkdir site/pydantic_core-$PYDANTIC_CORE.dist-info; cp rs/pydantic_core-$PYDANTIC_CORE/PKG-INFO site/pydantic_core-$PYDANTIC_CORE.dist-info/METADATA
cp "$HERE/fastapigo_guest.py" "$HERE/ssl.py" "$X"/build/lib.wasi-wasm32-3.15/_sysconfigdata*.py site/
python3 "$HERE/mkzip.py" root/lib/python.zip cpython/Lib site

# Start Python, import FastAPI, and keep that memory as the module's own.
wasmtime wizer -W unknown-imports-trap=y -S cli=y,inherit-stdin=n,inherit-stdout=y,inherit-stderr=y \
  --init-func fg_wizer --dir root::/ -o fastapi.wasm guest.wasm
ls -l fastapi.wasm
[ "$MODE" != wasm ] || exit 0

# Translate. The limits keep it within 8 GB.
[ -d wasm2go ] || { git clone -q $GH/goccy/wasm2go; git -C wasm2go checkout -q $WASM2GO; git -C wasm2go apply "$HERE/wasm2go-jumptable.patch"; }
(cd wasm2go && go build -o "$W/wasm2go-bin" ./cmd/wasm2go)
cp root/lib/python.zip "$ROOT/internal/pylib/python.zip"
cd "$ROOT"; rm -rf internal/guest
GOGC=30 GOMEMLIMIT=4500MiB "$W/wasm2go-bin" -i "$W/fastapi.wasm" -out-dir internal/guest -pkg guest -import github.com/rin2yh/go-fastapi-wasm2go/internal/guest
