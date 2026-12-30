// Command conformance runs FastAPI's own test suite inside the translated interpreter and sorts the
// outcome into passed, failed and out of scope. Prepare its files with conformance/setup.sh first.
//
//	go run ./conformance                           the whole suite, and rewrites RESULTS.md
//	go run ./conformance tests/test_application.py some files
//
// The output of the tests that failed goes to conformance/work/failures.txt.
//
// Every test file gets an interpreter of its own, so a trap costs one test and not the run.
package main

import (
	"bytes"
	"cmp"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	"github.com/rin2yh/go-fastapi-wasm2go/internal/py"
	"github.com/rin2yh/go-fastapi-wasm2go/internal/pylib"
)

// event is what guest.py reports.
type event struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	When    string `json:"when"`
	Outcome string `json:"outcome"`
	Text    string `json:"text"`
	Code    int    `json:"code"`
}

// test is the final state of one test, or of a file that could not be collected.
type test struct {
	id, outcome, text string
}

const (
	passed  = "passed"
	failed  = "failed"
	skipped = "skipped"
)

// host is the guest's imports. Only send is used: guest.py replaces what would poll.
type host struct{ events chan event }

func (host) Poll(*base.Module, int64) int32 { return -2 }
func (host) Read(*base.Module, int32)       {}
func (h host) Send(m *base.Module, p, n int32) {
	var e event
	if err := json.Unmarshal(py.Memory(m)[uint32(p):][:n], &e); err != nil {
		panic(err)
	}
	h.events <- e
}

func main() {
	log.SetFlags(0)
	dir := flag.String("dir", "conformance", "directory of guest.py, known.tsv and work")
	jobs := flag.Int("j", runtime.GOMAXPROCS(0), "interpreters to run at a time")
	limit := flag.Duration("timeout", 3*time.Minute, "time allowed for one test")
	flag.Parse()
	if err := run(*dir, *jobs, *limit, flag.Args()); err != nil {
		log.Fatal(err)
	}
}

func run(dir string, jobs int, limit time.Duration, only []string) error {
	repo := filepath.Join(dir, "work", "fastapi")
	files := only
	if len(files) == 0 {
		var err error
		if files, err = testFiles(repo); err != nil {
			return err
		}
	}
	known, err := readKnown(filepath.Join(dir, "known.tsv"))
	if err != nil {
		return err
	}
	source, err := os.ReadFile(filepath.Join(dir, "guest.py"))
	if err != nil {
		return err
	}

	queue := make(chan string)
	var mu sync.Mutex
	var tests []test
	var errs []error
	var wg sync.WaitGroup
	for range min(jobs, len(files)) {
		// Tests write files, so each interpreter running at the same time has its own.
		fsys, err := guestFiles(dir, repo)
		if err != nil {
			return err
		}
		wg.Go(func() {
			for f := range queue {
				got, err := runFile(fsys, string(source), f, limit)
				mu.Lock()
				tests = append(tests, got...)
				if err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", f, err))
				}
				mu.Unlock()
			}
		})
	}
	for _, f := range files {
		queue <- f
	}
	close(queue)
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}

	if tests, err = addMissing(filepath.Join(dir, "work", "tests.txt"), files, tests); err != nil {
		return err
	}
	slices.SortFunc(tests, func(a, b test) int { return cmp.Compare(a.id, b.id) })
	r := sortOut(tests, known)
	var output strings.Builder
	for _, t := range tests {
		if t.outcome == failed {
			fmt.Fprintf(&output, "--- %s\n%s\n", t.id, t.text)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "work", "failures.txt"), []byte(output.String()), 0o644); err != nil {
		return err
	}
	fmt.Println(r.summary())
	if len(only) == 0 {
		if err := os.WriteFile(filepath.Join(dir, "RESULTS.md"), []byte(r.markdown()), 0o644); err != nil {
			return err
		}
		for _, k := range known {
			if !k.used {
				errs = append(errs, fmt.Errorf("known.tsv: nothing fails for %s any more", k.pattern))
			}
		}
	}
	// A pattern that also covers passing tests would hide it when they break.
	for _, t := range tests {
		if t.outcome != passed {
			continue
		}
		for _, k := range known {
			if match(k.pattern, t.id) {
				errs = append(errs, fmt.Errorf("known.tsv: %s covers %s, which passes", k.pattern, t.id))
			}
		}
	}
	for _, t := range r.unknown {
		errs = append(errs, fmt.Errorf("no reason in known.tsv: %s", t.id))
	}
	return errors.Join(errs...)
}

