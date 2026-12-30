package py

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	"github.com/rin2yh/go-fastapi-wasm2go/internal/pylib"
)

// newImage is an image booted on a file system that holds the library.
func newImage(t *testing.T) (base.FS, *Image) {
	t.Helper()
	fsys := base.NewMemFS()
	if err := fsys.MkdirAll("lib", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := fsys.WriteFile("lib/python.zip", pylib.Zip, 0o444); err != nil {
		t.Fatal(err)
	}
	image, err := NewImage(fsys, nil)
	if err != nil {
		t.Fatal(err)
	}
	return fsys, image
}

// run executes source in an interpreter started from image and returns its result and output.
func run(t *testing.T, fsys base.FS, image *Image, source string) (int32, string) {
	t.Helper()
	var out bytes.Buffer
	wasi := base.NewWASI(base.WASIConfig{Stdout: &out, Stderr: &out, FS: fsys})
	m, err := image.Start(wasi, nil)
	if err != nil {
		t.Fatal(err)
	}
	rc := Exec(m, source)
	_ = wasi.CloseAll()
	Release(m)
	return rc, out.String()
}

const hashFile = "FASTAPI_TEST_HASH_FILE"

func stringHash(t *testing.T) string {
	t.Helper()
	fsys, image := newImage(t)
	rc, out := run(t, fsys, image, "print(hash('a'), end='', flush=True)\n")
	if rc != 0 || out == "" {
		t.Fatalf("rc %d, got %q", rc, out)
	}
	return out
}

func TestImage_Start(t *testing.T) {
	t.Run("files it opens do not meet descriptors of the image", func(t *testing.T) {
		fsys, image := newImage(t)
		for range 2 {
			rc, got := run(t, fsys, image, `
import sys, zipfile, importlib.metadata
import starlette.datastructures as d
z = zipfile.ZipFile("/lib/python.zip")
names = z.namelist()
print(d.__spec__.origin, type(d.URL.replace).__name__, len(z.read(names[0])) > 0, importlib.metadata.version("fastapi"))
sys.stdout.flush()
`)
			if want := "built-in cython_function_or_method True 0.170.1\n"; rc != 0 || got != want {
				t.Errorf("rc %d, got %q, want %q", rc, got, want)
			}
		}
	})
	t.Run("string hashes differ between processes", func(t *testing.T) {
		if path := os.Getenv(hashFile); path != "" {
			if err := os.WriteFile(path, []byte(stringHash(t)), 0o600); err != nil {
				t.Fatal(err)
			}
			return
		}
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		path := t.TempDir() + "/hash"
		var log bytes.Buffer
		cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestImage_Start$/^string_hashes_differ_between_processes$")
		cmd.Env = append(os.Environ(), hashFile+"="+path)
		cmd.Stdout, cmd.Stderr = &log, &log
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		here := stringHash(t)
		if err := cmd.Wait(); err != nil {
			t.Fatalf("%v\n%s", err, log.String())
		}
		there, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if here == string(there) {
			t.Errorf("hash('a') is %s in both processes", here)
		}
	})
}
