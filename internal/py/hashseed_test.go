package py

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	"github.com/rin2yh/go-fastapi-wasm2go/internal/pylib"
)

// hashFile names the file a child process of TestHashSeed writes its hash to.
const hashFile = "FASTAPI_TEST_HASH_FILE"

// The seed of string hashes must differ between processes: a seed fixed at build time would let an attacker
// prepare colliding keys.
func TestHashSeed(t *testing.T) {
	if path := os.Getenv(hashFile); path != "" {
		if err := os.WriteFile(path, stringHash(t), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var hashes [2][]byte
	for i := range hashes {
		path := t.TempDir() + "/hash"
		cmd := exec.Command(exe, "-test.run=^TestHashSeed$")
		cmd.Env = append(os.Environ(), hashFile+"="+path)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if hashes[i], err = os.ReadFile(path); err != nil {
			t.Fatal(err)
		}
	}
	if bytes.Equal(hashes[0], hashes[1]) {
		t.Errorf("hash('a') is %s in both processes", hashes[0])
	}
}

// stringHash is hash('a') in an interpreter started from a new image.
func stringHash(t *testing.T) []byte {
	t.Helper()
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
	var out bytes.Buffer
	wasi := base.NewWASI(base.WASIConfig{Stdout: &out, Stderr: &out, FS: fsys})
	m, err := image.Start(wasi, nohost{})
	if err != nil {
		t.Fatal(err)
	}
	defer Release(m)
	rc := Exec(m, "import sys\nprint(hash('a'), end='', flush=True)\n")
	_ = wasi.CloseAll()
	if rc != 0 || out.Len() == 0 {
		t.Fatalf("rc %d, got %q", rc, out.String())
	}
	return out.Bytes()
}
