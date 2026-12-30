package py

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
)

// hashFile names the file the child process of TestHashSeed writes its hash to.
const hashFile = "FASTAPI_TEST_HASH_FILE"

// The seed of string hashes must differ between processes: a seed fixed at build time would let an attacker
// prepare colliding keys.
func TestHashSeed(t *testing.T) {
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
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestHashSeed$")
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
}

// stringHash is hash('a') in an interpreter started from a new image.
func stringHash(t *testing.T) string {
	t.Helper()
	fsys, image := newImage(t)
	rc, out := run(t, fsys, image, "print(hash('a'), end='', flush=True)\n")
	if rc != 0 || out == "" {
		t.Fatalf("rc %d, got %q", rc, out)
	}
	return out
}
