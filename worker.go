package fastapi

import (
	"context"
	"encoding/binary"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"maps"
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

	mu     sync.Mutex
	inner  map[uint32]*inner // by the call id of the middleware
	failed map[uint32]error  // by the call id of the function
}

// inner is what runs inside a middleware that called next.
type inner struct {
	ctx   context.Context
	reply chan frame
}

func (x *exchange) inside(middleware uint32) *inner {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.inner[middleware]
}

// next asks the guest to run what is inside the middleware, and waits for its response.
// raised tells that the error is an exception the guest holds.
func (x *exchange) next(ctx context.Context, w *worker, middleware uint32) (res *Response, raised bool, err error) {
	in := &inner{ctx, make(chan frame, 1)}
	x.mu.Lock()
	if x.inner[middleware] != nil {
		x.mu.Unlock()
		return nil, false, errors.New("fastapi: the middleware called next twice")
	}
	if x.inner == nil {
		x.inner = map[uint32]*inner{}
	}
	x.inner[middleware] = in
	x.mu.Unlock()
	w.in.push(frame{kind: 'N', id: middleware})
	var f frame
	select {
	case f = <-in.reply:
	case <-ctx.Done():
		return nil, false, ctx.Err()
	case <-x.ctx.Done():
		return nil, false, x.ctx.Err()
	}
	var r struct {
		Status  int         `json:"status"`
		Headers [][2]string `json:"headers"`
		Error   *string     `json:"error"`
		Call    uint32      `json:"call"`
	}
	if err := json.Unmarshal(f.meta, &r); err != nil {
		return nil, false, err
	}
	if r.Error != nil {
		x.mu.Lock()
		defer x.mu.Unlock()
		if err := x.failed[r.Call]; err != nil {
			return nil, true, err
		}
		return nil, true, errors.New(*r.Error)
	}
	res = &Response{Status: r.Status, Header: http.Header{}}
	for _, h := range r.Headers {
		res.Header.Add(h[0], fromLatin1(h[1]))
	}
	return res, false, nil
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
	wasi := base.NewWASI(base.WASIConfig{Stdout: os.Stdout, Stderr: os.Stderr, FS: fsys})
	var mod *base.Module
	defer func() {
		if r := recover(); r != nil {
			slog.Error("fastapi: the interpreter failed", "panic", r, "stack", string(debug.Stack()))
		}
		w.mu.Lock()
		w.closed = true
		w.mu.Unlock()
		close(w.dead)
		_ = wasi.CloseAll()
		if mod != nil {
			guest.ReleaseMemory(mod)
		}
	}()
	mod = guest.NewWithWASI(wasi, w)
	if exec(mod, "fastapigo_guest.build()") == 0 {
		exec(mod, "fastapigo_guest.serve()")
	}
}

func exec(m *base.Module, source string) int32 {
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
	case 'N':
		var n struct {
			Middleware uint32 `json:"middleware"`
		}
		if err := json.Unmarshal(f.meta, &n); err != nil {
			panic(err)
		}
		w.mu.Lock()
		x := w.open[f.id]
		w.mu.Unlock()
		if x != nil {
			x.inside(n.Middleware).reply <- f
		}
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
		Fn         string `json:"fn"`
		RID        uint32 `json:"rid"`
		Middleware uint32 `json:"middleware"` // the innermost one around the call, or 0
	}
	if err := json.Unmarshal(f.meta, &c); err != nil {
		panic(err)
	}
	w.mu.Lock()
	x := w.open[c.RID]
	w.mu.Unlock()
	if x == nil {
		// A middleware answered without waiting for next, or the client left: end what still runs.
		w.in.push(reply(f.id, map[string]any{"error": "the request ended"}))
		return
	}
	ctx := x.ctx
	if in := x.inside(c.Middleware); in != nil {
		ctx = in.ctx
	}
	fn := w.funcs[c.Fn]
	out, err := result(f.id, fn, func() (frame, error) {
		if fn.wrap != nil {
			return wrapped(f.id, fn, ctx, x, w)
		}
		return called(f.id, fn, ctx, f.body)
	})
	if err != nil {
		x.mu.Lock()
		if x.failed == nil {
			x.failed = map[uint32]error{}
		}
		x.failed[f.id] = err
		x.mu.Unlock()
	}
	w.in.push(out)
}

