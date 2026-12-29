package fastapi

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
)

// The seed of str hashes must differ between processes: a fixed one invites hash-flooding attacks.
func TestHashSeedDiffersBetweenProcesses(t *testing.T) {
	const child = "FASTAPIGO_PRINT_HASH"
	if os.Getenv(child) != "" {
		fsys, err := guestFS()
		if err != nil {
			t.Fatal(err)
		}
		m, _, err := newInterpreter(newWASI(fsys), &worker{})
		if err != nil {
			t.Fatal(err)
		}
		if runPython(m, "print('hash', hash('a'), flush=True)") != 0 {
			t.Fatal("the guest failed")
		}
		return
	}
	var seen [][]byte
	for range 2 {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), child+"=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		line, _, _ := bytes.Cut(out, []byte("\n"))
		if !bytes.HasPrefix(line, []byte("hash ")) {
			t.Fatalf("no hash in %q", out)
		}
		seen = append(seen, line)
	}
	if bytes.Equal(seen[0], seen[1]) {
		t.Errorf("both processes print %q", seen[0])
	}
}
