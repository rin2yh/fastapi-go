package fastapi

import (
	"context"
	"encoding/binary"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"os"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rin2yh/fastapi-go/internal/guest"
	"github.com/rin2yh/fastapi-go/internal/guest/base"
	"github.com/rin2yh/fastapi-go/internal/pylib"
)

// A frame is a kind, a request or call id, a JSON header and raw bytes.
// build/fastapigo_guest.py documents the kinds.
type frame struct {
	kind byte
	id   uint32
	meta []byte
	body []byte
}

func (f frame) encode() []byte {
	b := make([]byte, 0, 9+len(f.meta)+len(f.body))
	b = append(b, f.kind)
	b = binary.LittleEndian.AppendUint32(b, f.id)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(f.meta)))
	return append(append(b, f.meta...), f.body...)
}

func decodeFrame(b []byte) frame {
	n := 9 + binary.LittleEndian.Uint32(b[5:])
	return frame{b[0], binary.LittleEndian.Uint32(b[1:]), b[9:n], b[n:]}
}

// queue never blocks its writer, so a slow client cannot hold up the event loop.
type queue struct {
	mu     sync.Mutex
	items  []frame
	signal chan struct{}
}

func newQueue() *queue { return &queue{signal: make(chan struct{}, 1)} }

func (q *queue) push(f frame) {
	q.mu.Lock()
	q.items = append(q.items, f)
	q.mu.Unlock()
	select {
	case q.signal <- struct{}{}:
	default:
	}
}

func (q *queue) pop() (frame, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return frame{}, false
	}
	f := q.items[0]
	q.items[0] = frame{}
	q.items = q.items[1:]
	return f, true
}

type exchange struct {
	ctx context.Context
	out *queue
}

// worker is one interpreter. Only its own goroutine touches the module.
type worker struct {
	funcs   map[string]*function
	in      *queue
	stop    chan struct{}
	dead    chan struct{}
	built   chan error
	load    atomic.Int64
	current []byte

	mu     sync.Mutex
	open   map[uint32]*exchange
	closed bool
}

var guestFS = sync.OnceValues(func() (base.FS, error) {
	fsys := base.NewMemFS()
	return fsys, errors.Join(
		fsys.MkdirAll("lib", 0o755), fsys.MkdirAll("app", 0o755), fsys.WriteFile("lib/python.zip", pylib.Zip, 0o444))
})

func startWorker(spec []byte, funcs map[string]*function) (*worker, error) {
	fsys, err := guestFS()
	if err != nil {
		return nil, err
	}
	w := &worker{
		funcs: funcs, in: newQueue(), stop: make(chan struct{}), dead: make(chan struct{}),
		built: make(chan error, 1), open: map[uint32]*exchange{},
	}
	w.in.push(frame{kind: 'A', body: spec})
	go w.run(fsys)
	select {
	case err := <-w.built:
		if err != nil {
			close(w.stop)
		}
		return w, err
	case <-w.dead:
		return nil, errors.New("fastapi: the interpreter ended while it started")
	}
}

func (w *worker) run(fsys base.FS) {
	wasi := newWASI(fsys)
	release := func() {}
	defer func() {
		if r := recover(); r != nil {
			slog.Error("fastapi: the interpreter failed", "panic", r, "stack", string(debug.Stack()))
		}
		w.mu.Lock()
		w.closed = true
		w.mu.Unlock()
		close(w.dead)
		_ = wasi.CloseAll()
		release()
	}()
	mod, free, err := newInterpreter(wasi, w)
	release = free
	if err != nil {
		slog.Error("fastapi: starting the interpreter", "err", err)
		return
	}
	if runPython(mod, "fastapigo_guest.build()") == 0 {
		runPython(mod, "fastapigo_guest.serve()")
	}
}

func newWASI(fsys base.FS) *base.WasiStubs {
	return base.NewWASI(base.WASIConfig{Stdout: os.Stdout, Stderr: os.Stderr, FS: fsys})
}