func testFiles(repo string) ([]string, error) {
	var files []string
	for _, root := range []string{"tests", "scripts/tests"} {
		err := filepath.WalkDir(filepath.Join(repo, root), func(p string, e fs.DirEntry, err error) error {
			if err == nil && strings.HasPrefix(e.Name(), "test_") && strings.HasSuffix(p, ".py") {
				rel, _ := filepath.Rel(repo, p)
				files = append(files, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			return nil, fmt.Errorf("run conformance/setup.sh first: %w", err)
		}
	}
	return files, nil
}

// addMissing adds the tests that exist and that the interpreter did not run, as failures. A file that
// could not be loaded gives its error to its tests.
func addMissing(name string, files []string, tests []test) ([]test, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("run conformance/setup.sh first: %w", err)
	}
	seen := map[string]test{}
	for _, t := range tests {
		seen[t.id] = t
	}
	for id := range strings.Lines(string(b)) {
		id = strings.TrimSuffix(id, "\n")
		file, _, _ := strings.Cut(id, "::")
		if _, ok := seen[id]; ok || !slices.Contains(files, file) {
			continue
		}
		t := test{id, failed, "not collected"}
		if whole, ok := seen[file]; ok {
			t.outcome, t.text = whole.outcome, whole.text
			tests = slices.DeleteFunc(tests, func(t test) bool { return t.id == file })
		}
		tests = append(tests, t)
	}
	return tests, nil
}

func guestFiles(dir, repo string) (*base.MemFS, error) {
	site, err := os.ReadFile(filepath.Join(dir, "work", "site.zip"))
	if err != nil {
		return nil, fmt.Errorf("run conformance/setup.sh first: %w", err)
	}
	fsys := base.NewMemFS()
	err = errors.Join(
		fsys.MkdirAll("app", 0o755), fsys.MkdirAll("tmp", 0o777), fsys.WriteFile("dev/null", nil, 0o666),
		fsys.WriteFile("lib/python.zip", pylib.Zip, 0o444), fsys.WriteFile("site.zip", site, 0o444),
	)
	for _, root := range []string{"tests", "docs_src", "scripts", "docs/en/docs/img", "pyproject.toml"} {
		err = errors.Join(err, filepath.WalkDir(filepath.Join(repo, root), func(p string, e fs.DirEntry, err error) error {
			if err != nil || !e.Type().IsRegular() {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(repo, p)
			return fsys.WriteFile("repo/"+filepath.ToSlash(rel), b, 0o644)
		}))
	}
	return fsys, err
}

// runFile runs one test file, again without the tests already done when the interpreter trapped.
func runFile(fsys base.FS, source, file string, limit time.Duration) ([]test, error) {
	done := map[string]*test{}
	for {
		job, err := json.Marshal(map[string]any{"file": file, "skip": slices.Sorted(maps.Keys(done))})
		if err != nil {
			return nil, err
		}
		literal, err := json.Marshal(string(job)) // a JSON string is a Python string too
		if err != nil {
			return nil, err
		}
		events := make(chan event)
		var out bytes.Buffer
		traps := make(chan any, 1)
		go func() {
			defer close(events)
			traps <- execute(fsys, host{events}, &out, "JOB = "+string(literal)+"\n"+source)
		}()

		var current *test
		ended := false
		why := ""
		timer := time.NewTimer(limit)
		for open := true; open; {
			var e event
			select {
			case e, open = <-events:
			case <-timer.C:
				// The goroutine cannot be stopped. Draining lets it end if the test ever does.
				go func() {
					for range events {
					}
				}()
				why, open = fmt.Sprintf("no end after %v", limit), false
			}
			if !open {
				break
			}
			switch e.Kind {
			case "collect":
				done[e.ID] = &test{e.ID, e.Outcome, e.Text}
			case "start":
				timer.Reset(limit)
				current = &test{id: e.ID}
				done[e.ID] = current
			case "report":
				// Setup, call and teardown each report: the first that did not pass counts.
				// Without a report of its teardown a test did not pass.
				if current.outcome == "" && (e.Outcome != passed || e.When == "teardown") {
					current.outcome, current.text = e.Outcome, e.Text
				}
			case "end":
				ended = true
				if current != nil && current.outcome == "" {
					current.outcome, current.text = failed, fmt.Sprintf("pytest ended with %d during the test", e.Code)
				}
				// 0: passed, 1: some failed, 2: a collection error, 5: nothing to run
				if !slices.Contains([]int{0, 1, 2, 5}, e.Code) {
					done[file] = &test{file, failed, fmt.Sprintf("pytest ended with %d\n%s", e.Code, out.String())}
				}
			}
		}
		timer.Stop()
		if ended {
			return values(done), nil
		}
		if why == "" {
			why = fmt.Sprintf("the interpreter ended: %v\n%s", <-traps, out.String())
		}
		if current == nil {
			done[file] = &test{file, failed, why}
			return values(done), nil
		}
		current.outcome, current.text = failed, why
	}
}

func values(done map[string]*test) []test {
	var tests []test
	for _, t := range done {
		tests = append(tests, *t)
	}
	return tests
}

func execute(fsys base.FS, h host, out io.Writer, source string) (trap any) {
	wasi := base.NewWASI(base.WASIConfig{Stdout: out, Stderr: out, FS: fsys})
	var m *base.Module
	defer func() {
		trap = recover()
		_ = wasi.CloseAll()
		if m != nil {
			py.Release(m)
		}
	}()
	image, err := booted(fsys)
	if err != nil {
		panic(err)
	}
	if m, err = image.Start(wasi, h); err != nil {
		panic(err)
	}
	py.Exec(m, source)
	return nil
}

// A reason explains the failures of the tests that match a pattern.
type reason struct {
	scope, why, pattern string
	used                bool
}

const outOfScope = "対象外"

// readKnown reads known.tsv: 対象外 or 失敗, the reason, and a pattern of test ids where * is anything.
func readKnown(name string) ([]*reason, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var known []*reason
	for i, line := range strings.Split(string(b), "\n") {
		if line == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 || f[0] != outOfScope && f[0] != "失敗" {
			return nil, fmt.Errorf("%s:%d: want 対象外 or 失敗, a reason and a pattern", name, i+1)
		}
		known = append(known, &reason{scope: f[0], why: f[1], pattern: f[2]})
	}
	return known, nil
}

func match(pattern, id string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == id
	}
	rest, ok := strings.CutPrefix(id, parts[0])
	if !ok {
		return false
	}
	last := len(parts) - 1
	for _, p := range parts[1:last] {
		if _, rest, ok = strings.Cut(rest, p); !ok {
			return false
		}
	}
	return strings.HasSuffix(rest, parts[last])
}

var (
	bootOnce  sync.Once
	bootImage *py.Image
	bootErr   error
)

// booted is the interpreter image every test file starts from.
func booted(fsys base.FS) (*py.Image, error) {
	bootOnce.Do(func() { bootImage, bootErr = py.NewImage(fsys, host{}) })
	return bootImage, bootErr
}
