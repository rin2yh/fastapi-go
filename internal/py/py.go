// Package py starts the Python interpreter: CPython joined with the separately translated parts.
package py

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/rin2yh/go-fastapi-wasm2go/internal/link"
	h "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h"
	"github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
)

// prelude makes the converted packages importable and lets inspect see converted functions as functions.
const prelude = `import sys
BuiltinImporter = sys.meta_path[0]
ModuleSpec = type(sys.__spec__)
class _Packages:
    names = frozenset((%s))
    @classmethod
    def find_spec(cls, name, path=None, target=None):
        if name in cls.names:
            s = ModuleSpec(name, BuiltinImporter, origin="built-in", is_package=True)
            s.submodule_search_locations.append("/lib/python.zip/" + name.replace(".", "/"))
            return s
sys.meta_path.insert(0, _Packages)
import inspect
_f = inspect.isfunction
inspect.isfunction = lambda o: _f(o) or type(o).__name__ == "cython_function_or_method"
`

// settle imports FastAPI and leaves the interpreter at rest: an image of it must hold no open file, because
// an interpreter started from the image has none. The metadata finder keeps the library's zip open until its
// cache is cleared.
const settle = `import fastapigo_guest, gc, importlib, os
importlib.invalidate_caches()
gc.collect()
for fd in range(3, 64):
    try:
        os.fstat(fd)
    except OSError:
        continue
    if not (os.fstat(fd).st_mode & 0o170000 == 0o040000):
        raise RuntimeError("file descriptor %d is still open" % fd)
gc.freeze()
`

func cstr(m *base.Module, s string) int32 {
	p := h.X_fg_alloc(m, int32(len(s)+1))
	copy(h.Memory(m)[uint32(p):], s+"\x00")
	return p
}

// Exec runs source in __main__ and returns 0 when it ended without an exception.
func Exec(m *base.Module, source string) int32 { return h.X_fg_exec(m, cstr(m, source)) }

// Memory is the interpreter's memory.
func Memory(m *base.Module) []byte { return h.Memory(m) }

// mappings holds the memory mapped for each interpreter started from an image.
var mappings sync.Map

// Release gives the interpreter's memory back. Nothing may use the interpreter afterwards.
func Release(m *base.Module) {
	if mem, ok := mappings.LoadAndDelete(m); ok {
		_ = base.UnmapMemory(mem.([]byte))
		return
	}
	h.ReleaseMemory(m)
}

// boot starts Python with the converted parts joined to it and FastAPI imported.
func boot(wasi *base.WasiStubs, host base.HostImports) (*base.Module, *link.Linked) {
	m := h.NewWithWASI(wasi, host)
	h.X__initialize(m)
	l := link.Link(m)
	for _, name := range slices.Sorted(maps.Keys(link.Modules)) {
		slot, ok := l.Slots[link.Modules[name]]
		if !ok || h.X_PyImport_AppendInittab(m, cstr(m, name), slot) != 0 {
			panic("fastapi: no converted module " + name)
		}
	}
	if h.X_fg_init(m) != 0 {
		panic("fastapi: Python did not start")
	}
	var names strings.Builder
	for _, p := range link.Packages {
		fmt.Fprintf(&names, "%q, ", p)
	}
	if Exec(m, fmt.Sprintf(prelude, names.String())) != 0 || Exec(m, settle) != 0 {
		panic("fastapi: FastAPI did not load")
	}
	return m, l
}

// memoryCeiling is the address space reserved for one interpreter's memory.
const memoryCeiling = 1 << 30

// Image is one interpreter with FastAPI imported, kept so that every interpreter starts from it.
type Image struct {
	image *base.SharedImage
	bases []int32
}

// NewImage boots an interpreter on fsys and keeps its memory. host is not called.
func NewImage(fsys base.FS, host base.HostImports) (*Image, error) {
	s := &Image{}
	s.image = base.NewSharedSnapshot(func() (*base.Module, error) {
		wasi := base.NewWASI(base.WASIConfig{FS: fsys})
		m, l := boot(wasi, host)
		s.bases = l.Bases
		return m, wasi.CloseAll()
	})
	return s, s.image.Err()
}

// Start starts an interpreter from the image.
func (s *Image) Start(wasi *base.WasiStubs, host base.HostImports) (*base.Module, error) {
	mem, err := s.image.Memory(memoryCeiling)
	if err != nil {
		return nil, err
	}
	m := h.NewFromSnapshot(wasi, host, mem, s.image.Size(), s.image.Globals())
	mappings.Store(m, mem)
	link.Relink(m, s.bases)
	return m, nil
}
