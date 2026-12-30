package py

import (
	"bytes"
	"testing"

	"github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	"github.com/rin2yh/go-fastapi-wasm2go/internal/pylib"
)

type nohost struct{}

func (nohost) Poll(*base.Module, int64) int32  { return -2 }
func (nohost) Read(*base.Module, int32)        {}
func (nohost) Send(*base.Module, int32, int32) {}

// An interpreter started from the image has no open file, so a file it opens must not meet a descriptor that
// the image still believes to be open: reading a zip would then read another file's bytes.
func TestStartFromImage(t *testing.T) {
	fsys := base.NewMemFS()
	if err := fsys.MkdirAll("lib", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := fsys.WriteFile("lib/python.zip", pylib.Zip, 0o444); err != nil {
		t.Fatal(err)
	}
	image, err := NewImage(fsys, nohost{})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		var out bytes.Buffer
		wasi := base.NewWASI(base.WASIConfig{Stdout: &out, Stderr: &out, FS: fsys})
		m, err := image.Start(wasi, nohost{})
		if err != nil {
			t.Fatal(err)
		}
		rc := Exec(m, `
import sys, zipfile, importlib.metadata
import starlette.datastructures as d
z = zipfile.ZipFile("/lib/python.zip")
names = z.namelist()
print(d.__spec__.origin, type(d.URL.replace).__name__, len(z.read(names[0])) > 0, importlib.metadata.version("fastapi"))
sys.stdout.flush()
`)
		_ = wasi.CloseAll()
		Release(m)
		if got, want := out.String(), "built-in cython_function_or_method True 0.170.1\n"; rc != 0 || got != want {
			t.Errorf("rc %d, got %q, want %q", rc, got, want)
		}
	}
}