func reply(id uint32, meta any) frame {
	b, err := json.Marshal(meta)
	if err != nil {
		b = []byte(`{"error":"unencodable error"}`)
	}
	return frame{kind: 'V', id: id, meta: b}
}

// result runs a Go function. The error is the one next returns to the middleware around it.
func result(id uint32, fn *function, run func() (frame, error)) (out frame, err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("fastapi: panic", "func", fn.name, "panic", r, "stack", string(debug.Stack()))
			out, err = reply(id, map[string]any{"error": "panic"}), fmt.Errorf("panic: %v", r)
		}
	}()
	return run()
}

func wrapped(id uint32, fn *function, ctx context.Context, x *exchange, w *worker) (frame, error) {
	type outcome struct {
		res      *Response
		encoding string // Content-Encoding of the original body
		raised   bool
		err      error
	}
	var inside atomic.Pointer[outcome] // next may run in another goroutine
	res, err := fn.wrap(ctx, func(ctx context.Context) (*Response, error) {
		res, raised, err := x.next(ctx, w, id)
		o := &outcome{res: res, raised: raised, err: err}
		if res != nil {
			o.encoding = res.Header.Get("Content-Encoding")
		}
		inside.CompareAndSwap(nil, o) // a second call only fails
		return res, err
	})
	got := inside.Load()
	if got == nil {
		got = &outcome{}
	}
	switch {
	case err != nil:
		if got.raised && errors.Is(err, got.err) && err.Error() == got.err.Error() {
			return reply(id, map[string]any{"reraise": true}), err // reported where it happened
		}
		slog.Error("fastapi: middleware error", "func", fn.name, "err", err)
		return reply(id, map[string]any{"error": err.Error()}), err
	case res != nil && res == got.res && res.Body == nil:
		return reply(id, map[string]any{"keep": map[string]any{"status": res.Status, "headers": pairs(res.Header)}}), nil
	case res != nil && res == got.res && got.encoding != "" && res.Header.Get("Content-Encoding") == got.encoding:
		// It described the body that is replaced, such as one GZip compressed.
		plain := *res
		plain.Header = maps.Clone(res.Header)
		plain.Header.Del("Content-Encoding")
		return respond(id, fn, &plain)
	}
	return respond(id, fn, res)
}

func called(id uint32, fn *function, ctx context.Context, args []byte) (frame, error) {
	v, err := fn.call(ctx, args)
	if err != nil {
		if he, ok := errors.AsType[*HTTPError](err); ok {
			sent := *he
			sent.Header = maps.Clone(he.Header)
			for k, v := range sent.Header {
				sent.Header[k] = latin1(v)
			}
			return reply(id, map[string]any{"http": sent}), nil
		}
		slog.Error("fastapi: handler error", "func", fn.name, "err", err)
		return reply(id, map[string]any{"error": err.Error()}), err
	}
	switch v := v.(type) {
	case None:
		return reply(id, map[string]any{}), nil
	case Response:
		return respond(id, fn, &v)
	case *Response:
		return respond(id, fn, v)
	}
	body, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		slog.Error("fastapi: encoding the result", "func", fn.name, "err", err)
		return reply(id, map[string]any{"error": err.Error()}), err
	}
	return frame{kind: 'V', id: id, meta: []byte("{}"), body: body}, nil
}

// respond sends r in place of what FastAPI would make. The length is the guest's to set.
func respond(id uint32, fn *function, r *Response) (frame, error) {
	if r == nil {
		err := errors.New("nil Response")
		slog.Error("fastapi: no response", "func", fn.name, "err", err)
		return reply(id, map[string]any{"error": err.Error()}), err
	}
	h := maps.Clone(r.Header)
	maps.DeleteFunc(h, func(k string, _ []string) bool { return http.CanonicalHeaderKey(k) == "Content-Length" })
	status := r.Status
	if status == 0 {
		status = http.StatusOK
	}
	f := reply(id, map[string]any{"raw": map[string]any{"status": status, "headers": pairs(h)}})
	f.body = r.Body
	return f, nil
}

func pairs(h http.Header) [][2]string {
	out := [][2]string{}
	for k, vs := range h {
		for _, v := range vs {
			out = append(out, [2]string{k, latin1(v)})
		}
	}
	return out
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