// boot starts Python and imports FastAPI. Python picks its hash seed here, so this must run in every process
// and never at build time: a seed known in advance invites hash-flooding attacks.
func boot(m *base.Module) error {
	guest.Initialize(m)
	if guest.FgInit(m) != 0 || runPython(m, "import fastapigo_guest, gc; gc.collect(); gc.freeze()") != 0 {
		return errors.New("fastapi: Python did not start")
	}
	return nil
}

// started is a booted interpreter's memory, made once per process. Workers run on copy-on-write mappings of it.
var started = sync.OnceValue(func() *base.SharedImage {
	var m *base.Module
	var wasi *base.WasiStubs
	defer func() {
		if m != nil {
			_ = wasi.CloseAll()
			guest.ReleaseMemory(m)
		}
	}()
	return base.NewSharedSnapshot(func() (*base.Module, error) {
		fsys, err := guestFS()
		if err != nil {
			return nil, err
		}
		wasi = newWASI(fsys)
		m = guest.NewWithWASI(wasi, &worker{})
		return m, boot(m)
	})
})

// memoryCeiling is how far a worker's memory may grow: all of wasm32's 4 GiB where int holds it.
const memoryCeiling = math.MaxInt & (1<<32 - 1)

// newInterpreter returns a booted interpreter and the function that frees its memory.
func newInterpreter(wasi *base.WasiStubs, host base.HostImports) (*base.Module, func(), error) {
	image := started()
	memory, err := image.Memory(memoryCeiling)
	if err != nil { // no mmap, or nowhere to put the image: boot one here, which only costs time and memory
		m := guest.NewWithWASI(wasi, host)
		return m, func() { guest.ReleaseMemory(m) }, boot(m)
	}
	m := guest.NewFromSnapshot(wasi, host, memory, image.Size(), image.Globals())
	return m, func() {
		guest.ReleaseMemory(m)
		_ = base.UnmapMemory(memory)
	}, nil
}

func runPython(m *base.Module, source string) int32 {
	p := guest.FgAlloc(m, int32(len(source)+1))
	copy(guest.Memory(m)[uint32(p):], source+"\x00")
	return guest.FgExec(m, p)
}

// Poll, Read and Send are the guest's imports.
func (w *worker) Poll(_ *base.Module, ms int64) int32 {
	var timeout <-chan time.Time
	if ms > 0 {
		t := time.NewTimer(time.Duration(ms) * time.Millisecond)
		defer t.Stop()
		timeout = t.C
	}
	for {
		if f, ok := w.in.pop(); ok {
			w.current = f.encode()
			return int32(len(w.current))
		}
		if ms == 0 {
			return -1
		}
		select {
		case <-w.in.signal:
		case <-timeout:
			return -1
		case <-w.stop:
			return -2
		}
	}
}

func (w *worker) Read(m *base.Module, p int32) {
	copy(guest.Memory(m)[uint32(p):], w.current)
	w.current = nil
}

func (w *worker) Send(m *base.Module, p, n int32) {
	b := make([]byte, n)
	copy(b, guest.Memory(m)[uint32(p):])
	f := decodeFrame(b)
	switch f.kind {
	case 'U':
		var u struct {
			Error *string `json:"error"`
		}
		err := json.Unmarshal(f.meta, &u)
		if u.Error != nil {
			err = errors.New("fastapi: " + *u.Error)
		}
		select {
		case w.built <- err:
		default:
		}
	case 'C':
		go w.call(f)
	default:
		w.mu.Lock()
		x := w.open[f.id]
		w.mu.Unlock()
		if x != nil {
			x.out.push(f)
		}
	}
}

func (w *worker) call(f frame) {
	var c struct {
		Fn  string `json:"fn"`
		RID uint32 `json:"rid"`
	}
	if err := json.Unmarshal(f.meta, &c); err != nil {
		panic(err)
	}
	w.mu.Lock()
	x := w.open[c.RID]
	w.mu.Unlock()
	if x == nil {
		return
	}
	w.in.push(result(f.id, w.funcs[c.Fn], x.ctx, f.body))
}

func result(id uint32, fn *function, ctx context.Context, args []byte) (out frame) {
	fail := func(meta any) frame {
		b, err := json.Marshal(meta)
		if err != nil {
			b = []byte(`{"error":"unencodable error"}`)
		}
		return frame{kind: 'V', id: id, meta: b}
	}
	defer func() {
		if r := recover(); r != nil {
			slog.Error("fastapi: panic", "func", fn.name, "panic", r, "stack", string(debug.Stack()))
			out = fail(map[string]any{"error": "panic"})
		}
	}()
	v, err := fn.call(ctx, args)
	if err != nil {
		if he, ok := errors.AsType[*HTTPError](err); ok {
			return fail(map[string]any{"http": he})
		}
		slog.Error("fastapi: handler error", "func", fn.name, "err", err)
		return fail(map[string]any{"error": err.Error()})
	}
	if r, ok := v.(Response); ok {
		v = &r
	}
	switch v := v.(type) {
	case None:
		return frame{kind: 'V', id: id, meta: []byte("{}")}
	case *Response:
		if v == nil {
			return fail(map[string]any{"error": "nil Response"})
		}
		headers := [][2]string{}
		for k, vs := range v.Header {
			if http.CanonicalHeaderKey(k) != "Content-Length" {
				for _, s := range vs {
					headers = append(headers, [2]string{k, s})
				}
			}
		}
		status := v.Status
		if status == 0 {
			status = http.StatusOK
		}
		f := fail(map[string]any{"raw": map[string]any{"status": status, "headers": headers}})
		f.body = v.Body
		return f
	}
	body, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		slog.Error("fastapi: encoding the result", "func", fn.name, "err", err)
		return fail(map[string]any{"error": err.Error()})
	}
	return frame{kind: 'V', id: id, meta: []byte("{}"), body: body}
}

// pool spreads requests over workers. State lives in Go, so any worker can serve any request.
type pool struct {
	spec    []byte
	funcs   map[string]*function
	workers []atomic.Pointer[worker]
	done    chan struct{}
	once    sync.Once
}

func newPool(n int, spec []byte, funcs map[string]*function) (*pool, error) {
	p := &pool{spec: spec, funcs: funcs, workers: make([]atomic.Pointer[worker], n), done: make(chan struct{})}
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			w, err := startWorker(spec, funcs)
			if errs[i] = err; err == nil {
				p.workers[i].Store(w)
				go p.keep(i, w)
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			p.close()
			return nil, err
		}
	}
	return p, nil
}

// keep replaces a worker whose interpreter failed.
func (p *pool) keep(i int, w *worker) {
	for {
		select {
		case <-p.done:
			return
		case <-w.dead:
		}
		p.workers[i].Store(nil)
		next, err := startWorker(p.spec, p.funcs)
		if err != nil {
			slog.Error("fastapi: restarting a worker", "err", err)
			select {
			case <-p.done:
				return
			case <-time.After(time.Second):
				continue
			}
		}
		w = next
		p.workers[i].Store(w)
		select {
		case <-p.done:
			close(w.stop)
			return
		default:
		}
	}
}

func (p *pool) pick() *worker {
	var best *worker
	for i := range p.workers {
		if w := p.workers[i].Load(); w != nil && (best == nil || w.load.Load() < best.load.Load()) {
			best = w
		}
	}
	return best
}

func (p *pool) close() {
	p.once.Do(func() {
		close(p.done)
		for i := range p.workers {
			if w := p.workers[i].Load(); w != nil {
				select {
				case <-w.stop:
				default:
					close(w.stop)
				}
				<-w.dead
			}
		}
	})
}

func (w *worker) add(id uint32, x *exchange) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return fmt.Errorf("fastapi: the worker ended")
	}
	w.open[id] = x
	return nil
}

func (w *worker) remove(id uint32) {
	w.mu.Lock()
	delete(w.open, id)
	w.mu.Unlock()
}
